# PlainHTML cluster report: w-number WordPress network & hentaireader.org

Date: 2026-12-03 · Agent: plainhtml-clusters · HEAD `517a1d7` (no commits made)

## TL;DR

| Cluster | Outcome | Evidence |
| --- | --- | --- |
| `w-number` single-series WordPress network | **WORKS** (one entry, two hosts proven live) | w85: 113 pages / 8,899,345 B / sha256 `610ddc…ef24` / verify exit 0 · w14: 30 pages / 11,966,353 B / sha256 `9c1eaa…a83b` / verify exit 0 |
| `hentaireader.org` | **BLOCKED-BY-RUNTIME** (no code change) | `#readerarea` empty, page list built by `reader-blob.js`; no plain-HTTP page list exists |

Files changed:

| File | Change |
| --- | --- |
| `grabber/plainhtml.go` | +36/−1: new `isLazyPlaceholderSrc` helper (lines 616–629), one new condition when picking `src` (line 831), one appended `SiteSelector` entry (lines 1526–1546) |
| `grabber/plainhtml_wnumber_test.go` | new test file with 3 fixtures tests (lines 41, 100, 137) |
| `docs/mvp2/agents/plainhtml2/**` | fixtures, recon scripts, this report |

No existing selector entry was modified. The new entry is appended after `mangadrama` (last position in `var siteSelectors`, table now ends at line 1547), so match order for every pre-existing entry is unchanged.

## Target-by-target

### 1. `w85.thetowerofgod.com` — WORKS

- Homepage IS the series page: `https://w85.thetowerofgod.com/`, HTTP 200 (185,147 B saved).
- Chapter list: `div#Chapters_List` (widget `All Chapters`, nested `ul/li`), one
  `<a href="https://w85.thetowerofgod.com/manga/tower-of-god-chapter-527/">Tower Of God, Chapter 527</a>`
  per chapter, newest first. 653 unique chapter links, numbers 1..653, no list pagination.
  The `Latest Chapters` sidebar (`ceo_latest_comics_widget`) repeats ten anchors **outside**
  `#Chapters_List`, so scoping `Rows` to that id excludes them.
- Reader: `https://w85.thetowerofgod.com/manga/tower-of-god-chapter-327/` HTTP 200 (219,911 B).
  Raw HTML has 226 `<img>`: 113 a3-lazy-load nodes
  (`<img class="lazy lazy-hidden" src=".../a3-lazy-load/assets/images/lazy_placeholder.gif" data-src="https://1.bp.blogspot.com/.../s15000/NNN.jpg">`)
  plus 113 `<noscript>` twins carrying the real URL in `src`.
  goquery/net/html does **not** expose `<noscript>` children (`noscript img` → 0 nodes), so the
  parsed DOM has exactly the 113 lazy nodes. Without the placeholder rule the downloader would
  have fetched `lazy_placeholder.gif` 113 times.

### 2. `w14.maid-sama.com` — WORKS with the same entry

Confirmed exact FQDN: `https://w14.maid-sama.com/` (200, 190,359 B). Same `#Chapters_List`
widget, 102 listed chapters (`Maid Sama, Chapter 85.2`, href
`.../manga/maid-sama-chapter-85-2/`), no list pagination.

Reader variant differs: `https://w14.maid-sama.com/manga/maid-sama-chapter-45/` has 30 plain
`<img src="https://blogger.googleusercontent.com/img/b/.../s1600/01.jpg">` and **zero**
`data-src` / lazy placeholders. This is why `Image` is `div.entry-content img` rather than
`img[data-src]`: the latter yields 113 pages on w85 but **0** pages on w14.

### 3. `w22.thebeginningaftertheendmanga.com` — NOT COVERED (incomplete list)

Homepage 200 (242,427 B) uses Kadence blocks; rows are
`li.wp-block-kadence-listitem … a.kt-svg-icon-link` with text
“The Beginning After The End, Chapter 259 (Added)”. The page contains only **102 unique
chapter URLs out of the 1..259 range** (grep of `chapter-<N>`: 1, 2, 258, 259 plus 98 others;
3..151 etc. absent). There is no chapter-list pagination capability in `grabber/plainhtml.go`,
so an entry here would silently truncate the series to the ~102 newest chapters and silently
fail to find most chapter numbers. No entry added.

Its reader (`…-chapter-209/`, 255,916 B) is clean for the shared generic path: 104
`div.entry-content img`, each `src` a `data:image/svg+xml` placeholder and the real file in
`data-src` on `img.thebeginningaftertheendmanga.com` — the existing `data:image` branch would
pick those up if the series page ever listed the full chapter set.

### 4. `w5.theexiledheavyknight.com` — NOT COVERED (different template)

