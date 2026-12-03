# Heavy-unrecognised: converting "Site not recognised" signals into verified capability

Agent: `heavy-unrecognised` (subagent of `lead`). Repo `manga-downloader`, HEAD `517a1d7` + the
Lead's `registry.go`/`registry_test.go` registration of `webtoonoku` (not committed, never pushed).
Scope respected: I created only **new** files (`grabber/webtoonoku.go`, `grabber/tonarinoyj.go`,
their `_test.go`, `grabber/testdata/{webtoonoku,tonarinoyj}/**`) plus `docs/mvp2/agents/heavy/**`.
No shared file was edited.

## Verdict table

| # | Candidate | Alive | Mechanism | Verdict |
|---|-----------|-------|-----------|---------|
| 1 | `webtoonoku.org` | yes (200) | static HTML series page + static lazy `<img>` reader, two CDNs | **adapter built, registered, live-verified** |
| 2 | `tonarinoyj.jp` | yes (200) | static per-episode JSON (`/episode/{id}.json`), catalogue = prev-chain walk | **adapter built, registered, live-verified** |
| 3 | `dashumanhua.com` | yes (200) | reader page builds pages with packed `eval(function(p,a,c,k,e,d){…})` | **needs JS** |
| 4 | `pie.co.jp` | yes (200) | WordPress series page, but "chapters" are external `yondemill.jp` / Amazon links | **static-but-not-worth-it** (no free catalogue) |
| 5 | `matogrosso.jp` | yes (200) | site shut down; homepage is a 「サイト更新停止のご案内」 notice linking out | **dead catalogue** |
| 6 | `manhuagui.com` | yes (200) | chapter page ships 0 `<img>`, packed `window["\x65\x76\x61\x6c"](…)` builds the pages | **needs JS** (decoy confirmed) |

## 1. webtoonoku.org — adapter built and live-verified

**Alive**: `https://webtoonoku.org/manhwa/martial-peak/` returned 200, 2,382,805 bytes.
Theme `flavor-flavor`, generator "Manhwa Scraper 1.0.0". It is a real catalogue, not a link farm:
the grid is `div#chapterList` with **3,839** `a.chapter-box[data-chapter]` anchors (newest first),
no pagination, no premium/coin/locked marker (`grep -c` for premium/kilit/locked/coin/vip = 0).

**Mechanism**: fully static.
- Series page: `<div class="chapter-grid" id="chapterList"><a href="https://webtoonoku.org/martial-peak-chapter-3867/" class="chapter-box" data-chapter="3867"><span class="chapter-num">Ch 3867</span>…`
- Reader page (`/martial-peak-chapter-1/`): `<div class="reader-images" id="readerImages"><div class="lazy-image-container" data-index="0">…<img data-src="https://cdn-2.webtoon-oku.net/webtoon/manga_5f0ec1891096f/05734ef1905ade14d982a4e8457900b1/003.jpg" …>`
  Second host in use: `https://media.okutoon.com/chapters/…/….webp` (WebP). No referer, no cookie,
  no Cloudflare: a direct CDN fetch returned `200 image/jpeg`, 272,935 bytes, 800×1132,
  sha256 `06b87e31bff0cc600ade2bd31d167843e51ca5d575ef1424b2627c32c4fe411b`.

**Code**: `grabber/webtoonoku.go` (+ `grabber/webtoonoku_test.go`).
`Test()` matches `webtoonoku.org` exactly (after stripping `www.`) and only series/reader routes:
`^/manhwa/[a-z0-9][a-z0-9-]*/?$` and `^/[a-z0-9][a-z0-9-]*-chapter-\d+(?:-\d+)?/?$`.
A reader URL is resolved back to its series through `h1.reader-title a[href*="/manhwa/"]`.
Chapter numbers come from `data-chapter` (decimal chapters such as `498.5` are supported), the
grid is newest-first so `SortOrder` is assigned ascending, duplicate rows are deduped by URL.
Pages are `#readerImages img` (`data-src`, falling back to `src`), skipping `no-image`/`data:` placeholders.
`Language` is `tr`.

**Registry entry (already added by the Lead)**:
```go
{ID: "webtoonoku", Name: "OkuToon", Ecosystem: "native", Mode: "http",
    Domains: []string{"webtoonoku.org"},
    New:     func(g *Grabber) Site { return NewWebtoonoku(g) }},
```

