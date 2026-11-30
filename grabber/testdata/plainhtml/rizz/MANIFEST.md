# rizzfables.com reader fixtures

Fixtures for the anchored-banner filter in `getPlainHTMLImageURLFromPage`
(`grabber/plainhtml.go`), tested by `grabber/plainhtml_banner_test.go`.
All URLs are public; no cookies, tokens or account data are present.

## Real captures

Both files are byte-for-byte copies of the captures committed under
`docs/site-integration/squads/rizzfables.com/fixtures/` (`chapter-1.html` and
`chapter-163.html`, see that directory's MANIFEST for the full capture log and
replay commands). Captured 2026-11-29 12:03–12:10 UTC (20:03–20:10 +08:00) with
`curl`, plain GET, not logged in, HTTP 200 `text/html; charset=UTF-8`.

| Fixture | Source URL | Bytes | SHA-256 |
| --- | --- | ---: | --- |
| `reader-ch1.html` | `https://rizzfables.com/chapter/r2311170-legends-of-the-swordsman-scholar-chapter-1` | 96,291 | `161b10d245f287bffd2d1a45b05b915202e47ac95970e20b5570341c033b6006` |
| `reader-ch163.html` | `https://rizzfables.com/chapter/r2311170-legends-of-the-swordsman-scholar-chapter-163` | 91,661 | `f027a8b031926af824e358ca8e65da5aae6f22d003daa1747305414cdeda152d` |

No trimming was needed: both captures are already well under the 300 KiB
fixture budget, so they are stored verbatim (real page size, real page order)
instead of being cut down. Hashes match the values recorded at capture time.

## Why these two

The reader markup is `<div id="readerarea" class="rdminimal">` containing the
chapter's page images followed by one Discord invite banner nested in a link:

```html
<img src="...chapter-1-1313.webp"> ... <img src="...chapter-1-28.webp">
<a href="https://discord.com/invite/Yxhj5FbATU"> <img src="https://cdn.rizzfables.com/wp-content/uploads/2024/08/20/66c47bc2c15dd.webp"></a>
```

The `Image` selector for the MangaThemesia row is `#readerarea img`, so the
banner is collected as an extra page:

| Fixture | `#readerarea img` | `#readerarea > img` (pages) | delta |
| --- | ---: | ---: | --- |
| `reader-ch1.html` | 30 | 29 | banner dropped, 30 → 29 |
| `reader-ch163.html` | 17 | 16 | banner dropped, 17 → 16 |

Page images are served from `cdn.55779955.xyz` (a third-party CDN), the
banner from `cdn.rizzfables.com`. That is the point of the fixtures: the filter
must look at the anchor, not at the image host.

## Sanitization

The captures were already sanitized upstream: the anonymous `ci_session`
cookie was only ever in the response headers (`ch1.headers` / `ch163.headers`
in the docs directory, value replaced with `REDACTED`) and never in the page
bodies, so nothing session-bound is committed here. A grep of both files for
`cf_clearance`, `csrf`, `_token`, `session_id`, `ci_session`, `Bearer ` and
`api_key` returns no matches. Only the two page bodies were copied — the
response-header files and every other capture from that session were not.
