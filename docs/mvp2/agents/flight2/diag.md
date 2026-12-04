# Flight/Next.js host diagnostics — flight2

Read-only diagnosis of `grabber/flight.go` + `grabber/nextflight.go` against eight failing hosts.
All pages fetched 2026-12-04 through `http://127.0.0.1:10808`, Chrome 131 UA, saved under
`pages/`, joined RSC streams under `payloads/`, reader pages under `chapters/`.

The series URL probed per host is the one from the earlier failing runs
(`docs/mvp2/agents/nextflight/runs/<host>/cli.log`); it is stated in each section.
`hasPart` entries are `ComicIssue` objects, so `number` comes from `issueNumber` and there is no
`pageCount`, which makes the adapter pass `listed count 0` to `FetchChapter`.

## revivalscans.com

Series probed: `https://revivalscans.com/series/beautiful-days/` (HTML 71,857 B, 74 chapter anchors).

- Failing error: `Flight lists no chapters with a usable URL and number`
- Payload key: `chapters` — **74 entries**, no `chapterPath`/`readerPath`, no `chaptersTruncated`.
- Entry fields: `id`, `number`, `title`, `releaseDate`, `isNew`, `isHot`, `accessRoles` — **no `url`, no `slug`**.
- Reader route: `/read/<series-slug>/<number>` (74 DOM anchors, e.g. `/read/beautiful-days/102`).
  The adapter's visible-anchor scan only accepts links under the series path `/series/<slug>/…`,
  so it never sees `/read/...`; `nextFlightReaderPath` has no `revivalscans.com` case.
- Reader image key: `pages[].url` — e.g. `/api/images/chapters/beautiful-days/29/1.jpg`;
  chapter 102 is behind a Supporter login (premium), so its `pages` is `[]`.

```json
{"id":"102","number":102,"title":"Chapter 102","releaseDate":"2026-11-26T11:39:53.989Z","isNew":true,"isHot":true,"accessRoles":["supporter","elite follower","follower"]}
```

Verdict: entries carry only `id`+`number`; reader route is `/read/<series-slug>/<number>` (not under
`/series/<slug>`), and a URL fix must also read `pages[].url` and treat `accessRoles` as locked.

## punkrecordz.com

Series probed: `https://punkrecordz.com/manga/one-piece/` (HTML 52,995 B).

- Failing error: `Flight lists no chapters with a usable URL and number`
- Payload key: `chapters` — **25 entries**, `chapterCount: 1182` (truncated to newest 25).
- Entry fields: `id`, `number`, `title`, `slug` (= the number, `"1200"`), `publishedAt`,
  `viewCount`, `pageCount`, `firstPageUrl` (thumbnail), `firstPageWidth/Height` — **no `url`**.
- Reader route: `/<series-slug>/<number>` — DOM anchors are `/one-piece/1200`, i.e. the `/manga`
  prefix is dropped. The payload has no URL and `nextFlightReaderPath` has no `punkrecordz.com` case.
- Reader image key: `pages[].url` — 17 absolute S3 URLs (`s3-preprod3.punkrecordz.com/.../pages/0000-*.webp`),
  key is `pages`, not `images`.

```json
{"id":"0356bfd7-e256-45d8-9f99-6e80f36102e6","number":1200,"title":"La lettre de Lily","slug":"1200","publishedAt":"2026-11-29T18:34:50.224Z","viewCount":1261,"pageCount":17,"firstPageUrl":"/api/media/thumbnail?v=4&key=mangas%2F4f00fc34-0153-4389-bee3-1afb1a49cee1%2Fchapters%2F0356bfd7-e256-45d8-9f99-6e80f36102e6%2Fpages%2F0000-oNblBhGLEoblVAE-cVnCz.webp&variant=chapter","firstPageWidth":1370,"firstPageHeight":2000}
```

Verdict: entries carry only `slug` (the number); reader route is `/<series-slug>/<slug>` without
`/manga`, images come from `pages[].url`, and the list is truncated (25 of `chapterCount: 1182`).

## yurinekoz.com

Series probed: `https://yurinekoz.com/manga/takane-san-arashi-chan/` (HTML 126,273 B).

- Failing error: `Flight lists no chapters with a usable URL and number`
- Payload key: `chapters` — **5 entries**, with `totalChapters: 59` (truncated to newest 5).
- Entry fields: `id`, `chapterNumber` (e.g. `"Bonus 58"`), `title`, `name`, `slug`
  (e.g. `cbonus-58-f78ce`), `createdAt`, `publishedAt`, `contentType`, `wordCount`.
