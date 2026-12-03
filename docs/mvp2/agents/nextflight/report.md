# Next.js / Nuxt cluster triage — what the Flight primitive already covers

Date: 2026-12-03 · Scope: the sweep rows carrying marker `next` with status
`UNRECOGNISED` or `NO_CHAPTERS` · Evidence dir: `docs/mvp2/agents/nextflight/`

## Headline

| bucket | meaning | hosts |
|---|---|---|
| **a** | works today with the shipped RC binary (af36414) | **0** |
| **b** | chapter list decodable with the *existing* Flight primitive; only an adapter is missing | **20** |
| **c** | chapter list is on the page, but decoding needs a step `flight.go` does not have | **14** |
| **d** | JS-only or walled (403 / paywall / age gate / SPA) | **6** |
| | total | **40** |

Two corrections to the task's starting facts:

1. **40 hosts, not 31.** `collect_targets.py` over
   `docs/mvp2/agents/{lead,lead-sweep,sweep-family,sweep-probe-a,sweep-probe-b}/results.jsonl`
   selects `"next" in markers` + status in {`UNRECOGNISED`,`NO_CHAPTERS`},
   deduped by (domain,status,series_url): 40 domains, 37 + 3. The "31" in the
   task is the p25 Next-cluster sample (`docs/p25/agents/e/primitives.md`
   says "18/31 Next-cluster domains"); the sweep union is larger. All 40 are
   triaged below.
2. **`grabber/flight.go` has no chapter-list decoder.** The shipped file is
   155 lines and exports only `nextFlightStream`,
   `extractBalancedJSON`/`extractBalancedJSONAt` and `FlightImages`
   (`"images":"$<id>"` refs). `initialChapters` appears in the tree only as a
   fixture string in `grabber/hijala_test.go:23`, and there is no monomanga
   adapter. So bucket (b) below means "one new function over the existing
   stream", exactly the `flight_chapters.go` sketched in
   `docs/p25/agents/e/primitives.md` P4/P5 — not "the adapter forgot to call
   something".

## Method (no JS, no browser, no bypass)

All requests: Chrome 124 UA, `Accept-Language: en`, proxy
`http://127.0.0.1:10808`, one retry on 429/5xx. Nothing was executed: Flight
chunks are reassembled from `self.__next_f.push([1,"…"])` and JSON-decoded as
plain strings in Python (`parse_flight.py`), or balanced-delimiter extracted
(`extractBalancedJSON` equivalent).

| script | what it does | output |
|---|---|---|
| `collect_targets.py` | builds the host list from the sweep rows, repairs two `href=""…""` URLs (lezhin.jp, nuviatoon.org) | `targets.csv` |
| `probe_pages.py` | fetches each series page; records status, bytes, `self.__next_f`/`__NEXT_DATA__`, buildId, `/_next/data` ids, visible chapter anchors, `/api/…` paths, page markers; snapshots HTML | `evidence.jsonl`, `pages/`, `probe.log` |
| `parse_flight.py` | rebuilds the Flight stream, scans `"key":[` arrays and RSC `row:<id>:[` arrays, scores chapter-likeness | `flight.jsonl`, `flight.log` |
| `inspect_flight.py` | dump of the top candidates with samples | `inspect.log` |
| `probe_next_data.py`, `dump_next_data.py`, `nextdata.jsonl` | pages-router hosts: `__NEXT_DATA__` pageProps and `/_next/data/<buildId><path>.json` | `nextdata.jsonl`, `nextdata.log`, `nextdata_dump.log` |
| `run_cli.sh` | real binary, one chapter per host, 4 at a time | `runs/<host>/cli.log`, `cli-exits.txt` |
| `probe_templates.py`, `probe_readers.py`, `probe_readers2.py`, `find_reader_urls.py` | reader-URL template hunt + page-image arrays on the reader page | `templates.log`, `readers.log`, `readers2.log`, `readers.jsonl` |
| `proof_download.py` | full static chain for two hosts, twice into separate dirs, deterministic CBZ | `proof/<host>/run{1,2}/` |
| `classify.py` | merges everything into the buckets | `classification.jsonl`, `table.md` (the table below) |

CLI invocation per host (exactly the task's shape, plus `--browser-visible-timeout 0`
so a challenge fails fast instead of opening a browser):

