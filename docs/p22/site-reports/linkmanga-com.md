# linkmanga.com — P22 site investigation

- Investigator: `p22-site-03`, 2026-12-02 (Asia/Shanghai), read-only.
- Site: **https://linkmanga.com** — WordPress **7.1.5** + **Madara** theme (`themes/linkmanga`, ver 7.1.5),
  plugin `madara-core` (script ver 1.6.3), Yoast SEO sitemaps, LiteSpeed, `wp-manga-chapter-report`.
- **Verdict up front: BLOCKED for every HTML page except the home page.** The home page is 200 and
  static. Every other HTML URL — series, reader, listing, genre, search, feed, AMP, `?p=<id>`,
  `robots.txt`, `sitemap.xml` — returns **HTTP 403 with a Cloudflare managed challenge**
  (`cf-mitigated: challenge`), on direct HTTP, on the proxy, and in BAC. No chapter list and no
  reader page could be obtained live. The Madara template was therefore documented from Wayback
  raw captures (labelled **archived, not live** everywhere below) and every image URL taken from
  them was re-fetched live to confirm the storage host is real and unprotected.
- The one genuinely live content endpoint is `POST /wp-admin/admin-ajax.php`
  `action=manga_get_reading_nav` (no auth, no nonce, **no Cloudflare**), which returns the chapter
  slug list for a numeric manga post id as an HTML `<select>`.

Evidence: `evidence.jsonl` (48 probes), `fixtures/` (21 verbatim documents + `MANIFEST.md`).

---

## A. Home / series discovery

**Reachable:** `https://linkmanga.com/` → **200, 115428 bytes** on both direct HTTP and the proxy
(byte-identical), 117123 bytes after BAC render. Title `Linkmanga | read manga online free`.
No challenge, no JS gate. It is the *only* page in the whole site that answers 200 with HTML.

Static HTML contains the series links — 30 of them — so no rendering is needed for discovery:

```html
<div class="page-item-detail manga">
    <div id="manga-item-9774" class="item-thumb  c-image-hover" data-post-id="9774">
    </div>
    <div class="item-summary">
        <div class="post-title font-title">
            <h3 class="h5">
                <a href="https://linkmanga.com/manga/bokujou-ol/" data-wpel-link="internal">Bokujou OL</a>
```

- 30 × `div.page-item-detail.manga`, each with `data-post-id` (**the numeric manga post id**, present
  30/30). 37 `/manga/` hrefs total.
- Series link pattern: **`/manga/<slug>/`** (no locale prefix, no `/series/`, no `/comic/`).
- The `div.item-thumb` is **empty — no cover `<img>` at all** — and `div.list-chapter` is empty too,
  in the static body *and* in the BAC-rendered DOM (0 `data-src`, 0 `lazyload`, only three `cover-`
  string matches site-wide). The home page therefore yields titles + slugs + post ids only. That is
  a theme bug/feature, not lazy loading: there is nothing to wait for.
- Chapter link patterns seen across the site: `/manga/<slug>/ch-<n>/`,
  `/manga/<slug>/vol-<NN>/ch-<n>/`, and non-integer variants `ch-029-5`, `ch-106-5`, `ch-004_1`,
  `ch-065-2_1`.
- Everything that would extend discovery is behind the challenge: `/manga/` 403 (5582 B),
  `/page/2/` 403, `/?s=one&post_type=wp-manga` 403 (5690 B), `/manga-genre/action/` 403 (5642 B),
  `/robots.txt` 403 (5615 B), `/sitemap.xml` and `/sitemap_index.xml` 403, `www.` host 403.

**Enumeration, live:** Yoast's `/wp-sitemap.xml` is CF-exempt and lists **476 229 chapter URLs**
(page 1 is `/wp-sitemap.xml`, then `/wp-sitemap2.xml` up to `/wp-sitemap477.xml`; exactly 1000 `<loc>` per page, page 477 has 229; pages ≥478 return a
615-byte empty `<urlset>` with HTTP 200 — so the end must be found by probing, not by reading an
index). It has **zero series-root URLs** and **zero image entries** despite declaring the image
namespace, 1000 `<lastmod>`, no `<changefreq>`:

