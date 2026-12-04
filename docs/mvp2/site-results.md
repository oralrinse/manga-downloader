# mvp2 — site results

This round started from 3,379 distinct content sites (`docs/mvp2/queue.csv`) and
closed every one of them. "Closed" does not mean "LIVE": each site ends in a
state backed by evidence recorded on disk, and a site that could not be
downloaded is reported with the reason instead of being quietly dropped.

Numbers in this page are written by `tools/mvp2/report_numbers.py` from the
canonical matrix (`docs/site-integration/inventory/site-test-matrix.csv`), the
remaining-site ledger (`docs/mvp2/remaining-ledger.csv`), the queue and the raw
evidence ledgers (`docs/site-integration/raw/*.jsonl`). Rerun it to refresh.

## 1. Headline

The `mvp2e-20261204` round added **3** new independent sources, all L8, and two
generic fixes rather than three per-site hacks. `silentquill.net` was being
refused by the placeholder guard: its page 3 is a pure-white lossy WebP, which
`golang.org/x/image/webp` decodes as 235 (it does not expand the 16..235 video
range), so the whites-page floor had to become format-aware. `revivalscans.com`
and `punkrecordz.com` decode but their readers live outside the series path
(`/read/<series>/<n>` and `/<series>/<n>`), and both return their page list
under `pages`. Together the three fixes are one decoder rule and three reader
routes; the diagnosis behind them is
[agents/flight2/diag.md](agents/flight2/diag.md).

| metric | value |
|---|---:|
| canonical matrix rows | 289 |
| LIVE_DOWNLOAD_VERIFIED (all rounds) | 222 |
| ... GENERAL / ADULT / UNKNOWN | 178 / 40 / 4 |
| L8 (two independent runs, identical archives) | 215 |
| distinct CBZ sha256 among LIVE rows | 216 |
| BLOCKED / HISTORICAL / UNREACHABLE / ALIAS | 24 / 22 / 20 / 1 |
| **new independent sources, `mvp2-20261203`** | **27** |
| pages / bytes across those sources | 924 / 432,284,813 |
| **new independent sources, `mvp2b-20261203`** | **7** |
| pages / bytes across those 7 | 279 / 54,459,713 |
| **new independent sources, `mvp2c-20261203`** | **2** |
| pages / bytes across those 2 | 272 / 35,509,382 |
| **new independent sources, `mvp2d-20261204`** | **7** |
| pages / bytes across those 7 | 260 / 75,147,964 |
| **new independent sources, `mvp2e-20261204`** | **3** |
| pages / bytes across those 3 | 66 / 55,901,355 |
| archives written across the five rounds | 46 |

The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
289 / 222 / 215. Of the 56 new LIVE rows, 12 are the MVP round being published
in the matrix, 27 are the `mvp2` round's own downloads, 7 come from the
restarted subtasks (`mvp2b`) that closed two parser-gap clusters, 2 (`mvp2c`)
are sites the recovery round's parser fixes unlocked, 7 (`mvp2d`) came from the
shared Flight decoder, Madara chapter-API paging and two T2 checks, and 3
(`mvp2e`) from the WebP blank-page rule plus three reader routes.

## 2. Every site has a closure state

| closure | sites | meaning |
|---|---:|---|
| DEAD | 1237 | research-DB check says parked/gone; not re-probed |
| CLOSED_NO_SERIES | 1057 | homepage answered, no series link found |
| CLOSED_BLOCKED | 252 | 401/403/429/451 or Cloudflare/WAF; **not bypassed** |
| BROKEN | 213 | inventory marks the adapter/rule broken |
| CLOSED_UNRECOGNISED | 194 | a series URL exists, no adapter identifies it |
| CLOSED_LIVE | 42 | verified download recorded, L7 not claimed |
| CLOSED_LIVE_L7 | 119 | one verified download recorded this round |
| CLOSED_UNREACHABLE | 81 | DNS/TLS/connect failure |
| CLOSED_LIVE_L8 | 70 | verified twice, byte-identical archives |
| CLOSED_NO_CHAPTERS | 25 | series page parsed, chapter list empty |
| CLOSED_FAILED | 28 | chapter listed, download failed |
| HISTORICAL | 22 | was LIVE in 2026-11-29, no current record |
| NOT_REACHABLE | 21 | pre-check rejected the host |
| CLOSED_ALIAS | 11 | mirror or redirect of a counted source |
| CLOSED_SHORT_CHAPTER | 5 | chapter is genuinely <3 pages |
| CLOSED_OTHER | 2 | not a site (shared hosting suffix) |
| **UNPROCESSED** | **0** | — |

