# P22 — Fixture manifest

Fixtures are captured page bytes. They are committed only where an offline test
depends on them; everything else stays in the audit directory as evidence and is
referenced by path.

## Committed (used by tests)

`grabber/testdata/omegascans/` — marked `-text` in `.gitattributes` so the bytes
(and these hashes) survive checkout on Windows.

| file | source | bytes | sha256 | used by |
|---|---|---|---|---|
| `chapter-1.direct.html` | `https://omegascans.org/series/get-out/chapter-1` (direct HTTP) | 94,192 | `895ecc9f1c6fefa4bacd14b0c2cc2c29faa00a3b59e03cd83a9a8f47a356ac96` | `TestOmegascansFlightImages` |
| `chapter-21.direct.html` | `https://omegascans.org/series/get-out/chapter-21` (direct HTTP, paid) | 62,598 | `2b10329bec6b407d46e965e4f4b6cc0501c7c4abcbb8aab9ae16317e7fb9de04` | `TestOmegascansPaywalledChapterIsAnError` |
| `series-get-out.direct.html` | `https://omegascans.org/series/get-out` (direct HTTP) | 128,710 | `d746ba69ef339543d2541690f70233afa420b2ae0ef61c92135abbc0d4e39b2d` | `TestOmegascansSeriesPage` |
| `api-chapter-query-789.json` | `https://api.omegascans.org/chapter/query?page=1&perPage=10000&series_id=789` | 9,099 | `017ef354f3417625b35961ded063e46b228d9b244a5bbc3ff7516f0cd5432979` | `TestOmegascansChaptersFromAPI` |

All four were copied byte-for-byte from the audit capture; the hashes match
`audits/manga-downloader-p22-20261202/omegascans-org/fixtures/MANIFEST.md`.

## Evidence only (not committed)

| site | directory | contents |
|---|---|---|
| omegascans.org | `omegascans-org/fixtures/` + `evidence.jsonl` | 10 captures: home/series/chapter direct+proxy+BAC, two API JSONs, MANIFEST with per-file hashes |
| procomic.net | `procomic-net/fixtures/` | series (both hosts, direct+BAC), reader pages, catalog; `evidence.jsonl` |
| s2read.com | `s2read-com/fixtures/` | home, series, chapter, ajax, CDN image probe; `evidence.jsonl` |
| utoon.us | `utoon-us/fixtures/` | home (301 chain), series (static + ajax pages), reader; `evidence.jsonl` |
| linkmanga.com | `linkmanga-com/fixtures/` | 21 captures incl. CF challenge headers, admin-ajax fragments, archived template |
| taiyo.moe | `taiyo-moe/fixtures/` | API responses, CDN image, sign-in redirects; `evidence.jsonl` |
| woopread.com | `woopread-com/` | series/reader captures, `robots.txt` |

Audit root: `H:\PersonalComputerSoftware\Code\audits\manga-downloader-p22-20261202\`
(each site directory also has its `report .md` copied into `docs/p22/site-reports/`).

## Why not commit everything

Captures contain Cloudflare challenge pages, session-less homes and 100 KB+ HTML
per page; committing them would bloat the repository without adding test value.
The rule applied: commit a fixture only if a test fails without it. Today that is
the four omegascans files.
