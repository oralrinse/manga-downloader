# grabber/testdata/guya

- Source host: guya.moe (also served as guya.cubari.moe)
- Used by: `grabber/guya_test.go`
- Contents: `series.json` — the `/api/series/<slug>/` payload for one series, trimmed to the fields the adapter reads.
- Why it exists: Covers the BaseUrl normalisation fix: guya.moe 302s to guya.cubari.moe, so chapter handles must be resolved against the canonical host.

Trimmed excerpt of the real page fetched during P14 (2026-11-30): only the markup/JSON the adapter reads is kept, client-side scripts and unrelated sections are removed, and no cookies, tokens or account data were captured.

| file | bytes | sha256 |
|---|---|---|
| `series.json` | 811 | `6d4e2778e138185d73aad182aeef54178ccdba6289122c5e8bd8240e6ffba196` |