```
<urlset xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
        xmlns:image="http://www.google.com/schemas/sitemap-image/1.1" ...>
<loc>https://linkmanga.com/manga/online-game-nakama-to-sashi-off-shitara-shokuba-no-onijoushi-ga-kita/vol-02/ch-029-5/</loc>
```

18 pages sampled → 17 980 unique chapter URLs over **333 unique series slugs**; chapter slug shapes
`ch-N` 10947, `vol-N/ch-N` 5416, `ch-N-N` 786, `vol-N/ch-N-N` 711, `ch-N_N` 87, `vol-N/ch-N_N` 24,
`ch-N-N_N` 7, `vol-N/ch-N-N_N` 2. So chapters are enumerable live, series pages are not.

## B. Series page

Live: `https://linkmanga.com/manga/a-wizards-restaurant/` → **403, 5687 bytes**,
`cf-mitigated: challenge`, `server: cloudflare`, body `<title>Just a moment...</title>`;
`fixtures/series-direct-403.html`. BAC render of the same URL → 44643 bytes, `<title>请稍候…</title>`
(CF interstitial in Chinese: "linkmanga.com 正在进行安全验证 … 验证成功。正在等待 linkmanga.com 响应"),
**0 chapter rows**; `fixtures/bac-series-a-wizards-restaurant.html`. `?p=3746`,
`?post_type=wp-manga&p=3746`, `/embed/`, `?style=paged`, `/amp/`, `/feed/` all 403.
Two attempts each (direct, proxy, BAC); no bypass attempted, per protocol.

Archived template (`fixtures/archived-series-a-wizards-restaurant.html`, 141487 B,
Wayback `id_` 20261028100029):

| element | selector / markup |
|---|---|
| title | `div.post-title h1` — `A Wizard's Restaurant` |
| cover | `div.summary_image img` → `https://linkmanga.com/wp-content/uploads/images/cover-3746.jpg` (live 200, 39353 B) |
| chapter wrapper | `div.listing-chapters_wrap.show-more` |
| chapter list | `ul.main.version-chap` |
| row | `li.wp-manga-chapter` (157 rows; first row has class `"wp-manga-chapter  "` with trailing spaces) |
| link | `li.wp-manga-chapter > a[href="https://linkmanga.com/manga/a-wizards-restaurant/ch-156/"]`, text `chapter 156` |
| volume | none on this series — 0 `span.vol` in 157 rows; volume prefixes appear only in the URL of other series (`vol-02/ch-029-5`) |
| date/badge | `span.chapter-release-date > span.c-new-tag img[title="6 hours ago"]` |
| status | `div.post-status` → `OnGoing` |
| pagination | **none** — 157 chapters on one page, no `?paged=`, no `/page/`, no "load more" |
| AJAX holder | **none** — no `#manga-chapters-holder`, no `data-id=` on the list |

So the archived series page renders its full chapter list server-side, newest-first
(ch-156 → ch-000), which is the standard Madara `version-chap` behaviour.

**The live chapter list does exist, but only as an admin-ajax fragment**, and it is not the same
shape as the series page (no titles, no dates, no volumes — slugs only):

```
POST https://linkmanga.com/wp-admin/admin-ajax.php      Content-Type: application/x-www-form-urlencoded
action=manga_get_reading_nav&manga=3746&chapter=ch-156&volume_id=0&style=paged&type=manga
→ 200, 34269 bytes, text/html
```

```html
<div class="c-selectpicker selectpicker_chapter" for="volume-id-0">
  <select class="selectpicker single-chapter-select" >
    <option class="short " data-limit="40" value="ch-158"
            data-redirect="https://linkmanga.com/manga/a-wizards-restaurant/ch-158/?style=paged"
            data-navigation="" > Ch.158 </option>
    ... 159 options, newest→oldest ...
    <option ... value="ch-156" ... selected='selected'> Ch.156 </option>
    ... last three: ch-002, ch-001, ch-000
```

- **159 options** on 2026-12-02 vs 157 rows in the 2026-10-28 capture → the series is still
  updating (ch-157, ch-158 are new). Correct, fresh, complete chapter slug list.
- Param rules measured: `manga` must be the **numeric post id** (a slug returns a 4-byte whitespace
  body); `chapter` is required but **not validated** (a chapter post id works and returns the same
  159 options); `manga=<chapter post id>` returns whitespace; missing `chapter` → `{"success":false}`.
