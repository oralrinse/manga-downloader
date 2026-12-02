# woopread.com — P22 site investigation (investigator #2)

- Date: 2026-12-02 (Asia/Shanghai). Read-only: no repo edits, no
  `~/.config/manga-downloader` changes, no BAC daemon restart.
- Workspace: `H:\PersonalComputerSoftware\Code\audits\manga-downloader-p22-20261202\woopread-com`
  (WSL `/mnt/h/PersonalComputerSoftware/Code/audits/manga-downloader-p22-20261202/woopread-com`).
- Every document below came back over plain HTTP with no cookies.

## Verdict at a glance

| Question | Answer |
|---|---|
| A. Discovery | Works. Next.js App Router; `/series/<slug>` links are fully server-rendered on `/` and `/browse`; `?page=N` pagination. |
| B. Series page | Works statically for 89 of 189 chapters; the rest are inside a collapsed group whose markup is not in the HTML. All 189 records are in the `self.__next_f` flight payload. |
| C. Reader | **Not an image reader.** Chapter body is text paragraphs (`div[data-paragraph-index]`); zero page images, no long-strip, no image CDN for content. No login/paywall. |
| D. Transport | Direct, proxy `127.0.0.1:10808`, and BAC all return 200. Cloudflare is in front but does not challenge. |
| E. Template | Unique. Shares the Next.js App Router with one sibling (procomic) but has no selector, URL or content-type overlap with any existing `madara` / `mangareader` / `mangathemesia` / `foolslide` family. |
| LIVE-capable | **No.** No image pipeline target; `robots.txt` disallows all crawling; full chapter list needs RSC parsing. |
| Bespoke Go | Text/novel content kind + RSC flight parser + slug-based chapter URLs. See §G. |

---

## A. Home and series discovery

**Reachable directly.** `GET https://woopread.com/` → `HTTP/2 200`,
`text/html; charset=utf-8`, **489,968 bytes**, `<title>Home - WoopRead - WoopRead</title>`.
The host resolves to Cloudflare (`104.21.22.59`, `172.67.202.251`) but no
challenge, JS challenge, or cookie is needed. `http://woopread.com/` → **301**
to `https://woopread.com/`.

**Framework: Next.js App Router, not WordPress/Madara.** Evidence in the static
HTML:

- `self.__next_f` appears 7× on home, 3× on the series page, 3× on a chapter;
- `/_next/static/...` assets 65× / 74× / 92× respectively;
- response headers include
  `vary: rsc, next-router-state-tree, next-router-prefetch, next-router-segment-prefetch, Accept-Encoding`;
- `__NEXT_DATA__` count is **0**; `wp-manga` count is **0** on every page.

The WordPress trace is media-only: cover URLs point at
`https://imgcdn.woopread.com/wp-content/uploads/...` (701 `wp-content`
occurrences on home, 91 on the series page, 8 on a chapter) — i.e. a headless
WordPress media library behind a custom Next.js front end, not a Madara theme.

**Discovery is static.** The home page contains 84 `href="/series/..."` links
and 59 `<img>` tags with no JS. Link pattern is a single path segment:

```html
<a href="/series/the-star-painting-genius">…</a>
```

**Canonical listing is `/browse`, after two redirects.** `GET /series/` →
**308** `/series` → **301** `/browse` → **200** (137,728 bytes, `<h1>Browse
Novels</h1>`, 20 series cards, 22 images). Server-side pagination works with a
query parameter:

| URL | status | bytes | cards |
|---|---|---|---|
| `https://woopread.com/browse` | 200 | 137728 | 20 |
| `https://woopread.com/browse?page=2` | 200 | 142480 | 20 different |
| `https://woopread.com/browse?page=3` | 200 | 144279 | 20 different |

There are **no page-number links or "page" text in the DOM**; the `?page=N`
scheme has to be constructed. Content is uniformly prose: `/browse` says
"Browse Novels"; grep for `manhwa|comic|manga` over home and browse returns
zero hits.

**Search** exists and is a plain GET: `/search?q=talent` → 200, 46,093 bytes,
`<title>Search Novels - WoopRead</title>`, 1 result. `?query=` is ignored
(0 results). Result card:

```html
<a class="block group" aria-label="View details for The Star-Painting Genius"
   href="/series/the-star-painting-genius">
```

---

## B. Series page

URL: `https://woopread.com/series/the-star-painting-genius` → **200**,
**261,935 bytes**, `<title>The Star-Painting Genius - WoopRead</title>`,
`<h1>The Star-Painting Genius</h1>`.

Cover (13 `<img>` on the page, one cover):

```html
<img alt="Cover" … src="/_next/image?url=https%3A%2F%2Fimgcdn.woopread.com%2Fwp-content%2Fuploads%2F2026%2F06%2Fcover%2FFNoweePP8AA-1780422352.webp&w=1200&q=75">
```

Underlying CDN file:
`https://imgcdn.woopread.com/wp-content/uploads/2026/06/cover/FNoweePP8AA-1780422352.webp`.

**Chapter count vs. DOM.** The badge says `189 chapters`. The static DOM has
**91 chapter anchors, 90 unique**: 89 rows in the expanded group
`Chapters 101–189`, plus a "Read Now" link to chapter 1 and a "Latest Chapter"
link to chapter 189 (the 189 link duplicates its own row: 91 total, 90 unique).
The second group is collapsed and contributes **no anchors at all**:

```html
<div class="space-y-2.5">
  <div class="overflow-hidden rounded-lg border bg-background-tertiary border-primary/60">
    <button type="button" aria-expanded="true" …>
      <span class="min-w-0 flex-1 truncate font-semibold text-text">Chapters 101–189</span>
      <span …>89 chapters</span>
    </button>
    …
  <div class="overflow-hidden rounded-lg border bg-background-tertiary border-transparent">
    <button type="button" aria-expanded="false" …>
      <span class="min-w-0 flex-1 truncate font-semibold text-text">Chapters 1–100</span>
      <span …>100 chapters</span>
```

So a CSS-only scraper gets **89/189** chapters. Clicking the second accordion
would need JS; the complete list is nevertheless in the initial response, as
React Server Component flight data.

**Row markup** (89 identical wrappers):

```html
<a class="group block min-w-0 border-b border-border-dark py-2.5"
   href="/series/the-star-painting-genius/chapter-189-the-contract-2">
  <div class="truncate text-sm font-semibold group-hover:text-primary text-text">Chapter 189: The Contract (2)</div>
  <div class="mt-0.5 flex items-center gap-1.5 text-xs text-text-tertiary">… about 2 hours ago</div>
</a>
```

Useful selectors: list container `div.space-y-2.5`; row `a.group.block[href]`;
title `div.truncate.text-sm.font-semibold`; date `div.mt-0.5`. The outer
`<h2>` is `Chapters`; the sort toggle is a button whose label reads
`Newest First` and whose `aria-label` is `Sort chapters oldest first` (the
label describes the action, not the state).

**Order.** UI defaults to newest-first: visible rows run 189 → 101. The RSC
array is the opposite, ascending 1 → 189. Do not infer order from DOM position
when reading the payload.

**Chapter URL shape is slug-based, not number-based.** The route is

```
/series/<novelSlug>/<chapterSlug>
```

where `chapterSlug` *usually* starts with `chapter-<n>-…`, but five chapters
(16–20) have slugs without that prefix: `light-and-shadow`, `experience`,
`the-child-who-sees-light`, `preparing-for-the-competition`,
`happy-merchant`. Verified:

| URL | status | bytes |
|---|---|---|
| `…/the-star-painting-genius/light-and-shadow` | 200 | 280605 |
| `…/the-star-painting-genius/chapter-light-and-shadow` | 404 | 31639 |
| `…/the-star-painting-genius/chapter-16-light-and-shadow` | 404 | 31645 |

A downloader **must take the `href`/slug from the page**, never build
`chapter-<number>-<title>` itself.

**Full list without expanding the accordion.** The flight payload embeds the
whole array (this is the only place all 189 records appear):

```
44:["$","$L49",null,{"chapters":[{"id":"cmpwxmu3w68ac09o3df7jxuqe",
"title":"Chapter 1: The Shadow and the Swirl","number":1,
"slug":"chapter-1-the-shadow-and-the-swirl","groupId":null,
"groupNumber":null,"publishDate":"2026-06-02T17:49:38.921Z"}, …]}]
```