- Reader route: `/manga/<series-slug>/<chapter-slug>` — DOM anchors are
  `/manga/takane-san-arashi-chan/cbonus-58-f78ce` and `/manga/takane-san-arashi-chan/c0-c8683`.
  The payload has no URL; the adapter has no `yurinekoz.com` route case, and the visible-anchor
  regex rejects the `c…`-prefixed slug because it requires a leading digit.
- Reader image key: **UNKNOWN** — reader page `/manga/takane-san-arashi-chan/cbonus-58-f78ce` has
  no `images`/`pages`/`panels` array and only `/loading.webp` in the DOM; the reader is client-fetched.

```json
{"id":"f78cee61-7a86-4fb0-9306-5ab6cc3db63a","chapterNumber":"Bonus 58","title":"","name":null,"slug":"cbonus-58-f78ce","createdAt":"2026-04-09T07:21:12.524Z","publishedAt":"2026-04-09T07:21:12.523Z","contentType":"IMAGES","wordCount":0,"readingTimeMinutes":0}
```

Verdict: entries carry only `slug`; reader route is `/manga/<series-slug>/<chapter-slug>` and the
visible-anchor regex rejects `c…`-prefixed slugs; list is truncated (5 of 59).

## toongrab.com

Series probed: `https://toongrab.com/manga/log-into-the-future/` (HTML 176,198 B).

- Failing error: `Flight chapter list is incomplete: 20 payload entries, 32 visible chapter anchors, 12 unmatched`
- Payload key: `chapters` — **20 entries** (373 down to 354); sibling `stats.chapters: 373`.
- Entry fields: `id`, `chapterNumber`, `title`, `views`, `createdAt` — no URL, no slug, no pageCount.
- Reader route: `/manga/<series-slug>/chapter-<number>` (adapter already has this case, 32 anchors).
- Reader image key: not reached; chapter reader not inspected.
- Pagination: none in payload. The list is only the newest 20 of 373; the 12 "unmatched" anchors are
  **character-biography links** (e.g. a character blurb ending in `Chapter 135`), not chapter-list rows.

```json
{"id":"c86dd62e-2a43-48f2-9baf-e33f9b1e8c7f","chapterNumber":373,"title":null,"views":54,"createdAt":"2026-12-03T07:38:01.758Z"}
```

Verdict: the completeness check counts chapter links inside character bios as list anchors, and the
payload itself is truncated to the newest 20 of 373; no pagination marker exists in the payload.

## nuviatoon.org

Series probed: `https://nuviatoon.org/comics/i-only-need-the-duke-s-child` (HTML 120,419 B).

- Failing error: `chapter "..." has 0 reader pages (listed count 0)`
- Payload key: `chapters` — **40 entries**, matching 40 DOM anchors.
- Entry fields: `id`, `number`, `title`, `priceCoins`, `publishedAt`, `likeCount`, `commentCount` —
  no URL, no slug, no pageCount. The adapter's visible map resolves `/comics/<slug>/chapter/<n>`
  (suffix `chapter/39` matches `flightReaderSuffix`), so chapters are listed.
- Reader route: `/comics/<series-slug>/chapter/<number>` (DOM anchors).
- Reader image key: **UNKNOWN** — reader page has no `images`/`pages`/`panels` array and no chapter
  `<img>` in the SSR DOM (only logo); page-specific chunk calls `/api/reading-progress` only, so the
  image API is called after hydration and was not identifiable statically.

```json
{"id":"8b375476-f9f4-41ad-ba0c-7eba1df9b145","number":39,"title":null,"priceCoins":0,"publishedAt":"2026-12-03T00:48:14.804Z","likeCount":0,"commentCount":0}
```

Verdict: chapter list decodes via DOM anchors, but the reader page is a client shell; images come from
an unidentified post-hydration API, so `FetchChapter` sees 0 pages.

## kawaiimanga.org

Series probed: `https://kawaiimanga.org/manga/tsunami-warning/` (HTML 49,910 B).

- Failing error: `chapter "..." has 0 reader pages (listed count 0)`
- Payload key: `hasPart` — **12 `ComicIssue` entries** (issueNumber 21 downward).
- Entry fields: `@type`, `issueNumber`, `name`, `url` (absolute) — `number` comes from `issueNumber`.
- Reader route: absolute `https://kawaiimanga.org/reader/tsunami-warning/<issueNumber>`.
- Reader image key: **UNKNOWN** — reader page `/reader/tsunami-warning/21` has no `images`/`pages`/
  `panels` array and no chapter `<img>`; it preconnects to `manga-api.kawaii-anime.com` /
  `manga-cdn.kawaii-anime.com` and the only visible call is `POST /api/ad-attempt` with
  `x-app-key: km_2026_live`. The image endpoint is not statically discoverable.

