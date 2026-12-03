# mvp2 — remaining candidates, product integration and engineering closure

This directory is the delivery record for the MVP-2 round (2026-12-03). Start
with the document that matches your question:

| question | document |
|---|---|
| What did this round actually add? | [site-results.md](site-results.md) |
| Can I use the binary as a product? | [product-results.md](product-results.md) |
| What changed in the code, and how was it tested? | [engineering.md](engineering.md) |
| How do I install and verify it? | [install/install.md](install/install.md), [install/install-verification.md](install/install-verification.md) |
| What is still broken, blocked or undecided? | [remaining-issues.md](remaining-issues.md) |
| Did an independent auditor agree? | [audit/final-audit.md](audit/final-audit.md), [audit/disposition.md](audit/disposition.md) |
| Where is the raw evidence? | `docs/site-integration/raw/*-mvp2-20261203.jsonl`, `docs/mvp2/agents/*/results.jsonl` |

## Headline

- **270** rows in the canonical matrix, **203 LIVE**, **196 at L8**, **197
  distinct archives** among LIVE rows.
- **27 new independent sources** this round, all L8: two independent CLI runs,
  separate output directories, identical page names/counts and identical
  whole-archive sha256, both `verify-cbz` clean.
- **3,379 sites closed**, **0 unprocessed**: 1,237 dead, 1,057 no series link,
  252 blocked, 210 unrecognised, 213 broken rule/adapter,
  212 LIVE (42 earlier rounds, 119 at L7, 51 at L8), 81 unreachable,
  28 no chapters, 28 failed, 22 historical, 21 not reachable,
  11 alias, 5 short chapter, 2 not a site.
- The 203 LIVE rows are not one round's work: the matrix carries a per-round
  split (`p18 … p25`, `mvp`, `mvp2`) so an older download can never be
  presented as new work. This round contributed 27 of them.
- Product: site directory, config with one precedence rule, typed exit codes,
  chapter-selection transparency, resume/quarantine, reader-declared short
  chapters, two new native adapters (MANWA, jjmhw) covering ten hostnames.
- Builds: reproducible from independent clones, `-trimpath`, `vcs.modified=false`;
  clean-environment acceptance on Linux/amd64 and Windows/amd64; **arm64 is
  build-only** (no hardware to run it).

## How to reproduce the numbers

```bash
python3 tools/mvp2/report_numbers.py          # every number quoted in the reports
python3 tools/site-matrix/gen_matrix.py       # rebuild the matrix from raw evidence
python3 tools/mvp2/ledger.py                  # rebuild the closure ledger
python3 tools/mvp2/data/build_all.py          # rebuild catalogue/identity/stats
python3 tools/mvp2/data/verify_claims.py      # re-check every claim in the data report
```

The reports quote these generators rather than hand-typed totals, so a stale
number cannot survive a rerun.

## Evidence trail

- Every promoted source has a download row, an `l8-rerun` regression row and an
  archive row in `docs/site-integration/raw/`, written only by
  `promote_sweep.py` / `promote_matrix.py`, which refuse to write unless both
  runs hash identically and both pass `verify-cbz`.
- Archives live in `artifacts/manga-downloader-cbz/` outside the repository and
  are **not** published; hashes are recorded in the ledgers and in
  `SHA256SUMS.txt`.
- `docs/mvp2/identity-manual.csv` records every mirror/alias decision with its
  evidence, and `docs/mvp2/agents/lead/` holds the Lead's own run records.
