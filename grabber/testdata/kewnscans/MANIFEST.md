# grabber/testdata/kewnscans

- Source host: kewnscans.org
- Used by: `grabber/keyoapp_test.go`
- Contents: `series.html` — series page with the chapter list; `chapter-3.html` — one chapter reader page.
- Why it exists: Covers the upcoming-chapter fix: scheduled chapters render as real links with an `Upcoming` badge in a sibling `span.text-xs`, which used to be counted as published and made the whole series fail at `no pages found`.

Trimmed excerpt of the real page fetched during P14 (2026-11-30): only the markup/JSON the adapter reads is kept, client-side scripts and unrelated sections are removed, and no cookies, tokens or account data were captured.

| file | bytes | sha256 |
|---|---|---|
| `chapter-3.html` | 1,312 | `5c2a6a8f8f5437b21929ead52f6288b230c5f543da08ed6f6f1a30fead0b74f2` |
| `series.html` | 3,940 | `8ce8632f4a803cbaef08c125119dc7e7e19c3deff1efe65881ada1d01d681b45` |