Live total: 231 rows (42 + 119 at L7 + 70 at L8). The distinction that matters:
`CLOSED_UNRECOGNISED` (194) is a *parser* gap, `CLOSED_BLOCKED` (252) is an
*access* wall, and `CLOSED_NO_SERIES` (1057) is a *content-shape* problem.
Mixing them is how a round convinces itself it is done when it is not.

## 3. The 27 new independent sources (`mvp2-20261203`)

All at L8: two independent CLI runs, separate output directories, identical
page names/counts and identical whole-archive sha256, both `verify-cbz` clean.
Archives live in `artifacts/manga-downloader-cbz/mvp2-20261203/`.

How the 27 is counted, so a reader can re-derive it: `tools/mvp2/report_numbers.py`
takes the `kind=download` rows of `downloads-mvp2-20261203.jsonl`, drops the hosts
listed in `docs/mvp2/identity-manual.csv` whose canonical host also has a row of
its own (the 久久 and baozimh mirrors), and reports the remainder. It is ledger
arithmetic, not a semantic proof: `tools/mvp2/dedupe.py` independently flags
sha-collisions and cross-host aliases, but its clean set is not identical to the
27 because it also sees pre-round rows. A stricter independence proof would need
full-image comparison across rounds, which only 145 of 203 archives still allow.
See `docs/mvp2/audit/final-audit.md` (UNVERIFIABLE 4) for that limit.

Where the adapter column reads `–`, the host stopped answering between the
download and the promotion step (Cloudflare resets the connection), so the
adapter could not be re-identified; the row carries `adapter_error` in the raw
ledger instead of a guess. The adapter totals in this table therefore describe
the identified subset, not all 27 rows. `tools/mvp2/identify` reproduces any
individual verdict.

| site | adapter | pages | bytes | sha256 |
|---|---|---:|---:|---|
| 108read.com | plain-html (tcb route) | 60 | 15,597,802 | `b90468e0dc1cb17c` |
| topcomicporno.com | tcb | 39 | 12,683,210 | `4618b4593fc03951` |
| hentai20.io | tcb | 15 | 12,324,752 | `7b01d0f5fe655ede` |
| manhwaddict.com | tcb | 14 | 13,369,863 | `47f7fdb306d477de` |
| bymichiby.com | plain-html | 54 | 10,863,811 | `fc7dcbc7b14c4f9f` |
| komiktap.info | tcb | 13 | 8,708,279 | `6e98878bbbc1aea7` |
| god-doujin.com | plain-html | 7 | 32,601,309 | `bed789f35050d87c` |
| mangadistrict.com | tcb | 45 | 41,092,907 | `5ddff5b44952faf0` |
| cafecomyaoi.com.br | plain-html | 37 | 18,753,355 | `fc832f754f899c8a` |
| petrotechsociety.org | plain-html | 17 | 1,185,553 | `b3f8e7c0545000fe` |
| euphoriascan.com | plain-html | 8 | 5,565,310 | `7eb0fb07209d92b1` |
| mihentai.net | plain-html | 65 | 14,162,976 | `4a912495d0f83481` |
| moondaisyscans.pro | plain-html | 7 | 21,273,812 | `2f6c88a7e1ad0f10` |
| doujinmoon.com | tcb | 46 | 22,653,472 | `3544da63df18007f` |
| mangahub.us | tcb | 6 | 1,254,223 | `0135520125e9c3fd` |
| speed-manga.com | tcb | 23 | 12,156,203 | `baca9683b04e6ceb` |
| manwauu.cc | **manwa** (new) | 60 | 9,336,411 | `73bb582783d22e6f` |
| covendasbruxonas.com | tcb | 2 | 6,955,045 | `a2f826420738320e` |
| leermanhwas.com | tcb | 7 | 9,251,039 | `18dbec82b48f7828` |
| manga18fx.com | tcb | 20 | 6,083,994 | `70dcc569ffadbb54` |
| mangadna.com | tcb | 14 | 7,127,777 | `5149040ac4b3c696` |
| mangadass.com | tcb | 24 | 7,899,108 | `d57842d6e8fe04bf` |
| kuroimanga.com | tcb | 4 | 28,726,970 | `6e37348e884a83b6` |
| azorafly.com | tcb | 16 | 37,964,396 | `1b9ac6d47a5f1735` |
| jjmhw.cc | jjmhw (new native adapter) | 220 | 19,940,100 | `0c0f369b28845361` |
| leemiau.com | plain-html (entry point to `leer.lectovela.com`) | 41 | 40,852,813 | `54eba63f43cffa8b` |
| doujinx-h.com | not identified at promotion time | 60 | 13,900,323 | `beb3bd47a1640f79` |