```json
{"@type":"ComicIssue","issueNumber":21,"name":"الفصل 21","url":"https://kawaiimanga.org/reader/tsunami-warning/21"}
```

Verdict: `hasPart` decodes with absolute reader URLs, so only image extraction is missing; the reader
is client-rendered from an external API whose chapter-image route is UNKNOWN.

## platinumlilyscan.com

Series probed: `https://platinumlilyscan.com/series/gyaru-to-gyaru-no-yuri/` (HTML 59,705 B).

- Failing error: `chapter "..." has 0 reader pages (listed count 49)`
- Payload key: `chapters` — **1 entry**; `pageCount: 49`, `pages: []` (empty).
- Entry fields: `id`, `seriesId`, `number`, `title`, `pageCount`, `publishedAt`, `previewUrl`,
  `downloadable`, `joint`, `isFinal`, `pages` (empty array).
- Reader route: `/series/<series-slug>/chapter/<number>` (the one DOM anchor).
- Reader image key: **UNKNOWN** — the series-level `pages` is empty and the reader page
  `/series/gyaru-to-gyaru-no-yuri/chapter/1` has no `images`/`pages` array and no chapter `<img>`;
  its reader is client-fetched.

```json
{"id":"cmx5dmnmc0kt31w8cdaonjaly","seriesId":"cmx5bic1w0kn41w8c9aj3kvc5","number":1,"title":"#GalxGalYuri","pageCount":49,"publishedAt":"2026-12-02T00:17:30.132Z","previewUrl":"/uploads/chapters/gyaru-to-gyaru-no-yuri/1/1796170644765-bn6bqj.webp","downloadable":false,"joint":"Ushuaia Scan","jointFull":false,"isFinal":false,"commentCount":0,"pages":[]}
```

Verdict: the series has 1 chapter (the "49" is its `pageCount`, not a chapter count); `pages` is empty
at series level and the reader page is a client shell, so the image API must be called.

## silentquill.net

Series probed: `https://silentquill.net/series/the-slave-reversing-rebel-demon-king-...-ha/` (HTML 94,919 B).

- Failing error: placeholder-image rejection (not a list/URL error).
- Payload key: `chapters` — **14 entries**, twice (a rich array with `slug`/`chapter_no`, then a
  label-only `{id,label}` array); reader route `/<slug>/` (adapter has the case).
- Reader image key: `pages[]` of objects `{url,width,height}` on the reader page
  (`$L23` component prop), e.g. `/img/p/101985-BTaQVwqCDCEMntok`, 37 pages — adapter's `pages` case works.
- Page 3 check: `https://silentquill.net/img/p/101987-MI3TJG7iFXeI43gd` → HTTP 200, `image/webp`,
  **3,292 bytes, 1125×1600**, decoded mean **#ffffff** (255,255,255), every channel 255.
  Neighbouring pages are 1350×2275/1350×1920 with real content (means ~#7a6261, ~#b6948d).

```json
{"id":11154,"slug":"the-slave-reversing-rebel-demon-king-how-a-devil-of-the-weakest-race-builds-a-forbidden-ha-chapter-1","chapter_no":"1","subtitle":null,"volume_id":null,"time_ago":"1 month","sort_key":1}
```

```json
{"url":"/img/p/101987-MI3TJG7iFXeI43gd","width":1125,"height":1600}
```

Verdict: page 3 is a genuine pure-white 1125×1600 page (3,292 B), not an 800×1200 `#f2f2f2`
placeholder; the rejection is a false positive and the page should be kept.

## Cross-host summary

- Chapter-list keys found: `chapters` (7 hosts), `hasPart` (kawaiimanga).
- URL sources: absolute payload `url` (kawaiimanga), payload `slug` + per-host template
  (punrecordz/yurinekoz/silentquill), DOM anchors (nuviatoon, platinum, toongrab), neither (revivalscans).
- Reader images: `pages[].url` (punkrecordz, revivalscans, silentquill); UNKNOWN client API for
  nuviatoon, kawaiimanga, platinum, yurinekoz.
- Truncation observed: punkrecordz 25/1182, yurinekoz 5/59, toongrab 20/373; revivalscans 74 (all
  visible), kawaiimanga 12, nuviatoon 40, platinum 1, silentquill 14.
