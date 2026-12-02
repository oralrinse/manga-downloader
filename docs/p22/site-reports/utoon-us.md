# utoon.us — P22 site investigation

Investigator: p22-site-06 · Date: 2026-12-02 · Time-boxed, read-only.
Fixtures in `fixtures/`, machine-readable probes in `evidence.jsonl`.

> **Headline:** utoon.us is **LIVE, unfenced and fully server-rendered**. The
> The earlier cheap-probe note that left it "UNREACHABLE / no series links" is a **redirect artifact**:
> the bare `https://utoon.us/` answers `301 → /en/ → www.utoon.us/en/`, and a
> probe that does not follow the chain parses an empty 301 body. The final
> `200` document already contains 20 series cards, 26 series links and — on a
> series page — the 10 newest chapter rows, with **no JS execution**.
> Older chapters come from a WordPress `admin-ajax.php` "load more" POST
> (10 rows/page, 16 pages for a 160-chapter series), not from rendering.
> Reader images are `data-src` lazyload URLs on `cdn.utoon.us`, duplicated once
> per page inside `<noscript>`. A native adapter already exists in the repo
> (`grabber/utoon.go`, registered as `utoon`, mode `http`) and matches the
> mechanism observed here.

---

## 0. Correction to the prior context

The earlier cheap probe recorded `{"url":"https://utoon.us/","count":0}` in
`docs/site-integration/raw/discover-home.jsonl`, and the site was parked as
UNREACHABLE. The two-hop redirect explains it:

```
GET https://utoon.us/        -> 301  server: cloudflare
                                    x-redirect-source: MU-Plugin-Standalone
                                    location: https://utoon.us/en/
GET https://utoon.us/en/     -> 301  x-redirect-by: WordPress
                                    location: https://www.utoon.us/en/
GET https://www.utoon.us/en/ -> 200  158,161 B (dynamic; drifts ±100 B)
```

