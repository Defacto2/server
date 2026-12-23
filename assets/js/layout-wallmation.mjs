/**
 * @module layout-wallmation
 * Handles tile sizing and visibility-based playback for /files/wallmation.
 */
export default function wallmation() {
  const grid = document.getElementById('wallmation-grid');
  if (!grid) return;

  const STORAGE_KEY = 'wallmation-tile-size';
  const validSizes = new Set(['md', 'lg', 'xl']);
  const buttons = Array.from(document.querySelectorAll('[data-wall-size]'));

  function applySize(size, persist) {
    if (!validSizes.has(size)) return;
    grid.dataset.size = size;
    buttons.forEach((b) => {
      const active = b.dataset.wallSize === size;
      b.classList.toggle('btn-primary', active);
      b.classList.toggle('btn-outline-secondary', !active);
      b.setAttribute('aria-pressed', active ? 'true' : 'false');
    });
    if (persist) {
      try {
        localStorage.setItem(STORAGE_KEY, size);
      } catch {
        // ignore storage errors
      }
    }
  }

  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved) applySize(saved, false);
  } catch {
    // ignore storage errors
  }

  buttons.forEach((btn) => {
    btn.addEventListener('click', () => applySize(btn.dataset.wallSize, true));
  });

  const BLANK = 'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7';
  const imgs = Array.from(grid.querySelectorAll('img[data-anim]'));
  const countEl = document.getElementById('wallmation-count');
  if (countEl) countEl.textContent = `${imgs.length} animations`;
  const visible = new Set();

  function play(img) {
    if (img.getAttribute('src') !== img.dataset.anim) {
      img.setAttribute('src', img.dataset.anim);
    }
    img.classList.remove('is-paused');
  }

  function pause(img) {
    const fallback = img.dataset.static || BLANK;
    if (img.getAttribute('src') !== fallback) {
      img.setAttribute('src', fallback);
    }
    img.classList.add('is-paused');
  }

  const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reducedMotion) {
    const notice = document.createElement('div');
    notice.className = 'alert alert-info mx-3 mb-2 py-2 small';
    notice.setAttribute('role', 'status');
    notice.textContent = 'Animations are paused because your device has Reduce motion enabled.';
    grid.closest('.wallmation-shell')?.before(notice);
    return;
  }

  if ('IntersectionObserver' in window) {
    const observer = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        const img = entry.target;
        if (entry.isIntersecting) {
          visible.add(img);
          if (!document.hidden) play(img);
        } else {
          visible.delete(img);
          pause(img);
        }
      }
    }, { rootMargin: '0px', threshold: 0.95 });

    imgs.forEach((img) => observer.observe(img));

    document.addEventListener('visibilitychange', () => {
      if (document.hidden) {
        visible.forEach(pause);
      } else {
        visible.forEach(play);
      }
    });
  } else {
    imgs.forEach(play);
  }
}
