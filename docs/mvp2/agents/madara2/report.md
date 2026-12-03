# Madara2 — why the domain-agnostic `tcb` adapter says "Site not recognised"

Date: 2026-12-03 · operator: madara-squad (subagent of `lead`)
Repo: `H:\PersonalComputerSoftware\Code\repository\manga-downloader`, HEAD `90d2544`
Binary probed: `/tmp/mvp2-rc5/linux-amd64/manga-downloader` (rev `af36414`; `git diff af36414..HEAD -- grabber/generic.go` is empty)
Network: every request through `http://127.0.0.1:10808`, browser UA, `X-Requested-With: XMLHttpRequest` only where a site's own JS uses it.

## Verdict

25 unrecognised hosts were sampled from the 203-row UNRECOGNISED pool and probed by hand.
**No host in the sample is matched by the stock binary today**: `tools/mvp2/identify` returned 0 matches over all 25 — some rows said "no adapter matched", others aborted on 403/404/connection-reset during that 25-host burst (see *Attempt-dependence*). For the clean rows that settles the older ledger entries; for the errored ones the single-request fetches below show no stock-Madara chapter list either.
Two narrow extensions were built *outside* the tree (Go `-overlay`, no shared file edited) and proven with real downloads + `verify-cbz`:

| extension | hosts proven | what it buys |
|---|---|---|
| `patched/tcb.go` — accept `div.wp-manga-chapter`, trailing slash optional | `zazamanga.com` | 1 host, 2-line change, no new code path |
| `patched-b/tcb.go` — also follow the theme's `window.getChaptersUrl` JSON list | `clanmanhwa.com`, `zinmanga.net` (same backend as the other five) | 7 hosts behind one backend (Mangabooth/ZinManga fork) |

The other 17 hosts are not reachable by widening `Tcb.Test()`: 6 are WordPress with a non-Madara chapter list, 10 are not WordPress at all (mostly Next.js/Vite), 1 is a Cloudflare 403.

## Bucket counts

| bucket | meaning | count |
|---|---|---|
| a | stock Madara the adapter *should* match but does not | **1** |
| b | Madara whose chapter list is AJAX/JSON-only | **7** |
| c | WordPress, but not a stock Madara series page | **6** |
| d | not WordPress at all (or not a live site) | **10** |
| e | blocked (Cloudflare/403) | **1** |
| | total | **25** |

## Method

1. `select_candidates.py` — joins `docs/mvp2/remaining-ledger.csv` with the three sweep `results.jsonl` files and the embedded profile bundle, keeps only rows whose `closure`/`status` mention `UNRECOGNISED`, prefers `/manga|/series|/comic|<slug>/` shapes and `wp_manga`/`madara` markers, then applies a curated 25-host shortlist (`candidates.json`, each with a `why_selected`).
2. `fetch_evidence.py` — GETs each series page (browser UA, proxy, 40 s timeout), records HTTP status/bytes/markers, dumps the HTML to `raw/<domain>.html`, then probes `<series>/ajax/chapters` with POST (as `Tcb.Test` does) and GET. Output `evidence.jsonl`.
3. `scan_patterns.py`, `inspect_page.py`, `classify.py` — raw-HTML forensics (real class counts, `getChaptersUrl`, generators, `wp-content`, framework fingerprints). Output `classify.txt`.
4. `probe_api.py` — for hosts declaring `getChaptersUrl`, fetches the JSON list and dumps its shape to `api-probe.jsonl`.
5. `table.py` — regenerates the per-site table below from `evidence.jsonl` + raw HTML; bucket/notes curated there so the table and evidence cannot drift.
6. End-to-end proof: patched adapters built with `go build -overlay=…` into `bin/md-patch-a` / `bin/md-patch-b`, run twice into separate dirs; `proofs.py` recomputes bytes/pages/sha256 and re-runs `go run ./tools/verify-cbz`. Output `proofs.jsonl`.