Regex extraction over the raw HTML yields **189/189** records with
`id`, `title`, `number`, `slug`, `publishDate`. No `__NEXT_DATA__`, no JSON
API, and no `/api/` string is present in the payload; the data is inline RSC.
There is no XHR endpoint and no "load more": the list is server-rendered in the
initial HTML (89 rows) and completed only by the flight array.

---

## C. Reader page

URL tested:
`https://woopread.com/series/the-star-painting-genius/chapter-1-the-shadow-and-the-swirl`
→ **200**, **356,746 bytes**, no redirect, no `Set-Cookie`, no login gate.
`<title>Chapter 1: The Shadow and the Swirl - The Star-Painting Genius</title>`.

**Content is text, not images.** This is decisive for the manga-downloader
pipeline:

```html
<div id="chapter-cmpwxmu3w68ac09o3df7jxuqe">
  <div class="space-y-4 [&amp;_.footnote-ref]:text-blue-400 …"
       style="font-family:var(--font-merriweather);font-size:16px;line-height:1.5;color:#E0E0E0;background-color:transparent">
    <div data-paragraph-index="0" class="mb-4 last:mb-0 transition-all duration-300 relative group/paragraph">
      … <p>TL: Ooga</p>
    </div>
    <div data-paragraph-index="1" …><p>I remember the first day a picture spoke to me.</p></div>
```

- 343 `div[data-paragraph-index]` blocks on chapter 1, each with `<p>` text.
- The chapter `<div id="chapter-<cuid>">` id changes per chapter (`cuid`); use
  `div[id^="chapter-"]` or `div.space-y-4` rather than the literal id.
- **`<img>` count is 4, all UI chrome**: the series cover (via
  `/_next/image?url=https%3A%2F%2Fimgcdn.woopread.com%2F…/cover/…`) plus
  Patreon, NovelUpdates and Discord logos from `/assets/images/…`.
- No `data-src`, no `data-original`, no `srcset` page images, no CSS
  background strip, no long-strip. The only CDN host is
  `imgcdn.woopread.com`, and it serves covers/avatars — not chapter pages.
- BAC render added exactly 2 images (comment author avatars under
  `imgcdn.woopread.com/wp-content/uploads/2026/10|11/profile/…`) and changed
  nothing in the chapter body (343 paragraphs both ways).

**No paywall / no member-only content observed.** The latest chapter,
`https://woopread.com/series/the-star-painting-genius/chapter-189-the-contract-2`
→ **200**, 263,347 bytes, 221 paragraphs, unauthenticated. Grep for
`premium|subscriber|member-only|login to read|sign in to read|coin|unlock`
returns nothing on the series page, chapter 1 or chapter 189; the only
"patron" hit is a Patreon donation link. So: **no login required, no chapter
paywall**.

**Navigation** (icon-only links, no text):

```html
<a aria-label="Next chapter" … href="/series/the-star-painting-genius/chapter-2-fragments-of-talent">
<a aria-label="Prev chapter" … href="/series/the-star-painting-genius/chapter-188-…">
```

Chapter 1 has only `Next chapter`; chapter 189 only `Prev chapter`. Selectors:
`a[aria-label="Next chapter"]`, `a[aria-label="Prev chapter"]`.

---

## D. Transport matrix

True direct required bypassing the shell-wide proxy env in WSL
(`http_proxy`/`https_proxy` were set to `127.0.0.1:10808`); direct probes used
`env -u http_proxy -u https_proxy -u HTTP_PROXY -u HTTPS_PROXY curl --noproxy "*"`.
Proxy probes used the default env (`http://127.0.0.1:10808`). BAC probes went
through `p22-render.py` only (never the BAC API directly).

