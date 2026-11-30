# mangathemesia fixtures

Fixtures for the MangaThemesia `ts_reader` fallback (`grabber/generic_tsreader.go`).
All URLs are public; no cookies, tokens or account data were used or are present.

## Real capture

| | |
| --- | --- |
| Page | `https://violetmanga.com/serena-chapter-1/` (Serena, chapter 1) |
| Captured | 2026-11-29, 18:25 +08:00, HTTP 200 |
| Tool | `tools/fetch-page` (the project's hardened HTTP stack), live page 99,748 bytes |
| Fixture | `chapter-1.html`, 5,390 bytes |
| Payload | `ts_reader.run({...})` object kept verbatim: 4,950 bytes, SHA-256 `99c4d95ffdae8e9fa0354eb94481f6b9d3cfe7b086d82916d3122d1a5d955a50` |

The live page was trimmed to the parts the adapter reads: the `<h1 class="entry-title">Serena</h1>`
title, the empty `<div id="readerarea"></div>` (the theme renders the pages at runtime, so the
DOM really has no images), and the `<script>ts_reader.run({...})</script>` block. Dropped:
header/nav, chapter select/nav, comments, related-series grid, footer, and the
`var post_id = ...` script that follows the payload. The payload itself was not modified: it still
has the real `post_id` 73370, absolute URLs with escaped slashes, and 60 `.jpg` pages
(`.../manga/serena/1/0.jpg` … `.../59.jpg`).

This shape was also cross-checked against two further captures of the same day, which were not
committed: `https://violetmanga.com/serena-chapter-152/` (6 `.jpg` pages in a hash directory) and a
chapter of a different series with 15 `.webp` pages. No captured chapter mixed `.jpg` and `.webp`
inside one payload, which is why the mixed-format case below is synthetic.

## Synthetic variants

All variants use the same markup skeleton as the real page and differ only in the payload, so each
one isolates a single parser rule.

| Fixture | Size | SHA-256 | Purpose |
| --- | --- | --- | --- |
| `chapter-relative.html` | 683 | `222cb554ec5dcf4e28faab7bdfc118d281a381e34edc68a22bfdfb44260371e2` | Relative URLs (`/wp-content/...`, `images/...`, `../shared/...`) and a protocol-relative `//cdn...` URL, resolved against the chapter URL. |
| `chapter-multi-source.html` | 840 | `ac664ec5644bc66810c89100266305d32f38761e4ca5963add170d8a921dc7f8` | Three sources: the first has `images: []`, the second is non-empty, the third must never be merged in. |
| `chapter-empty-images.html` | 591 | `46869ddea27ac1d5179a351369b9d3d53cb4f1c7e7c98a37932335e2933fb7ff` | Two sources, both with empty `images`: must fail with a clear "no images" error. |
| `chapter-malformed.html` | 630 | `4885a128efd43402b42ba142fc850943457da4dbe9e058943d77cb37140aec05` | Balanced object with a trailing comma (invalid JSON): must report `invalid ts_reader payload`, never panic. |
| `chapter-brace-in-string.html` | 738 | `f42999a8440b940d18eda4280a7feee771f18d209c528ea90e1f40446510c9d9` | `{NO} IMAGE ] YET` inside the `noimagehtml` string: a naive brace counter would truncate the object, the scanner must not. |
| `chapter-mixed.html` | 847 | `347943aa49d8050bb4cc8d5f65465da574cab6f1be09966cd407f168e5018269` | Real-shape payload with `.jpg` and `.webp` pages interleaved, to pin extension handling. |

All fixtures serve with an empty `#readerarea`, so the DOM yields zero images and the script is the
only page source. Tests live in `grabber/generic_tsreader_test.go`.
