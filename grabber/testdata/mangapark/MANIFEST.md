# grabber/testdata/mangapark

- Source host: mangapark1.com
- Used by: `grabber/mangapark_test.go`
- Contents: `series.html` — bato-layout series page; `chapters.json` — the `get-chapter-list` response behind "Load All Chapters"; `chapter.html` — one reader page.
- Why it exists: Covers the layout change: no `window.seriesData`, plain HTTP gets `403 Just a moment...`, and chapter links now sort by `data-number` while `notice` banners and `data:` placeholders must be skipped.

Trimmed excerpt of the real page fetched during P14 (2026-11-30): only the markup/JSON the adapter reads is kept, client-side scripts and unrelated sections are removed, and no cookies, tokens or account data were captured.

| file | bytes | sha256 |
|---|---|---|
| `chapter.html` | 2,441 | `b19b8c5d412f260f5dac1f286a2f588de37d0b23009470bfd8a385cf9df67f84` |
| `chapters.json` | 500 | `ccdaeb06b862d79aa3894730228034e89e939dc4a59e47a33cb96a4a49e96943` |
| `series.html` | 1,693 | `3842e0eb7ca1c953dfd1491158011a0a9fa9ee2dfa02cd4c3ae1e4352aecfcc7` |