**Live evidence (real CLI, `/tmp/md9` built by the Lead)**:
```
/tmp/md9 "https://webtoonoku.org/manhwa/martial-peak/" 1 -f cbz -o /tmp/hv-run1 -x http://127.0.0.1:10808 -r 1 --timeout 45s
→ Selected 1 of 3839 listed chapter(s): 1
→ saved file "Martial Peak 1 - Ch 1.cbz"
```
| run | dir | file | bytes | sha256 | verify-cbz |
|-----|-----|------|-------|--------|------------|
| 1 | `/tmp/hv-run1` | `Martial Peak 1 - Ch 1.cbz` | 4,277,881 | `97c5e5b2c0aa328977b795fa28272f75b8d51b094cbf1ef6bff8e5730f9a3c26` | `OK …`, exit 0 |
| 2 | `/tmp/hv-run2` | `Martial Peak 1 - Ch 1.cbz` | 4,277,881 | `97c5e5b2c0aa328977b795fa28272f75b8d51b094cbf1ef6bff8e5730f9a3c26` | `OK …`, exit 0 |

Two independent runs, each directory holding exactly one CBZ, identical sha256 — reproducible.
The chapter itself: 16 pages, 4,362,111 bytes of JPEG, every page passed the downloader's image
validation; page 1 sha256 matches the raw CDN fetch above.

Second live run (decimal chapter + the WebP CDN):
```
/tmp/md9 "https://webtoonoku.org/manhwa/tales-of-demons-and-gods/" 498.5 -f cbz -o /tmp/hv-tdg2 -x http://127.0.0.1:10808 -r 1 --timeout 45s
→ Selected 1 of 913 listed chapter(s): 498.5   (title "Tales of Demons and Gods")
→ 9 pages, CBZ 2,195,360 bytes, sha256 de6b90aad13712c504e25bcb60ac8ef56ca2921e2ea065e676946a32f87b8767
→ verify-cbz OK, exit 0; a repeat download produced the identical sha
```

**Offline tests**: `go test ./grabber/ -run Webtoonoku -count=1` → 6/6 pass (Test() matrix with
lookalike hosts, title, 5 chapters with numbers 3867/3866/3865/3864/498.5 and SortOrder 5..1,
duplicate dropped, relative URL resolved, 3 pages with two CDN hosts + placeholder skipped,
reader-URL→series, number parser, URL resolver).

## 2. tonarinoyj.jp — adapter built, registered and live-verified

**Alive**: homepage and `/series/oneshot` return 200. The site is となりのヤングジャンプ;
`/series/oneshot` is a 読切 listing whose **919** anchors point to `/episode/{id}` — a real
catalogue, but every `/series/{id}` route 404s, so there is no per-series HTML page.

**Mechanism**: static JSON, no JS execution. `GET https://tonarinoyj.jp/episode/{id}.json` returns
`readableProduct` with `id`, `number`, `title`, `isPublic`, `hasPurchased`,
`pageStructure.pages[]` (`{type:"main"|"link"|"other"|"backMatter", src, width, height}`),
`series{id,title}`, `permalink`, and — the key field — `prevReadableProductUri` /
`nextReadableProductUri`. Pages are extension-less
`https://cdn-img.tonarinoyj.jp/public/page/2/<hash>`; the packer sniffs each format.
The catalogue is therefore the **prev-chain walk** (exactly what the viewer does), seeded by an
episode URL or by the per-series RSS (`/rss/series/{id}`, which lists only currently-free episodes,
so it is used as a seed, not as the chapter list).

**Cost, measured honestly**: one JSON request per chapter, sequential.
A background walk of One Punch Man traversed **318 episodes / 287 forward links in 285 s**
(≈0.9 s per episode, all `isPublic=true`, `hasPurchased=false`). A one-shot or a 1–2 episode
series costs 1–2 requests. `FetchChapters` caches the walk, so `FetchTitle` does not repeat it.

**Code**: `grabber/tonarinoyj.go` (+ `grabber/tonarinoyj_test.go`).
`Test()` matches `tonarinoyj.jp` exactly for `^/episode/(\d+)/?$` and `^/(?:rss|atom)/series/(\d+)/?$`;
listings and the non-existent series pages are rejected rather than accepted-then-failing.
`FetchChapters` walks `prevReadableProductUri` back to the first episode (cycle guard + 5,000 limit),
reverses to reading order, and skips episodes that are neither public nor purchased — including them
would make every run fail on a locked chapter. Non-`main` page entries are dropped; `Language` is `ja`.

**Registry entry (added by the Lead in `grabber/registry.go:63`, golden row
`{"tonarinoyj", "*grabber.Tonarinoyj", "http"}` in `grabber/registry_test.go:28`)**:
```go
{ID: "tonarinoyj", Name: "Tonarinoyj", Ecosystem: "native", Mode: "http",
    Domains: []string{"tonarinoyj.jp"},
    New:     func(g *Grabber) Site { return NewTonarinoyj(g) }},
```