- `action=manga_get_chapters` (the usual Madara AJAX chapter endpoint) is **not registered for
  logged-out users**: `POST action=manga_get_chapters&manga=3746` → **400, body is the single byte
  `0`**. Same for `madara_get_chapters`, `wp-manga-get-chapters`, `manga_chapters`.
- `action=wp_manga_archive_loadmore` → 400 `0`; `action=madara_load_more` → 200 **empty body**;
  there is no `#navigation-ajax` element anywhere on this theme's pages.
- `action=wp-manga-search-manga&title=wizard` → 200, 1204 B,
  `{"success":true,"data":[{"title":"Sword &amp; Wizards (Novel)","url":"https://linkmanga.com/manga/sword-wizards-novel/","type":"manga"}, …]}`
  — 9 hits, **no post id**, so search cannot bootstrap the numeric id needed above.

Canonical trap: the archived series page declares
`<link rel="canonical" href="https://linkmanga.com/manga/imawa-no-kuni-no-alice/">` (and `og:url`
the same) while the live reading-nav redirects point at `/manga/a-wizards-restaurant/…`. The Yoast
canonical is stale/aliased to a different slug — do not trust it as the series key; the working slug
is the one in the URLs and in `data-redirect`.

## C. Reader page

Live: `https://linkmanga.com/manga/a-wizards-restaurant/ch-156/` → **403, 5708 bytes**
(`fixtures/reader-direct-403.html`); proxy identical; BAC on `manga/senpai-is-mine/ch-242/` →
44646 bytes of the same 请稍候 interstitial, 0 chapter links, 1 image
(`fixtures/bac-chapter-senpai-is-mine-ch-242.html`). BLOCKED.

Archived reader (`fixtures/archived-chapter-ch-156.html`, 210901 B, Wayback `id_` 20261028100029):

```html
<div class="c-page-content style-1 reading-content-wrap chapter-type-manga"
     data-site-url="https://linkmanga.com/">
  <h1 id="chapter-heading">A Wizard's Restaurant - chapter 156</h1>
  <div class="reading-content">
    <input type="hidden" id="wp-manga-current-chap" data-id="387462" value="ch-156"/>
    <div class="page-break no-gaps">
      <img id="image-0" src="
            https://linkmanga.com/wp-content/uploads/WP-manga/data/manga_6a9128564c018/ch-156/e001.jpg"
           class="wp-manga-chapter-img">
    </div>
    ... 106 of these ...
```

- Container: `div.reading-content`; images: **`img.wp-manga-chapter-img`**, ids `image-0`…`image-105`.
- Attribute actually used: **`src`**, and 106/106 of them start with whitespace **inside the
  attribute value** (a newline plus tabs). Any `src="https://` regex misses every image; trim after
  `src=`.
- No `data-src`, no `data-original`, no `srcset`, no CSS background, no lazy-load JS: all 106 image
  URLs are in the initial HTML. 106 `div.page-break.no-gaps` wrappers = **long-strip reader, one
  image per row**, so DOM order is the page order.
- Navigation: `div#manga-reading-nav-head` / `#manga-reading-nav-foot`
  (`data-position`, `data-chapter="ch-156"`, `data-id="3746"`), each containing the same
  `div.chapters_selectbox_holder[data-manga="3746"][data-chapter="ch-156"][data-vol="0"][data-type="manga"][data-style="list"]`
  — those data attributes are exactly the admin-ajax params. Older chapter:
  `div.nav-previous > a.btn.prev_page[href=.../ch-155/]`. Newer chapter lives in `div.nav-next > a`;
  on this page (ch-156 is the newest) it is
  `<a href="https://linkmanga.com/manga/a-wizards-restaurant/" class="btn back">Manga Info</a>`,
  i.e. "next" degrades to the series page at the end of the list — do not treat it as a chapter URL.
  `select.host-select` has a single option `value="local"` = `Server 1` (no mirror/CDN choice).
