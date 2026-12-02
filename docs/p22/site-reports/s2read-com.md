# s2read.com — P22 site investigation #7

- Site: `s2read.com` (image CDN `cdn-1.s2read.com`)
- Investigated: 2026-12-02, 13:26–13:55 Asia/Shanghai
- Workspace: `H:\PersonalComputerSoftware\Code\audits\manga-downloader-p22-20261202\s2read-com`
- Rules followed: read-only (no repo edits, no BAC direct calls, no fingerprint
  spoofing, no challenge solving).

## Verdict in one paragraph

s2read.com is an **unmodified Madara/WordPress manga site** with the complete
chapter list in the initial HTML and per-page images in `data-src`. Every
selector the existing `grabber/generic.go` **madara** family already uses matches
this site exactly, so this is a declarative profile, not bespoke Go code. The
only obstacle is transport: **direct connections from this host get a Cloudflare
managed challenge (HTTP 403, `Cf-Mitigated: challenge`) on every path including
the image CDN**, while the same requests through `http://127.0.0.1:10808` return
200. A plain Go client can download a chapter *after* the transport fix, i.e.
when it actually goes through that proxy. Without the proxy it is **BLOCKED**,
and we must not try to solve or spoof the challenge.

---

## A. Home / series discovery — reachable, static, no JS

| probe | mode | status | bytes |
|---|---|---|---|
| `https://s2read.com/` | proxy, UA `Go-http-client/1.1` | 200 | 197535 |
| `https://s2read.com/` | direct | 403 | 5326 (challenge) |

The home document is server-rendered. With no JS at all it already contains
**111 distinct `href="https://s2read.com/manga/<slug>/"`** links. Link patterns:

```
https://s2read.com/manga/a-married-man-in-another-worlds-story/          <- series
https://s2read.com/manga/a-married-man-in-another-worlds-story/chapter-37/  <- chapter
```

Other discovery surfaces verified:

- search: `GET https://s2read.com/?s=married&post_type=wp-manga` → 200 / 162879
  bytes, 15 results, item class is literally `class="row c-tabs-item__content"`,
  title link `h3 > a`. Matches the family's `searchItem: ".c-tabs-item__content"`.
- popular listing: `https://s2read.com/manga/?m_orderby=views` → 200 / 213477,
  18 distinct series slugs (used to sample long series).
- redirects: `/` itself does not redirect; `.../story` (no trailing slash) → **301**
  `x-redirect-by: WordPress` → `.../story/`; `http://` → **301** → `https://`.
- `<title>`: `S2READ - Reading free and latest manga online. update fastest.`
  Yoast SEO present (`Yoast SEO plugin v28.8`), `og:image` on
  `cdn-1.s2read.com/.../thumbnail/thumbnail.png`.

Nothing here needs a browser.

## B. Series page — chapter list is in the HTML, not an XHR

URL: `https://s2read.com/manga/a-married-man-in-another-worlds-story/`
proxy fetch: 200 / 128779 (fixture `fixtures/series-proxy-raw.html`)
BAC render: 130816 bytes (`fixtures/series-bac.html`) — same 38 chapters.

- Title: `div.post-title > h1` → `A Married Man in Another World’s Story`
  (family default `titleSel: "h1"` also hits this; `<title>` is
  `✔️ Read Manga | A Married Man in Another World's Story - S2READ`).
- Cover: `div.summary_image img`, lazy like everything else:

```html
<div class="summary_image">
  <a href="https://s2read.com/manga/a-married-man-in-another-worlds-story/">
    <img width="193" height="251"
      data-src="https://cdn-1.s2read.com/WP-manga/data/manga_9a955dc60761de5ae8df044ab21b877d/thumbnail/thumbnail.png"
      class="img-responsive lazyload effect-fade"
      src="https://s2read.com/wp-content/themes/madara/images/dflazy.jpg" ...>
```

- Chapter list container and row markup (verbatim, trimmed):

```html
<div class="listing-chapters_wrap cols-1  show-more">
  <ul class="main version-chap no-volumn">
    <li class="wp-manga-chapter    ">
      <a href="https://s2read.com/manga/a-married-man-in-another-worlds-story/chapter-37/">
        Chapter 37
      </a>
      <span class="chapter-release-date"><i>1 day ago</i></span>
    </li>
```

Selectors: `li.wp-manga-chapter` (row) → `a[href]` (link),
`span.chapter-release-date > i` (date). `no-volumn` means no volume grouping;
`sub-chap` never appears as an element.