Homepage 200 (90,349 B) has no `#Chapters_List`. Two `<section class="m-list shadow-br">`:
the first/last widget has 2 links (chapters 1 and 188), the main list has 188 anchors with 188
unique numbers 1..188 (complete). Its reader (`…-chapter-95/`, 56,485 B) has h1
`h1.title.single-title`, 16 plain page images
`https://pic.readkakegurui.com/file/sancdn/the-exiled-heavy-knight-knows-how-to-game-the-system/chapter-95/N.webp`
inside `#content.post-single-content .wp-block-image figure img`, plus one non-page
`#header-background` image. A separate entry would be needed (and would have to avoid the
duplicate first/last widget); not added, to keep this change to the single shared
`#Chapters_List` template that two hosts actually use.

### 5. `hentaireader.org` — BLOCKED-BY-RUNTIME

- Series: `https://hentaireader.org/manga/57011` (200, 45,280 B). `#chapterlist` is itself
  `<div class="eplister" id="chapterlist">` and holds exactly 10 `.bsx` rows, **all with the same
  href** `https://hentaireader.org/read/57011`, labelled `Imagenes 1/10` … `Imagenes 10/10`.
  These are not 10 chapters; they are 10 links to one reader.
- Reader: `https://hentaireader.org/read/57011` (200, 23,353 B) has
  `<div id="readerarea"></div>` **empty**, a loading placeholder
  (`#readerarea-loading img` = `readerarea.svg`), `select#select-paged` with a single `?/?`
  option, and prev/next as `href="#/prev/"` / `#/next/`. Only 8 images exist in the whole page
  (logo, loading svg, 5 recommendation covers). No `data-rb`, `ts_reader`, `var pages` or
  `chapImages` array anywhere in the HTML.
- The gallery is populated client-side by obfuscated
  `https://hentaireader.org/assets/js/reader-blob.js?v=1791521880` (24,657 B). Decoding its
  string table produced `readerBlob`, `ReaderBlob`, `data-rb`, `data-index`, `data-src`,
  `img.ts-m`, `readingMode` but **no endpoint or page-list data**; the HTML has no `data-rb`
  node to feed it.
- Server-side derivation probes: `/read/57011/1` and `/read/57011/2` → 404; `?page=1` and
  `?paged=2` → 200 but still 0 page images.
- CDN check (recorded for future work, not used): series CSS contains 10
  `.page_speed_NNN { background: url('https://htm4.giolandscaping.com/library/57011/sprite/<sha>.webp') }`
  rules. Dropping `/sprite/` gives the full page
  (`…/library/57011/<sha>.webp` → 200, 482,542 B, image/webp, 2040×2880), while the sprite path
  is a 5,036 B thumbnail. Both return **403** without a `Referer` and 200 with
  `Referer: https://hentaireader.org/` (the downloader's `Referer: site.BaseUrl()` in
  `downloader/fetch.go:109` would pass). But no existing `SiteSelector` field can read CSS
  `background:` URLs, and the reader page itself is JS-filled, so per the brief this is
  classified blocked-by-runtime rather than inventing a browser path.

## Selector added (exact code)

`grabber/plainhtml.go:1526-1546`:

```go
	// w-number WordPress network (w85.thetowerofgod.com,
	// w14.maid-sama.com, ...): each series is its own host and the homepage
	// IS the series page, so no /manga/<slug>/ path identifies it. The whole
	// chapter list is the "All Chapters" widget rendered into
	// div#Chapters_List (nested ul/li, one <a href=".../manga/<slug>-
	// chapter-N/"> per chapter, newest first); the "Latest Chapters"
	// sidebar repeats ten of those anchors but lives outside that div.
	// Reader pages are the theme's Blogger embed: the raw HTML carries each
	// page twice, once as an a3-lazy-load <img class="lazy"
	// src=".../lazy_placeholder.gif" data-src="https://1.bp.blogspot.com/
	// .../s15000/NNN.jpg"> and once as a <noscript> fallback carrying the
	// same real URL in src. net/html parses <noscript> content as text, so
	// goquery only ever sees the lazy node; isLazyPlaceholderSrc then makes
	// data-src win over the shared gif. Other series on the network (w14)
	// skip the lazy plugin entirely and ship plain <img src>, which the same
	// selector also collects.
	{
		Title: "h1.entry-title",
		Rows:  `#Chapters_List a[href*="chapter-"]`,
		Image: "div.entry-content img",
	},
