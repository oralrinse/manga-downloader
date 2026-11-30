# Integration HTML fixtures (P13-M1, task E1)

These files are the offline parsing corpus for the full business chain:
`IdentifySite → FetchTitle → FetchChapters → FetchChapter → downloader → packer → CBZ`.

They are **independent files, not inline test strings**, so that:

* a selector change in `grabber/generic.go` turns a test red for the right reason;
* the fixture can be reviewed as HTML instead of as a Go string literal;
* one fixture can be shared by more than one test without copy-paste drift.

## Provenance

All files are **synthetic**. They were written from the selector contracts in
`grabber/generic.go` (`genericSpecs`) and the framework descriptions in
`docs/p12-audit/generic-adapters.md`; they are not copies of any site's pages,
contain no copyrighted work, no real titles, no cookies and no personal data.
Page images are not stored here: the tests generate PNG bytes at run time and
serve them from the same `httptest` server, so a fixture only has to declare
the *paths* the parser must find.

## What each file covers

| File | Served as | Covers |
| --- | --- | --- |
| `madara-series.html` | `/madara/one/` | chapter list via `li.wp-manga-chapter` (Madara) |
| `madara-chapter-1.html` | `/madara/one/1/` | Madara *paged* reader: one image + `#single-pager` dropdown (data-redirect points at another chapter, never a page) |
| `madara-chapter-1-list.html` | `/madara/one/1/?style=list` | Madara *list* reader: whole chapter in one document, 3 images with `data-src`/`src` mix and one duplicate |
| `madara-chapter-2.html` | `/madara/one/2/` | single-page chapter |
| `mangareader-series.html` | `/reader/one/` | chapter list via Kotatsu markup `#chapterlist > ul > li` |
| `mangareader-chapter-1.html` | `/reader/one/1/` | `div#readerarea img`, two images in one document, `data-src`/`src` mix |
| `mangareader-chapter-1-page-2.html` | `/reader/one/1/?page=2` | legacy page-2 document, kept for the KeiSource-style pagination path (not requested by the Kotatsu contract) |
| `mangareader-chapter-2.html` | `/reader/one/2/` | single-page chapter |
| `mangathemesia-series.html` | `/themesia/one/` | chapter list via `#chapterlist li` |
| `mangathemesia-chapter-1.html` | `/themesia/one/1/` | `#readerarea img`, 30 pages, `data-src`/`src` alternation, a `data:` URI that must be skipped, a repeated page that must be de-duplicated |
| `foolslide-series.html` | `/fool/one/` | chapter list via `div.list div.element` + `title` attribute |
| `foolslide-chapter-1.html` | `/fool/read/1/` | `var pages = [...]` JSON with escaped slashes and a duplicate entry |
| `foolslide-chapter-2.html` | `/fool/read/2/` | single-entry `var pages` |

## Expected results

The expected chapter counts, page lists and image bytes are asserted in
`p10_chain_test.go` (`TestProfileFullChainAllFamilies`), not duplicated here:
each fixture's `fixture` struct in that file is the single source of truth for
what the parser must produce. If you change a fixture, the test must be updated
in the same commit, which is the point.

## Rules for adding a fixture

1. One behaviour per file. Do not append a second variant to an existing file;
   add a new file, or the test stops proving which branch it covers.
2. Keep it small. If a fixture needs more than ~2 KB of markup, it is probably
   covering several branches at once.
3. Declare every page path the parser is expected to output; the test fails on
   both missing and extra pages.
4. Never put a live URL, a tracking parameter, a login token or real content in
   a fixture.