- Image URL shape: `https://linkmanga.com/wp-content/uploads/WP-manga/data/manga_<13-hex>/ch-<n>/<letter><NNN>.jpg`
  - host is **the site itself** (no image CDN), path is static and **not** behind Cloudflare.
  - `manga_6a9128564c018` is stable per series (same for ch-155 and ch-156) and **cannot be derived**
    from the post id or slug (sha/md5/sha256 combinations all tested, no match).
  - the filename prefix letter is **arbitrary per chapter**: ch-156 = `e001.jpg … e105.jpg` plus a
    final `e135.jpg` (numeric gap, 106 files); ch-155 = `j001.jpg … j114.jpg`. Zero-padded to three
    digits. → filenames can never be generated; page order must come from DOM order, not numeric sort.

Live verification that the storage host works (direct HTTP, no challenge):
`…/manga_6a9128564c018/ch-156/e001.jpg` → **200, 140931 B, image/jpeg 690×1332**
(`fixtures/reader-image-ch-156-e001.jpg`); also e002 96357, e050 85028, e100 182955, e105 135099,
and the last page of that chapter, `e135.jpg` → 200, 206523 B. The *other* chapter's names work
too: `.../ch-155/j114.jpg` → 200, 149864 B — so the prefix letters are real, per-chapter, and
both chapters' pages are served from the same unprotected host.
`e106.jpg`/`e107.jpg` → **301 to `https://linkmanga.com/`** (out-of-range page numbers redirect to
the homepage, they do not 404 — treat a 301 as "no more pages"). Directory listing
`…/ch-156/` → 403 with a 1140-byte Apache body (a *real* 403, not the CF interstitial).
`cover-3746.jpg` → 200, 39353 B.

## D. Transport matrix

Measured twice, reproducible. Direct and proxy produce **byte-identical** bodies for every URL —
the proxy changes nothing here; it is neither a bypass nor a degradation.

| target | direct HTTP | proxy `http://127.0.0.1:10808` | BAC render |
|---|---|---|---|
| `/` home | **200, 115428** | 200, 115428 (identical) | 200, 117123 (30 cards, no challenge) |
| `/manga/a-wizards-restaurant/` | 403, 5687 CF challenge | 403, 5687 (identical) | 44643 B 请稍候 interstitial, 0 rows |
| `/manga/a-wizards-restaurant/ch-156/` | 403, 5708 CF challenge | 403, 5708 (identical) | 44646 B 请稍候 (other chapter), 0 links |
| `/wp-sitemap.xml` | **200, 140069** | 200 | — |
| admin-ajax `manga_get_reading_nav` | **200, 34269** | 200, 33945 (same endpoint, same 159 options) | — |
| `…/ch-156/e001.jpg` | **200, 140931 jpeg** | 200, 140931 | — |
| chapter storage dir listing | 403, 1140 (Apache) | — | — |

**Which one works: direct HTTP** — for the home page, the sitemap, admin-ajax and the image host.
The proxy adds nothing (identical bytes, identical 403s). BAC does not solve the challenge: with
`--wait-ms 40000 --settle-ms 10000` it still lands on `请稍候…` / `Just a moment...`, so rendering is
useless for series and reader pages. Raw challenge headers: `fixtures/cf-challenge-headers.txt` —
`cf-mitigated: challenge`, `server: cloudflare`, CSP `script-src 'nonce-…' https://challenges.cloudflare.com`,
`accept-ch`/`critical-ch` client-hint lists, `cf-ray: …-LHR`, `server-timing: chlray`.

## E. Template comparison — what is shared, what is unique

Shared with the generic **Madara** baseline (i.e. anything else in the P22 set that runs Madara):
`/manga/<slug>/` series URLs and `/manga/<slug>/ch-<n>/` reader URLs; `div.post-title h1` title;
`div.summary_image img` cover at `/wp-content/uploads/images/cover-<id>.jpg`;
`ul.main.version-chap > li.wp-manga-chapter > a` chapter rows, newest-first, server-rendered;
`div.reading-content > img.wp-manga-chapter-img` with plain `src`, long-strip `div.page-break`;
`#manga-reading-nav-head/-foot` with `data-chapter`/`data-id` and a `single-chapter-select`;
`var manga = {ajax_url, home_url, manga_paged_var, manga_id, chapter_slug}`; Yoast
`/wp-sitemap*.xml`; `/wp-json/` with `wp/v2` but no manga routes (`wp-manga` type is 401
`rest_cannot_read_type`); admin-ajax `wp-manga-search-manga` returning `{title,url,type}` without ids.

