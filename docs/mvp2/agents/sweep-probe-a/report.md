# Sweep probe A — C2_RULES, sha1(domain)%2==0 slice

Agent: `sweep-probe-a` · Date: 2026-12-03 · Repo: `H:\PersonalComputerSoftware\Code\repository\manga-downloader`
Pinned binary: `/tmp/md-mvp2` (sha256 `712a4205…c243873`, build `b6180b0`) — **not rebuilt**.
Proxy for every request: `http://127.0.0.1:10808`. Go 1.26.5 from `/home/larva/.local/go/bin/go`.

## 1. Scope

`docs/mvp2/queue.csv`: 3 380 rows; `state=QUEUED_ELIGIBLE` 1 668; `tier=C2_RULES` 1 461.
Slice rule `int(sha1(domain).hexdigest(),16) % 2 == 0` → **733 hosts** (all probed, `probe.jsonl` 733 lines).
No row from another tier was touched.

## 2. Step 1 — homepage probe (20 workers, stdlib urllib, 25 s timeout, 600 KB cap)

| item | count |
|---|---|
| probed | 733 |
| HTTP 200 / 202 | 526 |
| 503 | 104 |
| 403 | 66 |
| 522/523/530/521/500 | 24 |
| 0 (DNS/conn fail) | 6 |
| 404 / 401 / 402 | 5 |
| 301/302 | 2 |

`site_kind`: other 327, http-error 201, series 99, chapters 51, parked 40, unreachable 6, redirect-other 6, blog 3.
Series-link present: 101 hosts; ≥5 chapter links: 75.

Marker hits (a host can hit several, `foolslide` is mostly the substring "slide" in random markup and is noise):

| marker | hosts | marker | hosts |
|---|---|---|---|
| foolslide (noisy) | 231 | wp_manga | 24 |
| cloudflare | 96 | madara_theme | 21 |
| next | 61 | mangathemesia | 6 |
| nuxt | 5 | svelte | 5 |
| mangastream | 3 | astro | 1 |

Homepage gen: 526 of the 200s were real HTML; 40 parked, 3 blogs, 6 redirected cross-domain (aliases folded by registrable host and by series URL, e.g. `laviniafansub.shop→.my`, `komikindo.cam→.click`, `mangafox.fun→mangahub.us`).

## 3. Step 2 — ranking

`select.py` tiers: A = wp-manga/madara marker and ≥1 series link; B = mangastream marker or ≥5 chapter links; C = ≥2 series links. Skips parked/blog/redirect-other/http-error, non-200/202, challenge titles, Cloudflare + 403/503 without links.
**96 eligible after dedupe; 90 tested** (cap). Tiers: A 12, B 19, C 59.
Tested-by-marker: foolslide 59, cloudflare 26, wp_manga 12, madara_theme 10, mangastream 3, next 2, mangathemesia 2.

## 4. Step 3 — pinned-binary test, chapter 1

Command per host: `/tmp/md-mvp2 <series_url> 1 -f cbz -o <out>/run1 -c 5 -C 10 -r 1 --timeout 45s -x http://127.0.0.1:10808`, verify with `go run ./tools/verify-cbz`. LIVE then re-run from scratch in `run2/` (no copying) and compare sorted page names + whole-archive sha256.

| status | count |
|---|---|
| UNRECOGNISED | 64 |
| LIVE | 8 |
| CHAPTER_FAIL | 7 |
| NO_CHAPTERS | 4 |
| SHORT_CHAPTER | 3 |
| BLOCKED | 2 |
| TIMEOUT | 2 |
| **tested** | **90** |

LIVE 8, **L8 8, L7 0** (both runs byte-identical for all 8).

### 4.1 LIVE sources (all new — no C0/C1 coverage; chapter 1, verify exit 0, run1 == run2)

| domain | series URL (after alias fold) | pages | bytes | cbz sha256 | L8 |
|---|---|---|---|---|---|
| topcomicporno.com | https://topcomicporno.com/manga/metelo-en-la-cesta/ | 39 | 12 683 210 | `4618b4593fc039513dfb597ab659f954579316b6429278b94a0891d8b6335e34` | yes |
| komikindo.cam | https://komikindo.click/manga/oideyo-mizuryu-kei-land-mizuryu/ | 42 | 5 957 280 | `2e2047c3f64f37eb1d6586c1ad369cf3d03c8db6c083f3837e46450586131e05` | yes |
| bymichiby.com | https://bymichiby.com/manga/me-converti-en-el-objeto-del-ansioso-amor-del-sr-segawa/ | 54 | 10 863 811 | `fc7dcbc7b14c4f9fe825a3d21d0d99fbc5fb4594c2751d37b6bbd52d76d150bb` | yes |
| hentai20.io | https://hentai20.io/manga/my-sex-partners-were-actually-family/ | 15 | 12 324 752 | `7b01d0f5fe655ede7abe2e6433d9e3c7f766b0620000528759cec857c818e0d0` | yes |
| manhwaddict.com | https://manhwaddict.com/manga/my-girlfriend-was-already-fully-trained/ | 14 | 13 369 863 | `47f7fdb306d477de07ab8fc839ce3769bd4cb881c6608f3f948a78c24d5d6b99` | yes |
| komiktap.info | https://komiktap.info/manga/the-billionaires-monster-cock-son-in-law/ | 13 | 8 708 279 | `6e98878bbbc1aea7115a773e4b7873a45b24a4da24a76f6f5cffeb3af41bbca7` | yes |
| god-doujin.com | https://god-doujin.com/manga/wireless-onahole/ | 7 | 32 601 309 | `bed789f35050d87c49ea55a28c9577939a53ffcccd4223d19a71f25aef2f9f69` | yes |
| mangafox.fun | https://mangahub.us/manga/star-martial-god-technique | 6 | 1 254 223 | `0135520125e9c3fd27498c5fc1967c2fe1a5a63d0712850f33af440c4318c60c` | yes |

