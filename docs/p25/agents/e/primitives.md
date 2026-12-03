# Reusable parsing primitives (P25.1 / Agent E)

Every item below was read in the repo at current HEAD, not inferred from docs.
Line numbers are from that read. "Clusters" refer to `clusters.csv`.

---

## P1. Family-keyed CSS spec table — `grabber/generic.go:55-100` (`var genericSpecs = map[string]genericSpec{...}`)

`genericSpec` (fields declared `grabber/generic.go:30-53`) carries
`titleSel, chapterSel, linkSel, imageSel, styleList, searchItem, searchLink, pageJSON, tsReader, searchPostField, searchPath`.
Consumed by `ProfileAdapter.Test()` (`grabber/generic.go` ~160-210) and
`ProfileAdapter.FetchChapter()` (~300-380). One table row is the whole adapter.

- Selectors actually in the table today:
  - `profile.FamilyMadara`: `li.wp-manga-chapter` / `div.reading-content img`, `styleList: true`.
  - `profile.FamilyMangaReader`: `#chapterlist > ul > li, #en-chapters > li.chapter-item` / `div#readerarea img, .container-reader-chapter > div > img`, `tsReader: true`.
  - `profile.FamilyMangaThemesia`: `#chapterlist li` / `#readerarea img`, `tsReader: true`.
  - `profile.FamilyFoolSlide`: `div.list div.element` / empty imageSel, `pageJSON: "var pages ="`, POST `search/`.
- Parses: series title, chapter list, chapter page images, search results — for any site in one of the four WP families.
- Unlocks: **C01, C02, C03, C04** (and any future overrides).
- Generalisation gap: the table is keyed by `profile.Family*` constants, so a site whose markup is right but whose family label is absent cannot use it. That is the single biggest config gap (see P9).

## P2. `ts_reader.run({...})` reader payload — `grabber/generic_tsreader.go`

`tsReaderObjects` scans the balanced `{...}` after the literal `ts_reader.run(`;
`tsReaderPayload{Sources []struct{Images, ImageURLs []string}; Images, ImageURLs []string}`;
`fetchTSReaderPages` is called from `FetchChapter` only when the DOM produced zero images.
- Parses: ordered page image URLs from the JS call (MangaThemesia/MangaReader hybrids).
- Unlocks: **C03**; also the tail of **C02** (many MangaReader installs ship the MangaThemesia reader).
- Why it does not close C03 by itself: `ts_reader` is **reader-page only**. `Test()` sees the series page, so no profile can be verified from a homepage; verification needs one chapter fetch per site. Recommend a `Test` mode that fetches chapter #1 when the chapter list is non-empty.

## P3. Inline JS page array — `pageJSON` spec + `extractPageManifest(htmlText, marker string)` `grabber/generic.go:443`

Finds `var pages = [ ... ]` (FoolSlide) and decodes it. Same helper family as `extractTitle` (`:533`), `parseChapters` (`:589`).
- Unlocks: **C04**.
- Reusable beyond FoolSlide: any reader that inlines `var pages =`, `window.pages =`, `var chapterImages =` — a two-line spec field (`pageJSON`) already parameterises the marker.

## P4. Next.js flight stream — `grabber/flight.go`

- `nextFPushRe` = `(?s)self\.__next_f\.push\(\[1,"(.*?)"\]\)`
- `nextFlightStream(html string) (string, error)` — joins all chunks and JSON-unescapes them (**this is what makes cross-chunk keys work**: in the monomanga sample `"chapterNumber"` is literally split across a `</script><script>` boundary).
- `extractBalancedJSON(s, marker)`, `extractBalancedJSONAt`, `flightImagesRefRe` (`"images":"$<id>"` indirection), `FlightImages(stream) ([]string, error)` — used by `grabber/elftoon.go:14-20` and `grabber/luascans.go:270` for **reader pages only**.
- Unlocks today: chapter **images** for C05 members with existing adapters.
- Missing: series→chapter-list mapping. See P5.

## P5. NEW — generic Next flight chapter list (highest-value new primitive)

Evidence (saved: `samples/next_initialChapters_monomanga.html`):