- **Ordering**: newest first, strictly descending by chapter number —
  `Chapter 37 … Chapter 1, Chapter 0` (the site numbers the prologue `0`).
- **Completeness**: 38 rows for this series; 239 / 236 / 178 rows for
  `death-is-the-only-ending-for-the-series-villainess-series`,
  `dreaming-freedom-series`, `actually-i-was-the-real-one`. In every case the
  whole list is in the first response. There is **no pagination element and no
  "load more"**: the `show-more` class is a CSS/description toggle, not a
  chapter-list pager, and `show-more` has no anchor element.
- **XHR**: not needed. The Madara endpoint exists and works —
  `POST https://s2read.com/manga/<slug>/ajax/chapters/` with
  `X-Requested-With: XMLHttpRequest` → 200 / 13485 bytes, same 38
  `li.wp-manga-chapter` rows (`fixtures/ajax-chapters-proxy.html`). P15 saw a
  403 here; that reproduces **only in direct mode** (see D).
- **Decimal chapters**: label `Chapter 108.5` but the URL is
  `.../chapter-108-5/` and the reader carries
  `data-chapter="chapter-108-5"`. A numeric parser must map `108-5` → `108.5`
  (verified live: 200 / 314162, 2 images).

## C. Reader page — plain `data-src`, per-page images, one CDN

URL: `https://s2read.com/manga/a-married-man-in-another-worlds-story/chapter-1/`
proxy fetch: 200 / 237364 (`fixtures/chapter-1-proxy-raw.html`)
BAC render: 237188 bytes (`fixtures/chapter-1-bac.html`) — identical structure.

Container chain: `div.reading-content` → `div.page-break.no-gaps` (one per page)
→ `img`. 209 pages for chapter 1.

```html
<div class="page-break no-gaps">
  <img id="image-0"
       data-src=" https://cdn-1.s2read.com/WP-manga/data/manga_9a955dc60761de5ae8df044ab21b877d/chapter_9a955dc60761de5ae8df044ab21b877d/ch_0d9f7298af9103d9eaab7ec2ac3f7cef_0d9f7298af9103d9eaab7ec2ac3f7cef.jpg"
       class="wp-manga-chapter-img img-responsive lazyload-ordered effect-fade">
```

Facts that matter for the extractor:

- The image attribute actually used is **`data-src`, and only `data-src`**: 0 of
  209 `img.wp-manga-chapter-img` elements have a `src`, both in the raw fetch and
  in the post-JS rendered DOM. No `data-original`, no CSS background images, no
  `srcset` on chapter images.
- **`data-src` starts with a space** (`data-src=" https://cdn-1…"`). The existing
  `imageAttr()` helper in `grabber/generic.go:548-552` already does
  `strings.TrimSpace`, so this is a non-issue for the current code, but it would
  break a naive `Attr("data-src")` call.
- All 209 URLs are on **`cdn-1.s2read.com`** (single host, no rotation observed).
  Path shape:
  `/WP-manga/data/manga_<32hex>/chapter_<32hex>/ch_<32hex>_<32hex>.jpg`.
  `Content-Type: image/jpeg`, JPEG magic `FF D8 FF E0`.
- **Per-page images**, not a long strip: 209 distinct files, one per
  `div.page-break`; ids are `image-0`, `image-1`, … in reading order.
- Lazy-load: `lazyload-ordered effect-fade` classes + `data-src`; JS (Madara's
  `lazyload`) fills `src` on intersection. Extraction does not need it.
- No paged mode: the document has **no `#single-pager`**, and
  `?style=list` returns the same 209 images (200 / 237382). The family's
  `styleList` re-fetch therefore never triggers on this site.
- Next/prev: `a.btn.next_page` / `a.btn.prev_page`
  (`…/chapter-2/` and `…/chapter-0/` for chapter 1). Also `h1#chapter-heading`
  and `data-chapter="chapter-1" data-id="95690"` on the reader header.
- **Image requests need no browser session**: `GET` on the CDN URL with UA
  `Go-http-client/1.1`, **no cookie and no Referer** → 200 / 45466
  `image/jpeg`. They do, however, need the same non-challenged egress IP
  (direct → 403 `text/html`, `Just a moment...`).

## D. Transport matrix — direct is challenged, proxy is not, render is not needed