**Rating caveat:** 5 of the 8 (`topcomicporno`, `hentai20`, `manhwaddict`, `komiktap`, `god-doujin`) are 18+/adult series; `queue.csv` rates them GENERAL. They were reachable as public pages and no gate was bypassed, but the rating column needs correcting before these are promoted.

### 4.2 Short chapters (not lowered)

* `laviniafansub.shop` — 1 page (verify FAIL "only 1 image entries")
* `tonizu.top` — 1 page
* `noxsubs.net` — 2 pages

### 4.3 Blocked / timeout (recorded, not retried around)

* `hentaizone.xyz` BLOCKED — series page and `ajax/chapters` both HTTP 403.
* `mahouirexnohentaikarte.com` BLOCKED — alias `animanga-planet.com` 403.
* `seraphic-deviltry.com`, `sektedoujin.cc` TIMEOUT — `--timeout 45s` exceeded (sekte: page 5 on `yuucdn.net`). One retry at `-C 2` was applied only to 429 hosts; none 429'd.

### 4.4 Near-live worth a manual rerun

* `mundomanhwa.com` — CHAPTER_FAIL exit 3 but **18 pages downloaded and verify-cbz passes** (archive_ok). The failure is chapter selection, not parsing: `1 of 2 chapters failed - Chapter 1` and the series has a duplicated chapter number. A single-chapter run (`-r 1` on the second copy) is expected to be LIVE.
* `kitsunedawn.com` — CHAPTER_FAIL because the reader emits SVG icons in the image container; first pages are real (`cdn.kitsunedawn.com/.../001.jpg`, 1677×4096) but the template grabs icon `<img>`s.

## 5. Top 3 parser-gap misses (real signal, not a gate)

### 5.1 `readfairytail`/`readopm` network — full server-rendered chapter list **and** pages, binary says "Site not recognised"

Tested URL: `https://ww3.readfairytail.com/manga/edens-zero/` (readopm.com alias; same theme on `ww8.read7deadlysins.com`, `readjujutsukaisen.com`, `readkingdom.com`).
Series page: 588 chapter anchors, row markup:

```
<div class="w-full md:w-2/3 px-2"><div class="bg-bg-secondary p-3 rounded mb-3 shadow"><div class="grid grid-cols-4 items-center">
  <a class="text-sm md:text-base font-bold mb-1 text-text-normal" href="https://ww9.readfairytail.com/chapter/edens-zero-chapter-293/">Eden’s Zero Chapter 293</a>
```

Chapter 1 (`/chapter/edens-zero-chapter-1/`): **159 static page images**, no JS needed:

```
<img src="https://cdn.readfairytail.com/file/mangap/1112/10001000/1.jpeg" class="mb-3 mx-auto js-page" fetchpriority="high" alt="Eden’s Zero Chapter 1 - Page 1" />
<img data-src="https://cdn.readfairytail.com/file/mangap/1112/10001000/2.jpeg" src="data:image/gif;base64,…" class="mb-3 mx-auto js-page lazy-load" alt="Eden’s Zero Chapter 1 - Page 2" />
<img src="https://cdn.readfairytail.com/file/mangap/1112/10001000/2.jpeg" class="mb-3 mx-auto js-page" alt="Eden’s Zero…" />
```

Suggested fix: a `SiteSelector` with series `a[href*="/chapter/"]` (dedupe, sort by chapter number) and chapter `img.js-page` taking `data-src` when present else `src`; dedupe the lazy/non-lazy twins by URL. Signal: 588→0 chapters recognised despite zero JS.

### 5.2 `w-number` single-series WordPress network — homepage is a 663-chapter list, pages are plain `<img>`

Hosts: `w85.thetowerofgod.com`, `w14.maid-sama.com`, `w22.thebeginningaftertheendmanga.com`, `w5.theexiledheavyknight.com`.
`https://w85.thetowerofgod.com/` homepage:

```
<div id='Chapters_List' class='widgets_on_page wop_tiny1 …'><ul><li id="ceo_latest_comics_widget-3" class="widget ceo_latest_comics_widget">
 <h2 class="widgettitle">All Chapters</h2><ul>
 <li><a href="https://w85.thetowerofgod.com/manga/tower-of-god-chapter-653/">Tower Of God Chapter 653</a></li>
```