`mangahub.us` and `speed-manga.com` were only reachable as redirect targets
(`mangafox.fun`, `speed-manga.net`); both were re-run directly on their own host
before being counted (`docs/mvp2/agents/lead/canonical.jsonl`).

### 3b. The 7 sources from the restarted subtasks (`mvp2b-20261203`)

The nine agents of this round failed together at 17:32. Three of their tasks
were restarted afterwards (`plainhtml-clusters`, `readfairy-adapter`,
`heavy-unrecognised`); these are what they closed. Every row is two independent
CLI runs into separate directories, identical whole-archive sha256, both
`verify-cbz` exit 0.

| domain | adapter | pages | bytes | sha256 (12) |
|---|---|---:|---:|---|
| webtoonoku.org | `webtoonoku` (new native) | 16 | 4,277,881 | `97c5e5b2c0aa` |
| tonarinoyj.jp | `tonarinoyj` (new native) | 32 | 6,928,085 | `e5c29cbe155e` |
| readfairytail.com | `readfairy` (new native) | 47 | 8,769,835 | `a045528de5ec` |
| readkingdom.com | `readfairy` | 21 | 10,101,262 | `f64a69410c49` |
| read7deadlysins.com | `readfairy` | 20 | 3,516,952 | `4a6b7d2eb7d0` |
| w85.thetowerofgod.com | plain-html (new selector entry) | 113 | 8,899,345 | `610ddce0e61f` |
| w14.maid-sama.com | plain-html (new selector entry) | 30 | 11,966,353 | `9c1eaa5f5177` |

The three native adapters are `grabber/webtoonoku.go` (3,839 chapters on one
series, static `#chapterList` + two CDNs), `grabber/tonarinoyj.go` (no series
page exists; the catalogue is a prev-chain over static
`/episode/{id}.json` documents seeded from `/rss/series/{id}`) and
`grabber/readfairy.go` (server-rendered series page, 551 anchors on Fairy Tail,
`<noscript>` duplicates removed, CDN served because the engine already sends a
`Referer`). The `w-number` pair needed only one appended selector entry plus a
lazy-placeholder rule so `data-src` wins over `lazy_placeholder.gif`.

Two hosts in the `w-number` network were deliberately **not** claimed:
`w22.thebeginningaftertheendmanga.com` lists only 102 of 259 chapters (no
chapter-list pagination exists, so an entry would silently truncate) and
`w5.theexiledheavyknight.com` uses a different template. Neither was forced.

### 3c. The 6 sources from the shared decoder (`mvp2d-20261204`)

This round's code was written in a session where WSL refused to start
(`Wsl/Service/CreateInstance/E_ACCESSDENIED`), so the Go build, the double runs
and `verify-cbz` were executed afterwards by the Lead. Every row below is two
independent CLI runs (separate processes, separate directories), identical
whole-archive sha256, both `verify-cbz` exit 0.