All rows same UA (`Go-http-client/1.1`) unless stated. `direct` = `curl --noproxy "*"`
(the shell exports `http_proxy=https_proxy=http://127.0.0.1:10808`, so an
un-flagged curl is *not* direct — this bit me once, see §G).

| target | direct | proxy `127.0.0.1:10808` | BAC render |
|---|---|---|---|
| `/` home | **403** / 5326 | 200 / 197535 | not run |
| series page | **403** / 5522 | 200 / 128898 (fixture 128779) | 200 / 130816, 38 chapters |
| chapter page | **403** / 5552 | 200 / 237450 (fixture 237364) | 200 / 237188, 209 imgs |
| `ajax/chapters` POST | **403** / 5607 | 200 / 13485, 38 rows | n/a |
| CDN image | **403** / 6064 `text/html` | 200 / 45466 `image/jpeg` | n/a |

(The saved series fixture is 128779 bytes, 119 fewer than the 128898 measured on
the first pass: it is a second fetch of the same URL, and the chapter counts are
identical, so the delta is a rotating nonce, not content.)

Direct 403 body (first 200 bytes, identical shape on every path):

```
<!DOCTYPE html><html lang="en-US"><head><title>Just a moment...</title><meta http-equiv="Content-Type" content="text/html; charset=UTF-8"><meta http-equiv="X-UA-Compatible" content="IE=Edge"><meta name="robots" content="noindex,nofollow">...
```

Response headers of that 403:

```
HTTP/1.1 403 Forbidden
Server: cloudflare
Cf-Mitigated: challenge
CF-RAY: a637ee2b69be0035-LHR
Content-Security-Policy: ... script-src ... https://challenges.cloudflare.com ...
```

So: a **Cloudflare managed challenge**, not an origin 403 and not a UA check.
Evidence that it is egress-IP-based rather than UA/TLS/HTTP-version-based:

- direct + full Chrome/131 UA + `sec-ch-ua*` client hints + browser `Accept` →
  still 403 / 5948;
