# leercapitulo.co test fixtures

Provenance: HTML captured live from `https://leercapitulo.co` on **2026-11-29**
(squad S-LEERCAPITULO reconnaissance). Scripts and inline event handlers were
replaced with HTML comments before storing; no other content was edited.
Fixtures are consumed only by `grabber/leercapitulo_test.go` and are served
from an `httptest` server, so the adapter is tested against on-disk markup
without touching the network.

Real captures (`*-real.html`) are byte copies of the sanitized captures. The
`synthetic` files are hand-written pages that model a documented state the live
site did not show during capture (old markup, empty container, pagination,
duplicate rows, placeholders, ...).

| File | Bytes | Kind | What it exercises |
| --- | --- | --- | --- |
| `series-0-zero-real.html` | 30250 | real | Series page, `article.lc-panel h1` = `0 -zero-`, 4 chapter rows, `4 disponibles`, dates `2026-10-13`. |
| `series-one-piece-real.html` | 298928 | real, trimmed | One Piece series page. Capture had 1276 chapters; **950 rows kept** and a `<!-- FIXTURE TRIM ... -->` comment added (see below). Label stays `1276 disponibles`, so the fixture is the silent-truncation case for the declared-count guard. |
| `reader-0-zero-real.html` | 10460 | real | Reader page: `main#lcPages` with 11 page `img[data-src]` (one with a placeholder `src`), page counter `1 / 11`. |
| `reader-one-piece-real.html` | 137418 | real | Reader page: 17 page images, `data-src` only. |
| `series.html` | 3083 | synthetic | Decimal chapter numbers (895, 733.5, 700, 52.05, 3, 1, 0), 8 anchors of which two share `/leer/0cj9hhn6di/kingdom/895/` (href dedupe), `#chapterFilter`/`#chapterOrder` outside `#chapterList`, `7 disponibles`. |
| `series-empty.html` | 693 | synthetic | `#chapterList` present with 0 rows and `0 disponibles`: typed markup error, not an empty success. |
| `series-no-container.html` | 946 | synthetic | Old Hakuneko-generation markup (`.chapter-list li.row a.xanh`, `h1.title-manga`): no `#chapterList` at all. Must fail typed. |
| `series-announcement.html` | 1151 | synthetic | A row without `span.n` whose href is not a reader link (`/manga/.../announcements/`): skipped, not an error. |
| `series-unparsable.html` | 1001 | synthetic | A reader row whose label and URL segment carry no number: typed error, never silently dropped. |
| `series-paginated.html` | 3501 | synthetic | 20 rows plus a `Cargar más` button **inside** `#chapterList`: typed error instead of reading a partial list. |
| `reader.html` | 952 | synthetic | Page attribute chain: absolute `data-src` (jpg/png), relative `data-original` (`/pages/kingdom-1-3.webp`), protocol-relative `src` (`//es1s11...`); ad `<img>`s outside `#lcPages` are excluded. |
| `reader-dup.html` | 702 | synthetic | Two identical `data-src`, one `data:` placeholder and one empty `data-src`: 1 page after dedupe/placeholder skip. |
| `reader-empty.html` | 427 | synthetic | `#lcPages` present with 0 images: typed error naming URL, selector and matched count. |
| `reader-old.html` | 586 | synthetic | Old reader markup (`div.comic_wraCon img`), no `#lcPages`: markup-change error, never the "chapter not available" one. |

## Trimming of `series-one-piece-real.html`

The original capture listed 1276 chapter rows and is ~2.9 MB. To stay under the
300 KiB fixture budget, rows 951-1276 were removed and this comment was inserted
at the cut point:

```
<!-- FIXTURE TRIM: kept 950 of 1276 chapter rows; count label "1276 disponibles" and lc-facts Capitulos=1276 untouched. -->
```

The `1276 disponibles` label and the `lc-facts` block were intentionally left
untouched: `TestLeerCapituloFetchChaptersTruncatedList` asserts that the adapter
refuses a list shorter than the advertised count instead of returning it.

## Regenerating

Re-capture the live pages described in
`docs/site-integration/squads/leercapitulo.co/website-analysis.md` (series
`/manga/xizvzider5/100/`, readers `/leer/xizvzider5/100/1/` and
`/leer/.../one-piece/1200/`), strip `<script>` blocks, keep the files under
300 KiB by trimming chapter rows (keeping the count label), and update the byte
counts and dates in this file.