```
"initialChapters":[{"_id":"4432...","chapterNumber":128.2,"title":"Blu-ray Özel Bölüm 2: ...",
 "slug":"bolum-128.2","chapterType":"manga","uploadDate":"2026-03-08T14:46:24.475Z",
 "isActive":true,"isAdult":true,"views":923,"manga":"68f3...","isLocked":false}, ...]
```

25 chapter slugs in that payload; series metadata (`lastChapterDate`, `bannerImage`, `otherNames`, `volumes[{startChapter,endChapter}]`) is in the same stream.

Proposed shape (new file `grabber/flight_chapters.go`, no change to `flight.go`):

```go
type FlightChapter struct {
    Number  float64 `json:"chapterNumber"`
    Title   string  `json:"title"`
    Slug    string  `json:"slug"`
    Date    string  `json:"uploadDate"`
}
// flightChapterList scans the joined flight stream for the first of
// "initialChapters":[, "chapters":[, "chapterList":[ and decodes the array.
func flightChapterList(stream string) ([]FlightChapter, error)
```

- Input: HTML of a series page (run `nextFlightStream` first).
- Output: ordered chapter refs; URL built as `<base>/<slug>` when `slug` looks path-safe, else `<base>/chapter/<slug>` (per-site `chapterPath` config).
- Failure modes: (a) payload empty because the app fetches after hydration (promanga.pro — 61 KB page, 3 `__next_f` chunks, zero chapter rows) → must fall back to API discovery, do not retry; (b) only the first N chapters present (`initialChapters` = page 1) → needs a paginated endpoint, so the adapter must expose "partial list" rather than silently truncating; (c) `chapterNumber` may be a string on other apps → `json.Number`; (d) chunk boundary splitting a key (handled by `nextFlightStream`); (e) multiple arrays in one stream → dedupe by slug.
- Unlocks: **C05** (~30-45 sites estimated, 26 observed without a bespoke adapter).

## P6. Lazy-image attribute chain — `imageAttr` `grabber/generic.go:632`, `resolveSafeURL` `:741`

Ordered fallback over `data-src`, `data-original`, `data-lazy-src`, `src`; resolves relative/protocol-relative URLs and rejects off-host.
- Used by every DOM adapter (C01, C02, C03, C04, C10, C13-n/a).
- Reusable as-is for any new CSS-selector adapter; no change needed.

## P7. Hardcoded selector list — `grabber/plainhtml.go` (`SiteSelector{Title, Rows, Link, Chapter, ChapterTitle, Image, TitleAttr, TitleCut, ImageBlobArray, ImageBlobPrefix}`)

An ordered, non-config-driven `selectors := []SiteSelector{...}` list tried per site (tcbonepiecechapters, asurascans, ...).
- This is the de-facto "custom WP theme" mechanism and it *works*, but adding a site requires a Go edit + rebuild.
- Unlocks now: a handful of one-off sites; it is the template for **C10** (P9 replaces it with config).

## P8. Discovery detail-link regex — `tools/site-probe/discover.go`

`hrefRe` + `detailPathRe` (broadened in P24 to `manga|mangas|comic(s)|manhua|manhwa(s)|series|title(s)|book(s)|webtoon(s)|obra(s)|read|komik(s)|truyen(-tranh)|creations|...`), `listingPathRe` rejects bare catalogues, `nonDetailRe` rejects list/page/genre/tag, same-host only; `discoverParallel` in `discover_parallel.go`.
- Why it matters here: **16/31 Next-cluster domains and 4/4 probed client-rendered Next catalogues expose zero detail anchors on the homepage**. Broadening the regex cannot help; those need the site's JSON catalogue endpoint. Conversely, for C02/C03 the regex already finds 90-554 links per page, so discovery is not the bottleneck there.

## P9. NEW — selector-only "custom" family (config-only adapters)

`profile/profile.go:57` already defines `Selectors{Title, ChapterList, ChapterLink, PageImage, SearchItem, SearchTitle, SearchPath}` and `profile.go:129` `Profile` carries `Selectors map[string]string`, plus `Limits`. Nothing in `grabber/generic.go` consumes a selector set without a family constant.