```

Shared-reader support, `grabber/plainhtml.go:616-629`:

```go
// isLazyPlaceholderSrc reports whether an <img src> is the shared "not loaded
// yet" asset that a lazy-loading plugin leaves in the DOM until JavaScript
// swaps the real address in. Such a placeholder must not win over data-src:
// a3-lazy-load (the w-number WordPress network) sets src to
// wp-content/plugins/a3-lazy-load/assets/images/lazy_placeholder.gif for every
// page and keeps the real URL in data-src, so trusting src would download the
// same 1x1 gif once per page.
func isLazyPlaceholderSrc(src string) bool {
	lower := strings.ToLower(src)
	return strings.Contains(lower, "lazy_placeholder") ||
		strings.Contains(lower, "lazy-placeholder") ||
		strings.Contains(lower, "lazyload-placeholder")
}
```

and the one changed line in `getPlainHTMLReaderImages` (`grabber/plainhtml.go:831`):

```go
		if src == "" || strings.HasPrefix(src, "data:image") || isLazyPlaceholderSrc(src) {
			src = s.AttrOr("data-src", "")
		}
```

The assignment stays unconditional (as before) so a `data:` URI with no `data-src` still
becomes `""` and is dropped — that behavior is pinned by the existing
`TestPlainHTMLAnchoredImagesKept/data_uri_only_image_keeps_the_placeholder_rule` and
`TestPlainHTMLCollectsDataOriginal` tests, which failed when an early version used
`if real := …; real != ""`.

## Fixtures saved from the live site

All under `docs/mvp2/agents/plainhtml2/fixtures/`. Trimmed fixtures keep the real DOM
structure (title + `h1.entry-title` + the relevant container) byte-for-byte:

| File | Bytes | Used by |
| --- | --- | --- |
| `w85-series-trimmed.html` | 71,940 | `TestPlainHTMLWNumberFixture` (series match + 653 chapters) |
| `w85-reader-trimmed.html` | 96,244 | `TestPlainHTMLWNumberFixture` (113 lazy pages) |
| `w14-series-trimmed.html` | 11,231 | `TestPlainHTMLWNumberPlainReaderFixture` (102 chapters) |
| `w14-reader-trimmed.html` | 11,198 | `TestPlainHTMLWNumberPlainReaderFixture` (30 plain pages) |
| `w85-home.html` | 185,147 | raw homepage (untrimmed recon) |
| `w85-ch327.html` | 219,911 | raw reader (untrimmed recon) |
| `w14-home.html` | 190,359 | raw homepage |
| `w14-ch45.html` | 183,401 | raw reader |
| `w22-home.html` | 242,427 | w22 series page (incomplete list evidence) |
| `w22-ch209.html` | 255,916 | w22 reader (data:image + data-src) |
| `w5-home.html` | 90,349 | w5 series page (different template evidence) |
| `w5-ch95.html` | 56,485 | w5 reader (16 pages) |
| `hr-series.html` | 45,280 | hentaireader series (10 same-href rows) |
| `hr-reader.html` | 23,353 | hentaireader reader (empty `#readerarea`) |

Recon scripts kept for reproducibility: `probe_page.py`, `snippet.py`, `run_probe.sh`,
`analyze_hr.py`, `inspect_blob.sh`, `analyze_reader.py`, `trim_fixture.py`,
`imgs_in_entry.py`, `chapters_list.py`, and `evidence/reader-blob.js` +
`evidence/dumpblob.js`.

## Real end-to-end downloads (final code)

Commands used (WSL, proxy `http://127.0.0.1:10808`):

```
/tmp/md-pc "https://w85.thetowerofgod.com/" 327 -f cbz -o /tmp/w85-327b -x http://127.0.0.1:10808 -r 1 --timeout 5m -y
/tmp/md-pc "https://w14.maid-sama.com/"    45  -f cbz -o /tmp/w14-45   -x http://127.0.0.1:10808 -r 1 --timeout 5m -y
```

| Host | Series URL | Chapter | Pages | CBZ bytes | sha256 | verify-cbz |
| --- | --- | --- | --- | --- | --- | --- |
| w85 | `https://w85.thetowerofgod.com/` | 327 | 113 | 8,899,345 | `610ddce0e61f22f6069fffa708d0145e60ef8f947a830ead6f630f20ada8ef24` | `OK`, exit 0 |
| w14 | `https://w14.maid-sama.com/` | 45 | 30 | 11,966,353 | `9c1eaa5f517774a2e6cf1a579e0f6bd94b7a32fbb876cbc6fe3529936e6ea83b` | `OK`, exit 0 |

Artifacts: `/tmp/w85-327b/Tower Of God 327 - Tower Of God, Chapter 327.cbz` (113 entries
`000.jpg`…`112.jpg`, 9,226,051 B uncompressed) and
`/tmp/w14-45/Maid Sama 45 - Maid Sama, Chapter 45.cbz` (30 entries). CLI output was exactly
`Selected 1 of 653 listed chapter(s): 327` / `- saved file …` and
`Selected 1 of 102 listed chapter(s): 45` — no warnings, retries, or fallbacks. A repeat run of
w85 reproduced the same byte count and sha256.

