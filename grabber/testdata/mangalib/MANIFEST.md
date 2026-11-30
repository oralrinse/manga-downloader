# grabber/testdata/mangalib

- Source host: mangalib.me
- Used by: `grabber/mangalib_p14_test.go`
- Contents: `constants.json` — the `/api/constants` payload with the CDN server list; `chapter.json` — one chapter payload.
- Why it exists: Covers CDN discovery: the hardcoded `img2.imglib.info` returns 403, so the adapter now picks the best server from `secondary`/`compress`/`main`/`download` in that order.

Trimmed excerpt of the real page fetched during P14 (2026-11-30): only the markup/JSON the adapter reads is kept, client-side scripts and unrelated sections are removed, and no cookies, tokens or account data were captured.

| file | bytes | sha256 |
|---|---|---|
| `chapter.json` | 456 | `4ed33f039912fb33cf3e5048fb8090148bbdcc5dcb39e9706b3a1e9b2847a1f2` |
| `constants.json` | 571 | `b6bc40c766e177ddfc79c7be5dd61fa32a1e7b1d4a1d6136b9063a7dd42e23b6` |