Genuinely unique / surprising here:
1. **Cloudflare managed challenge on every HTML page except `/`** — including series, reader,
   sitemap-adjacent pages, `robots.txt`, and even `?p=<id>` permalinks. Home is exempt, images and
   `/wp-sitemap*.xml` and `admin-ajax.php` are exempt. This is the single fact that decides the site.
2. **The home page ships empty `div.item-thumb` and empty `div.list-chapter`** — covers and latest
   chapters are simply not emitted, so rendering gains nothing; titles/slugs/`data-post-id` are all
   you get.
3. **`manga_get_chapters` is not registered for guests (400, body `0`)** while
   **`manga_get_reading_nav` is**, and the latter returns the full chapter list as an HTML
   `<select>` — a non-standard way to get a chapter list, and it needs the numeric post id that no
   live endpoint exposes (search omits ids; sitemap has no series roots; `/wp/v2/media` gives covers
   only).
4. **Sitemap is chapter-only, 476 229 URLs over 477 pages**, 1000 per page, silent empty `<urlset>`
   past the end instead of 404 — enumeration must probe until empty.
5. **Stale Yoast canonical** pointing at a different series slug (`imawa-no-kuni-no-alice` vs
   `a-wizards-restaurant`).
6. **Image filenames are unguessable** (arbitrary per-chapter letter prefix + numeric gaps) while the
   storage host is unprotected; missing page numbers 301 to the homepage instead of 404.
7. `?style=paged` (the reader mode the nav links to) is 403 like the rest — irrelevant here, but it
   means Madara's paged mode is unreachable too.

## LIVE-capable verdict

**No.** The site cannot be driven live with a plain HTTP client:

- series page, reader page, listing, search, genre, feed: 403 Cloudflare challenge on direct, proxy
  and BAC → no chapter titles, no chapter rows, **no image URLs**;
- the only live chapter-slug source (`admin-ajax` `manga_get_reading_nav`) requires the numeric manga
  post id, which is available for exactly the 30 series on the home page and for nothing else;
- even with a chapter slug in hand, the reader page is blocked, and image filenames cannot be
  derived from anything — so the image URL list is unobtainable, which is fatal;
- image bytes themselves are fetchable, but only given URLs that cannot be discovered.

A partial "sitemap + admin-ajax" path can enumerate 476k chapter URLs and 159-chapter slug lists for
the 30 home-page series, but it never yields a single image, so it cannot download anything.

## What a declarative profile would need / what forces bespoke Go code

Selectors a profile would carry (all from the archived template, live-unverifiable):
`series.title=div.post-title h1`; `series.cover=div.summary_image img@src`;
`series.chapters=ul.main.version-chap > li.wp-manga-chapter > a@href` (newest-first, no pagination);
`chapter.images=div.reading-content img.wp-manga-chapter-img@src` (trim leading whitespace!);
`chapter.next=div.nav-next a@href` (guard: may point at the series page). Plus the ajax contract `action=manga_get_reading_nav` with
`manga`/`chapter`/`volume_id`/`style`/`type`.

Bespoke Go work this site would force:
- a WP **admin-ajax POST client** (form-encoded `action` + params, HTML `<select>` parser, not JSON)
  and a way to obtain the numeric **manga post id** — only the home page exposes it
  (`div.item-thumb[data-post-id]` paired with `div.post-title a[href]`), so discovery is capped at
  30 series;
- an `src` normaliser that strips leading newlines/tabs inside the attribute;
- DOM-order page ordering (no numeric sort, no filename synthesis) and tolerance for numeric gaps
  (`e105` → `e135`);
- treat **301 as end-of-chapter** (missing pages redirect to the homepage, they don't 404);
- no-hash-derivation logic: the `manga_<13hex>` dir must be read from the HTML, never computed;
- and, decisively, a **Cloudflare-challenge strategy** (a real browser session with a solved
  challenge, or declaring the site unsupported). A stock `net/http` client will get 403 on every
  page that matters; neither the proxy nor BAC render helps, so the honest engineering answer is
  "unsupported without a challenge solver", not a profile tweak.
