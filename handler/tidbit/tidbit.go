// Package tidbit offers hyperlinked historical information about the Scene releasers and groups.
//
//nolint:exhaustruct_v5,gochecknoglobals
package tidbit

import (
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"path"
	"slices"
	"strings"

	"github.com/Defacto2/server/handler/releaser"
	"github.com/Defacto2/server/internal/nils"
	"github.com/Defacto2/server/model"
	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

const Dir = "public/md/tidbit" // Dir is the relative directory of the markdown files.

const extensions = parser.CommonExtensions | parser.AutoHeadingIDs | parser.NoEmptyLineBeforeBlock | parser.Footnotes

const (
	acidProd     = "acid-productions"
	bcc          = "boys-from-company-c"
	cellar       = "the-cellar-elite"
	cia          = "crackers-in-action"
	copyright    = "copyright-infiltration-agency"
	cws          = "courier-weektop-scorecard"
	dynamix      = "dynamix"
	fairlight    = "fairlight"
	fiveO        = "five-o"
	genesis      = "genesis"
	grim         = "graphics-rendered-in-magnificence"
	hybrid       = "hybrid"
	inc          = "international-network-of-crackers"
	pe           = "public-enemy"
	pentagram    = "pentagram"
	ptlClub      = "ptl-club"
	pwa          = "pirates-with-attitudes"
	razor1911    = "razor-1911"
	sda          = "silicon-dream-artists"
	tdt          = "the-dream-team"
	theFirm      = "the-firm"
	trsi         = "tristar-ampersand-red-sector-inc"
	untouchables = "untouchables"
)

// ID is the identifier of the tidbit.
type ID int

// URI is the URL slug of the releaser.
type URI string

// Tidbits is a map of tidbits mapped to their URIs.
type Tidbits map[ID][]URI

// Tidbit is a map of tidbits mapped to their descriptions.
type Tidbit map[ID]string

var groups = Tidbits{
	1:    []URI{untouchables, "the-untouchables"},
	1111: []URI{"the-racketeers", "digital-gang", "strata_crackers", "usalliance", "byt"},
	111:  []URI{theFirm},
	2:    []URI{fiveO},
	200:  []URI{fiveO, bcc, "pirates-r-us", theFirm},
	3:    []URI{fairlight, "united-software-association*fairlight"},
	4:    []URI{"the-zapper"},
	5:    []URI{"ipl"},
	400:  []URI{fairlight, "artists-in-revolt"},
	500:  []URI{fairlight, "fairlight-dox"},
	6:    []URI{"aces-of-ansi-art", acidProd},
	666:  []URI{acidProd},
	667:  []URI{acidProd, "the-acquisition"},
	669:  []URI{acidProd, "relentless-pursuit-of-magnificence"},
	668:  []URI{"acid-newsletter"},
	7:    []URI{"the-duplicators"},
	8:    []URI{"pirates-club-inc"},
	9:    []URI{"against-software-protection"},
	10:   []URI{"software-pirates-inc"},
	11:   []URI{"the-illinois-pirates"},
	12:   []URI{"cracking-101", "national-elite-underground-alliance", "buck-naked-productions"},
	13:   []URI{"esp-pirates", "esp-headquarters-bbs"},
	14:   []URI{"silicon-valley-swappe-shoppe"},
	15:   []URI{"toads"},
	515:  []URI{fiveO, "toads"},
	16:   []URI{"c-ampersand-m"},
	17:   []URI{"the-billionarre-boys-club"},
	18:   []URI{"canadian-pirates-inc", "kgb", ptlClub},
	19:   []URI{"the-underground-council"},
	199:  []URI{ptlClub, "sprint", "the-underground-council", "byte-bandits-bbs", "triad"},
	// MCM / INC / NYC etc require a sequential order
	20:  []URI{"miami-cracking-machine"},                           // 201
	26:  []URI{"new-york-crackers"},                                // 202
	201: []URI{"new-york-crackers", "miami-cracking-machine", inc}, // 20
	202: []URI{inc},                                                // 26
	333: []URI{"norwegian-cracking-company", inc, "the-humble-guys"},
	// end
	21:   []URI{"public-domain"},
	22:   []URI{"bentley-sidwell-productions"},
	23:   []URI{bcc},
	24:   []URI{fairlight},
	25:   []URI{"future-crew"},
	27:   []URI{"vortex-software"},
	28:   []URI{copyright},
	2700: []URI{theFirm, "swat", "national-underground-application-alliance", fairlight},
	2800: []URI{theFirm, "mutual-assured-destruction", pe},
	29:   []URI{"big-brother"},
	30:   []URI{"cmen"},
	31:   []URI{"erkle"},
	32:   []URI{"extasy", "xerox", fairlight},
	34:   []URI{"scd_dox", "software-chronicles-digest"},
	35:   []URI{"software-chronicles-digest"},
	36:   []URI{"the-humble-guys"},
	37:   []URI{"netrunners", "minor-threat", "nexus"},
	38:   []URI{"mai-review", "sda-review", sda},
	39:   []URI{sda, "masters-of-abstractions-and-illusions", "maximized-ansi-designers"},
	40:   []URI{"hype"},
	41:   []URI{"alpha-flight", "outlaws", "storm-inc"},
	42:   []URI{"thhg"},
	43:   []URI{"tmh"},
	44:   []URI{"the-racketeers"},
	45:   []URI{cia},
	46:   []URI{"legion-of-doom"},
	47:   []URI{"the-grand-council"},
	48:   []URI{untouchables, "uniq", "xap", pentagram},
	488:  []URI{untouchables, "untouchable-art"},
	49:   []URI{"italsoft"},
	50:   []URI{"future-brain-inc"},
	51:   []URI{"pirate"},
	52:   []URI{"creators-of-intense-art", "art-creation-enterprise"},
	53:   []URI{"vla"},
	54:   []URI{"the-north-west-connection"},
	55:   []URI{"the-sysops-association-network"},
	56:   []URI{"american-pirate-industries"},
	57:   []URI{"pirates-sick-of-initials"},
	58:   []URI{"byte-bandits-bbs"},
	59:   []URI{"sorcerers"},
	590:  []URI{"sorcerers", "future-brain-inc"},
	60:   []URI{"katharsis"},
	61:   []URI{"national-elite-underground-alliance"},
	62:   []URI{pe, "pe*trsi*tdt", "north-american-society-of-anarchists", "red-sector-inc", tdt},
	63:   []URI{pe},
	64:   []URI{razor1911},
	65:   []URI{trsi, "red-sector-inc"},
	66:   []URI{trsi, "pe*trsi*tdt", tdt, "skid-row", "coop"},
	67:   []URI{trsi},
	68:   []URI{tdt},
	69:   []URI{"rom-1911", razor1911},
	70:   []URI{"high-society"},
	71:   []URI{"trinity-reviews", "lancelot-2"},
	72:   []URI{"real-pirates-guide"},
	73:   []URI{"the-amatuer-crackist-tutorial"}, //nolint:misspell
	74:   []URI{"church-chat", ptlClub},
	75:   []URI{"corrupted-programming-international", "cpi-newsletter"},
	76:   []URI{"official-unprotection-scheme-library", "copycats-inc"},
	77:   []URI{"the-elementals-piratelist"},
	78:   []URI{"game-release-list"},
	79:   []URI{"gif-news"},
	80:   []URI{"hackers-unlimited", "mickey-mouse-club"},
	800:  []URI{"hackers-unlimited", "mickey-mouse-club", cia},
	81:   []URI{"national-pirate-list"},
	82:   []URI{"phreakers-handbook"},
	83:   []URI{"spectrum"},
	84:   []URI{"the-pirate-world", "the-pirate-syndicate"},
	85:   []URI{fairlight},
	86:   []URI{"scb"},
	87:   []URI{"imperial-warlords"},
	88:   []URI{"public-brand-software"},
	89:   []URI{"stealth-pirates-corp"},
	90:   []URI{"occult-network"},
	91:   []URI{"microcomputer-assembly-software-hackers"},
	92:   []URI{"the-knights-of-the-round-table"},
	93:   []URI{"black-star-productions"},
	94:   []URI{"the-washington-state-network"},
	95:   []URI{"reno"},
	96:   []URI{"myth-inc"},
	97:   []URI{"crime-syndicate-net"},
	98:   []URI{"ecp"},
	99:   []URI{"west-coast-alliance"},
	100:  []URI{"warriors-against-copy-protection"},
	101:  []URI{"the-stealth-pirate-network"},
	102:  []URI{"state-of-the-art"},
	103:  []URI{"psycho-corporate-productions"},
	104:  []URI{"association-of-software-conspiracy"},
	105:  []URI{"north-american-pirate_phreak-association"},
	106:  []URI{"the-union"},
	107:  []URI{"the-sure-logic-syndicate"},
	108:  []URI{"the-alternative"},
	109:  []URI{"quartex"},
	110:  []URI{"gainseville-pirates-association"},
	112:  []URI{"ffa"},
	113:  []URI{"eagle-soft-incorporated"},
	114:  []URI{"digital-exchange-pirate-board-alliance"},
	115:  []URI{"bdp"},
	116:  []URI{"assembly-language-magazine"},
	117:  []URI{"acme"},
	118:  []URI{"acronym"},
	119:  []URI{"bad-ass-dudes", "bad-news"},
	120:  []URI{"bad-association"},
	121:  []URI{"classic-vocs"},
	122:  []URI{"club-elan"},
	123:  []URI{"damn-excellent-ansi-design"},
	1234: []URI{"damn-excellent-ansi-design", inc},
	124:  []URI{"digital-noise-alliance"},
	125:  []URI{"disassemblers-of-america"},
	126:  []URI{"dragon-clan"},
	127:  []URI{"dread"},
	128:  []URI{"dutch-computer-enterprise"},
	129:  []URI{"east-coast-connection"},
	130:  []URI{"electro-magnetic-crackers", "ultra-tech*electro-magnetic-crackers"},
	// 131:  []URI{"ultra-tech*electro-magnetic-crackers"},
	132:  []URI{"game_busters"},
	133:  []URI{"gcl"},
	134:  []URI{"heavenly-hackers-group"},
	135:  []URI{"interceptor"},
	136:  []URI{"los-angeles-sysops-alliance"},
	137:  []URI{"mad"},
	138:  []URI{"oblivion"},
	139:  []URI{"pacific-brigade"},
	140:  []URI{"paradox"},
	141:  []URI{"pc_cracking-service"},
	142:  []URI{"personal-cracking"},
	143:  []URI{"petra"},
	144:  []URI{"powr"},
	145:  []URI{"psycho"},
	146:  []URI{"roach"},
	147:  []URI{"west-coast-cracking-production"},
	148:  []URI{"warez"},
	149:  []URI{"unit-173"},
	150:  []URI{"union-of-crackers"},
	151:  []URI{"tired-of-protection"},
	152:  []URI{"the-warez-alliance"},
	153:  []URI{"the-syndicate"},
	154:  []URI{"strike"},
	155:  []URI{"software-in-danger"},
	156:  []URI{"roi-production", "warez-houze-bbs"},
	157:  []URI{"the-ware-report"},
	158:  []URI{copyright},
	159:  []URI{copyright, cia},
	160:  []URI{"god-network"},
	161:  []URI{"corporation-for-public-cybercasting-2001"},
	162:  []URI{"defjam"},
	163:  []URI{"amateur-crackist-tutorial"},
	164:  []URI{"phoenix"},
	165:  []URI{"advanced-pirate-technology"},
	166:  []URI{"censor", "rabid"},
	167:  []URI{"cosmic-press"},
	168:  []URI{"dune-newsletter", "deadly-underground-network-of-elites"},
	169:  []URI{"fear-newsletter"},
	170:  []URI{"galactic-review"},
	171:  []URI{"illuminatus"},
	172:  []URI{"victoria-independent-piracy"},
	173:  []URI{"tsan-newsletter"},
	174:  []URI{"toxic-shock"},
	175:  []URI{"the-humble-review", "thg-fx"},
	1750: []URI{"thg-fx"},
	176:  []URI{"radiant"},
	177:  []URI{"quasar-magazine"},
	178:  []URI{"propaganda"},
	179:  []URI{"prevues"},
	180:  []URI{"nuke-infojournal"},
	181:  []URI{"micropirates-inc"},
	182:  []URI{"legion-of-dynamic-discord"},
	183:  []URI{"lancelot"},
	184:  []URI{"insanity"},
	185:  []URI{"imphobia"},
	186:  []URI{"bbslst"},
	187:  []URI{"7415"},
	188:  []URI{"ameriboards"},
	189:  []URI{"copiers-newsletter"},
	190:  []URI{"apex"},
	192:  []URI{"dmz-review"},
	193:  []URI{"eliteslst"},
	194:  []URI{"euro_bbs_list"},
	195:  []URI{"excretion-anarchy"},
	196:  []URI{"graphically-enhanced-magazine"},
	197:  []URI{"hype-magazine", "hype"},
	198:  []URI{"lancelot-2"},
	203:  []URI{"mac_pirate-list"},
	204:  []URI{"mr-bane-800-number-list"},
	205:  []URI{"national-network-of-anarchists-and-nihilists"},
	206:  []URI{"not-productions"},
	207:  []URI{"pirates-analyze-warez"},
	208:  []URI{"pirates-cove"},
	209:  []URI{"swedish-real-top-list"},
	210:  []URI{"the-cutting-edge"},
	211:  []URI{"the-dark-wheel"},
	212:  []URI{"the-hack-report"},
	213:  []URI{"the-illustrator", "prognosis"},
	214:  []URI{"the-product"},
	215:  []URI{"the-software-review"},
	216:  []URI{"uncut-ware-report"},
	217:  []URI{"ware-report"},
	218:  []URI{"wildsider"},
	219:  []URI{"world-elite-bbs-list"},
	220:  []URI{"adrenalin"},
	221:  []URI{"brumus-bear-review"},
	222:  []URI{"apex-reviewers"},
	223:  []URI{"anti-warez-association"},
	224:  []URI{"altered-reality"},
	225:  []URI{"globelist-world-bbs-listing"},
	226:  []URI{"elite-underground"},
	227:  []URI{"elite-bbs-listing"},
	228:  []URI{"demented-review-crew"},
	229:  []URI{"cybercrime-international-network", "packet"},
	230:  []URI{"criminals-of-radical-extremes"},
	231:  []URI{"criminal-intent"},
	232:  []URI{"corruption"},
	233:  []URI{"iridium-magazine"},
	234:  []URI{"hijack"},
	235:  []URI{"ice-weekly-newsletter"},
	236:  []URI{"infinity-crew"},
	237:  []URI{"insane-reality"},
	238:  []URI{"maniac-magazine"},
	239:  []URI{"osmium"},
	240:  []URI{"pandemonium"},
	241:  []URI{"paradigm-press"},
	242:  []URI{"pc-charts"},
	243:  []URI{"phantasy-magazine"},
	244:  []URI{"pirate-sites"},
	245:  []URI{"review-inc", "wildstar"},
	246:  []URI{"shallow-grounds"},
	247:  []URI{"spetznas"},
	248:  []URI{"spreadpoint"},
	249:  []URI{"terratron"},
	250:  []URI{"the-real-console-release-charts"},
	251:  []URI{"the-review-crew"},
	252:  []URI{"top-group-charts"},
	253:  []URI{"traderslist", "fabulous-baker-boys"},
	254:  []URI{"underground-experts-united"},
	255:  []URI{"unreal-magazine"},
	256:  []URI{"atomic-review"},
	257:  []URI{"aryan-sekret-service"},
	259:  []URI{"anti-debugging-tricks"},
	260:  []URI{"lithium", "alt_1"},
	261:  []URI{"the-alliance"},
	262:  []URI{"brotherhood-of-warez"},
	263:  []URI{"blur"},
	264:  []URI{"blackadder-ftp-site-list"},
	265:  []URI{"big-book-of-boxes"},
	266:  []URI{"best-of-the-best-phreaking-man", "the-brotherhood"},
	267:  []URI{"bizarre-types-of-wares"},
	268:  []URI{"ralph-productions", "coming-soon"},
	269:  []URI{"console-news"},
	270:  []URI{"corpse", "corosion"}, //nolint:misspell
	271:  []URI{"consolitation"},
	272:  []URI{"doyadigm"},
	273:  []URI{"digital-press", "console-gaming-informers"},
	274:  []URI{"distorted"},
	275:  []URI{"demo-reviews"},
	276:  []URI{"datazine"},
	277:  []URI{"dreadloc"},
	278:  []URI{"frontier-console-magazine"},
	279:  []URI{"evolution-magazine"},
	280:  []URI{"german-modem-scene-report"},
	281:  []URI{"future-game-listings"},
	282:  []URI{"image-magazine"},
	283:  []URI{"hard-core-hackers"},
	284:  []URI{"insomnia-emag"},
	285:  []URI{"banch-o-guyz", "lamer-of-the-world"},
	286:  []URI{"nsdap"},
	287:  []URI{"no-fear", "nofear-news"},
	288:  []URI{"pirate-software-alliance"},
	289:  []URI{"ntt"},
	290:  []URI{"really-awful-music", "ram-newszine"},
	291:  []URI{"quality-control-reviews"},
	292:  []URI{"progeny"},
	293:  []URI{"primal", "primag"},
	294:  []URI{"rebels-of-telecommunications", "prophecy"},
	295:  []URI{"ransom"},
	296:  []URI{"scam-magazine"},
	297:  []URI{"robin-nests-hack-report"},
	298:  []URI{"software-runners-from-hell"},
	299:  []URI{"software-pirates-alliance"},
	300:  []URI{"strictly-pirates"},
	301:  []URI{"stellar-7", "the-console-mag"},
	302:  []URI{"the-brotherhood-of-gods-and-retards"},
	303:  []URI{"the-demo-contact-list"},
	304:  []URI{"the-pirates-manifesto"},
	305:  []URI{"the-week-charts"},
	306:  []URI{"the-worldwide-amiga-bbs-list"},
	307:  []URI{"toxin"},
	308:  []URI{"trip-2-hell"},
	309:  []URI{"virus-laboratories-and-distribution"},
	310:  []URI{"a_list"},
	311:  []URI{"amiga-major-games-release-charts"},
	312:  []URI{"bbs-and-users-digest"},
	313:  []URI{"cyberspace-chart", "lisence"}, //nolint:misspell
	314:  []URI{"dutch-trader-charts"},
	315:  []URI{"fake-list"},
	316:  []URI{"higher-mental-plane"},
	317:  []URI{"hydra-magazine"},
	318:  []URI{"infinity-e_mag"},
	319:  []URI{"monthly-competition"},
	320:  []URI{"psxdox"},
	321:  []URI{"pure-console"},
	322:  []URI{"swedish-elite-bbs-list"},
	323:  []URI{"the-jargon-file"},
	324:  []URI{"the-dreamcharts-release"},
	325:  []URI{"sony-playstation-report"},
	326:  []URI{"inquisition"},
	327:  []URI{"the-week-in-warez"},
	328:  []URI{"the-naked-truth-magazine"},
	329:  []URI{"reality-check-network"},
	330:  []URI{"the-game-review"},
	331:  []URI{"the-reviewers-guild"},
	332:  []URI{"trc-ware-report"},
	334:  []URI{"the-warez-magazine"},
	335:  []URI{"3rd-world-paki-report"},
	336:  []URI{"affinity"},
	337:  []URI{"cybermail"},
	338:  []URI{"defacto"},
	339:  []URI{"the-gamers-edge", "the-reviewers-guild"},
	340:  []URI{"rebels"},
	341:  []URI{"defacto2"},
	342:  []URI{"the-council"},
	343:  []URI{"core"},
	344:  []URI{"chemical-reaction"},
	345:  []URI{"email-compilation"},
	347:  []URI{"aesthetic"},
	348:  []URI{"core-reviews", "core"},
	349:  []URI{"hybrid-christmas-e_mag"},
	350:  []URI{"monthly-console-scene-charts-international"},
	351:  []URI{"most-complete-psx-cheat-list-ever"},
	352:  []URI{"pc-hacking-faq"},
	353:  []URI{"console-release-dates"},
	354:  []URI{"zenith-zine", "kirra"},
	355:  []URI{"scooby-snack-magazine"},
	356:  []URI{"sony-playstation-game-reviews"},
	357:  []URI{"tfw"},
	358:  []URI{"the-reservoir-warez-report", "the-reservoir-dogs"},
	359:  []URI{"sneakers"},
	360:  []URI{"wave"},
	361:  []URI{"top-telnet-traders-weekly"},
	362:  []URI{"weekly-courier-report"},
	363:  []URI{"the-warez-loop"},
	364:  []URI{"the-legendary-report"},
	365:  []URI{"how-to-crack"},
	366:  []URI{"madwizards"},
	367:  []URI{"mp3"},
	368:  []URI{"new-dtl"},
	369:  []URI{"anemia"},
	370:  []URI{"just-the-facts"},
	371:  []URI{"the-flame-arrows"},
	372:  []URI{"impact"},
	373:  []URI{"emporio"},
	374:  []URI{"vengeance"},
	375:  []URI{"outlaws-exchange"},
	376:  []URI{"spirit-of-illusion"},
	377:  []URI{"ultra-tech"},
	378:  []URI{grim, sda},
	379:  []URI{grim, "nc_17"},
	380:  []URI{"master-artists-guild-for-the-elite"},
	381:  []URI{grim, "gaming-review-international-magazine"},
	382:  []URI{"hipe"},
	383:  []URI{"licensed-to-draw"},
	384:  []URI{"mirage"},
	385:  []URI{"the-cracking-lords", "dead-memory"},
	386:  []URI{"insane-creators-enterprise"},
	387:  []URI{"icepack"},
	388:  []URI{"the-phoney-coders"},
	389:  []URI{"creators-of-revolutionary-pictures"},
	399:  []URI{"valiant"},
	401:  []URI{"gothic"},
	402:  []URI{"skill"},
	403:  []URI{"superior-art-creations"},
	404:  []URI{"paradigm"},
	405:  []URI{"class"},
	406:  []URI{"prestige"},
	407:  []URI{"reaction", "cream", "prestige"},
	408:  []URI{"reaction", "forgive-us-crazy-kids"},
	409:  []URI{dynamix},
	410:  []URI{"pyradical"},
	411:  []URI{hybrid},
	4110: []URI{hybrid, "eclipse", dynamix},
	4111: []URI{hybrid, "tdu_jam", razor1911, dynamix, genesis},
	412:  []URI{"legend"},
	413:  []URI{pentagram},
	414:  []URI{"legend", pentagram, genesis},
	415:  []URI{genesis},
	416:  []URI{"tdu_jam"},
	417:  []URI{"pwa", pwa, "electronics-boutique-cracking-group"},
	418:  []URI{pwa},
	419:  []URI{"titan-of-pwa", pwa},
	420:  []URI{"united-group-international"},
	421:  []URI{"pussycat"},
	422:  []URI{"zero-waiting-time"},
	423:  []URI{"air"},
	424:  []URI{"bean"},
	425:  []URI{"assign"},
	426:  []URI{"again"},
	427:  []URI{"highroad"},
	428:  []URI{"beat"},
	429:  []URI{"fighting-for-fun"},
	430:  []URI{"seek-n-destroy"},
	431:  []URI{"zone"},
	432:  []URI{"venom"},
	433:  []URI{"imars"},
	434:  []URI{"moemoe"},
	435:  []URI{"tport"},
	436:  []URI{cws},
	437:  []URI{"the-force-team"},
	438:  []URI{"the-sabotage-rebellion-hackers"},
	439:  []URI{cws, "monthly-cracking-report"},
	440:  []URI{"monthly-cracking-report"},
	441:  []URI{cws, "orgasming-gaming-magazine"},
	442:  []URI{"arcade"},
	443:  []URI{"hexwars"},
	444:  []URI{"audiostrike"},
	445:  []URI{"linezer0"},
	446:  []URI{"amplify"},
	447:  []URI{"arctic"},
	448:  []URI{"6581"},
	449:  []URI{"darksiders"},
	450:  []URI{"spirit"},
	451:  []URI{"lightforce"},
	452:  []URI{"resistance-is-futile"},
	453:  []URI{"duplex"},
	454:  []URI{"xdb"},
	455:  []URI{"the-console-division"},
	456:  []URI{"orion"},
	457:  []URI{"arab-team-4-reverse-engineering"},
	458:  []URI{"nrp"},
	459:  []URI{"crack-in-morocco"},
	460:  []URI{"icon"},
	461:  []URI{"the-net-monkey-weekly-report"},
	462:  []URI{"prozacs-personal-gaming-report"},
	463:  []URI{"integrity"},
	464:  []URI{"reverse-engineers-dream"},
	465:  []URI{"united-traders-of-germany"},
	466:  []URI{"united-cracking-force", "united-traders-of-germany"},
	467:  []URI{"united-cracking-force"},
	468:  []URI{"the-crazed-asylum"},
	469:  []URI{"phrozen-crew"},
	470:  []URI{"forum_pc-bbs"},
	471:  []URI{"celerity-bbs"},
	472:  []URI{"tcs-bbs"},
	473:  []URI{"emulex-bbs"},
	474:  []URI{"tcs-bbs", "emulex-bbs"},
	490:  []URI{"k_rad-and-elite"},
	491:  []URI{"marinate-high-council"},
	492:  []URI{"taran"},
	493:  []URI{cellar},
	494:  []URI{cellar, "krack"},
	495:  []URI{cellar, "cracking-101"},
	496:  []URI{"leechsoft"},
	497:  []URI{"ritz-crackers", bcc},
}

// Markdown returns the markdown content of the tidbit that is stored in the directory
// in the provided file system. If the file does not exist or is empty then nil is returned.
//
// Generally the String method should be used to get the description of the tidbit instead
// of this Markdown method.
func (id ID) Markdown(sl *slog.Logger, fsys fs.FS, dir string) []byte {
	const msg = "tidbit markdown"
	if err := nils.Check(sl, fsys); err != nil {
		panic(fmt.Errorf("%s: %w", msg, err))
	}

	name := path.Join(dir, fmt.Sprintf("%d.md", id))

	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		name := fmt.Sprintf("%d.md", id)
		sl.Error(msg, slog.String("read_error", name), slog.Any("error", err))
		return nil
	}

	p := parser.NewWithExtensions(extensions)
	doc := p.Parse(b)
	renderer := html.NewRenderer(html.RendererOptions{
		Flags: html.CommonFlags | html.HrefTargetBlank,
	})
	return markdown.Render(doc, renderer)
}