| domain | adapter | pages | bytes | sha256 (12) | what unblocked it |
|---|---|---:|---:|---|---|
| asuratoons.info | `nextflight` (new) | 14 | 7,004,172 | `0f025824e115` | Flight `chapters` payload |
| mangamori.dev | `nextflight` | 66 | 19,254,688 | `b1c1b6e66a2f` | Flight `chapters` |
| toon-hub.com | `nextflight` | 11 | 15,125,276 | `3db89b3ab889` | Flight `episodes` |
| monomanga.com.tr | `nextflight` | 3 | 1,083,338 | `fdde4fbc70d5` | Flight `initialChapters`; the series lists 107..128.2, so chapter 107 is the first real one and is 3 pages site-side |
| clanmanhwa.com | `tcb` | 95 | 6,564,629 | `8516573f6bcf` | Madara `window.getChaptersUrl` paging (45 chapters over 5 pages) |
| hentaimanga.me | plain-html | 10 | 14,284,427 | `c0d173c4e31b` | T2 selector entry (`section.chapter-panel ol#chapter-list`) |
| manhwabuddy.com | `tcb` | 61 | 11,831,434 | `d1a535b82df0` | T2 retry: reader already covered by the stock Tcb selectors |

`clanmanhwa.com`'s archive is byte-identical to the squad's earlier overlay-build
proof (`8516573f6bcf4e19…`), which is the strongest evidence that the chapter-API
paging reproduces the patched behaviour without a patch.

Two candidates were **refused rather than forced**: `rocksmanga.com` produced a
genuinely 2-page chapter (below the `verify-cbz` floor of 3 — the same class as
`toonhunter.com`), and `toongrab.com` reports `Flight chapter list is incomplete:
20 payload entries, 32 visible chapter anchors, 12 unmatched`, so the adapter
aborts instead of archiving a truncated list. A third working site,
`hentai20.lol`, was **folded rather than counted**: its `Stop Smoking` chapter is
byte-identical (`73cb23ac620f5c5a…`, 336 pages) to `hentaideck.com` from round
`p25-20261203`, so it is recorded as a mirror in `identity-manual.csv`.

## 4. Mirrors folded, not counted

| host | relation | evidence |
|---|---|---|
| bzmanga.com, kukuc.co, dinnerku.com, webmota.com | mirror of the same baozimh front-end | chapter 1 of one shared slug gave the identical CBZ `2ba0bb2aa9f1afa1` on all four |
| czmanga.com | 301 → twmanga.com | redirect target already LIVE |
| elftoon.com | 301 → elftoon.net | redirect target already LIVE |
| hentai20.ink | mirror of hentai20.io | same three series on both catalogues |
| natsu.id | mirror of natsu.one | identical `wp-theme-natsu` catalogue, generic portal title |
| inu-manga.com | 301 → inu-manga.net | same archive sha256 |
| komikindo.cam / komikindo.live | 301 → komikindo.click | series host differs from queue host |
| mangafox.fun, speed-manga.net | entry points | only redirect to mangahub.us / speed-manga.com |

`docs/mvp2/identity-manual.csv` is the decision record; `dedupe.py` flags the
heuristic cases and the manual file overrides it. A second source is counted
only when a different host serves different bytes; a different hash alone is not
proof (the same site re-encodes on its CDN), which is why the mirror calls above
rest on *catalogue* evidence, not only on hashes.

## 5. Chinese sources

- **MANWA** — new native adapter (`manwauu.cc`, `manwadz.cc`, `manwali.cc`,
  `manwari.cc`, `mwuu.cc`). 60-page chapter, two runs, identical sha256. This
  needed a real engine fix: the chapter API returns encrypted WebP that must be
  transformed before it can be validated, and the old order validated first.
- **久久 / jjmhw** — one adapter covering `jjmhw.cc`, `jjmhw2.top`, `mxshm.top`,
  `mxs12.cc`, `ikanhm.top`. A 220-page chapter verified, second run
  byte-identical, inline ad strips skipped and reported (`skipped 5 inline ad
  strip(s)`). Five hostnames, one content source.
