# Structure notes — zh adult sites that do not fit any existing family

All markup below was copied from pages fetched 2026-12-03 via `http://127.0.0.1:10808` (all of these load
fine direct as well). Saved copies: `/tmp/p25-d/dom/*.html`, `/tmp/p25-d/mw_chapter.js`. Anything marked
"unresolved" was not chased further for time reasons and is stated as such.

---

## jjmhw.cc / jjmhw2.top / mxshm.top / mxs12.cc / ikanhm.top  — 久久·漫小肆 cluster (ADULT)

The only cluster that already works through declarative data (verified `profiles verify` pass 3×).
Recorded here because the selectors are non-obvious.

**Series page** `https://jjmhw.cc/book/1246` (~45 KB, blank generator, jQuery only)

```html
<div class="detail-list-title" id="detail-list-title">…</div>
<div id="chapterlistload">
  <ul class="view-win-list detail-list-select" id="detail-list-select">
    <li><a href="/chapter/58437" target="_blank" rel="nofollow">第1話-在朋友家裡遇見理想對象</a></li>
    …
```
- chapter list: `ul#detail-list-select > li > a[href]` (also `#chapterlistload`)
- only the first N chapters are server-rendered; `div#detail-list-more` (`onclick="charpterMore();"`) loads
  the rest — hence `chapters: 15` in the profile evidence for a 228-page chapter book.
- title: `.comic-name` / `h1`

**Chapter page** `https://jjmhw.cc/chapter/58437` (~52 KB)

```html
<div id="content">
  <div class="fanye"><a href="/chapter/58438">下一章</a></div>
  <div class="comiclist"><div class="comicpage"><div>
      <img class="lazy" data-original="https://www.jjmhw13.one/static/upload/book/1246/58437/5257498.jpg">
```
- images: `div.comiclist img.lazy` — 228 `<img class="lazy" data-original="…">`, **no `src` at all**;
  `grabber/generic.go:627` already tries `data-original` (third attr), so nothing else is needed.
- image host is a different domain (`www.jjmhw13.one`) — absolute URLs, no rewriting needed.
- profile that passes: `{"title":".comic-name, h1","chapter_list":"ul#detail-list-select li","chapter_link":"a[href]","page_image":"div.comiclist img.lazy"}`

Mirror proof: `jjmhw2.top` and `mxshm.top` returned the **same** `images_sha256`
(`d8b7910d12aa16fb6e48ba099c72ca7933d4b90348404bad07437ae8cdd22bb3`); homepage bodies are byte-identical
(62 527 B).

---

## MANWA cluster — manwadz.cc → manwauu.cc, manwali.cc, mwuu.cc, manwari.cc (ADULT)

Static series HTML, JS reader. 77 240 B identical template on all four hosts.

**Series page** `https://manwauu.cc/comic/94789` (~77 KB)

```html
<div id="currentListTitle">…</div>
<div id="chapter-grid-container" class="chapter-grid">
  <div class="chapter-item chapter-page-1"><div class="chapter-name">…</div><div class="chapter-meta">…</div></div>
  …
<a href="/comic/94789/2224677">…</a>
```
- 31 `div.chapter-item` on page 1 (20 on `chapter-page-1`, 11 on `chapter-page-2`) — client-side pagination
  via `#chapterCount`, `#chapter-grid-container`, and `div.chapter-controls`.
- chapter links: `/comic/<seriesId>/<chapterId>` (numeric, no slug).
- also `#chapterUrl`, `#chapterNum`, `#countdown-display` (a countdown gate exists on some chapters).

**Chapter page** `https://manwauu.cc/comic/94789/2224677` (22 KB) — **no page images in the DOM at all**,
only 7 UI `<img>` (`/static/assets/images/ICON-*.png`, `/static/home_icon_his.png`). Reader container is
`#showimgcontent` inside `.epContent.episode-detail`.

**Reader payload** — `/static/mh/js/chapter.js?v=0910` (115 KB) builds it:

```js
... imagesResponse.data.pagination.total ... totalImages = imagesResponse.data.pagination.total || 0;
const images = imagesResponse.data.images || [];
this.renderVerticalMode($('#showimgcontent'), images, false);
fetch(`/api/.../${this.chapterId}?page=${nextPage}&page_size=${this.pageSize}&image_source=${encodeURIComponent(currentImageSource)}`)
  → res.code === 200 && res.data && Array.isArray(res.data.images)
```
- endpoint: same-origin `/api/...` (exact prefix is assembled in the bundle; the literal strings in the file
  are `/api`, `/api/user/info`, `/api/user/history`, `/api/feedback` — the chapter path segment is built at
  runtime).
- response shape: `{code:200, data:{images:[…], pagination:{total:<n>, total_pages:<n>}}}`
- query params that matter: `page`, `page_size`, `image_source` (server-side image-source selector —
  multiple CDNs per chapter).
- other scripts: `lazy-loader.js?v=1`, `source-selector.js?v=123`, `mescroll.min.js`.
- **To write a parser**: GET the chapter page, read `window.COMIC_ID` / the chapter id from the URL, then
  page `/api` until `pagination.total_pages`. No encryption, no PoW — but HTML-only adapters cannot see it.

Note: `manwadz.cc` now 301s to `manwauu.cc`; `manwauu.cc` has no DB row.

---

## hanman18.com — 禁漫天堂 clone (ADULT) {#hanman18}

231 KB homepage 「Hanman18.com - 禁漫天堂」, custom PHP.

- series: `/manhwa/<slug>` (and numeric `/manhwa/1236`), chapter: `/manhwa/<slug>/<n>`;
  genre pages `/manga-list/<中文>`; feed `/latest-release/<n>`.
- covers: `https://azminv2.hanman18.com/uploads/manga/<slug>/cover/cover_thumb_2.webp`.
- series DOM: `.detail_chapter` > `.detail_listInfo`, `.mg_chapter` ×10, `.chapter_info` / `.chapter_info hide`,
  `.chapter_count`, `.chapter_view`; chapter hrefs are plain `/manhwa/1236/18` (18…1 descending).
- **reader is obfuscated**: the chapter page contains only 4 `<img>` (logo/UI) and a script that builds the
  page list at runtime:

```js
slides_p_path[…]  … '<img alt="" src=\'' + atob(slides_p_path[_0x7668x1]) + '\' class="img-responsive image-chapter" />'
```
  plus `jquery-2.2.3` from `code.jquery.com`, `Lazy_Load_JQuery` from `rawgit.com`, container
  `.chapter_boxImages` / `.chapter_detail` / `.chapter_control`.
- parser shape: evaluate/deobfuscate `slides_p_path` (base64 array) → ordered image URLs. Cheaper route:
  check whether an uncompressed endpoint exists under `/manhwa/<slug>/<n>?json` or the mobile host before
  writing a JS-equivalent deobfuscator (unresolved).

---

## toonlook.com (ADULT) {#toonlook}

WordPress 7.1.1, theme `mangora`, WP Rocket, Site Kit — but **not** WP-Manga.

- series: `https://toonlook.com/manhwa/<slug>/`; chapter: `…/<n>-chapter-<m>/?lang=en`
- series DOM: `div.chapters-list` containing 101 `<a class="chapter-item …">` elements
  (`chapter-item__name`, `chapter-item__date`); a second widget uses `chapter-item group/chapter`.
- `/manhwa/<slug>/ajax/chapters` → **404** (186 KB themed 404) ⇒ the Tcb/`madaraAjaxChapters` path cannot work.
- chapter page: 152 KB, **no page `<img>`**; markers `data-manga-id="29"`, `data-id="99"`, and
  `wp-json/wp/v2/chapter/30`.