**Live evidence (real CLI, `/tmp/md-hv-tn` built from the registered tree)**:
```
/tmp/md-hv-tn "https://tonarinoyj.jp/rss/series/12207421984544055935" 1 -f cbz -o /tmp/hv-tn1 -x http://127.0.0.1:10808 -r 1 --timeout 45s
→ Selected 1 of 1 listed chapter(s): 1
→ saved file "家庭教師ならどり～むまで 1 - [テーマ読切：おねえさん] 家庭教師ならどり～むまで.cbz"
```
| run | dir | bytes | sha256 | verify-cbz |
|-----|-----|-------|--------|------------|
| 1 | `/tmp/hv-tn1` | 6,928,085 | `e5c29cbe155e8bd38f3867214f6ee4b3cf0af928711a0ee8298a20218a8a6b24` | `OK …`, exit 0 |
| 2 | `/tmp/hv-tn2` | 6,928,085 | `e5c29cbe155e8bd38f3867214f6ee4b3cf0af928711a0ee8298a20218a8a6b24` | `OK …`, exit 0 |

Two independent CLI runs, each directory holding exactly one CBZ, identical sha256 — reproducible.
32 pages (`pageStructure.pages` filtered to `type:"main"`), 7,096,622 bytes of source images, `ja`.
The same series through the pre-registration driver produced the same 32 pages
(7,099,588 B hand-zipped, sha256 `8a8d57a9…`), so both paths agree.

**Offline tests**: `go test ./grabber/ -run Tonarinoyj -count=1` → 7/7 pass (Test() matrix,
prev-chain order 1→2 with the non-public 3 skipped, title from the JSON, permalink used as chapter
URL, only `main` pages, `ja`, RSS seed, non-public chapter rejected, URL resolver, feed seed).

## 3. dashumanhua.com — needs JS (not built)

Alive (200), series page `https://www.dashumanhua.com/comic/sixingzhixingguan/` (95,769 bytes), reader
`https://www.dashumanhua.com/read-34.html` (51,697 bytes). The reader statically contains only
`icon_loading.gif` placeholders, a logo and 18 *recommendation covers* from `res.taozi.icu`; the
actual page list is produced by one packed `eval(function(p,a,c,k,e,d){…})` (Dean-Edwards packer)
working on `picTree`/`banquan`. Extracting it would require a JS unpacker in Go — the task forbids a
JS runtime, and triage already rated it not worth it. **Verdict: needs JS.**

## 4. pie.co.jp — static but not a free catalogue

`https://comics.pie.co.jp/series/hoshitabi/` (WordPress 7.1.5, 166,808 bytes) is server-rendered,
but its 48 "chapter" links point to `https://yondemill.jp/contents/…?view=1` and `amazon.co.jp`
— i.e. an external storefront/paywall, not chapters this tool may download.
**Verdict: static-but-not-worth-it** (no bypass attempted, per constraints).

## 5. matogrosso.jp — dead catalogue

`https://matogrosso.jp/` (12,786 bytes) is a shutdown notice:
`『マトグロッソ』サイト更新停止のご案内｜イースト・プレス`, with 12 anchors that all leave to
`comic-porta.com/series/…` and `eastpress.co.jp`. No series, no chapters. **Verdict: dead catalogue.**

## 6. manhuagui.com — decoy confirmed

`https://www.manhuagui.com/comic/32602/` is alive (35,275 bytes, 311 anchors, real chapter links),
but the chapter page `https://www.manhuagui.com/comic/32602/810441.html` is 6,675 bytes with
**0 `<img>`** and the packed loader `window["\x65\x76\x61\x6c"](function(p,a,c,k,e,d){…})`.
The page list only exists after JS execution. **Verdict: needs JS** — matches triage, no investment.

## Files

New code (mine):
- `grabber/webtoonoku.go`, `grabber/webtoonoku_test.go`
- `grabber/tonarinoyj.go`, `grabber/tonarinoyj_test.go`
- `grabber/testdata/webtoonoku/{series.html,chapter.html,chapter_rel.html}`
- `grabber/testdata/tonarinoyj/{episode_1001.json,episode_1002.json,episode_1003.json,feed.xml}`

Fixtures / evidence under `docs/mvp2/agents/heavy/fixtures/` (raw responses):
`webtoonoku.org_.html`, `webtoonoku.org_manhwa_martial-peak_.html`, `webtoonoku_ch1.html`,
`w_ch100.html`, `webtoonoku_hapci.html`, `webtoonoku_tdg.html`, `webtoonoku_tdg_4985.html`,
`ch1_p003.jpg`, `tonarinoyj.jp_series_oneshot.html`, `tonarinoyj_ep1.html`, `tonarinoyj_ep1.json`,
`tonarinoyj_search.html`, `tonarinoyj_series.html`, `tonarinoyj_series_real.html`,
`tonarinoyj_serieslist.html`, `dashumanhua_read34.html`,
`www.dashumanhua.com_comic_sixingzhixingguan_.html`, `comics.pie.co.jp_series_hoshitabi_.html`,
`manhuagui_chapter.html`, `matogrosso.jp_.html`.