- **manhuagui.com** — documented as blocked rather than adapted: the chapter
  page contains zero `<img>` elements and its JS payload is a decoy
  (`['\x73\x70\x6c\x69\x63']` = "splic"). Not a selector problem.
- **zaimanhua.com** — already LIVE since p18; re-verified this round (21 pages).
- **twbzmg.com** — baozimh mirror family, 36 pages verified; `baozimh.com`
  itself is dead.
- **renrensm.org** — 40 pages, but its CDN re-encodes between runs (20 of 40
  WebP entries differ while page names match), so it stays **L7**, honestly
  labelled rather than promoted.
- **mycomic.com** — Cloudflare 403 on a plain client, with browser headers, with
  and without proxy. Recorded as blocked, not bypassed.

## 6. What was not worth more investment

- **252 blocked** sites: Cloudflare/`cf-ray` challenges, 403s, 429s, login
  walls. None were bypassed; the set is recorded with the wall type so nobody
  re-invests in it by accident.
- **1057 no-series** + **1237 dead**: mostly rule-collection debris and parked
  domains. Re-probing them again would cost days for no downloads.
- **210 unrecognised**: the honest parser backlog. Three concrete clusters were
  identified with evidence (readfairytail network, the `w-number` single-series
  WordPress network, `hentaireader.org`); they are listed in
  `remaining-issues.md` rather than claimed as done.
- **61 domains** whose TLS the Go client rejects (e.g. `sushiscan.fr`, expired
  2026-11-21) — an external condition, not a parser bug.

## 7. Matrix integrity

- `tools/mvp2/queue.py` was renamed `build_queue.py`: the old name shadowed the
  Python stdlib `queue` module and broke `ThreadPoolExecutor`.
- The matrix now carries `content_rating` per row and a per-round split, so this
  round's 27 downloads are visible as `mvp2-20261203=27` and can never be
  mistaken for older evidence.
- Six LIVE pairs in the matrix are still the same content on two domains
  (`aurorascans.com/qimanhwa.com`, `cnbzmg.com/twmanga.com`, `drakecomic.net/.org`,
  `genztoons.org/genzupdates.com`, `guya.cubari.moe/guya.moe`,
  `manhuabug.com/manhuathai.com`).
  They are listed rather than deleted: the rows are real evidence, and the
  de-duplicated count is what the reports quote (203 rows → 197 distinct
  archives; alias grouping gives 196 grouped sites in `docs/mvp2/data/stats.json`).
  `stats.json` reports 198 distinct LIVE hashes because it counts identity
*groups* rather than matrix rows; the two bases differ by one group that holds
  two hashes. Both derivations are printed in `stats.json` next to the number,
  so the difference is auditable rather than mysterious.

## 3e. The 3 new independent sources (`mvp2e-20261204`)

Two independent CLI runs each, separate directories, identical whole-archive
sha256, both `verify-cbz` clean. Archives live in
`artifacts/manga-downloader-cbz/mvp2e-20261204/`.

| site | adapter | chapter | pages | bytes | sha256 |
|---|---|---|---:|---:|---|
| silentquill.net | nextflight | 1 | 37 | 11,407,272 | `4066eff0f49ee05b` |
| revivalscans.com | nextflight | 29 | 11 | 32,920,438 | `6a52541a8ccae6fd` |
| punkrecordz.com | nextflight | 1176 | 18 | 11,573,645 | `a8cbf4f38c4d6c47` |

Six further hosts in the same cluster were diagnosed and are still blocked, each
for a stated reason: `yurinekoz.com`, `renascans.net`, `philiascans.org`,
`nuviatoon.org`, `kawaiimanga.org` and `platinumlilyscan.com` all serve a
client-rendered reader whose image list is fetched after hydration (no
`images`/`pages` array and no page `<img>` in the SSR body), and
`toongrab.com` refuses because its payload is truncated to the newest 20 of 373
chapters. Those are recorded in
[remaining-issues.md](remaining-issues.md) rather than forced.