Proposed: register `profile.FamilyCustom` with an **empty** `genericSpec` and change `ProfileAdapter` to overlay `profile.Selectors` onto the spec (spec value as default, override when present). Roughly 15 lines in `generic.go` plus the constant:

```go
if s, ok := a.profile.Selectors["ChapterList"]; ok && s != "" { spec.chapterSel = s }
```

- Then a new theme = one JSON profile entry (domains, base_url, selectors, tsReader/pageJSON flags), **no Go change and no rebuild**.
- Unlocks: **C10** (~20-30 sites), and turns C09 (ALG) / C14 (htmx) into config once their URL walker exists.
- Risk: selector typos fail silently as "0 chapters"; `Test()` must keep failing loudly (it already returns `"profile %s: no chapters found on %s"`).

## P10. NEW — ALG `/read/` chapter walker

Signature (saved: `samples/alg_hachirumi_series.html`, `samples/alg_mahoushoujobu_series.html`):

```html
<tbody id="chapterTable">
  <tr class="table-default" data-chapter="4">
    <td class="chapter-title"><a href="/read/manga/earth-recording-0001/4/1/">4 - Oneshot ...</a></td>
```

Chapter URL shape `/read/manga/<slug>/<chapter>/<page>/`, reader JS `/static/js/alg_lib.js`, homepages carry 180-216 `/read/manga/` links. Server-rendered PHP, so one GET per page number.

- Shape: `ChapterList: #chapterTable tr`, `ChapterLink: td.chapter-title a`, `PageImage: #chapterContainer img` (verify), plus a chapter-pagination walker (page 2..N until 404/short page).
- Effort M because of the pagination loop, not the parsing.
- Unlocks: **C09** (3 observed; mirrors likely).

## P11. Cloudflare interstitial — not a parser

13/76 fresh homepages (11 of them NSFW-only) return `Just a moment...` (saved: `samples/cf_challenge_hentaicube.html`), plus 18×403 and 8×503 that are probably the same wall. `plain-html-browser` exists but the chrome stub in this environment cannot drive it.
- No DOM/JSON primitive helps; this needs clearance cookies, a proxy with a solver, or a real browser. Treat as infrastructure, not a template (C12).

## P12. SPA JSON APIs — nothing to reuse

C06 (Nuxt, `window.__NUXT__`), C07 (SvelteKit, `_app/immutable`), C08 (Astro islands), C11 (`window.__bdata` hash router, saved: `samples/bdata_spa_crystalcomics.html`) have **no payload on the homepage and no shared shape**. Each needs its own XHR endpoint found in minified JS. Do not build a generic SPA primitive; cost per site is 1-2 h with a browser and the payoff is 5-10 sites per framework.

---

## Primitive → cluster coverage matrix

| primitive | C01 | C02 | C03 | C04 | C05 | C06-C08 | C09 | C10 | C11 | C12 |
|---|---|---|---|---|---|---|---|---|---|---|
| P1 spec table | ✅ | ✅ | – | – | – | – | – | ⚠ (needs P9) | – | – |
| P2 ts_reader | – | ⚠ fallback | ✅ | – | – | – | – | – | – | – |
| P3 pageJSON | – | – | – | ✅ | – | – | – | – | – | – |
| P4 FlightImages | – | – | – | – | ⚠ readers only | – | – | – | – | – |
| P5 flight chapters (NEW) | – | – | – | – | ✅ | – | – | – | – | – |
| P6 imageAttr | ✅ | ✅ | ✅ | – | – | – | ✅ | ✅ | – | – |
| P7 plainhtml list | – | – | – | – | – | – | ⚠ | ✅ (hardcoded) | – | – |
| P8 discover regex | ✅ | ✅ | ✅ | ⚠ | ⚠ 18/31 only | – | ✅ | ✅ | – | – |
| P9 selector family (NEW) | – | – | – | – | – | – | ⚠ | ✅ | – | – |
| P10 ALG walker (NEW) | – | – | – | – | – | – | ✅ | – | – | – |