Helpers (throwaway, not product code): `docs/mvp2/agents/heavy/_work/{grid.py,probe_urls.py,
count_reader.py,dom_reader.py,mdproof_go.mod,mdproof_main.go,domcount_main.go}`.

## Checks

- `gofmt -l grabber/` → empty (for my files and the whole package).
- `go vet ./grabber/` → clean.
- `go test ./grabber/ -count=1` → `ok github.com/elboletaire/manga-downloader/grabber 5.551s`
  (whole package, including the concurrent `plainhtml`/`readfairy` work present at the time).
- `go test ./grabber/ -run 'Webtoonoku|Tonarinoyj' -count=1` → all pass.
- `verify-cbz` exit 0 on every CBZ quoted above.

## 命令报错回顾

1. `python3 ../_work/grid.py webtoonoku_mp.html` → `FileNotFoundError`. Cause: guessed the fixture
   filename. Fix: used the real name `webtoonoku.org_manhwa_martial-peak_.html`; re-run succeeded.
2. `go vet ./grabber/` → `chapters[0].GetSortOrder undefined (type Filterable has no field or method
   GetSortOrder)` in `tonarinoyj_test.go`. Cause: the getter lives on the embedded `Chapter`, not on
   the `Filterable` interface. Fix: type-assert `chapters[0].(*TonarinoyjChapter).GetSortOrder()`.
3. `go test -run Tonarinoyj` → `404 … https://tonarinoyj.jp/episode/1002.json`. Cause: fixtures kept
   the canonical origin, so `prevReadableProductUri` escaped the httptest server and hit the real
   site. Fix: the test server rewrites `https://tonarinoyj.jp` → `srv.URL` in the JSON/RSS bodies,
   and the assertions were updated to the rewritten URLs. Tests now run fully offline.
4. Proof driver `panic: interface conversion: grabber.Filterable is *grabber.TonarinoyjChapter, not
   *grabber.WebtoonokuChapter` in `/tmp/mdproof/main.go`. Cause: the throwaway driver assumed the
   webtoonoku chapter type when building the `Referer`. Fix: a `type switch` over both chapter types
   (product code was unaffected).
5. Proof driver downloaded 912 chapters instead of 1: I passed `498.5` while the filter was
   `Number <= maxChapter`, so every earlier chapter was selected and written to `/tmp/mdproof/tdg`.
   Fix: added an `exact` argument (`Number == maxChapter`), killed the run, removed the 33 MB
   directory, and re-ran with `… 498.5 exact` → 1 chapter, 9 pages. Verified `ls /tmp/mdproof`.
6. `python3 - <<PY … PY` with escaped quotes → `SyntaxError: unexpected character after line
   continuation character`. Cause: the documented WSL single-quote/heredoc quirk (a `"` inside the
   outer `'…'` and `\"` escapes do not survive). Fix: moved the logic into real files
   (`count_reader.py`, `dom_reader.py`, `probe_urls.py`) and ran them by path.
7. `python3 count_reader.py "…-chapter-498-5/"` → `HTTP Error 404`. Cause: invented slug; the real
   one is `tales-of-demons-and-gods-okutoon-chapter-498.5/`. Fix: used the slug taken from the
   saved series page. Not an adapter bug.
8. `ps aux | grep -c "[m]dproof"` → `1`. Benign: the pattern still matched the wrapping
   `bash -lc` command line itself, so it is a self-match, not a live process. Confirmed separately
   with `ls`/`kill` that nothing of the runaway run remained.
9. `pkill -f "/tmp/mdproof/proof"` → exit 1. Benign: `pkill` exits 1 when no process matches (the
   run had already ended on the chapter-16 fetch error), which is also why the earlier `rm` chain
   reported exit 1; re-ran the cleanup explicitly and verified the directory was gone.
10. Ad-hoc regex counts (`img data-src="…"` on a slice starting at `id="readerImages"`) gave 13
    images for the decimal chapter while the adapter returned 9. Cause: the slice ran past the
    container and also caught 5 reaction emoji `<img>` tags after it, and the strict regex missed
    one tag. Fix: counted with a real DOM (`dom_reader.py`, then a goquery probe) → exactly 8 page
    images inside `#readerImages` on the `okutoon` slug; the catalogue's own 498.5 row points at a
    different chapter page with 9 pages on `cdn-2.webtoon-oku.net`, which is what the CLI downloaded.
    Lesson: do not count HTML with regexes; the adapter's goquery selector is authoritative.

No real defect remains open. Registered adapter (`webtoonoku`) and the pending `tonarinoyj` entry are
the only things the Lead still needs to act on.