// String returns the tidbit description that is stored as a markdown file in the provided file system.
func (id ID) String(sl *slog.Logger, fsys fs.FS) string {
	b := id.Markdown(sl, fsys, Dir)
	if b == nil {
		return ""
	}

	return string(b)
}

// URI returns the URIs of the tidbit.
func (id ID) URI() []URI {
	return slices.Clone(groups[id])
}

// URL returns the HTML links of the tidbit but the provided URI is excluded.
func (id ID) URL(uri string) template.HTML {
	if id == -1 {
		return ""
	}

	urls := id.URI()
	if urls == nil {
		return ""
	}

	sorted := slices.Clone(urls)
	slices.Sort(sorted)

	html := make([]string, 0, len(sorted))
	for _, val := range sorted {
		if val == URI(uri) {
			continue
		}
		path := string(val)
		html = append(html, `<a href="/g/`+path+`">`+releaser.Link(path)+`</a>`)
	}
	s := strings.Join(html, " &nbsp; ")

	return template.HTML(s)
}

// Copy returns a copy of the tidbits index.
func Copy() Tidbits {
	out := make(Tidbits, len(groups))
	for id, uris := range groups {
		out[id] = slices.Clone(uris)
	}
	return out
}

// Find returns the tidbit IDs for the given URI.
//
// The ID returned can be used in a string conversion to get the description.
// The ID can also be used to get the URIs of the tidbit.
func Find(uri string) []ID {
	target := URI(uri)
	var ids []ID
	for id, uris := range groups {
		if slices.Contains(uris, target) {
			ids = append(ids, id)
		}
	}

	return ids
}

