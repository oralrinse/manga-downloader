# procomic.net — P22 site investigation

Investigator: p22-site-04 · Date: 2026-12-02 · Time-boxed, read-only.
Fixtures in `fixtures/`, machine-readable probes in `evidence.jsonl`.

> **Headline:** procomic is a two-host Next.js App Router site. The catalog
> (`procomic.net/ar/series/<slug>`) carries **no chapter list at all** — even
> after rendering. The real chapter list and the reader live on a **second host,
> `procomic.pro`**, whose chapter pages embed the image manifest as **React
> Server Component flight data**, not as `<img>` tags and not via any REST API.
> Images are served anonymously from `app.procomic.pro`; the `cdn2.procomic.pro`
> URLs also present in the payload are 403 to non-browser clients.

---

## 0. Correction to the P21 context

P21 reported "direct HTTP and proxy both hit `TLS handshake timeout`". **That did
not reproduce.** Both transports reach the origin now (see D). One trap explains
a false "direct" result on this machine:

```
http_proxy  = http://127.0.0.1:10808
https_proxy = http://127.0.0.1:10808
no_proxy    = localhost,127.0.0.1,::1,...
```

`curl` inherits those, so a bare `curl https://procomic.net/` is **not** direct —
it reported `remote_ip=127.0.0.1`. Every "direct" figure below was taken with
`--noproxy "*"` and confirmed by `remote_ip` being a Cloudflare edge address.

---

## A. Home / series discovery

| probe | mode | status | bytes | note |
|---|---|---|---|---|
| `https://procomic.net/` | direct | 301 | 3 | `location: /ar` |
| `https://procomic.net/ar` | direct | 200 | 600,753 | 67 × `href="/ar/series/..."` |

Root redirects to the Arabic locale and pins a cookie:

```
HTTP/1.1 301 Moved Permanently
Server: cloudflare
location: /ar
Set-Cookie: language=en; Path=/; Expires=...; Domain=.procomic.net; Secure; SameSite=lax
```

The static, unrendered `/ar` document is **already complete** for series
discovery — 67 distinct series links inside 600,753 bytes:

```
<a ... href="/ar/series/a-glimpse-into-jianghu-935">
<a ... href="/ar/series/rebirth-the-invincible-heavenly-emperor-934">
<a ... href="/ar/series/10000-fold-amplification-all-my-skills-are-forbidden-spells-933">
```

- Link pattern: **`/{locale}/series/{slug}-{numericId}`** (`ar` default, `en`
  available via `hreflang` alternates).
- No `/manga/`, no `/comic/`, no pagination query on the home page.
- Rendering is **not** needed for discovery. (P21's "364 KB, no `/series/`
  links" was most likely the pre-redirect root document or a different locale
  pick; `/ar` has them statically.)

---

## B. Series page — and where the chapter list actually is

**B.1 `procomic.net/ar/series/a-glimpse-into-jianghu-935` — 200, 63,344 bytes, 0 chapters.**

```
"/chapter"  → 0 occurrences
"api" (case-insensitive) → 0 occurrences
"xhr"/"axios"/"fetch(" → 0
```

There is **no chapter list, no AJAX endpoint and no `/api/` string** anywhere in
the document. All the document carries is aggregate metadata inside the
Next.js flight payload:

```
\"chaptersCount\":54 ... \"totalChapters\":54,\"latestChapterNumber\":\"26\",
\"latestChapterDate\":\"2026-12-01T08:02:22.561Z\",
\"readHref\":\"https://procomic.pro/ar/a-glimpse-into-jianghu-935\",
\"readIsExternal\":true,
\"originalSources\":[{\"publisher\":\"kuaikan\",\"sourceId\":\"27364\",\"url\":\"https://www.kuaikanmanhua.com/web/topic/27364\",\"title\":\"一目江湖\"}]
```

**B.2 BAC render of the same URL — 69,775 chars, still 0 chapter links.**

Rendered through the shared helper with `--wait-ms 25000 --settle-ms 10000`;
the DOM grew by ~9 KB of chrome (nav, reactions, ad slots) and **no chapter
list appeared**. So the list is not late-bound; it is simply not produced on
this host.

**B.3 The chapter list is server-rendered on `procomic.pro`.**

`readHref` gives the reader origin: `https://procomic.pro/ar/<slug>` (note: no
`/series/` segment on the reader host).

`https://procomic.pro/ar/a-glimpse-into-jianghu-935` → **200, 235,527 bytes**,
36 `/chapter` occurrences, **16 unique chapter links**, no JS required:

```
<a href="/ar/chapter/a-glimpse-into-jianghu-0-264120">
<a href="/ar/chapter/a-glimpse-into-jianghu-26-264234">
<a href="/ar/chapter/a-glimpse-into-jianghu-25-264236">
<a href="/ar/chapter/a-glimpse-into-jianghu-24-264240">
... down to /ar/chapter/a-glimpse-into-jianghu-12-264202
```

