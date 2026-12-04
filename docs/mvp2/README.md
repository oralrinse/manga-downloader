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
| Was the product walked on Windows? | [agents/codex/win/report.md](agents/codex/win/report.md) — 41 PASS / 3 FAIL / 1 NOT-TESTED, both code defects fixed |
| Where is the raw evidence? | `docs/site-integration/raw/*-mvp2-20261203.jsonl`, `docs/mvp2/agents/*/results.jsonl` |

## Headline

- **289** rows in the canonical matrix, **222 LIVE**, **215 at L8**, **216
  distinct archives** among LIVE rows.
- **46 new independent sources** across the five evidence rounds of this task,
  all L8: 27 in `mvp2-20261203`, 7 in `mvp2b-20261203`, 2 in
  `mvp2c-20261203`, 7 in `mvp2d-20261204` and 3 in `mvp2e-20261204`, each proved by two
  independent CLI runs into separate directories with identical page
  names/counts and identical whole-archive sha256, both `verify-cbz` clean.
- **3,379 sites closed**, **0 unprocessed**: 1,237 dead, 1,057 no series link,
  252 blocked, 194 unrecognised, 213 broken rule/adapter,
  231 LIVE (42 earlier rounds, 119 at L7, 70 at L8), 81 unreachable,
  28 no chapters, 28 failed, 22 historical, 21 not reachable,
  11 alias, 5 short chapter, 2 not a site.
- The 219 LIVE rows are not one round's work: the matrix carries a per-round
  split (`p18 … p25`, `mvp`, `mvp2`, `mvp2b`, `mvp2c`, `mvp2d`) so an older download
  can never be presented as new work. This task contributed 43 of them.
- Three more native adapters (`webtoonoku`, `tonarinoyj`, `readfairy`), one
  `nextflight` adapter over 20 Flight sites, Madara chapter-API paging inside
  `tcb`, and three PlainHTML selector entries (`w-number`, `hentaimanga.me`,
  `fliptru.com.br`) came out of the restarted and handed-over subtasks; the
  registry now carries **63 adapters**.
- Product: site directory, config with one precedence rule, typed exit codes,
  chapter-selection transparency, resume/quarantine, reader-declared short
  chapters, two new native adapters (MANWA, jjmhw) covering ten hostnames.
- Builds: reproducible from independent clones, `-trimpath`, `vcs.modified=false`;
  clean-environment acceptance on Linux/amd64 and Windows/amd64; **arm64 is
  build-only** (no hardware to run it).
- The current release candidate is `v1.9.6-mvp2`, built from `9e4a74a` and
  documented in section 15 of `install/install-verification.md`; it contains this
  round's Flight decoder, `nextflight` adapter and Madara chapter-API paging.
  Earlier candidates keep their own sections, so no published hash is replaced.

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
- `docs/mvp2/agents/unrecognised/triage.{md,csv}` classifies every site without
  an archived download (1,632 rows) by what the sweep recorded, so the honest
  backlog is a table rather than a number.
- `docs/mvp2/identity-manual.csv` records every mirror/alias decision with its
  evidence, and `docs/mvp2/agents/lead/` holds the Lead's own run records.