// Missing returns true if no tidbit IDs exist for the given URI.
//
// The ID returned can be used in a string conversion to get the description.
// The ID can also be used to get the URIs of the tidbit.
func Missing(uri string) bool {
	target := URI(uri)
	for _, uris := range groups {
		if slices.Contains(uris, target) {
			return false
		}
	}

	return true
}

// Startup compares the URIs used in the Tidbits against those stored in the database.
// Any URIs not found are assumed to be typos, requiring fixing and are logged with a warning.
func Startup(ctx context.Context, sl *slog.Logger, db *sql.DB) {
	if db == nil {
		return
	}

	const msg = "Tidbit cannot "
	var names model.ReleaserNames
	// INFO: Use distinct names instead of distinct groups, otherwise magazines titles will cause false errors.
	if err := names.Distinct(ctx, db); err != nil {
		sl.Warn(msg+"get the distinct groups or magazines", slog.Any("error", err))
	}
	if len(names) == 0 {
		return
	}

	releaserSet := names.Slugs()

	for id, uris := range groups {
		for n, uri := range uris {
			key := string(uri)
			if !releaserSet.Has(string(uri)) {
				sl.Warn(msg+"find releaser", slog.String("uri / key", key),
					slog.Int("tidbit_id", int(id)), slog.Int("item_index", n))
			}
		}
	}
}

// Has returns true if the given releaser URI appears in any tidbit group entry.
func Has(uri URI) bool {
	if uri == "" {
		return false
	}
	for _, uris := range groups {
		if slices.Contains(uris, uri) {
			return true
		}
	}
	return false
}