| Page | Direct | Proxy :10808 | BAC render |
|---|---|---|---|
| `/` | 200, 489968 B | 200, 489968 B | not rendered |
| `/browse` | 200, 137728 B | not tested | not rendered |
| `/series/the-star-painting-genius` | 200, 261935 B | 200, 261935 B | ok, exit 0, 277272 B export |
| `/series/…/chapter-1-…` | 200, 356746 B | 200, 356746 B | ok, exit 0, 392448 B export |
| `/series/…/chapter-189-…` | 200, 263347 B | not tested | not rendered |

**All three transports work.** There is no Cloudflare interstitial on any
probe, and no UA gating (default `curl` User-Agent also returns 200 with the
same 261,935 bytes on the series page). Proxy and direct returns are byte-identical in size but differ in
sha256 (per-request/hydration content), e.g. home direct
`e1713b39a3e6cc77…` vs proxy `2e9b3eca9781a9aa…`; series direct
`c6efe26fba76b47d…` vs proxy `6a39b5b9c8f891bf…`. The DOM and chapter counts
are identical.

BAC adds nothing needed for this site: the series render still has 91 anchors
(the accordion is not auto-expanded), and the reader render only hydrates
comment avatars. Static GET is sufficient for every page that matters.

---

## E. Template comparison (the important part)

The other P22 sites were sampled from their own saved fixtures at the same
time. Concrete contrasts:

| Site | Stack marker | Series URL | Reader |
|---|---|---|---|
| **woopread.com** | Next.js App Router (`self.__next_f`, `vary: rsc`) | `/series/<slug>`; chapter `/series/<slug>/<chapterSlug>` | **text** `div[data-paragraph-index]`, 0 page images |
| s2read.com | Madara (`wp-manga` ×273, `wp-content` ×49) | Madara `/manga/…` | `class="wp-manga-chapter-img img-responsive lazyload-ordered effect-fade"` with `data-src` |
| procomic.net | Next.js (`self.__next_f` ×1) | Arabic `/ar/series`, `/ar/chapter/<slug>-<id>` | image pages |
| utoon.us | WordPress (`wp-content`, WP REST oembed) | `/en/<series>/<series>-chapter-N.html` | images with `data-src` |
| linkmanga.com | WordPress (`wp-sitemap.xml`), Cloudflare challenge "请稍候…" | Madara-ish | images |

**Shared with the other six:** only generic infrastructure — Cloudflare in
front, server-rendered HTML, slug-in-path routing. woopread shares Next.js
App Router with procomic.net, but procomic is an Arabic image manga site under
`/ar/…`, whereas woopread is an English prose site under `/series/…`; their
payload schema and reader markup have nothing in common.

**Genuinely unique:**

1. **No images in the reader at all.** Every existing grabber family and every
   `page_image` selector is image-oriented. woopread chapters are paragraphs.
2. **Chapter identity is an opaque slug.** `/series/<novel>/<slug>` where 5 of
   189 slugs omit the `chapter-<n>-` prefix; numeric URL construction 404s.
3. **Two-level accordion chapter list** where the static HTML only carries the
   newest group; the full list exists solely in the RSC flight array.
4. **Search** is `/search?q=<term>` and returns `a.block.group` cards; not a
   Madara `?s=` or MangaReader `/search?keyword=` form.

None of `madara`, `mangareader`, `mangathemesia`, `foolslide` can express this
site: no `wp-manga-chapter`, no `reading-content`, no `page_image`, no
`data-src`. A declarative profile alone cannot represent "chapter content is
text paragraphs" because the schema has no text field and the pipeline expects
images.

---

## F. LIVE-capable verdict

**Not LIVE-capable, and not profile-capable in the current architecture.**

1. **No downloadable image target.** `page_image` would match the 4 UI `<img>`
   tags (cover/logos) and nothing else. Downloading them would be wrong.
