# MVP-2 audit disposition

The independent auditor (`auditor-mvp2`, read-only, wrote only this directory)
delivered `final-audit.md` (325 lines) and `checks.jsonl` (68 checks):
**38 CONFIRMED / 26 WRONG / 4 UNVERIFIABLE**, severity S1 ×1, S2 ×4, S3 ×19, S4 ×2.

This page records what the Lead did with every finding. Nothing here rewrites the
auditor's file; the verdicts below are the Lead's, with the evidence that closed
each one.

## S1 — false headline numbers

`site-results.md` §1 said 24 sources / 603 pages / 357,591,577 B / 24 archives
while its own §3 table and `report_numbers.py` said 27 / 924 / 432,284,813 / 27.
Cause: `_update_numbers_final.py` patched the §3 heading but not §1.

**Fixed.** §1 now reads 27 / 924 / 432,284,813 / 27 and GENERAL 161. §2's closure
labels now match the ledger (CLOSED_LIVE 42, CLOSED_LIVE_L7 119, CLOSED_LIVE_L8 51).
The replacement was done by `tools/mvp2/_fix_docs_audit.py`, which asserts every
anchor so a stale file fails loudly instead of keeping a wrong number.

## S2 — real defects a user would hit

| # | finding | disposition |
|---|---|---|
| a | `grabber/tcb.go` fell back to the chapter URL when `#single-pager option` yielded nothing, archiving a multi-page chapter as one page with `lostPages == 0` | **Fixed.** The fallback now applies only when the page has no pager element at all; a pager with no parsed URL is an error. Test: `TestTcbFetchChapterRefusesUnparsedPager`. |
| b | `manhvaReaderPages` returned with `PagesCount = len(apiPages)`, so a truncated API response was self-consistent | **Fixed.** It also decodes `pagination.total_pages` and refuses when the declared total differs. Test: `TestManhvaReaderRefusesTruncatedPageList`. |
| c | the short-chapter marker is self-declared, so a 1–2 page truncation that survives the guards would mint `mangadl-short:v1` and pass `verify-cbz` | **Documented, not silently fixed.** The marker can only be honest about what the reader declared. `remaining-issues.md` #17 now says a short archive is L7 evidence plus a note, never proof of completeness, and that `verify-cbz -min-pages 4` is the only independent rejection. |
| d | hardcoded doc patching produced the S1 numbers | **Fixed** — the replacement scripts assert their anchors, and §1 is now derived from the generator's numbers. |

Regression after (a) and (b): rebuilt binary reproduced eight Tcb archives byte for
byte — flash-manga `b302db802826ede3`, hotcabaretscan `dbe8bf9ef309ef6e`,
inu-manga `5e58896860e50754`, kanzenin `36209c72756ba5f9`, manhwaddict
`47f7fdb306d477de`, hentai1 `429eee21862b5c15`, nhentaiyaoi `609d6ffc8ccd2b08`,
yurionair `cf581e64e8f8daea` — and mangarama's manhva path (`ac3dbe7a10e53c92`).
8 checked, 0 differences, so the guards reject only chapters that really lost
pages.

## S3 — documentation inaccuracies (19)