```
manga-downloader "<series_url>" 1 -f cbz -o runs/<host> \
  -x http://127.0.0.1:10808 -r 1 --timeout 5m --browser-visible-timeout 0 -y
```

**Result: 40/40 exit 1.** 37 print `Error: site not recognised: no adapter
matches "<url>"`. Three are claimed by *some* adapter and still fail:
`philiascans.org` and `webnex.cc` → `No chapters found`; `oremanga.net` →
`Selected 1 of 2 listed chapter(s): 1` then
`blocked host "www.oremanga.netpuzzle": cannot resolve … no such host` and
`No chapter could be downloaded`. So bucket (a) is empty, and two of the
three "recognised" hosts are False Positives of the generic adapters.

The oremanga failure is a concrete defect worth filing: the adapter joins the
image path onto the base URL without `/`, producing
`www.oremanga.netpuzzle`, and it lists 2 chapters where the page payload has
60. `grabber/plainhtml.go:1243` also lists `silentquill.net` as a MangaThemesia
Wordpress target and `grabber/tcb.go:50` names `astramanga.org` as a Madara
install whose admin-ajax 404s — neither adapter matches at runtime any more.

## Table (all 40 hosts)

`chapters` = chapters decoded statically from the series page. `reader` =
whether a reader page was fetched and how many page images were decoded
(`ok:N`), `shell` = 200 but no page list found, `template-gap` = no working
reader URL found. The `CLI today` column is the first line of
`runs/<host>/cli.log`.