Structural facts in the table are counted from the saved raw HTML, not from the first fetch pass: that pass looked for `listing-chapters_wrapper` and therefore recorded 0 for Madara's real `listing-chapters_wrap`. The report uses the corrected counts.

## Per-site evidence

<!-- table -->
| bucket | host | shape | HTTP | bytes | chapter rows `div`/`li` | `listing-chapters_wrap` | `wp-manga` | ajax POST status/rows | first chapter href | why this bucket |
|---|---|---|---|---|---|---|---|---|---|---|
| a | `zazamanga.com` | /manga | 200 | 115981 | 11/0 | 2 | 31 | 404/0 | `www.zazamanga.com/manga/confessional-sex/chapter-11` | Madara markup, chapters are `div.wp-manga-chapter`; URL has no trailing slash |
| b | `clanmanhwa.com` | /manga | 200 | 182675 | 0/0 | 1 | 74 | 404/0 | `www.clanmanhwa.com/manga/this-man-is-really-a-dog/chapter-1` | Madara fork; server-rendered rows removed, list comes from `window.getChaptersUrl` JSON |
| b | `diamondfansub.com` | /manga | 200 | 194714 | 0/0 | 1 | 75 | 404/0 | `www.zinmanga.art/manga/my-contractually-married-husband-want` | alias: `getChaptersUrl` points at zinmanga.art, same comic ids |
| b | `harimanga.co.uk` | /manga | 200 | 191403 | 0/0 | 1 | 77 | 404/0 | `www.harimanga.co.uk/manga/that-time-i-got-reincarnated-as-an` | same fork/backend |
| b | `kunmanga.co.uk` | /manga | 200 | 191654 | 0/0 | 1 | 76 | 404/0 | `www.kunmanga.co.uk/manga/this-man-is-really-a-dog/chapter-1` | same fork; `/manga/.+` without trailing slash |
| b | `kunmanga.online` | /manga | 200 | 205916 | 0/0 | 1 | 77 | 404/0 | `www.kunmanga.online/manga/that-time-i-got-reincarnated-as-an` | same fork |
| b | `zinmanga.art` | /manga | 200 | 191807 | 0/0 | 1 | 75 | 404/0 | `www.zinmanga.art/manga/my-maid-cant-keep-her-mouth-shut/chap` | same fork |
| b | `zinmanga.net` | /manga | 200 | 222974 | 0/0 | 1 | 75 | 404/0 | `www.zinmanga.net/manga/that-time-i-got-reincarnated-as-an-ev` | same fork |
| c | `bacakomik.pics` | /series | 200 | 62995 | 0/0 | 0 | 0 | 404/0 | `` | WP 7.1.5 / hello-elementor; `div.chapter-list` but 0 chapter anchors |
| c | `heavenmanga.com` | /manga | 200 | 81710 | 0/0 | 0 | 5 | 404/0 | `` | Madara post type, but this URL serves an archive template with 0 chapters (One Piece licensed -> viz.com) |
| c | `razure.org` | /series | 200 | 173003 | 0/0 | 0 | 0 | 404/0 | `razure.org/i-became-the-girl-nobody-wrote-down-chapter-1/` | WP / webnovel-theme; list is `div.cn-chapter` rows, not Madara |
| c | `scantrad-union.com` | /manga | 200 | 96234 | 0/0 | 0 | 1 | 404/0 | `scantrad-union.com/read/although-we-were-transported-to-an-a` | WP 7.1.5 / theme REM; `/read/<slug>/chapter-0.00/page-1/` routes |
| c | `shirodoujin.com` | /series | 200 | 154349 | 0/0 | 0 | 0 | 404/0 | `shirodoujin.com/taming-a-female-bully-chapter-95-bahasa-indo` | WP 7.1.5 / theme Mangazp; flat `/<slug>-chapter-95-...` routes |
| c | `woopread.com` | /series | 200 | 212083 | 0/0 | 0 | 0 | 404/0 | `woopread.com/series/i-was-mistaken-for-a-musical-genius-afte` | WP, Tailwind grid, `/series/<slug>/chapter-N`; not Madara selectors |
| d | `9grid.cc` | /series | 200 | 114227 | 0/0 | 0 | 0 | 404/0 | `` | Next.js, no WP markers |
| d | `eternalmangas.org` | /series | 200 | 72452 | 0/0 | 0 | 0 | 404/0 | `` | custom `div.em-chapter-row`, no WP markers |
| d | `freemangatop.com` | /manga | 200 | 662 | 0/0 | 0 | 0 | None/None | `` | serves a 662-byte "Wayback Machine Downloader DEMO" placeholder |
| d | `luxmanhwa.com` | /series | 200 | 18952 | 0/0 | 0 | 0 | 405/0 | `luxmanhwa.com/series/pregnant-and-gone-in-five-months/chapte` | 19 KB client-rendered shell, no WP markers |
| d | `nexcomic.com` | /series | 200 | 189840 | 0/0 | 0 | 0 | 200/0 | `nexcomic.com/series/listen-to-my-lady-s-story-conquest-recor` | Vite SPA, `div.sp-chapters`, no WP markers |
| d | `platinumlilyscan.com` | /series | 200 | 59705 | 0/0 | 0 | 0 | 404/0 | `platinumlilyscan.com/series/gyaru-to-gyaru-no-yuri/chapter/1` | Next.js, no WP markers |
| d | `revivalscans.com` | /series | 200 | 72268 | 0/0 | 0 | 0 | 404/0 | `` | Next.js, `/read/<slug>/<n>` |
| d | `rocksmanga.com` | /manga | 200 | 100222 | 0/0 | 0 | 1 | 404/0 | `rocksmanga.com/manga/even-if-i-fall-into-a-horror-story-i-st` | Next.js front-end; only WP trace is a legacy `post_type=wp-manga` form field |
| d | `toon-hub.com` | /comics | 200 | 165466 | 0/0 | 0 | 0 | 404/0 | `` | Next.js, `/en/comics/<slug>/episode-1/` |
| d | `ycscan.com` | /manga | 404 | 922 | 0/0 | 0 | 0 | 404/0 | `` | nginx 404; the series URL is dead |
| e | `webtoonlib.to` | /series | 403 | 5552 | 0/0 | 0 | 0 | 403/0 | `` | 403 Cloudflare interstitial — wall recorded, not bypassed |
<!-- /table -->