2. **Authorization is blocked by robots.** `https://woopread.com/robots.txt`
   → 200, 853 bytes, first rule `User-agent: *` / `Disallow: /` ("Block all
   crawlers for everything"), with additional blocks for downloaders
   (HTTrack, WebCopier, Offline Explorer, …). Per
   `docs/authorization-workflow.md`, live verification requires a controlled
   request with documented authorization; this site's own policy says no.
3. **The full chapter list is not declaratively reachable.** Default CSS gives
   89/189; the other 100 require clicking `aria-expanded="false"` or parsing
   `self.__next_f`.

Recommendation: record as **out of scope / BLOCKED for live verification**.
Do not register a profile; a fixture-verified entry would still have no content
to download.

## G. What would need bespoke Go code

If woopread support were ever wanted, a profile cannot do it:

1. **Text content kind.** New abstraction for prose chapters (paragraph
   extraction, HTML-to-text/EPUB/TXT output). The current `page_image` →
   CBZ path is inapplicable; even the CBZ writer assumes images.
2. **RSC flight parser.** Extract the `"chapters":[{…}]` array from
   `self.__next_f` (unescape `\"`, tolerant bracket scan), because the DOM
   omits 100 chapters. Alternatively drive a browser to click the accordion —
   heavier and unnecessary.
3. **Slug-based chapter URL builder.** `/series/<novel>/<chapterSlug>` from the
   payload's `slug`, with no `chapter-<n>` assumption; must tolerate slugs like
   `light-and-shadow`.
4. **Ordering/grouping.** Payload is ascending; UI is newest-first; groups are
   1–100 / 101–189 with `groupNumber:null` on every record, so grouping must be
   derived from `number`, not from the payload's group fields.
5. **Novel search** via `/search?q=` and `a.block.group[aria-label^="View details for "]`,
   plus `/browse?page=N` listing.

## H. Candidate declarative selectors (for the record only)

Even though the site is unusable for image download, these are the selectors a
profile would carry. They are listed to show exactly where the model breaks.

| Field | Candidate | Reality |
|---|---|---|
| `title` | `h1` | works |
| `chapter_list` | `div.space-y-2.5` | contains only the expanded group |
| `chapter_link` | `a.group.block[href^="/series/"]` | 89/189 rows |
| `page_image` | *(none)* | no content images exist |
| `search_item` | `a.block.group[href^="/series/"]` | works on `/search?q=` |
| `search_title` | `[aria-label^="View details for "]` (attribute) | title is in the aria-label, not an element |
| `search_path` | `/search?q={query}` | works; `?query=` is ignored |

## I. Artifacts and reproduction

- `fixtures/series-the-star-painting-genius.direct.html` — 261,935 B,
  sha256 `c6efe26fba76b47d0795701162350b7fb96951696b906a33957db705ad60f157`
- `fixtures/chapter-1-the-shadow-and-the-swirl.direct.html` — 356,746 B,
  sha256 `98b836911c5b4b52c794fcdd7fe81eac4b55368f48c5c38d99a1051d5dff0bff`
- `fixtures/chapter-16-light-and-shadow.direct.html` — 280,605 B,
  sha256 `0474d3ccea7e2a294a7d4f93e98e118e9271c3f9e373db8dc255131f1cc6e395`
- `fixtures/MANIFEST.md` — URL/mode/status/bytes/sha256, nothing stripped.
- `evidence.jsonl` — 20 probe objects in the protocol schema.
- `raw/` — full probe corpus: home direct/proxy, `/browse` 1–3, series
  direct/proxy/BAC, chapter 1 direct/proxy/BAC, chapter 16, chapter 189,
  search, `.headers` for each, plus `probe.py`/`classes.py` DOM checks.

Reproduce (direct):

```bash
env -u http_proxy -u https_proxy -u HTTP_PROXY -u HTTPS_PROXY \
  curl -sS --noproxy '*' -A 'Mozilla/5.0' \
  https://woopread.com/series/the-star-painting-genius -o series.html
```

BAC (only through the helper):

```bash
cd /mnt/h/PersonalComputerSoftware/Code/audits/manga-downloader-p22-20261202
python3 p22-render.py "https://woopread.com/series/the-star-painting-genius" \
  woopread-com/raw/series-bac.html
```

## J. Limitations

- Only one series (The Star-Painting Genius) was sampled in depth; the site
  lists novels exclusively on `/browse`, so the text-only conclusion is
  systematic, not per-series.
- The collapsed `Chapters 1–100` group was not clicked in a browser; the claim
  that it has no anchors is from the static HTML, and the claim that all 189
  records are in the payload is from regex extraction (189/189, numbers 1–189).
- No attempt was made to bypass robots.txt or any access control.
