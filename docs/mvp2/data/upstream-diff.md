# Upstream `check_results` defect, and the repaired dataset

The research database (`MangaResources/database/manga.db`) is read-only for this
project. Its `check_results` table has a real join defect, so any `access_status`
derived from it is a lower bound, not a fact.

## What is wrong

- `check_results` rows: 3627
- non-null `final_url`: 2682
- `final_url` naming another row's exact domain: 2382
- `final_url` naming a host under another row's base domain: 32
- `final_url` naming the row's own host: 161

A positional join means row N's fetch result is stored on row M. Re-alignment
recovers the intended row where the evidence is unambiguous:

- aligned: 161
- realigned: 2129
- unknown (kept UNKNOWN): 1337

Unknown reasons:

- ambiguous_targets: 1
- final_host_claimed_by_other_check: 284
- final_host_not_in_catalog: 107
- no_final_url: 945

## What this dataset is

`repaired-access-status.csv` has 3627 rows, one per `check_results` row.
1392 of them (38.4%) are `UNKNOWN` because the evidence does not
identify a site. The rest carry an `access_status_repaired` derived from the
re-aligned HTTP result only: 401/403/451 → WAF_BLOCKED, 402 → PAYWALL, 404/410 → DEAD,
429 → CAPTCHA, 2xx → PUBLIC, parking-page titles → DEAD, everything else UNKNOWN.

Distribution in this build:

- PUBLIC: 1808
- UNKNOWN: 1392
- WAF_BLOCKED: 379
- DEAD: 39
- CAPTCHA: 8
- PAYWALL: 1

## What this dataset is not

- It is not a write-back. `manga.db` is unmodified (`-wal` is 0 bytes).
- It is not a replacement for our own probe: `upstream_check_status` is carried
  beside the repaired value so the two can disagree and be read as disagreement.
- It is not a licence: an ADULT or PUBLIC classification never grants download
  permission.

Reproduce with `python3 tools/mvp2/data/build_repaired_access.py`.