No challenge page, no captcha, no login, no parked-domain interstitial. The
domain resolves to Cloudflare edge IPs and the origin answers plain HTTP.
(The *old* domain `utoon.net` **is** a hijacked/parked page — that is a
different domain and is correctly excluded by the repo's `Test()`.)

---

## A. Home / series discovery

| probe | mode | status | bytes | note |
|---|---|---|---|---|
| `https://utoon.us/` | direct | 301 | 0 | → `/en/`, CF edge 172.67.145.212, 0.99 s |
| `https://utoon.us/` | proxy | 301 | 0 | → `/en/`, remote_ip 127.0.0.1 |
| `https://utoon.us/en/` | direct | 301 | 0 | → `www.utoon.us/en/`, `x-redirect-by: WordPress` |
| `https://www.utoon.us/en/` | direct | 200 | 158,161–158,227 | 20 cards, 26 series hrefs |
| `https://www.utoon.us/en/` | proxy | 200 | 158,240 | same document |
| `https://www.utoon.us/en/` | BAC render | 200 | 157,947 chars | 20 cards — identical to static |
| `https://www.utoon.us/en/?s=baby+tyrant&lang=en` | direct | 200 | 146,838 | 1 series card + chapter rows |

**The homepage is static.** Cards live in `<div class="series-grid">` under the
`All Series` section, 20 per page:

```html
<div class="series-card">
  <a href="https://www.utoon.us/en/manga/<slug>.html" class="series-card-link">
    <div class="series-card-thumb" style="background-image: url('https://www.utoon.us/wp-content/uploads/read-<Title>.jpg'); height: 250px;">
      <div class="series-card-chapters"><i class="fas fa-book-open"></i> 64</div>
    </div>
    <div class="series-card-content"><h3 class="series-card-title">Title</h3></div>
  </a>
</div>
```

- Series link pattern: **`https://www.utoon.us/en/manga/<slug>.html`** — a
  trailing `.html`, *not* the Madara `/manga/<slug>/` convention.
- Counted in the raw 200 body: 20 × `class="series-card"`, 20 ×
  `series-card-link`, 26 × `/en/manga/` hrefs (the extra 6 are the header's
  random-series menu items).
- Cover image is a CSS `background-image`, not an `<img>` (a selector looking
  for `img` on a card returns nothing).
- Locales are path prefixes: `/en/`, `/fr/`, `/pt/`, `/es/`; the site
  redirects to the `en` tree by default.
- Search is a plain GET on the home URL with `s=` and a hidden `lang` field
  (`.hero-search-form form.search-form`). Results markup:
  `.search-series-results .series-grid .series-card` for series and
  `.search-chapter-results .chapters-list .chapter-item` for chapter hits
  (search returns *both* kinds; 1 series + 10 chapter rows for "baby tyrant").
- Home "Load More Series" is AJAX (`#load-more-series-grid`, no data-*
  attributes; page counter is JS-side), action `mangaverse_load_more` with
  `type=series_grid`. Page 2 returned 20 more cards, 18,322 B, `has_more:true`.
- A site-wide **latest-releases feed** (chapter + series URLs, no card parsing)
  is the same action with `type=home`; see the table in B.

**Render vs static:** the rendered homepage carries exactly the same catalog as
the static one (20 cards, 26 links, 0 chapter rows both ways); only chrome
differs.

---

## B. Series page

`https://www.utoon.us/en/manga/a-fortune-telling-princess.html` — 160 chapters.

| mode | status | bytes | `.chapter-item` |
|---|---|---|---|
| direct | 200 | 154,006 | **10** |
| proxy | 200 | 154,055 | 10 |
| BAC render (20 s wait, 8 s settle) | 200 | 153,664 chars | **10** |

`154,006` direct vs `154,055` proxy: the delta is per-request nonce/counter
noise, not content. Render matches static exactly → **the first page of the
chapter list is server-rendered and present at DOMContentLoaded**.

- Title: `h1.series-title` → `A Fortune-Telling Princess`
- Cover: `img` inside `.series-header-thumbnail` →
  `https://www.utoon.us/wp-content/uploads/read-A-Fortune-Telling-Princess.jpg`
- Declared count: `.series-chapter-count` → `160 Chapters`
- List container: `div.chapter-list-wrapper > div.chapters-list[data-category="101"]`
- Row markup (verbatim):

```html
<article id="post-41167" class="chapter-item post-41167 post type-post status-publish format-standard hentry category-a-fortune-telling-princess">
  <a href="https://www.utoon.us/en/a-fortune-telling-princess/a-fortune-telling-princess-chapter-159.html" class="chapter-link">
    <div class="chapter-info">
      <h3 class="chapter-title">A Fortune-Telling Princess , Chapter 159</h3>
    </div>
  </a>
</article>
```

- Chapter URL shape: **`https://www.utoon.us/en/<series-slug>/<series-slug>-chapter-<N>.html`**
  — note there is **no `/manga/` segment** on chapter URLs (only series pages
  carry it), and again the `.html` suffix.
- Numbering starts at **0** (prologue): `/…-chapter-0.html` returns 200 with
  8 images, and `nav-previous` on chapter 1 points at it.
- Default order is **newest first** (`Chapter 159 → 150`). The order widget is
  `.series-chapter-order` with `<span class="sort-trigger active" data-sort="desc">Newest First</span>`
  and a sibling `data-sort="asc"` trigger; AJAX `order=asc&page=1` returns
  chapters 0, 1, 2 … (verified).
- More rows: `<button id="load-more-series" class="load-more-button" data-category="101" data-total="160">Load More Chapters</button>`
  inside `.load-more-container`.

### The AJAX endpoint behind "Load More"

Inline config, printed on every series page:

```html
<script id="mangaverse-load-more-js-extra">
var mangaverse_ajax = {"ajax_url":"https://www.utoon.us/wp-admin/admin-ajax.php","nonce":"a4efc55700","current_lang":"en","i18n":{…}};
</script>
```

Driver: `wp-content/themes/mangaverse/assets/js/load-more.js?ver=1.3.2`.

Request (POST, form-encoded, **no cookie, no referer needed** — verified with
bare `curl`):

```
action=mangaverse_load_more
nonce=a4efc55700
page=2
type=series
category_id=101
order=desc
lang=en
```

Response shape:

```json
{"success":true,"data":{"html":"<article class=\"chapter-item\">…</article>…","has_more":true}}
```

Pagination boundaries for this 160-chapter series (10 rows/page):

| page | bytes | rows | has_more |
|---|---|---|---|
| 2 | 6,201 | 10 (ch 149→140) | true |
| 15 | 6,181 | 10 | true |
| 16 | 6,162 | 10 | **false** |
| 17 | 52 | 0 | false (`{"success":true,"data":{"html":"","has_more":false}}`) |

So 16 × 10 = 160 chapters exactly, and the walk terminates on `has_more`
(or an empty `html`). One action name, four `type` values, all verified live:

| `type` | extra params | rows returned | row markup |
|---|---|---|---|
| `series` | `category_id`, `order` | 10 chapter rows | `article.chapter-item > a.chapter-link` |
| `series_grid` | — | 20 series cards | `div.series-card > a.series-card-link` |
| `search` | `search_query` | 10 chapter rows | same as `series` |
| `home` | — | 9,785 B of `article.entry-archive` | `.manga-chapter-number`, `h2.entry-title a[rel=bookmark]` → chapter URL, `.archive-series a` → series URL |

`type=home` is effectively a **site-wide latest-releases feed** (chapter URL +
series URL per row, no cover parsing needed) — the cheapest discovery endpoint
on the site.

**Trap for a generic scraper:** the series page alone yields **10 of 160**
chapters. A grabber that only reads the HTML and never follows the POST
silently truncates the series to its 10 newest chapters.

**Render vs static:** rendering buys nothing — the AJAX list is an HTTP POST,
not client-side rendering.

---

## C. Reader page

`https://www.utoon.us/en/a-fortune-telling-princess/a-fortune-telling-princess-chapter-159.html`
— 200, 153,691 B, 10 pages.

```html
<figure class="wp-block-image">
  <img class="lazyload" decoding="async"
       src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"
       data-src="https://cdn.utoon.us/cdn/ReadEn/A%20Fortune-Telling%20Princess%20/Chapter%20159/001.webp"
       alt="Read A Fortune-Telling Princess  Manga Online" width="700" height="auto" loading="lazy">
  <noscript><img decoding="async" src="https://cdn.utoon.us/cdn/ReadEn/A%20Fortune-Telling%20Princess%20/Chapter%20159/001.webp" …></noscript>
</figure>
```

- Container: `.entry-content figure.wp-block-image`.
- Image attribute: **`data-src`** — `src` is a 1×1 base64 GIF placeholder.
- Lazy mechanism: **lazysizes** (`window.lazySizesConfig.loadMode = 1`,
  viewport mode). After a BAC render with 8 s settle the `src` was **still the
  GIF** and `data-src` unchanged — nothing hydrates without scroll. Any
  scraper must read `data-src` (or the `<noscript>` copy); reading
  `img[src]` yields the placeholder.
- Each page is emitted **twice** (lazyload `<img>` + `<noscript><img>`):
  chapter 159 has 21 `<img>` tags for 10 real pages, chapter 1 has 59 for 29.
  Deduplicate by URL.
- CDN: **`cdn.utoon.us`**, shape
  `/cdn/ReadEn/<Series Name, spaces preserved, trailing space>/Chapter <N>/<NNN>.<ext>`
  (page numbers zero-padded to 3). Example:
  `https://cdn.utoon.us/cdn/ReadEn/A%20Fortune-Telling%20Princess%20/Chapter%20159/001.webp`
  → 200, 1,385,960 B, `image/webp`.
- Extension is **per chapter, not per site**: ch159 is all `.webp`; ch1 is all
  `.jpeg` (29 pages, `001.jpeg` = 354,828 B); ch0 `.jpeg`. Never hardcode it.
- No hotlink protection: 200 with and without `Referer`, direct and via proxy.
- No per-page pagination — one chapter URL is one long strip of all images.
- Navigation: `nav.navigation.post-navigation.manga-chapter-navigation` with
  `div.nav-previous > a.mv-chapter-nav-btn.prev-btn[rel=prev]` and
  `div.nav-next > a…next-btn`; on the last chapter `div.nav-next` carries
  class `disabled` and no `href`.
- `body` class includes `mds-content-protection-active` — right-click/Ctrl-C
  JS blocking only; it does not alter the HTML or the image URLs.

---

## D. Transport matrix

| transport | `/` | `/en/` | home `www/en` | series | reader | `cdn.utoon.us` image | admin-ajax POST |
|---|---|---|---|---|---|---|---|
| direct (`--noproxy "*"`) | 301 | 301 | 200 · 158,161 B | 200 · 154,006 B | 200 · 153,691 B | 200 · 1,385,960 B | 200 · 6,201 B |
| proxy `127.0.0.1:10808` | 301 | 301 | 200 · 158,240 B | 200 · 154,055 B | (same doc) | 200 | 200 |
| BAC render | — | — | 200 · 157,947 chars | 200 · 153,664 chars, 10 rows | 200 · 153,324 chars | (not fetched by page) | — |

- **Direct HTTP works everywhere**, confirmed by `remote_ip` being a Cloudflare
  edge address (172.67.145.212 / 104.21.28.101), ~1–3.6 s.
- **Proxy works and adds nothing**; always pass `--noproxy "*"`, because the
  shell has `http_proxy`/`https_proxy` exported and a "direct" curl otherwise
  reports `remote_ip=127.0.0.1`.
- TLS: Google Trust Services WE1, `CN=utoon.us`, valid 2026-10-16 →
  2027-01-14, TLSv1.3 / TLS_AES_256_GCM_SHA384.
- `cf-cache-status: DYNAMIC`; the homepage body size drifts a few dozen bytes
  between requests (rotating nonce/per-request markers). Do not use byte
  equality as a diff check.
- No Cloudflare challenge, captcha, login, or paywall on any URL in this
  investigation.

**Verdict: LIVE-capable over plain direct HTTP. No browser required anywhere
in the read path.**

---

## E. Template comparison — is this a known family?

**WordPress, but not one of the four families the repo's declarative profile
system supports** (`madara`, `mangareader`, `mangathemesia`, `foolslide`).

Evidence for the platform:

- `wp-content/themes/mangaverse` (custom theme), plugins
  `manga-drive-sync`, `multilingual-manga-pie`, `manga-speed-loader`.
- `Link: <https://www.utoon.us/en/wp-json/>; rel="https://api.w.org/"`,
  `x-redirect-by: WordPress`, `admin-ajax.php` nonce/action protocol.
- Language plugin with four path prefixes (`/en/`, `/fr/`, `/pt/`, `/es/`).

What it shares with the rest of the P22 batch / known families:

- WordPress + Cloudflare + `admin-ajax.php` pagination is the same substrate
  as most Madara installs, and the AJAX response is an HTML fragment keyed on
  a per-page nonce — a very common WP pattern.
- Static SSR chapter list (first page) + HTML pagination: like
  mangathemesia/mangareader sites, but *unlike* `procomic.net` (Next.js RSC,
  no chapter list on the catalog host, no `<img>` in the reader at all).
- Reader with `<img>` tags and a separate CDN host — closer to the
  mangathemesia/madara reader than procomic's flight-payload manifests.

What is genuinely unique here:

1. **`.html` suffix on both series and chapter URLs**, and chapter URLs live
   at `/<locale>/<slug>/<slug>-chapter-<N>.html` with **no `/manga/` segment**
   (series pages are `/en/manga/<slug>.html`). A generic `/manga/` heuristic
   finds the series but misses every chapter.
2. **`mangaverse_load_more` nonce AJAX** is the *only* way to enumerate
   chapters past the newest 10 — a selectors-only profile silently truncates.
3. **`data-src` + base64 GIF placeholder + `<noscript>` duplicate** in the
   reader, with lazysizes that never hydrates in a headless snapshot.
4. **Chapter 0 prologue** and per-chapter image extension changes
   (`.webp` vs `.jpeg` within one series).
5. Cover images can come from a sister domain (`www.manganex.com`) on
   AJAX-loaded cards, so cover-host assumptions break.

### Could a declarative profile cover it?

**Not with schema v1 as it stands.** `profile/profile.go` fixes the family to
one of `madara | mangareader | mangathemesia | foolslide`, and a profile may
only override CSS selectors, a relative search path, and limits — there is no
field for an AJAX endpoint, an action name, a nonce selector, a page
parameter, or an HTML-fragment response. Two real blockers (plus one
non-blocker):

- **Family**: `mangaverse` is not a family, so `Validate()` rejects it.
- **Pagination**: `Limits.MaxPages` bounds an *HTML* page walk; the chapter
  list needs a POST loop with `has_more`.
- **Reader: not a blocker.** `getPlainHTMLImageURLFromPage` already falls back
  to `data-src` when `src` is a `data:` URI (`grabber/plainhtml.go:823-826`),
  and `buildUtoonPages` deduplicates the lazyload/noscript pair.

Viable routes, in order of cost:

- **(a) Keep the native adapter.** `grabber/utoon.go` (215 lines) already
  scrapes the nonce, walks `mangaverse_load_more` until `has_more` is false,
  dedupes by href, and builds pages from `data-src`; it is registered in
  `grabber/registry.go:126-128` as `{ID:"utoon", Mode:"http"}` and its
  `Test()` explicitly rejects the hijacked `utoon.net`. This investigation
  independently reconfirmed every step of that walk (16 pages / 160 rows,
  terminating empty page 17).
- **(b) Add a `mangaverse` family** to the generic adapters — it would cover
  utoon.us and the other MagVerse-theme clones (the theme is used by several
  reset-scans successors). That is a code change to `profile/` + a new
  generic grabber, not a data-only profile.
- **(c) Schema extension**, if the goal is data-only: a `load_more` block such
  as `{endpoint, action, page_param, extra_params, nonce_selector,
  nonce_var, items_path:"data.html", has_more_path:"data.has_more"}` would
  express utoon's pagination without new code — but that is a v2 schema plus
  a generic executor, not a profile-file-only fix.

For this batch the honest classification is: **native adapter (already
present) > new family > v2 schema**. Nothing about utoon.us requires a
browser.

---

## Reproduce

```bash
# 1. redirect chain (always --noproxy for direct)
curl.exe -sS --noproxy '*' -D - -o /dev/null https://utoon.us/
curl.exe -sS --noproxy '*' -D - -o /dev/null https://utoon.us/en/

# 2. series page (10 rows) and the AJAX walk (16 pages × 10)
curl.exe -sS --noproxy '*' https://www.utoon.us/en/manga/a-fortune-telling-princess.html
curl.exe -sS --noproxy '*' -X POST https://www.utoon.us/wp-admin/admin-ajax.php \
  --data 'action=mangaverse_load_more&nonce=<from page>&page=2&type=series&category_id=101&order=desc&lang=en'

# 3. reader (real URLs are in data-src)
curl.exe -sS --noproxy '*' https://www.utoon.us/en/a-fortune-telling-princess/a-fortune-telling-princess-chapter-159.html

# 4. render only for parity checks
cd /mnt/h/PersonalComputerSoftware/Code/audits/manga-downloader-p22-20261202
python3 p22-render.py 'https://www.utoon.us/en/manga/a-fortune-telling-princess.html' out.html
```
