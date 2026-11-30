# grabber/testdata/renrensm

- Source host: renrensm.com
- Used by: `grabber/renrensm_fixture_test.go`
- Contents: `series.html` — catalogue page (40 KB); `chapter.html` — one chapter page including the inline 720×83 `#101010` ad banner (20 KB).
- Why it exists: Covers the inline ad-strip path: the banner is a real uniform-colour image, so it must be classified as `ErrAdStrip` and skipped while the rest of the chapter still downloads.

Trimmed excerpt of the real page fetched during P14 (2026-11-30): only the markup/JSON the adapter reads is kept, client-side scripts and unrelated sections are removed, and no cookies, tokens or account data were captured.

| file | bytes | sha256 |
|---|---|---|
| `chapter.html` | 20,207 | `01a64ebfb5d7746e8a5f573efc85a70b4f9d7ea8d835ba07fb193530448ecc26` |
| `series.html` | 40,045 | `f6c6154689a1aecd2faf29f0d2293727da022eb0f205a29710114ff33a7819fc` |
