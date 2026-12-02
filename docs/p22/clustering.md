# P22 — Structure clustering

Seven sites were captured page by page (series page, chapter list, reader page,
image requests, transport behaviour) before any code was written. The clusters
below are facts from those captures, not a taxonomy invented in advance.

The point of clustering is to answer: *can one parser serve several sites?* A
cluster counts only if at least one strategy can be expressed without hardcoding
the site.

## C1 — WordPress + Madara (covered, onboarding is data)

Members: `s2read.com`, `linkmanga.com` (blocked).

| Element | Signature |
|---|---|
| Series title | `div.post-title h1` |
| Chapter list | `ul.main.version-chap > li.wp-manga-chapter > a[href]` |
| Chapter list fallback | `POST /wp-admin/admin-ajax.php` action `manga_get_chapters` / `manga_get_reading_nav` |
| Reader images | `div.reading-content img.wp-manga-chapter-img` |
| Image URL | `data-src` (often with a leading space inside the attribute) |
| Lazy loading | `lazyload` class; `src` may be a placeholder |
| Transport | Cloudflare may challenge the egress IP per site, not per family |

This is already `grabber/generic.go` `FamilyMadara` (selectors at
`grabber/generic.go:58`, `data-src` trimming at `grabber/generic.go:548-552`).
`linkmanga.com` proves the limit: when Cloudflare challenges every HTML page but
`/`, the family is unreachable regardless of selectors; a numeric post id that
only exists on the 30-card home page is not a chapter source.

**Onboarding cost:** one verified record in `profile/data/sites-v1.json` plus a
proxy choice. `s2read.com` was onboarded this way; a wrong selector would have
shown up as zero chapters, which the adapter now reports as an error instead of
an empty archive.

## C2 — WordPress "mangaverse" theme (covered by a native adapter)

Member: `utoon.us`.

| Element | Signature |
|---|---|
| Chapter list | first 10 rows server-rendered, the rest via `POST /wp-admin/admin-ajax.php` action `mangaverse_load_more` (`nonce`, `page`, `type=series`, `category_id`, `order=desc`, `lang`) |
| Reader images | `figure.wp-block-image > img.lazyload[data-src]` (`src` is a 1×1 GIF) |
| Duplicates | a `<noscript>` copy of each image — de-duplicated by URL |
| Transport | plain HTTP; the earlier UNREACHABLE verdict was a redirect artifact (301 → `/en/` → `www.` host) |

`grabber/utoon.go` already implemented this; P22 re-verified it end-to-end and
did not touch the code. The reusable lesson is *not* a parser but a probe rule:
a 301 chain that ends on a different host must be followed before a site is
declared dead.

## C3 — Next.js App Router, flight payload + public JSON API (**new, reused**)

Members: `omegascans.org` (verified), `procomic.net` (same shape, preview-limited).

The recurring signature:

1. The series page renders an **empty chapter container**; chapters are fetched
   client-side. Server HTML has no usable chapter list even after BAC rendering
   (omegascans renders 20 anchors only after ~30 s; procomic still has none).
2. A public JSON API exists on an `api.<host>` sibling and is the authoritative
   chapter list (`omegascans.org`: `GET /chapter/query?series_id=…&perPage=10000`;
   `procomic.net`: no API, flight carries `chaptersCount` but only 16 rows).
3. The reader page has **zero page `<img>`**; page URLs are in the RSC flight
   payload (`self.__next_f.push([1,"…"])`), reached through a hoisted row
   reference `"images":"$2b"` → `2b:[…]`. `omegascans` also exposes a rendered
   reader via BAC, but the flight payload is cheaper and needs no browser.
4. Images live on a separate `media.`/`app.` host; for procomic the `images[]`
   host is 403 and only `appImages[].desktop` works.
5. Pagination inside the reader is `p{N}` in the URL/path; the page count comes
   from the payload, not from the DOM.

**Shared strategy (implemented):** `grabber/flight.go` — `nextFlightStream`
(concatenate and unescape every `push` chunk), `extractBalancedJSON(At)`
(bracket-balanced JSON extraction that respects string escapes), and
`FlightImages` (resolve `$ref` → row → array, or fall back to inline
`"images":[…]`, reject empty arrays).

`grabber/omegascans.go` is the first adapter on top of it: series id from the
payload, chapters from the API with the paywall rule (`price > 0 && free_at in
the future` → skip), pages from `FlightImages`. The same primitives replaced the
private copies in `grabber/teamshadowi.go` and `grabber/rsccomic.go`.

**What does not generalise:** procomic's cross-host content routing, its
`appImages` preference over `images`, its AVIF packaging and its unresolved
cursor. Those are the ~40 % per-site remainder, not the 60 % that is now shared.

## C4 — REST API + member-gated HTML (blocked, out of scope)

Member: `taiyo.moe`.

Site pages (`/media/…`, `/chapters/…`) redirect to `/auth/sign-in` for anonymous
clients, BAC included. `api.taiyo.moe` and `cdn.taiyo.moe` are open:
`GET /chapters/{id}` → 77 `pages[].url`, `GET /medias/{id}/chapters?perPage<=100`
→ chapter list. A downloader could work against the API alone, but the site
itself gates reading behind an account; P22's rules say no login walls, so this
is BLOCKED, not a candidate.

## C5 — Cloudflare-challenged HTML (blocked, no cheap bypass)

Member: `linkmanga.com` (see C1). The only live data are the home page's 30
cards, an admin-ajax `<select>` of 159 chapter options (needs a numeric post id)
and a 476k-URL Yoast chapter sitemap whose image names are not derivable.

## C6 — Out of scope: novel/text sites

Member: `woopread.com`. 189 chapters of text in `div[data-paragraph-index]`, no
content images, `robots.txt: Disallow: /`. Not a manga source; DROP.

## Cluster → parser map

| cluster | parser | status |
|---|---|---|
| C1 Madara | `FamilyMadara` selectors + curated profile record | existing, reused |
| C2 mangaverse | `grabber/utoon.go` | existing, re-verified |
| C3 RSC flight | `grabber/flight.go` + `grabber/omegascans.go` | **new** |
| C4 REST API | none (site-specific) | blocked |
| C5 CF challenge | none | blocked |
| C6 novel | none | dropped |

Six real structures, one new reusable parser, two existing ones confirmed, three
sites that no parser can unlock for reasons outside the code.