Why `--timeout 5m` instead of the brief's `45s`: `--timeout` in `cmd/` is the **overall** run
limit (“overall time limit for the whole run”), and 113 image downloads need more than 45 s;
a 45 s limit would abort a healthy download. Per-request timeouts are separate.

## Test output

```
$ PATH=/home/larva/.local/go/bin:$PATH gofmt -l grabber/
                       (no output, exit 0)

$ PATH=/home/larva/.local/go/bin:$PATH go test ./grabber/ -count=1
ok      github.com/elboletaire/manga-downloader/grabber   5.425s

$ PATH=/home/larva/.local/go/bin:$PATH go test ./grabber/ -run "WNumber|IsLazyPlaceholder" -v -count=1
=== RUN   TestPlainHTMLWNumberFixture
--- PASS: TestPlainHTMLWNumberFixture (0.02s)
=== RUN   TestPlainHTMLWNumberPlainReaderFixture
--- PASS: TestPlainHTMLWNumberPlainReaderFixture (0.01s)
=== RUN   TestIsLazyPlaceholderSrc
--- PASS: TestIsLazyPlaceholderSrc (0.00s)
PASS
ok      github.com/elboletaire/manga-downloader/grabber   0.036s
```

The full `go test ./grabber/` run includes the 30 pre-existing selector tests, all green.

What the fixture tests pin:

- `TestPlainHTMLWNumberFixture`: `matchSite` picks the new entry; `FetchTitle` = “Tower Of
  God”; 653 chapters; first number 653, last 1, last URL
  `https://w85.thetowerofgod.com/manga/tower-of-god-chapter-1/`; reader = 113 pages, first
  `https://1.bp.blogspot.com/-zupVtxCutHM/…/s15000/001.jpg`, last
  `https://1.bp.blogspot.com/-7x33CwqhyBw/…/s15000/113.jpg`; no page URL may contain
  `lazy_placeholder`.
- `TestPlainHTMLWNumberPlainReaderFixture`: w14 match; 102 chapters; chapter 45 URL
  `…/manga/maid-sama-chapter-45/`; reader = 30 pages; first page on
  `blogger.googleusercontent.com`, ending `/s1600/01.jpg`.
- `TestIsLazyPlaceholderSrc`: table test for the three placeholder spellings plus non-matches.

## 命令报错回顾

1. **`unzip: command not found` (WSL)** — first attempt to count CBZ entries used `unzip -l`.
   Cause: unzip not installed in the WSL image. Fix: counted entries with Python
   `zipfile.ZipFile(...).namelist()` (113 and 30 entries respectively). Verified by the counts
   quoted above.
2. **`go test ./grabber/` failed 2 tests after my first edit** —
   `TestPlainHTMLAnchoredImagesKept/data_uri_only_image_keeps_the_placeholder_rule`
   (`got [data:image/gif;base64,abc], want []`) and `TestPlainHTMLCollectsDataOriginal`
   (`images = [data:image/gif;base64,R0lGOD …], want [https://cdn.example/1.jpg …]`).
   Cause: my initial version only overrode `src` when `data-src` was non-empty, so bare
   `data:` URIs were no longer dropped. Fix: keep the original unconditional assignment
   (`src = s.AttrOr("data-src", "")`) and only extend the condition with
   `isLazyPlaceholderSrc(src)`; rerun `go test ./grabber/ -count=1` → `ok … 5.4s`. Verified
   green, including the two tests above.
3. **PowerShell heredoc/quoting failures (early recon)** — `python3 - <<'PY' …` nested inside
   `wsl -e bash -lc '…'` lost its quoting, and piping `curl … | head` hit broken-pipe errors.
   Cause: PowerShell parses/joins the inner command line before WSL sees it. Fix: wrote the
   Python/bash probes as files under `docs/mvp2/agents/plainhtml2/` and invoked them with
   `wsl -e bash <path>`; no failures after that.
4. **First structural probe returned 0 chapters** — the regex required `/chapter-`, while the
   real hrefs are `…/tower-of-god-chapter-527/` (no slash before `chapter`). Cause: wrong
   assumption about the href prefix. Fix: matched `chapter-`, then re-ran; counts became
   w85 653 / w14 102.
5. **`grep -oE '<li[^>]*>'` matched `<link`** — `<li` is a prefix of `<link`. Cause: unanchored
   regex. Fix: replaced raw-regex element counting with an `HTMLParser`-based counter
   (`chapters_list.py` / `imgs_in_entry.py`), which also reported the 113 lazy + 113 noscript
   split correctly.
6. **`--timeout 45s` from the brief would abort the run** — not a command failure but a
   spec/environment mismatch: `--timeout` is the overall run limit, and w85 chapter 327 has
   113 images. Used `--timeout 5m` and documented it here; the actual downloads exited 0.

No other non-zero exits occurred; `gofmt -l` empty output is the expected success signal.