`ajax POST status/rows` is the status and number of `li.wp-manga-chapter` rows returned by `<series>/ajax/chapters`. Almost every host answered 404 there; the exceptions are `nexcomic.com` (200, zero Madara rows), `luxmanhwa.com` (405), `webtoonlib.to` (403) and `freemangatop.com` (no probe — the page is a 662-byte placeholder).

## Bucket (a): `zazamanga.com` — stock Madara, two predicates fail

`https://www.zazamanga.com/manga/confessional-sex` is ordinary Madara markup:

```html
<div class="listing-chapters_wrap">
  <div class="chapter-list main version-chap no-volumn">
    <div class="wp-manga-chapter manga-chapter-id-11">
      <span><a href="https://www.zazamanga.com/manga/confessional-sex/chapter-11" data-id="11">Chapter 11</a></span>
```

Two independent failures in `grabber/tcb.go`:

1. **URL gate** — `grabber/tcb.go:37` `regexp.MustCompile(`manga\/(.*)\/$`)` requires a trailing slash. The series URL has none, so `Test()` returns `(false, nil)` **before any request**. Verified by the stock CLI: `…/manga/confessional-sex` → `Error: site not recognised`.
2. **Row selector** — `grabber/tcb.go:69` and `:93` search only `li.wp-manga-chapter`. This site emits `div.wp-manga-chapter`, so with the trailing slash added (`…/manga/confessional-sex/`) the page is fetched (200) and `Test()` still returns false. Verified: same "no adapter matches" error.

### Minimal fix (2 lines, no new code path)