- Chapter URL shape: **`/{locale}/chapter/{seriesSlug}-{chapterNumber}-{chapterId}`**
- `chapterNumber` is the site's own numbering; `0` is the prologue
  (`a-glimpse-into-jianghu-0-264120`).
- Order in the document: newest → oldest (26, 25, 24, …, 12), prologue last.
- `en` variants are emitted alongside `ar` (36 total links = 16 ar + 16 en +
  4 nav), so **a locale prefix must be preserved** or the reader may bounce.

**B.4 The list is truncated — only 16 of 54.**

`totalChapters: 54` but only chapters 26→12 plus prologue are in the HTML. The
document mentions `loadMore` (×3) and `cursor` (×3), i.e. older chapters come
from a cursor-paginated call whose URL I did **not** capture (no `/api/`, no
`xhr`, and the browser network log is not visible through the render helper).
**This is the one unresolved unknown**: to reach all 54 chapters a bespoke
cursor walk is needed, or the reader's next-chapter links must be followed
backwards.

**B.5 What fills the list: RSC flight data, not a JSON API.**

The whole page is a Next.js App Router streaming document; the payload is
inline `self.__next_f.push([...])` with escaped JSON. There is **no endpoint to
call** — the "API" P21 hypothesised is the RSC stream itself:

```
<script>self.__next_f.push([1,"...\"chapterId\":264234,\"contentId\":935,..."])</script>
```

Chunk namespace confirms a custom app, not a CMS:
`/_next/static/chunks/app/(prochan-app)/layout-65124d3825e3f72b.js`.

---

## C. Reader page — image pattern

`https://procomic.pro/ar/chapter/a-glimpse-into-jianghu-26-264234` → **200,
110,072 bytes**, but:

```
"<img"     → 0
"data-src" → 0
"srcset"   → 0
```

The reader is a client component; images exist only as data in the flight
payload. Two parallel manifests are embedded:

**(a) `images[]` — `cdn2.procomic.pro`, 403 to us**

```
\"images\":[\"https://cdn2.procomic.pro/935/264234/1796103044164-943ixfvgc8.avif\",
            \"https://cdn2.procomic.pro/935/264234/1796103044166-f7eidedpnie.avif\",
            \"https://cdn2.procomic.pro/935/264234/1796103044168-vd97nm8f4w.avif\"],
 \"maps\":[],\"chapterId\":264234,\"contentId\":935,\"cdnPath\":\"cdn2\"
```

**(b) `appImages[]` — `app.procomic.pro`, works anonymously**

```
\"appImages\":[{\"mobile\":\"https://app.procomic.pro/chapters/935/264234/p1/1796103044164-943ixfvgc8-c2d32fcda2af-desktop.avif\",
                \"desktop\":\"https://app.procomic.pro/chapters/935/264234/p1/1796103044164-943ixfvgc8-c2d32fcda2af-desktop.avif\"}, ...]
```

Observed reality (chapter 26, 3 pages):

| URL | status | bytes | type |
|---|---|---|---|
| `cdn2.procomic.pro/935/264234/1796103044164-943ixfvgc8.avif` | **403** | 146 | text/html (nginx) |
| same, with `Referer: https://procomic.pro/` | **403** | 146 | text/html |
| same, via proxy 10808 | **403** | 146 | text/html |
| `app.procomic.pro/.../p1/...-c2d32fcda2af-desktop.avif` | **200** | 191,431 | image/avif |
| `.../p2/...-302f9aa0eb1c-desktop.avif` | **200** | 38,083 | image/avif |
| `.../p3/...-e9549ac53875-desktop.avif` | **200** | 87,526 | image/avif |
| `.../p1/<same base>-mobile.avif` | 404 | 146 | — |

**Winning pattern:**

```
https://app.procomic.pro/chapters/{contentId}/{chapterId}/p{pageNumber}/{baseName}-{contentHash}-desktop.avif
```

- Host: `app.procomic.pro` (not `cdn2`, not the page origin).
- `{contentId}` = series id (935); `{chapterId}` = chapter id (264234).
- `p{N}` = 1-based page ordinal — this is the only stable numbering; the file
  names themselves are `{epochMs}-{random}` and carry no order.
- No `Referer`, `Origin`, cookie or token required for `app.procomic.pro`.
- Format is **AVIF** in every case observed.
- Chapter 0 (`264120`) behaves identically: 3 images, same layout.

**Open question — 3 pages per chapter is suspiciously short for a manhua.**
Both chapter 26 and chapter 0 expose exactly 3 pages, and the series is flagged
`readIsExternal: true` with a `kuaikanmanhua` original source, so these are
most plausibly **free previews** of an externally hosted work rather than the
full chapter. The RSC payload says `"blocked":false,"context":"chapter"`, and
no paywall/lock flag is set, so nothing is technically preventing the 3 pages
from downloading — but a 3-page CBZ must not be mistaken for a complete
chapter. Verify against a non-external series before shipping.