| # | domain | bucket | payload key | chapters | reader | CLI today | note |
|---|--------|--------|-------------|----------|--------|-----------|------|
| 1 | mangamori.dev | b | `chapters` | 266 | ok:66 | unrecognised | chapters+rawChapters, chapterNumber+id; reader /truyen/<slug>/<n>; 'pages' with imageUrl |
| 2 | astramanga.org | b | `chapters` | 168 | template-gap | unrecognised | 168 chapters (id,number,volume_number,no slug); reader URL template not found (/chapter-1/ and /1 both 404); Madara-shaped per grabber/tcb.go:50 |
| 3 | nexusscanlation.com | b | `capitulos` | 124 | template-gap | unrecognised | Spanish keys (capitulos/numero/slug capitulo-<n>) — English-only key lists miss it |
| 4 | revivalscans.com | b | `chapters` | 74 | template-gap | unrecognised | 74 chapters id/number/title/accessRoles (newest are role-gated) |
| 5 | oremanga.net | b | `chapters` | 60 | template-gap | claims-partial-broken | 60 chapters in payload; claiming adapter lists 2 and joins image URLs without '/' → `www.oremanga.netpuzzle` |
| 6 | asuratoons.info | b | `chapters` | 52 | ok:14 | unrecognised | chapterNumber+slug, 52 incl. ch1; reader `/chapter/<series>-chapter-<n>`; 'images' array |
| 7 | rocksmanga.com | b | `chapters` | 45 | template-gap | unrecognised | 45 chapters number+title+id |
| 8 | nuviatoon.org | b | `chapters` | 40 | template-gap | unrecognised | 40 chapters id/number/title; chapter URLs id-based, unresolved |
| 9 | punkrecordz.com | b | `chapters` | 25 | template-gap | unrecognised | 25 chapters number+slug+pageCount+firstPageUrl(/api/media/thumbnail…) |
| 10 | monomanga.com.tr | b | `initialChapters` | 24 | ok:2 | unrecognised | p25 sample shape: chapterNumber+slug bolum-128.2, 24 chapters + `volumes`; reader `/manga/<slug>/bolum-<n>` 200, page list not one array |
| 11 | toongrab.com | b | `chapters` | 20 | ok:17 | unrecognised | chapterNumber+id (no slug); reader `/manga/<slug>/chapter-<n>`; signed CDN 'images' |
| 12 | yaoiflix.fit | b | `chapters` | 17 | ok:30 | unrecognised | number+slug bolum-<n>; reader `/manga/<slug>/bolum-<n>`; 'images' 30 objects with position/url |
| 13 | silentquill.net | b | `chapters` | 13 | ok:37 | unrecognised | chapter_no+full slug; reader `/<chapter-slug>/`; 'pages' 37 |
| 14 | kawaiimanga.org | b | `hasPart` | 12 | template-gap | unrecognised | schema.org hasPart: 12 ComicIssue URLs `/reader/<slug>/<n>` |
| 15 | katamanga.com | b | `hasPart` | 10 | template-gap | unrecognised | schema.org hasPart inside payload: 10 absolute `/manga/<slug>/chapter-<n>` URLs |
| 16 | philiascans.org | b | `chapters` | 9 | shell | claims-but-empty | 9 chapters + `rows` slug chapter-9-1; claiming adapter: "No chapters found"; reader 200 shows covers only, pages via /api/media |
| 17 | renascans.net | b | `chapters` | 9 | template-gap | unrecognised | 9 chapters chapter_number+is_locked/coins |
| 18 | toon-hub.com | b | `episodes` | 8 | ok:11 | unrecognised | episodeNumber+slug episode-<n>; reader `/comics/<slug>/episode-<n>`; 'panels' array |
| 19 | yurinekoz.com | b | `chapters` | 5 | template-gap | unrecognised | 5 chapters, number strings incl. 'Bonus 58' |
| 20 | platinumlilyscan.com | b | `chapters` | 1 | template-gap | unrecognised | 1 live chapter only (downloadable=false, previewUrl) |
| 21 | manhwashot.lat | c | `chapters`+anchors | 974 | template-gap | unrecognised | payload chapters = 957 bare integers; URLs only as 974 anchors `/manga/<slug>/capitulo-<n>/` |
| 22 | komiwa.net | c | `chapters`+`chaptersTruncated` | 129 | template-gap | unrecognised | payload 3 of numChapters=12 with chaptersTruncated; 129 `/chapter/<uuid>` anchors |
| 23 | keikomik.net | c | anchors | 105 | template-gap | unrecognised | 105 server-rendered `/chapter/<slug>-chapter-<n>` anchors; `__NEXT_DATA__` has only item/komikList |
| 24 | kairatoon.net | c | `__NEXT_DATA__.props.pageProps.ssrChapters` | 73 | ok:0 | unrecognised | 73 chapters {id,number,title,is_premium_only}; reader `/webtoon/<slug>/<n>` 200, no page array |
| 25 | webnex.cc | c | anchors | 59 | shell | claims-but-empty | payload has only `choices`; 59 `/read/<id>` anchors are the chapter list; claiming adapter: "No chapters found" |
| 26 | readhindimanga.app | c | `initialChapters` ($refs) | 42 | template-gap | unrecognised | 84 entries alternating `"$1a:props:firstChapter"` refs and chapter objects |
| 27 | 9grid.cc | c | `issues`+anchors | 32 | ok:33 | unrecognised | `issues` holds 3 entries (partial); real list is 32 `/read/17610/<n>` anchors; reader gives 'pages' 33 |
| 28 | toonx.to | c | `initialChapters` ($refs) | 15 | template-gap | unrecognised | initialChapters alternates RSC refs with the real objects |
| 29 | webtoonclub.com | c | `initialChapters` ($refs) | 15 | template-gap | unrecognised | same pattern; 30 entries ref+{id,chapterNumber,title,slug,pageCount} |
| 30 | hyakuro.net | c | `__NEXT_DATA__.props.pageProps.chapters` | 10 | template-gap | unrecognised | pages-router: 10 chapters {name,number,date}; also in `/_next/data/k_5Vt9HFZDEbkqTdIlUhJ/manga/<slug>.json`; links `/manga/<slug>/download/<n>` |
| 31 | ichicomi.com | c | api | 0 | template-gap | unrecognised | 177 "chapterish" anchors are other `/series/<slug>` links, not chapters; per-episode list is an XHR |
| 32 | jumptoon.com | c | api | 0 | template-gap | unrecognised | no chapter array in the 143 KB stream; anchors nav only |
| 33 | leituramanga.net | c | api | 0 | template-gap | unrecognised | 67 pushes, no chapter array; 3 anchors |
| 34 | to-corona-ex.com | c | `__NEXT_DATA__.props.pageProps.fallbackData` | 0 | template-gap | unrecognised | pages-router, buildId DS4b1QnX3qhtY7L277q35; no chapter arrays in pageProps; 1 `/episodes/<id>` anchor |
| 35 | emaqi.com | d | `chapters` | 329 | n/a | unrecognised | 329 chapters but VIZ-licensed, price/subscriptionAvailable/unlockWaiting → paywall |
| 36 | toontaku.com | d | `chapterWindow` | 20 | n/a | unrecognised | 20 entries all isLocked/isAccessible=false, accessType coin_required |
| 37 | lezhin.jp | d | none | 0 | n/a | unrecognised | adult/age gate; no chapter data server-side |
| 38 | simply-hentai.com | d | none | 0 | n/a | unrecognised | URL is a listing page (`/series/sort-commented/`), not a series page; NSFW |
| 39 | tapas.io | d | none | 0 | n/a | unrecognised | SPA, 0 `__next_f` pushes, no payload |
| 40 | webtoonlib.to | d | none | 0 | n/a | unrecognised | HTTP 403 (Cloudflare-ish challenge) → wall |

