# Independent audit of the p24 archive

Run by a subagent that did not write any of the code or collect any of the
evidence. Its job was to try to falsify the round's claims with its own tools.

## Verdicts

| check | result |
|---|---|
| archive files vs `SHA256SUMS.txt` | same name set, `sha256sum -c` 22/22 OK |
| every archived CBZ re-verified with `verify-cbz` | 22/22 exit 0 |
| the round's new domains are all present | 7/7 at the time of the audit (the round later grew to 28 files) |
| adult domains kept out of the archive | no hit (the only "match" was `18+` inside a timestamp) |
| download ledger records consistent with disk | 22/22 `LIVE`, `verify_exit=0`, non-empty `cbz_sha256` matching the file |
| L8 records | 17/17 `l8: true`, two distinct run directories, identical archive sha256, `differing_pages: 0` |
| matrix regenerated cleanly | 215 rows / 148 live / 142 L8, `gen_matrix.py --check` exit 0 |
| code spot check: entry selection | `grabber/plainhtml.go:409-426` picks the first entry that yields chapters (`rowsYieldChapters` at `:678-693` via `rowChapter` `:607`); rows-only entries fall back (`:423-429`) |
| code spot check: pagination | `appendPaginatedPages` (`:752`) reads `a#nextPage[href]` (`:753`), cap `readerPaginationLimit = 60` (`:740`), rejects foreign hosts and repeated URLs (`:769-772`) |
| independent re-download | `https://hxy4.com/manhua/125930` chapter 40: 25 pages / 7,124,251 B / sha256 `ef736c047ea77e3f8d0e755b66a0b85d1825c674acb3e2132be744bea51654b4`, byte-identical to the archived `hxy4-com-ef736c047ea7.cbz` |

Ten checks, nine confirmed, one partially rebutted: the work tree was dirty
while the audit ran, because two editors were active in parallel. The auditor
established that the dirt came from concurrent edits, not from the commit under
test.

## Risks it flagged

- Numbers are a moving target while other work continues; this audit pins the
  state at commit `1e39635`.
- Only `hxy4.com` was re-downloaded by the auditor; the other archives are
  backed by ledger consistency plus `verify-cbz`.
- L8 entries were checked for internal consistency (same sha, same page names),
  not re-run by the auditor.
- `origin/ai/rework` may be behind the local branch, so an external reader may
  not see the same tree.
- The adult filter is domain/keyword based, so it can miss an unfamiliar host.

## Environment gaps it hit

`unzip` is not installed in this WSL image (the auditor counted zip entries with
python's `zipfile` instead). `grep` and `grep -c` exit 1 on no match, and
`git merge-base --is-ancestor` exits 1 for a legitimate negative answer; both
were reported as benign rather than as failures.

## Follow-up taken

The audit's two open items were closed after it finished: the round archive grew
from 22 to 28 CBZ (all re-verified with the p24l build, 28/28 `sha256sum -c` OK)
and the report's headline numbers now come from `tools/p24/sync_report.py`, so
they cannot drift from the matrix again.