```diff
--- grabber/tcb.go
+++ grabber/tcb.go
@@ -37 +37 @@
-	re := regexp.MustCompile(`manga\/(.*)\/$`)
+	re := regexp.MustCompile(`manga\/([^/?#]+)\/?$`)
@@ -69 +69 @@
-			t.chaps = body.Find("li.wp-manga-chapter")
+			t.chaps = body.Find("li.wp-manga-chapter, div.wp-manga-chapter")
@@ -93 +93 @@
-	t.chaps = body.Find("li.wp-manga-chapter")
+	t.chaps = body.Find("li.wp-manga-chapter, div.wp-manga-chapter")
```

`([^/?#]+)\/?$` also stops the greedy `(.*)` from swallowing `/chapter/…` suffixes. The `li, div` union is safe for the sites the adapter already serves: goquery returns document order, and `FetchChapters` only reads the first `a[href]` of each row, so no `li` site changes behaviour.

### Proof (stock fails, patched build downloads)

Built without touching the tree:

```
go build -overlay=docs/mvp2/agents/madara2/overlay-a.json -o docs/mvp2/agents/madara2/bin/md-patch-a .
```

| run | binary | result | pages | bytes | sha256 | verify-cbz |
|---|---|---|---|---|---|---|
| `run-zaza-p1` | `bin/md-patch-a` | saved `Confessional Sex 1 - Chapter 1.cbz` | 152 | 10,726,030 | `4419cfeb7456e594ba3ea42d5b5a7e162a361ee3be237ac753c5381a500ffee6` | OK |
| `run-zaza-p2` | `bin/md-patch-a` | identical re-run | 152 | 10,726,030 | `4419cfeb7456e594ba3ea42d5b5a7e162a361ee3be237ac753c5381a500ffee6` | OK |
| (stock) | `mvp2-rc5` | `Error: site not recognised: no adapter matches …` | — | — | — | — |

`verify-cbz` exit 0 on both. CLI invocation for every run: `… "<url>" 1 -f cbz -o <dir> -x http://127.0.0.1:10808 -r 1 --timeout 5m`. Chapter pages are stock Madara (`div.reading-content`, `wp-manga-chapter-img`), which is why only the list needs fixing.

## Bucket (b): 7 hosts behind one Madara fork (Mangabooth / ZinManga)

All seven share: `generator="Powered by Madara - A powerful manga, novel theme from Mangabooth.com"`, 74–77 `wp-manga` occurrences, `listing-chapters_wrap` present but **empty**, 0 `li`/`div.wp-manga-chapter` rows, `/ajax/chapters` 404. Instead the page carries:

```js
window.getChaptersUrl = 'https://www.clanmanhwa.com/api/comics/this-man-is-really-a-dog/chapters'
```

GET that URL with `X-Requested-With: XMLHttpRequest` → 200 JSON:

```json
{"success":true,"data":{"chapters":[{"comic_id":106635,"chapter_id":…,"chapter_num":"1","chapter_name":"Chapter 1","chapter_slug":"chapter-1",…}],"total":45,"current_page":1,"per_page":10,"last_page":5}}
```

`api-probe.jsonl`: all 7 return 200; `diamondfansub.com`, `kunmanga.co.uk`, `kunmanga.online` and `zinmanga.net` share comic ids (106635/106639), i.e. one backend behind several domains. Chapter pages are stock Madara (`<img id='manga-image-0' class='wp-manga-chapter-img …' src='…'>`), so `FetchChapter` needs no change at all — only the list.

**Pagination trap (worth recording):** the endpoint returns 10 rows per page and `last_page`. A first version that fetched only page 1 made the CLI say

```
No chapters found for the specified ranges "1": the series lists 10 chapter(s), 36..45
```

i.e. it silently believed clanmanhwa had only chapters 36–45. The extension must walk pages up to `data.last_page`; `patch_b.py` does. That is also why this fix is a code path, not a one-liner, and should be reviewed separately from the 2-line bucket-(a) fix.

### Proof

| run | binary | host | file | pages | bytes | sha256 | verify-cbz |
|---|---|---|---|---|---|---|---|
| `run-clan-p1` | `bin/md-patch-b` | clanmanhwa.com | `This Man Is Really a Dog 1 - Chapter 1.cbz` | 95 | 6,564,629 | `8516573f6bcf4e19103118ccb064578a684ecb67fa073016c90835abbfcf3b77` | OK |
| `run-clan-p2` | `bin/md-patch-b` | clanmanhwa.com | identical re-run | 95 | 6,564,629 | `8516573f6bcf4e19103118ccb064578a684ecb67fa073016c90835abbfcf3b77` | OK |
| `run-zin-p1` | `bin/md-patch-b` | zinmanga.net | `That Time I Got Reincarnated as an Evil General … 1 - Chapter 1.cbz` | 64 | 10,370,329 | `97ea95c27e49d35a2dc687f8a73f5fb6006a685759b5441c6af1986c02cef1f0` | OK |

Stock rc refuses both series (`proofs.jsonl`, `kind: stock-rc-refusal`). `zinmanga.net` was downloaded once (not twice); the other five bucket-(b) hosts were **not** downloaded — their membership is proven by markup + API shape + shared comic ids, not by an archive.

## Why the other buckets are not adapter defects

* **c (6)** — WordPress, but the chapter list is not Madara's: `hello-elementor` with an empty `div.chapter-list`; `webnovel-theme`'s `div.cn-chapter`; theme REM's `/read/<slug>/chapter-0.00/page-1/`; Mangazp's flat `/slug-chapter-N/`; woopread's Tailwind grid. Each needs its own selectors, i.e. a profile, not a Tcb change. `heavenmanga.com` is the awkward one: it *is* a Madara install (body classes `post-type-archive-wp-manga`, `wp-manga-template-default`) but this URL renders an archive template with zero chapters and one outbound link to `viz.com` — One Piece is licensed away. There is nothing for any selector to find; calling it (a) would blame the adapter for an empty page.
* **d (10)** — no WordPress at all: 5 Next.js (`9grid.cc`, `platinumlilyscan.com`, `revivalscans.com`, `toon-hub.com`, `rocksmanga.com`), 1 Vite SPA (`nexcomic.com`, `div.sp-chapters`), `eternalmangas.org` (`div.em-chapter-row`), `luxmanhwa.com` (19 KB JS shell), `freemangatop.com` (662-byte "Wayback Machine Downloader DEMO" placeholder), `ycscan.com` (nginx 404). `rocksmanga.com` is the borderline one: a Next.js front-end whose only WP trace is a legacy `<input name="post_type" value="wp-manga">` form field — the HTML would never match `Tcb.Test()`.
* **e (1)** — `webtoonlib.to` answers 403 `Attention Required! | Cloudflare`. Recorded, not bypassed.

## Attempt-dependence (not smoothed over)

* `tools/mvp2/identify` over all 25 in one burst got HTTP 403 from the Go client for clanmanhwa, harimanga, kunmanga.co.uk, kunmanga.online, zinmanga.art, diamondfansub, zinmanga.net, zazamanga and shirodoujin; identical URLs fetched seconds later by a single CLI invocation (or by `fetch_evidence.py` with a browser UA) returned 200. So the 403s are burst/rate related, not a stable wall — but they are also not evidence that those hosts are freely scrapable at volume.
* `clanmanhwa.com` answered a bare `curl` with a 471-byte `https → http` meta-refresh and answered requests with a full browser header set with the real 182 KB page. The 471-byte file is kept as `raw/clanmanhwa.html` next to the real `raw/clanmanhwa.com.html`; it is a redirect artifact, not site content.
* `heavenmanga.com` and `bacakomik.pics` gave one `connection reset` during the burst and 200 on single requests.

## Recommendation

1. **Ship the 2-line bucket-(a) fix now** — `grabber/tcb.go:37`, `:69`, `:93` as in the diff above. It costs one union selector and a regex that no longer swallows path segments, and it was proven on a real 152-page archive twice. Consider adding `div.wp-manga-chapter` sites as a regression fixture.
2. **Treat bucket (b) as a separate, reviewed change** — follow `getChaptersUrl` only after the standard `/ajax/chapters` and page scrape both fail, walk `data.last_page`, synthesise `li.wp-manga-chapter` rows. Proven on 2 of 7 hosts; the other 5 share the backend but were not downloaded.
3. **Do not** extend `Tcb.Test()` toward buckets (c)/(d): their chapter lists are structurally different (per-site selectors) or the HTML does not exist (JS apps). Those belong in the profile system / new adapters, not in the Madara adapter.

## Least-certain conclusion

`heavenmanga.com`'s bucket. It is Madara by post type and body class but serves an archive template with no chapters, so it fits neither (a) nor cleanly (c). I filed it under (c) — "WordPress, but not a stock Madara series page" — and the table says why; if the lead prefers a separate "Madara, no chapter list at this URL" label, that is the one row to relabel.

Second-least-certain: calling `harimanga.co.uk`, `kunmanga.co.uk`, `kunmanga.online`, `zinmanga.art` and `diamondfansub.com` "proven" by family. Their markup, generator string and JSON endpoint match clanmanhwa/zinmanga.net exactly and they share comic ids, but only the two named hosts produced verified archives.

## Reproducibility

```
cd docs/mvp2/agents/madara2
python3 select_candidates.py           # candidates.json (25 of 203)
python3 fetch_evidence.py --fresh --dump   # raw/<domain>.html + evidence.jsonl
python3 scan_patterns.py && python3 classify.py > classify.txt
python3 probe_api.py                   # api-probe.jsonl
python3 table.py > report-table.md
cd ../../../..                         # repo root
go build -overlay=docs/mvp2/agents/madara2/overlay-a.json -o docs/mvp2/agents/madara2/bin/md-patch-a .
go build -overlay=docs/mvp2/agents/madara2/overlay-b.json -o docs/mvp2/agents/madara2/bin/md-patch-b .
cd docs/mvp2/agents/madara2 && python3 proofs.py   # proofs.jsonl (sha256 + verify-cbz + stock refusal)
```

`fetch_evidence.py` writes `evidence.jsonl`; `proofs.py` writes `proofs.jsonl`; both are one JSON object per line. Raw HTML is under `raw/` (~3 MB, kept so any fact in this report can be re-counted without refetching).

## 命令报错回顾

| error | cause | fix / verdict |
|---|---|---|
| `ParserError: …` / `SyntaxError: '(' was never closed` (3×) | PowerShell `wsl -e bash -lc '...'` terminates the payload at a single quote, and `python3 -c "…"` mangles nested quotes | not a repo defect: moved the code into `.py` files (`classify.py`, `peek.py`, `patch_b.py`, `peek_hvn.py`) and ran `python3 file.py`; all later runs clean |
| `KeyError: 'url'` / `'series_url'` / `'post_rows'` (4×) | `proofs.py` / `table.py` assumed candidate/evidence keys that are named differently or absent for one host | fixed the key names and used `.get()` for the optional ajax fields; re-ran to green |
| `sed: -e expression #1, char 74: unknown option to 's'` | tried to `sed` a replacement containing `/` | replaced with an `edit` call; the file then ran |
| `verify-cbz` last-line path repeated per row | first version verified all five archives in one batch and stamped the same last line on every row | changed `proofs.py` to verify per run directory; each row now carries its own line |
| stock CLI exit 1 (`site not recognised`) | expected — that is the defect under study | recorded in `proofs.jsonl` as `stock-rc-refusal` |
| `git`/tool exit 1 from `grep` with no match, `tail` pipelines | expected no-result exits | benign, dismissed |
| `go run ./tools/mvp2/identify` exit 1 | designed: exits 1 when any URL has an error | benign; output kept in `identify.jsonl` / `identify.err` |