## The payload keys worth wiring into `grabber/flight.go`

Bucket (b) is almost entirely four array keys plus one JSON-LD shape, and the
entry fields repeat:

| key | hosts | entries look like |
|---|---|---|
| `chapters` | 15 (asuratoons, oremanga, revivalscans, rocksmanga, nuviatoon, punkrecordz, toongrab, yaoiflix, silentquill, renascans, yurinekoz, platinumlily, philiascans, astramanga, mangamori) | `chapterNumber`/`number` + `slug`/`title`/`id`, sometimes `isLocked`/`accessType`/`priceCoins` |
| `initialChapters` | 3 (monomanga, + the bucket-c ref variants) | `chapterNumber` (int or `"29.00"`), `slug` (`bolum-128.2`) |
| `episodes` | 1 (toon-hub) | `episodeNumber` + `slug` (`episode-1`) + `accessType` |
| `capitulos` | 1 (nexusscanlation) | `numero`, `slug` (`capitulo-122`), `idioma`, `total_paginas`, `es_premium` |
| `hasPart` (schema.org JSON-LD) | 2 (katamanga, kawaiimanga) | `ComicIssue` with absolute `url` + `issueNumber` |

Field-name traps the decoder must handle (all observed):

* numbers as strings: `"29.00"` (webtoonclub), `"52"` (asuratoons), `"Bonus 58"` (yurinekoz), `128.1/128.2` decimals (monomanga);
* slug-less entries: astramanga/mangamori/punkrecordz carry `id` only or a numbers-only list, so a URL template is still needed per site;
* RSC refs: `"initialChapters":["$1a:props:firstChapter",{…},"$3d:props:…"]` (toonx, webtoonclub, readhindimanga) — the deref is "skip strings starting with `$`", the following object is the chapter;
* bare-integer lists: manhwashot `"chapters":[942,941,…]` (957 numbers, no URL, no slug);
* Spanish keys: `capitulos`/`numero` — an English-only key allowlist silently misses a 124-chapter site;
* truncation flag: komiwa `"chaptersTruncated":true` with `numChapters:12` but only 3 entries shipped.

Bucket (c) wants two extra primitives, both cheap and both JSON-only:

1. `__NEXT_DATA__` → `props.pageProps` (hyakuro 10, kairatoon 73 via
   `ssrChapters`; keikomik/to-corona-ex carry no list). For hyakuro the same
   data is also at `/_next/data/<buildId>/manga/<slug>.json` (200, 1733 B) —
   if the HTML route is added, the `/_next/data` call is unnecessary.
2. Anchor-derived lists for the four hosts that render `/chapter/…` or
   `/read/<id>` server-side but put nothing useful in the payload
   (keikomik 105, komiwa 129, webnex 59, manhwashot 974).

## The 2–3 sites worth adapting first, and why they are cheap

**1. asuratoons.info — `chapters` (52), reader `/chapter/<series-slug>-chapter-<n>`.**
The series page carries both a 52-entry `chapters` array (`$6ec…` object: `slug`,
`url` (uuid), `chapterNumber`, `volumeNumber`) *and* 58 server-rendered chapter
anchors, so the adapter does not even depend on the Flight decoder for the list.
Reader page returns an `images` array of 14 absolute WebP URLs on
`objects.asurassets.shop`. Free chapter 1, no login, no coins.