| # | finding | disposition |
|---|---|---|
| 6 | §7 duplicate-pair list wrong (`renrensm.com/.org`, missing aurorascans/qimanhwa) | Fixed: the six real groups are listed. |
| 7 | GENERAL 158 vs 161 | Fixed. |
| 8 | README "24 of them", "164 already LIVE / 29 no chapters" | Fixed: 27, and the ledger bullet is now generated from `remaining-ledger.csv` and asserted to sum to 3,379. |
| 9 | §2 closure labels 164 / 37 | Fixed: 42 / 119 / 51. |
| 10 | `stats.json` 198 distinct LIVE CBZ vs matrix 197 | Documented: groups vs rows, both derivations are printed in `stats.json`, and §7 explains the one-group difference. |
| 11 | adapter blank for 15 of 27 rows while §3 attributes adapters to all | Fixed: §3 states that `–` means the host stopped answering before re-identification and the adapter totals describe the identified subset only. |
| 12 | `jjmhw.cc` timestamp/`git_head` predate the commit they name | Fixed at the data: `git_head` = `d5eb54a` (the HEAD the worktree carried), timestamp = archive mtime (17:29:21), plus a `build` field and note saying the adapter was committed later in `96220d1`. |
| 13 | sweep-family "108read already listed" is false against the pre-round matrix | Fixed in the agent's report with an explicit correction: those rows entered the matrix during this round. |
| 14 | "27 independent" is ledger arithmetic, not `dedupe.py` | Documented in §3: how the number is derived, that `dedupe.py`'s clean set differs, and what a stricter proof would require. |
| 15 | `azorafly.com` carries a 16-page short marker HEAD's packer cannot emit | Documented as `remaining-issues.md` #18: earlier build, re-download before quoting the comment. |
| 16 | `product-results.md` 282 vs 284 | Fixed. |
| 17 | invented `Error:` prefix | Fixed. |
| 18 | `cmd/sites.go` 747 vs 745; native fixture 53→55 | Fixed (745). |
| 19 | `install-verification.md` says §12 verifies `503036b`; `build-info.txt` still b6180b0 | Fixed: §12 was rewritten for the final candidate `b3d5541` (the audit-closure commit, rebuilt because it adds the two reader guards), and `build-info.txt` was regenerated with `go version -m` from the five shipped artifacts — 5/5 `vcs.revision=b3d5541…`, 5/5 `vcs.modified=false`. |
| 20 | `install.md` 57 vs 59 adapters | Fixed at all four occurrences. |

## S4 — nits (2)

| # | finding | disposition |
|---|---|---|
| 21 | mpb bar writes outside `progressMu` | Documented as `remaining-issues.md` #19. The race detector is clean because mpb owns its own synchronisation; the two writers are still not serialised, and a future refactor should give the bar one owner. |
| 22 | 22 one-off `_*.py` scripts are effectively undocumented | Documented as `remaining-issues.md` #20, with the reason they are kept (they are this round's reproduction trail) and a hygiene task for later. |

## What stayed UNVERIFIABLE

The auditor could not re-run the evidence build (`712a4205…` is gone), 15 of 27 L8
pairs have no surviving run trees, cross-round content independence is only
checkable on 145 of 203 locatable archives, and no exhaustive same-series /
different-domain sweep was done. Those limits are stated in
`remaining-issues.md` and in the report's own numbers; the Lead did not paper over
them. The auditor's least-certain item — whether all 27 are truly independent —
remains the honest weak point of the round: domain, CBZ hash and homepage image
hash are pairwise different, which is strong but not a full perceptual comparison.

## How the fixes were applied

Each correction is a small, re-runnable script that asserts its own anchors, so a
stale paragraph fails loudly instead of being silently skipped:

- `tools/mvp2/_fix_docs_audit.py` — S1 headline, §2 closure table, §7 duplicate
  pairs, README bullet, `product-results.md` counts, `install.md` adapter count
  and transcript provenance.
- `tools/mvp2/_fix_docs_audit2.py` — adapter-attribution note, the 198/197 basis,
  `engineering.md` §8, four new `remaining-issues.md` entries.
- `tools/mvp2/_fix_docs_audit3.py` — `cmd/sites.go` line count, the sweep-family
  correction, and the derivation note for the 27-source count.
- `tools/mvp2/_fix_readme_ledger.py` — rebuilds the README closure sentence from
  `remaining-ledger.csv` and asserts the listed states sum to the row count.
- `tools/mvp2/_fix_jjmhw_provenance.py` — the `jjmhw.cc` timestamp/`git_head`
  correction, also touching the archive CSV note.

The Go fixes live in `grabber/tcb.go` with their regressions in
`grabber/tcb_manhva_test.go`; `tools/mvp2/regress.sh` carries the `www.`
normalisation. Everything else in the audit was documentation and is listed above.