Note also `latestChapterNumber: "26"` vs `totalChapters: 54`: numbering is not
dense, so chapter-number arithmetic (prev/next by ±1) cannot be used to walk
the series — use the chapter links.

---

## D. Transport matrix

| transport | root `/` | `/ar` | series (net) | reader (pro) | chapter page | image |
|---|---|---|---|---|---|---|
| direct (`--noproxy "*"`) | 301 | 200 · 600,753 B | 200 · 63,344 B | 200 · 235,527 B | 200 · 110,072 B | 200 · 191,431 B |
| proxy `127.0.0.1:10808` | 301 | works | works | works | not retried | **403** (same as direct) |
| BAC render | — | — | 200 · 69,775 chars, no chapters | — | — | — |

- **Direct HTTP works.** `remote_ip=104.21.45.19` (Cloudflare LAX edge), 2.45 s.
- **Proxy works too, and adds nothing** — the proxy `403` on the CDN is the
  CDN's own nginx rule, not a proxy failure.
- **BAC render is not needed and does not help** — it produced 6 KB more DOM
  and zero chapter rows.
- Env proxy vars make "direct" silently non-direct; always pass `--noproxy "*"`.
- No Cloudflare challenge, no captcha, no login wall encountered on any URL.

**Verdict: LIVE-capable over plain direct HTTP.** No browser required anywhere
in the read path.

---

## E. Template comparison — is this a known family?

**Not a manga CMS.** Concretely absent: `wp-content`, `laravel`, `livewire`,
`__NUXT__`, `drupal`, and any `Madara`-style `/manga/<slug>` + `#chapterlist`
convention. Present instead:

- Next.js **App Router** (`app/(prochan-app)/layout-*.js`, `main-app-*.js`,
  `self.__next_f.push`), Radix UI primitives, shadcn/Tailwind class soup
  (`inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md`).
- Custom two-host split: `procomic.net` = catalog/SEO, `procomic.pro` = reader,
  `app.procomic.*` = API/CDN. `readIsExternal` + `originalSources[].publisher`
  show it is an aggregator/licensing layer, not the publisher.

**Shared traits worth a family profile** (if other P22 sites are also Next.js):
`/{locale}/series/{slug}-{id}` → `/{locale}/chapter/{slug}-{num}-{id}`, RSC
flight payload as the data source, AVIF on a separate `app.*` host, latest-N
chapter list only, locale prefix mandatory.

**Genuinely unique here:**
1. The catalog page has **no** chapter list — a generic "series page → chapters"
   scraper returns zero rows and looks like a JS-only failure.
2. Cross-host handoff via `readHref` (`net` → `pro`), including a host rename in
   the path (`/ar/series/x` → `/ar/x`).
3. Two image manifests in one payload where the obvious one (`images[]`, `cdn2`)
   is **403** and the non-obvious one (`appImages[].desktop`) is the usable one.
4. 3-page previews + sparse chapter numbering.

---

## Declarative-profile sketch

```yaml
home:      https://procomic.net/            # 301 -> /ar
series:    https://procomic.net/{loc}/series/{slug}   # discovery only
reader:    https://procomic.pro/{loc}/{slug}          # chapter list HERE
chapter:   https://procomic.pro/{loc}/chapter/{slug}-{num}-{id}
links:
  series:   'a[href^="/ar/series/"]'
  chapters: 'a[href*="/chapter/"]'
payload:    'script:contains("__next_f")'   # escaped JSON, not DOM
images:     appImages[].desktop  >  images[]   # cdn2 is 403
image_url:  https://app.procomic.pro/chapters/{contentId}/{chapterId}/p{n}/{base}-{hash}-desktop.avif
format:     avif
auth:       none
```

## What would force bespoke Go code

1. **RSC payload parsing** — unescape `\"` inside `self.__next_f.push([...])`
   and JSON-decode; no CSS selector reaches the image list.
2. **Two-host, two-path routing** — resolve `readHref` from the net page, then
   re-slug the reader URL (`/ar/series/x` → `/ar/x`).
3. **Manifest choice** — must prefer `appImages[].desktop`; `images[]` yields
   403 and would look like a CDN ban.
4. **AVIF in CBZ** — Go stdlib has no AVIF decoder; either store `.avif` as-is
   (comic readers may not open it) or add a converter dependency.
5. **Chapter enumeration** — static list has 16/54; needs the cursor
   (`loadMore`/`cursor`) walk or reverse next-chapter traversal.
6. **Preview detection** — treat 3-page chapters as incomplete; needs a
   completeness check before a CBZ is declared valid.
