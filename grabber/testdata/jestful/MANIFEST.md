# jestful.net fixtures

Provenance for `grabber/testdata/jestful/`. All real captures come from
`docs/site-integration/squads/jestful.net/fixtures/` and were trimmed (scripts,
styles, analytics and unrelated page chrome removed) without altering the
markup under test.

| File | Provenance | Used for |
| --- | --- | --- |
| `series.html` | Real `series-ao-ashi-raw.html` (176,542 B); the `<title>`, `og:title`, modern breadcrumb, `h1.manga-detail-title` and the three real chapter cards (410, 409, 408) are preserved, with a minimal page shell rebuilt around them. | Title from `h1`, SSR chapter fallback, numeric sort. |
| `series-old-title.html` | Synthetic old-theme series page: no `h1.manga-detail-title`, only the `ol.breadcrumb ... span[itemprop="name"]` fallback. | Old title selector fallback. |
| `series-no-title.html` | Synthetic series page with neither title selector. | Typed error when both title selectors are empty. |
| `chapters.json` | Byte-identical copy of the real `chapters-ao-ashi.lst.json` (29,485 B, 261 entries, 410 down to 150). | `.lst` primary path, chapter count, ids, numeric ascending sort, Referer. |
| `chapters-empty.json` | Synthetic empty `.lst` body: exactly `[]` (2 B). The squad capture set contains no empty feed. | Empty-feed fallback and zero-chapter typed error. |
| `reader-410.html` | Real `chapter-410.html` (91,750 B); the real `<main id="reader-image-list" ...>` tag and its 28 real `img.reader-img` tags are preserved inside rebuilt `div.reader-image-wrap` wrappers; scripts and styles removed. | `img.reader-img` extraction, 28 pages, reader-first order (no `.iog` request). |
| `reader-old.html` | Synthetic old-theme reader with `img.chapter-img`: a root-relative `src`, a `data-src`-only image, an exact duplicate of it, and a `data:` URI tracker. | `img.chapter-img` fallback, relative resolution, dedupe, non-http filtering. |
| `reader-empty.html` | Synthetic reader shell (`main.reader-images-container`) with zero `<img>` elements. | Typed zero-page error and `.iog` fallback with an explicit chapter id. |
| `iog-410.html` | Synthetic `.iog?cid=` fragment in the documented live shape (single-quoted `class='chapter-img'`, unclosed `<img>` tags, trailing newlines). The three image URLs are copied from `reader-410.html`; the squad fixture set contains no `.iog` capture. | `.iog?cid=` fallback, `cid` query and Referer. |
| `listing.html` | Real `search-ao-ashi.html` (59,850 B); the real `h1.library-title` and one real `article.manga-update-card`'s cover/title `hwms-` links and three `bsaq-` chapter links are preserved inside a rebuilt article/grid shell, with no `a.chapter-card-item`. | Listing URL has no chapter cards; SSR fallback does not treat listing links as chapters, so the zero-chapter typed error path is exercised. |