- `GET /wp-json/wp/v2/chapter/30` → 200, keys include `class_list`, `template`, `meta`, but
  `content.rendered` is **empty** ⇒ images are served by a separate AJAX action loaded by
  `/wp-content/themes/mangora/assets/js/chapter-reader.js` (action name not extracted — unresolved).
- also loads `admin-ajax.php` (×2) and `mangora/assets/js/boot.js`, `icons.min.js`.

---

## 2cycomic.com — 次元 (ADULT-adjacent, nsfw=0 in DB)

281 KB homepage, 117 series links on one page. Vue SPA.

- series: `/book/<id>/` (e.g. `/book/69358/`), reader: `/chapter/<bookId>/<chapterId>.html`
- series DOM: `#detail-chapter`, `#j_chapter_list`, classes `j_chapter_badge`, `acgn-model-detail-chapter`;
  chapter links `a[href^="/chapter/"]`; update feed `/update/<n>.html`; tag pages `/booklists/<id>/<tag>/<p>.html`.
- chapter page (57 KB): `div.acgn-reader-chapter` > `.acgn-reader-chapter__scroll-box` >
  `.acgn-reader-chapter__swiper-box` > 10 × `.acgn-reader-chapter__item`; the `<img>` elements present are
  UI only (`/static/system/{visitor,gold,coins,tj}.png`) and there are **no `data-src`/`srcset`** attributes
  on page images ⇒ pages are injected by JS (paged swiper, 10 items per batch), images on
  `https://tuer.justpic01pt.com:666/picbed/…`. No JSON endpoint identified in the chapter HTML (unresolved:
  inspect the `acgn-reader` JS bundle).

---

## Other JS readers (homepage evidence only)

| site | URL shape | evidence |
|---|---|---|
| `cin.blue` | `/v/<id>` | 47 KB Next.js (`_app`/RSC) doujin site; no SSR image list |
| `cartoon18.com` | `/v/<id>`, `/q` | 48 KB Vue; `<img … .avif>` from `img.cartoon18.com`; Cloudflare in front |
| `toon.space` | `/t/<slug>` | 23 KB React shell; API `https://master.toonspace.io/api` |
| `nnhanman.xyz` | `/comic/<slug>.html` | 45 KB jQuery page, images `new.niaopic.com`; chapter list server-rendered, reader not checked |
| `h-comic.com` | `/api/` | SvelteKit `_app/immutable` bundles, 63 KB shell |
| `m.hipmh.com` | `/works/<slug>-<id>` | 129 KB SSR React/TanStack; covers `cover.s3imgs.top`; CN region note: page needs no login |
| `rouman5.com` | `/books` | 15 KB SPA + age gate 「BEFORE YOU ENTER 18+」 (not entered) |
| `manhuabika.com` | — | 3 776 B 「此应用需要 JavaScript」 shell only |

## Gallery sites (wrong data model — album, not chapter)

- 紳士漫畫 / MeiuPic 2.2.0 — `cloudwn.shop`, `wn07.cfd`, `wn01.cfd` (61 240 B, generator `MeiuPic 2.2.0`):
  albums at `/albums-<id>.html`, page images `//t4.wnimg2.cfd/data/t/…/001.webp`. An adapter would need an
  album→page walker, which no existing family implements.
- 香香腐宅 / BoyLove — `boylove.cc` (1 136 846 B), `boylove4.xyz` (1 137 681 B): `/home/book/cate.html`,
  assets under `/static_pc/`, images on `img.boylove.cc`. Same conclusion.

## Mainstream static controls (non-adult, for contrast)

- `manhuagui.com` `/comic/<id>/` 162 KB; `8comic.com` `/html/<id>` 174 KB; `311s.com`
  `#chapter-list .chapter-item` + `div.comic-content img.comic-image` (works with selectors, 800 chapters);
  `92mh.com` `/manhua/<id>/` with chapter URLs `/manhua/<id>/<cid>.html` (**chapter GET returned 502** on the
  direct+proxy attempt); `tuku.cc` `/manga-<id>/` 250 KB.
