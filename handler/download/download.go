// Package download handles the client file downloads.
package download

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Defacto2/helper"
	"github.com/Defacto2/server/handler/sess"
	"github.com/Defacto2/server/internal/dir"
	"github.com/Defacto2/server/internal/extensions"
	"github.com/Defacto2/server/internal/nils"
	"github.com/Defacto2/server/internal/postgres/models"
	"github.com/Defacto2/server/internal/tags"
	"github.com/Defacto2/server/model"
	"github.com/labstack/echo/v5"
)

const (
	// LargeFileThreshold is the file size above which non-editor downloads
	// share the global concurrency cap.
	LargeFileThreshold int64 = 15 * 1024 * 1024
	// maxConcurrentLarge is the maximum number of simultaneous large downloads
	// served to non-editors.
	maxConcurrentLarge = 3
	// LargeRetryAfter is the Retry-After header value sent with 503 responses.
	LargeRetryAfter = "30"
)

var (
	ErrNone = errors.New("download: not found")
	ErrStat = errors.New("download: file kept on this server cannot be found")
	ErrBusy = errors.New("download: too many concurrent large downloads")

	largeSem = make(chan struct{}, maxConcurrentLarge)
)

// Checksum serves the checksums for the requested file.
// The response is a text file named "checksums.txt" with the checksum and filename.
// The id string is the UID filename of the requested file.
func Checksum(ctx context.Context, c *echo.Context, db *sql.DB, obfsKey string) error {
	const format = "download checksum id %v: %w"
	if err := nils.Check(ctx, c, db); err != nil {
		return fmt.Errorf(format, obfsKey, err)
	}

	art, err := model.OneFileByKey(ctx, db, obfsKey)
	if err != nil {
		if sess.Editor(c) {
			art, err = model.OneEditByKey(ctx, db, obfsKey)
		}
		if err != nil {
			return fmt.Errorf(format, obfsKey, err)
		}
	}

	// an example checksum file body created by `shasum`
	// 72f8a29d75993487b7ad5ad3a17d2f65ed4c41be155adbda88258d0458fcfe29f55e2e31b0316f01d57f4427ca9e2422  sk8-01.jpg
	sum := strings.TrimSpace(art.FileIntegrityStrong.String)
	if sum == "" {
		return fmt.Errorf(format, art.ID, ErrNone)
	}
	name := art.Filename.String
	body := []byte(sum + " " + name)

	const fmtinf = "%s for " + format
	f, err := dir.CreateTemp("checksum-server.*.txt")
	if err != nil {
		return fmt.Errorf(fmtinf, "create temp file", obfsKey, err)
	}

	file := f.Name()
	defer os.Remove(file)

	if _, err := f.Write(body); err != nil {
		_ = f.Close()
		return fmt.Errorf(fmtinf, "write", obfsKey, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf(fmtinf, "close", obfsKey, err)
	}

	file = strings.TrimPrefix(file, "/")
	err = c.Attachment(file, "checksums.txt")
	if err != nil {
		return fmt.Errorf(fmtinf, "attachment", obfsKey, err)
	}

	return nil
}

// LastModified returns the last modification date and time that can be used
// with a HTTP Last-Modified [header].
//
//	RFC1123     = "Mon, 02 Jan 2006 15:04:05 MST"
//
// example output: Wed, 21 Oct 2015 07:28:00 GMT
// [header]:https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Last-Modified
func LastModified(art *models.File) string {
	const none = ""
	if art == nil || !art.FileLastModified.Valid {
		return none
	}

	if art.FileLastModified.Time.Year() <= model.EpochYear {
		return none
	}

	return art.FileLastModified.Time.UTC().Format(http.TimeFormat)
}

// Download configuration.
type Download struct {
	Dir    dir.Directory // Dir is the absolute path to the download directory.
	Inline bool          // Inline is true if the file should attempt to display in the browser.
}

// HTTPSend serves files to the client and prompts for a save location.
// The download relies on the URL ID parameter to determine the requested file.
func (d Download) HTTPSend(sl *slog.Logger, c *echo.Context, db *sql.DB) error {
	const msg = "download http send"
	const format = msg + " %s: %w"
	if err := nils.Check(sl, c, db); err != nil {
		return fmt.Errorf("%s: %w", msg, err)
	}

	logWarn := func(s, path, filename string, id int64) {
		sl.Warn(msg+" "+s, slog.String("path", path), slog.Int64("id", id),
			slog.String("filename", filename))
	}

	obfsKey := c.Param("id")
	ctx := c.Request().Context()
	art, err := model.OneFileByKey(ctx, db, obfsKey)
	switch {
	case err != nil && sess.Editor(c):
		art, err = model.OneEditByKey(ctx, db, obfsKey)
		if err != nil {
			return fmt.Errorf(format, "one edit by key", err)
		}
	case err != nil:
		return fmt.Errorf(format, "one file by key", err)
	}

	name := art.Filename.String
	uid := strings.TrimSpace(art.UUID.String)
	file := d.Dir.Join(uid)
	if !helper.Stat(file) {
		logWarn("cannot find the download file", file, art.Filename.String, art.ID)
		return fmt.Errorf("%s, %w: %s", msg, ErrStat, name)
	}
	if name == "" {
		logWarn("cannot find the download filename", file, art.Filename.String, art.ID)
		name = file
	}

	if d.Inline {
		text := tags.IsText(art.Platform.String)
		ext := filepath.Ext(art.Filename.String)
		return inline(c, text, file, name, ext)
	}

	if !sess.Editor(c) {
		info, err := os.Stat(file)
		if err != nil {
			logWarn("cannot stat the download file", file, art.Filename.String, art.ID)
			return fmt.Errorf("%s, %w: %s", msg, ErrStat, name)
		}
		if info.Size() > LargeFileThreshold {
			select {
			case largeSem <- struct{}{}:
				defer func() { <-largeSem }()
			default:
				return fmt.Errorf("%s: %w", msg, ErrBusy)
			}
		}
	}

	lastmod := LastModified(art)
	if lastmod != "" {
		// echo/v5 requires unwrapping to insert a header
		resp, err := echo.UnwrapResponse(c.Response())
		if err != nil {
			return fmt.Errorf(format, "http send unwrap response", err)
		}
		resp.Before(func() {
			resp.Header().Set(echo.HeaderLastModified, lastmod)
		})
	}

	file = strings.TrimPrefix(file, "/")
	if err := c.Attachment(file, name); err != nil {
		return fmt.Errorf(format, "attachment", err)
	}

	return nil
}

func inline(c *echo.Context, text bool, file, name, ext string) error {
	const format = "http send %s: %w"
	if err := nils.Check(c); err != nil {
		return fmt.Errorf(format, "check", err)
	}

	ext = strings.ToLower(ext)
	if text && slices.Contains(extensions.Image(), ext) {
		text = false
	}
	if text && slices.Contains(extensions.Media(), ext) {
		text = false
	}
	if !text {
		file = strings.TrimPrefix(file, "/")
		if err := c.Inline(file, name); err != nil {
			return fmt.Errorf(format, "inline", err)
		}
		return nil
	}

	contentType, err := textContentType(file)
	if err != nil {
		return fmt.Errorf(format, "content type", err)
	}
	if contentType != "" {
		c.Response().Header().Set(echo.HeaderContentType, contentType)
	}

	file = strings.TrimPrefix(file, "/")
	if err := c.Inline(file, name); err != nil {
		return fmt.Errorf(format, "text as inline", err)
	}

	return nil
}

func textContentType(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	var bom [2]byte
	n, err := f.Read(bom[:])
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read bom: %w", err)
	}
	if n == len(bom) {
		switch {
		case bom[0] == 0xff && bom[1] == 0xfe:
			return "text/plain; charset=utf-16le", nil
		case bom[0] == 0xfe && bom[1] == 0xff:
			return "text/plain; charset=utf-16be", nil
		}
	}

	modernText, err := helper.UTF8(file)
	if err != nil {
		return "", fmt.Errorf("utf-8: %w", err)
	}
	if !modernText {
		return "text/plain; charset=iso-8859-1", nil
	}
	return "", nil
}