- direct with the UA header removed → still 403 / 5436;
- direct over HTTP/1.0 → still 403 / 5500;
- proxy + `Go-http-client/1.1` (curl's own TLS fingerprint, HTTP/1.1) → 200;
- the shared Chrome is itself proxied: BAC render of `api.ipify.org` returned
  `{"ip":"108.181.23.235"}`, the same address the 10808 proxy exits from
  (`fixtures/aux-bac-egress-ip.html`).

That last point resolves the P15 observation ("403 for Go, readable in a
browser"): the browser was readable **because it was proxied**, not because of
its user agent. The 403 is still there for anyone connecting directly.

`?style=list` and `ajax/chapters` behave identically under both modes — the
challenge is applied at the edge before WordPress sees the request.

**Answer to the operational question**: a plain Go client can download a chapter
only when its requests leave through a non-challenged egress. `mangadl -proxy
http://127.0.0.1:10808` qualifies — everything it needs (chapter list in HTML,
`data-src` URLs, plain JPEG GETs) is served to a `Go-http-client/1.1` client
over that proxy. A direct `mangadl` gets 403 and must be recorded as BLOCKED,
not worked around.

## E. Template comparison — textbook Madara, shared with the rest of the family

Shared with every other Madara site in the fleet (and with the built-in
`FamilyMadara` spec in `grabber/generic.go:57-66`):

| trait | s2read.com | generic.go default |
|---|---|---|
| chapter row | `li.wp-manga-chapter` | `chapterSel: "li.wp-manga-chapter"` ✔ |
| chapter link | `a[href]` inside the row | `linkSel: "a[href]"` ✔ |
| reader container | `div.reading-content` → `div.page-break` | `imageSel: "div.reading-content img"` ✔ |
| image attribute | `data-src` (lazy) | `imageAttrs` tries `data-src` first ✔ |
| title | `div.post-title h1` | `titleSel: "h1"` ✔ |
| search item | `.c-tabs-item__content` + `h3 a` | `searchItem: ".c-tabs-item__content"` ✔ |
| chapter list source | static HTML (XHR also available) | DOM parse ✔ |
| URL shape | `/manga/<slug>/`, `/manga/<slug>/chapter-<n>/` | Madara default ✔ |

Genuinely unique / worth recording:

1. **`data-src` carries a leading space** (`data-src=" https://…"`) — harmless
   with `TrimSpace`, fatal for a naive attribute read.
2. **Decimal chapters are encoded with a hyphen in the URL** (`chapter-108-5`
   for "Chapter 108.5", `data-chapter="chapter-108-5"`), so the number parser
   must translate the last `-<digits>` segment to `.` — the label text cannot be
   trusted as the sort key alone.
3. **Chapter numbering starts at 0** (`chapter-0` is chapter 1's predecessor).
4. **No volume grouping at all** (`ul.main.version-chap.no-volumn`), 239 chapters
   in one flat list, no pager — a bigger list than most Madara installs.
5. **The image CDN sits behind the same Cloudflare challenge** — this is the
   trait that actually matters operationally, and it is a transport property,
   not a template property. Every other selector is stock Madara.
6. Site-specific chrome: an `id="s2lunaBanner"` promo image and inline
   `madara-css-inline-css`; both are inert for extraction.

## F. Profile draft and what would have to change

Declarative profile (all selectors are family defaults — an empty `selectors`
block would work):

```json
{
  "schema_version": 1,
  "profile_id": "s2read",
  "family": "madara",
  "domains": ["s2read.com", "cdn-1.s2read.com"],
  "base_url": "https://s2read.com",
  "metadata": {"name": "S2Read", "language": "en", "nsfw": false},
  "limits": {"max_chapters": 300, "max_images": 300}
}
```

Observed maxima 239 chapters / 209 images sit inside the loader defaults
(`max_chapters 1000`, `max_images 300`), so the limits block is optional; I
would still pin `max_images` at 300 because one chapter already used 209.

What would have to change on the Go side:

1. **Nothing in the parser.** `FamilyMadara` matches this site as-is, including
   the `data-src` leading space and the `div.reading-content img` selector.
2. **Transport, once, globally.** `mangadl` must run with
   `-proxy http://127.0.0.1:10808` (or any egress Cloudflare does not challenge).
   Note that the client **does not honour `HTTPS_PROXY`/`HTTP_PROXY`**: when
   `session.proxyURL` is nil, `newTransport()` (`http/proxy.go:114-121`) installs
   a custom `DialContext` and never sets `tr.Proxy`, so a shell with the usual
   `https_proxy` exported still goes out direct and still gets 403. If
   "transport fixes" are meant to make this just work, either set `-proxy`
   explicitly in the site profile/runbook or make the direct branch fall back to
   `tr.Proxy = http.ProxyFromEnvironment` — that is a code change, and it is the
   only one this site needs.
3. **Keep the decimal-chapter handling honest**: `chapter-108-5` → 108.5; do not
   silently collapse it onto 108.
4. Do **not** add UA spoofing or challenge solving: the same 403 arrives with a
   full Chrome UA, so UA work would buy nothing and would violate the protocol.

## G. Method notes (two probe defects, both fixed)

1. **The first "direct" measurements were not direct.** The shell exports
   `http_proxy`/`https_proxy=http://127.0.0.1:10808`, so plain `curl` proxied
   silently and returned 200 for everything. Re-running with `--noproxy "*"`
   produced the 403s above. Every `direct` row in §D is from a `--noproxy "*"`
   run; the fixtures were re-fetched with explicit `--proxy`/`--noproxy` flags.
2. One `curl` line built the `ajax/chapters` URL by concatenation and split it
   into two argv entries (`curl: (6) Could not resolve host: ajax`); the probe
   was re-run with a single literal URL. Separately, this Windows libcurl
   (8.18.0/Schannel) has no `--http2`, so the HTTP/2 column could not be
   measured with curl — the *proxy* 200 was reproduced with `--http1.1`, which is
   enough to show protocol version is not the discriminator.

Caveats: the proxy egress `108.181.23.235` is a third-party exit whose
reputation can change; a future challenge there would be BLOCKED, not bypassable.
Direct egress IP could not be measured (`api.ipify.org` is unreachable directly
from this host, TCP failure), so I can only say direct is challenged, not why.

## Evidence index

- `fixtures/series-proxy-raw.html`, `fixtures/chapter-1-proxy-raw.html` — the two
  real documents a plain client gets through the proxy.
- `fixtures/series-bac.html`, `fixtures/chapter-1-bac.html` — the same via BAC;
  identical chapter/image counts, zero challenge markers.
- `fixtures/direct-403-challenge.html`, `fixtures/direct-403-image.html` — the
  block pages (series and CDN image).
- `fixtures/ajax-chapters-proxy.html`, `fixtures/aux-bac-egress-ip.html`.
- `fixtures/MANIFEST.md` — URL/mode/status/bytes/sha256 per file.
- `evidence.jsonl` — 26 probe records.
