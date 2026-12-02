# P22 — BAC dynamic-page parsing, reusable parsers and multi-site onboarding

P22 asked a single question with several parts: after P15–P21 the project can
download ~85 sites, but every new site still costs a bespoke adapter. Which page
structures recur across real comic sites, which of them can be parsed by one
reusable strategy, and how cheap is onboarding now compared with P21?

This directory is the answer: seven sites investigated against live pages, six
structures identified, one new reusable parser (Next.js RSC flight payloads)
plus one data-only onboarding path (curated profile records), three sites
verified end-to-end (L7 + L8), two blocked by external conditions, one dropped.

## Deliverables

| # | Deliverable | Where |
|---|---|---|
| 1 | Final report | `final-report.md` |
| 2 | Seven per-site reports | `site-reports/*.md` (verbatim agent reports) |
| 3 | Structure clustering | `clustering.md` |
| 4 | Architecture and onboarding costs | `architecture.md` |
| 5 | Page-structure fingerprint library | `fingerprints.csv` |
| 6 | Fixtures | `grabber/testdata/omegascans/` (repo) + `fixtures/MANIFEST.md` (index) |
| 7 | Code | `grabber/flight.go`, `grabber/omegascans.go`, `grabber/omegascans_test.go`, `profile/data/sites-v1.json`, `profile/load.go` |
| 8 | Tests | `grabber/omegascans_test.go`, `profile/bundle_invariants_test.go` |
| 9 | Per-site evidence JSONL | `docs/site-integration/raw/downloads-p22-2026-12-02.jsonl` (+ cbz-archive, regression) |
| 10 | P22 matrix | `docs/site-integration/inventory/site-test-matrix.csv` (round `p22-2026-12-02`) |
| 11 | CBZ archive | `artifacts/manga-downloader-cbz/p22-20261202/` |
| 12 | Two-run SHA comparison | `verification.md` |
| 13 | Regression record | `verification.md` |
| 14 | Git record | `final-report.md` §7 |
| 15 | Independent audit | `audit/final-audit.md` (in the P22 audit directory); verdict substantiated, five P3 corrections applied (see `verification.md` §8) |
| 16 | SHA256SUMS | `artifacts/manga-downloader-cbz/p22-20261202/SHA256SUMS.txt` (3 CBZ) + `SHA256SUMS.txt` in the audit directory (101 evidence files) |

The evidence sources (raw captures, probe logs, BAC renders) live outside the
repository in `H:\PersonalComputerSoftware\Code\audits\manga-downloader-p22-20261202\`;
they are referenced, not copied, except the fixtures pinned into `testdata`.

## Result in one table

| site | structure | outcome | evidence |
|---|---|---|---|
| utoon.us | WordPress "mangaverse" theme (AJAX load-more, `data-src`) | **LIVE + L8** (29 pages, 7,180,828 B, `c7f1f8464dba…`) | re-verified; native adapter was already correct |
| s2read.com | WordPress + Madara (stock selectors, CF challenge on the egress IP) | **LIVE + L8** (7 pages, 2,410,824 B, `dfb1a7e88644…`) | one JSON profile record, zero parser code |
| omegascans.org | Next.js App Router: no chapter list in DOM, no `<img>` in reader | **LIVE + L8** (9 pages, 32,739,882 B, `db7d3b7e2c72…`) | new flight parser + native adapter |
| procomic.net | Next.js App Router, cross-host, preview-only payload | **NOT VERIFIED (preview-limited)** | 3 pages per chapter on the public payload |
| linkmanga.com | Madara behind Cloudflare managed challenge | **BLOCKED (CF)** | everything except `/` is 403, BAC too |
| taiyo.moe | REST API + member-gated reader | **NOT VERIFIED (login wall, API open)** | API/CDN public, reader pages redirect to sign-in |
| woopread.com | Next.js novel site (text, no page images) | **DROP** | not a manga site; `robots.txt` disallows `/` |

Matrix after P22 (generated, `gen_matrix.py --check` exit 0): **155 rows, LIVE 88
(p22 = 3), LIVE_HISTORICAL 22, BLOCKED 24, UNREACHABLE 20, IDENTIFIED 0, L8 86,
85 distinct CBZ hashes**.

## What is genuinely new

1. **`grabber/flight.go`** — the Next.js App Router decoder as a shared
   primitive (`nextFlightStream`, `extractBalancedJSON(At)`, `FlightImages`)
   instead of three private copies. `FlightImages` resolves the
   `"images":"$<row>"` indirection that prevents a naive `"images":[…]` regex
   from ever seeing a page URL.
2. **`profile/data/sites-v1.json` + `mergeCuratedSites`** — a project-owned
   bundle that supersedes disabled generated candidates by id. A verified site
   is now a data record; `s2read.com` was onboarded with no Go change.
3. **`grabber/omegascans.go`** — a native adapter for the RSC+API family: series
   id out of the flight payload, chapter list from the public API with the
   paywall rule, page URLs through `FlightImages`.

Everything else in P22 is evidence: what the seven sites actually are, what the
existing families already cover, and where the remaining cost sits.
