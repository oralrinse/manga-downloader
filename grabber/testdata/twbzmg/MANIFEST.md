# grabber/testdata/twbzmg

- Source host: twbzmg.com
- Used by: `grabber/baozimh_twbzmg_test.go`
- Contents: `series.html` — series page of `19天` (262,835 B on disk) with 488 chapters, almost all of them unnumbered titles.
- Why it exists: Covers unnumbered-chapter reconstruction: rows carry `chapter_slot` in the URL, the two chapter containers are ordered in opposite directions, and the old rule kept only the 3 numerically-titled chapters.

Trimmed excerpt of the real page fetched during P14 (2026-11-30): only the markup/JSON the adapter reads is kept, client-side scripts and unrelated sections are removed, and no cookies, tokens or account data were captured.

| file | bytes | sha256 |
|---|---|---|
| `series.html` | 262,835 | `740281b79d609f3fa458880cd3261150d62c99f46a993f4b22bf9aa07bc944f6` |
