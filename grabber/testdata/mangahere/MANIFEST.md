# grabber/testdata/mangahere

- Source host: www.mangahere.cc
- Used by: `grabber/mangahere_p14_test.go`
- Contents: `series.html` — trimmed series page carrying `.detail-main-list` and 1234 chapter links; `parking.html` — the 1,602 B parking page the site serves to non-browser TLS fingerprints.
- Why it exists: Covers the gate that refuses to treat a parking page as an empty chapter list, and the URL normalisation to `www.mangahere.cc`.

Trimmed excerpt of the real page fetched during P14 (2026-11-30): only the markup/JSON the adapter reads is kept, client-side scripts and unrelated sections are removed, and no cookies, tokens or account data were captured.

| file | bytes | sha256 |
|---|---|---|
| `parking.html` | 755 | `513b6a5f4339c7e62bda2b025dc48fb5d5ed57f599f838f72917dc3cebe726f3` |
| `series.html` | 852 | `b9320e06be5d46b68ad2826c6592342c65a6226cd51e455fe6d1cbca8ca1566f` |