**2. yaoiflix.fit — `chapters` (17), reader `/manga/<slug>/bolum-<n>`.**
Smallest complete chain found: 17 chapters with `number` + `slug` (`bolum-1`),
reader page is 108 KB with `"images":[{"position":1,"url":"…/bolum-1/0000.jpg",…}]`
— 30 pages, plain JPG, no tokens, no JS. Same `bolum-<n>` URL shape as
monomanga, so the same reader template serves both.

**3. toon-hub.com — `episodes` (8), reader `/comics/<slug>/episode-<n>`.**
`episodes` gives `episodeNumber` + `slug` (`episode-1`) + `accessType`
(free/vip), and the reader emits `panels`: 11 objects with absolute
`cdn-toonhub…` URLs. Note the episodes list is short (8), so the payoff is
small — pick it only if the `panels` shape is the one you want to standardise.

Honourable mentions: `toongrab.com` (20 chapters, reader `images` 17 signed
CDN URLs — same shape as asuratoons), `silentquill.net` (13 chapters, reader
`pages` 37 — but the shipped tree already names it as a MangaThemesia target,
so its adapter story is "fix the selector", not "new site"), and
`mangamori.dev` (266 chapters, reader `pages` 66) for volume rather than
simplicity.

## Download proof (static chain, not the CLI)

No adapter exists for any of these domains, so the shipped binary cannot
download them (`runs/*/cli.log` is the proof: all 40 exit 1). To show the
pages are actually reachable without JS, `proof_download.py` runs the whole
chain twice per host into separate directories — series page → chapter URL
template → reader page → page-image list → image bytes → deterministic CBZ —
and the two archives are byte-identical:

| host | chapter | pages | bytes | sha256 (run1 = run2) | verify-cbz |
|---|---|---|---|---|---|
| asuratoons.info | ch 1 | 14 | 7,156,037 | `d2bb2b80625bbd7815c10275c3c0d36537d5b8001e147ce1c916003127a7d235` | rc=0, rc=0 |
| yaoiflix.fit | ch 1 (bolum-1) | 30 | 17,485,630 | `2cc399bf749a6b24147fd821e7cc8556350fd34dcdc4654f520d89124c37c333` | rc=0, rc=0 |

`go run ./tools/verify-cbz` on all four archives printed `OK` and exited 0
each time. Caveat, stated plainly: these archives were packed by the harness,
not by `manga-downloader`; they prove the content is downloadable over plain
HTTP and that the page count/format is sound, **not** that the shipped binary
works for these hosts. The two runs also surfaced a CDN quirk: asuratoons
serves page 1 as JPEG under a `.webp` name (the harness names entries by
magic bytes, which is why verify-cbz's extension check passes).

## Walls recorded (not bypassed)

| host | wall |
|---|---|
| webtoonlib.to | HTTP 403 on the series page even with a browser UA |
| lezhin.jp | adult/age gate; the HTML carries no chapter tree |
| emaqi.com | VIZ-licensed chapters, `price`/`subscriptionAvailable`/`unlockWaiting` on every entry |
| toontaku.com | every entry `isLocked`/`isAccessible:false`, `accessType:"coin_required"` |
| simply-hentai.com | the sweep URL is a listing page, not a series; NSFW — out of scope |
| tapas.io | SPA with zero `self.__next_f` pushes; no server payload at all |

## Reproduce

```bash
cd docs/mvp2/agents/nextflight
python collect_targets.py            # targets.csv
python probe_pages.py                # evidence.jsonl + pages/
python parse_flight.py               # flight.jsonl
python inspect_flight.py > inspect.log
python dump_next_data.py             # pages-router hosts
bash run_cli.sh                      # runs/<host>/cli.log, cli-exits.txt
python probe_readers.py && python probe_readers2.py
python proof_download.py asuratoons proof/asuratoons/run1   # and run2
python proof_download.py yaoiflix   proof/yaoiflix/run1     # and run2
python classify.py                   # classification.jsonl + table.md
```

`table.md` is the generated copy of the table above; `classification.jsonl`
carries the same rows plus `auto_decoded_chapters` (what the generic scanner
found before the manual Spanish/anchor fixes).