Chapter page `…/manga/tower-of-god-chapter-650/`: 192 `<img>` tags of which 96 are real pages after dropping `lazy_placeholder.gif`:

```
<img decoding="async" src="https://blogger.googleusercontent.com/img/b/R29vZ2xl/AVvXs…/s15000/01.webp">
<img class="lazy lazy-hidden" decoding="async" src="//w85.thetowerofgod.com/wp-content/plugins/a3-lazy-load/assets/images/lazy_placeholder.gif" data-lazy-type="image" data-src="https://blogger.googleusercontent.com/img/b/R29vZ2xl/AVvXs…/s15000/01.webp">
```

Both the homepage and a chapter URL exit 1 with `Site not recognised` (verified directly with the pinned binary). Note the STEP-1 heuristic recorded a *chapter* URL as `series_url` for 4 of these hosts, so a retest must feed the homepage. Suggested fix: single-series template — rows `#Chapters_List li a[href*="/chapter-"]`, images `img[data-src]` (fallback `img[src]`), skip `a3-lazy-load` placeholders.

### 5.3 `hentaireader.org` — MangaThemesia-style gallery, selectors absent

Tested URL: `https://hentaireader.org/manga/57011` (adult content, public page).
Series page has one reader link inside the standard `#chapterlist` block:

```
<div class="bixbox bxcl epcheck"><div class="releases"><h2>Title: …</h2><a class="leer" href="https://hentaireader.org/read/57011">Read Manga</a></div>
<div class="eplister" id="chapterlist"><div class="bs styletere"><div class="bsx">…<a href="https://hentaireader.org/read/57011">
```

Reader page `div.readerarea` serves real `.webp` pages:

```
<div class="readerarea"><img src="https://htm4.giolandscaping.com/library/55937/bcbcd060c9d4d930046d86c8ac7fc745b472ff459f9877ba6d7ca23089cbd5bf.webp" class="ts-post-image wp-post-image attachment-medium size-medium" />
```

Binary: `Site not recognised`. Suggested fix: `#chapterlist .eplister a` rows + `div.readerarea img.ts-post-image` images. Caveat: the page labels itself "Imagenes 1/10", so the gallery may be paginated — verify page count before calling it LIVE (5 real images visible in the first view).

### 5.4 False lead — do not build a parser for the `_3SlhO` mangahub clones

`mangakakalot.fun`, `mangatoday.fun`, `mangareader.site`, `manganel.me` looked like the cleanest gap (Next.js, 909 anchors, plain `<img src="https://imgx.mghcdn.com/unordinary/416/1.jpg" class="PB0mN">`). The binary **did** recognise the site and downloaded 5 pages, then failed:

```
page 5: image validation failed for https://imgx.mghcdn.com/unordinary/1/6.jpg:
uniform-colour placeholder image (800x1145, ~#000000) (HTTP 200, image/jpeg, 7242 bytes)
```

The CDN serves 800×1145 all-black JPEGs to non-browser clients — a hotlink/anti-bot response, not a DOM mismatch. `manganel/mangatoday/mangareader` produce "no usable pages" for the same family reason. No selector work will fix this; skip unless a browser-context fetch is allowed (it is not, per the public-pages rule).

## 6. Artifacts

| file | content |
|---|---|
| `probe.jsonl` | 733 homepage rows (status, final_url, title, markers, series/chapter counts) |
| `candidates.jsonl` | 90 ranked picks with tier + markers |
| `results.jsonl` | 90 tested rows (status, exit, pages, bytes, sha256, verify, l7/l8, notes) |
| `misses.jsonl` | 75 re-fetched misses (anchor/img evidence) |
| `probe-summary.json` | machine-readable counts incl. `live_hosts` |
| `live-plan.csv` | 8 LIVE rows (`domain,series_url,chapter,opts`) |

Scripts (all under `tools/mvp2/sweep-probe-a/`): `probe_a.py`, `select.py`, `test_a.py`, `reconcile.py`, `stats.py`, `analyze_misses.py`, `inspect_site.py`, `gapcheck.py`, `snip.py`.

Repro: `python3 tools/mvp2/sweep-probe-a/probe_a.py …` → `select.py` → `test_a.py` → `reconcile.py` → `stats.py`.

## 7. Caveats

1. `foolslide` marker is mostly a substring false positive ("slide" in CSS/JS); the 8 LIVE did not come from it alone.
2. The queue's `series_url` heuristic sometimes captured a chapter URL (all four `w-number` hosts, `readopm` redirect); a retest of 5.2 must use the homepage.
3. 64 UNRECOGNISED is expected: the generic matcher's `siteSelectors` table only covers known DOM contracts; hosts reachable but structurally unique will always land here until a template is added.
4. `-C 5` on a 429 never happened; `-C 2` fallback therefore unused.
5. Two TIMEOUTs were on slow CDNs, not blocked; no archive was kept, as designed.