// ExtraZip configuration.
type ExtraZip struct {
	Extra    dir.Directory // Extra is the absolute path to the extra directory.
	Download dir.Directory // Download is the absolute path to the download directory.
}

// HTTPSend looks for any zip files in the extra directory and serves them to the client,
// otherwise it will serve the standard download file.
//
// This is used for obsolete file types that have been re-archived into a standard zip file.
func (e ExtraZip) HTTPSend(ctx context.Context, c *echo.Context, db *sql.DB) error {
	const msg = "extra zip http send"
	const format = msg + " %s: %w"
	if err := nils.Check(ctx, c, db); err != nil {
		return fmt.Errorf(format, "check", err)
	}

	obfsKey := c.Param("id")
	art, err := model.OneFileByKey(ctx, db, obfsKey)
	switch {
	case err != nil && sess.Editor(c):
		art, err = model.OneEditByKey(ctx, db, obfsKey)
		if err != nil {
			return fmt.Errorf(format, "one edit by key", err)
		}
	case err != nil:
		return fmt.Errorf(format, "one file by key", err)
	}

	ext := ".zip"
	name := filepath.Base(art.Filename.String) + ext
	uid := strings.TrimSpace(art.UUID.String)
	file := e.Extra.Join(uid + ext)
	if !helper.Stat(file) {
		name = art.Filename.String
		file = e.Download.Join(uid)
		if !helper.Stat(file) {
			return fmt.Errorf("%s, %w: %s", msg, ErrStat, name)
		}
	}
	if name == "" {
		name = file
	}

	file = strings.TrimPrefix(file, "/")
	if err := c.Attachment(file, name); err != nil {
		return fmt.Errorf(format, "attachment", err)
	}

	return nil
}
