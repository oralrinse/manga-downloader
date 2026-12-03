# MVP-2 Independent Audit

**Auditor:** independent (read-only on the repository; writes confined to `docs/mvp2/audit/`)
**Repository:** `H:\PersonalComputerSoftware\Code\repository\manga-downloader` (WSL `/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader`)
**Audit window:** 2026-12-03 18:24–18:50 (+08:00)
**Round under audit:** MVP-2, raw ledgers `docs/site-integration/raw/{downloads,regression,cbz-archive}-mvp2-20261203.*`

## 1. Scope and method

The brief was written for 24 promoted sources. While the audit ran, the round grew to 25, then 27
(`jjmhw.cc`, `leemiau.com`, `doujinx-h.com`), the matrix grew from 267 to 270 rows, and HEAD moved
from `503036b` to `c72e3bb` and then to two documentation commits (`4a1085e`, `29c443e`). This report
audits **the final state, 27 sources at HEAD `29c443e`**, and notes where an earlier state was
checked. Every claim below was re-derived with a command; prose in `docs/mvp2/` was not trusted.

Checks were run in WSL with `/home/larva/.local/go/bin/go`, `python3`, `/tmp/verify-cbz`, the RC
binaries in `/tmp/mvp2-rc4/`, and the real network through `http://127.0.0.1:10808`. Archive hashes
were recomputed with `hashlib.sha256`, not copied from the ledger. No source, ledger, archive, or git
history was modified; the only writes are this file, `checks.jsonl`, and the helper `_table.py`.

**Totals: 68 checks — 38 CONFIRMED, 26 WRONG, 4 UNVERIFIABLE.** Severity of the 26 WRONG findings:
S1 ×1, S2 ×4, S3 ×19, S4 ×2. Per-check detail, command and result are in `checks.jsonl`.

## 2. Delivery state

| Item | Value | Check |
|---|---|---|
| HEAD | `29c443e` "docs(mvp2): record the flag behaviour verified on the release candidate" | `git rev-parse --short HEAD` |
| RC commit | `c72e3bb`; `git diff --name-only c72e3bb HEAD -- '*.go'` is empty | CONFIRMED |
| Working tree | clean except this new `docs/mvp2/audit/` directory | `git status --short` |
| Promoted sources | 27, 924 pages, 432,284,813 bytes, 27 archives on disk | `python3 tools/mvp2/report_numbers.py` |
| Matrix | 270 rows, 203 LIVE, 196 L8, 197 distinct CBZ among LIVE | `gen_matrix.py --check`, `matrix-summary.txt` |
| Archive manifest | `make_sums.py --check`: 414 entries, 0 problems | CONFIRMED |

## 3. Claim-by-claim verdicts

### 3.1 Evidence vs disk (all 27, not only the 24 in the brief)

`python3 docs/mvp2/audit/_table.py` re-opened every `cbz_path`, recomputed sha256 and size, compared
them to `downloads-mvp2-20261203.jsonl`, and ran `/tmp/verify-cbz`.

| Claim | Verdict | Evidence |
|---|---|---|
| Every download row names an existing archive under `artifacts/.../mvp2-20261203/` | CONFIRMED | 27/27 exist; no fallback path needed |
| Byte size and sha256 match the row | CONFIRMED | 27/27 equal; `all_three_ok 27` |
| `verify-cbz` passes | CONFIRMED | exit 0 for 27/27 |
| §3 table matches the ledger | CONFIRMED | 27 rows, identical pages/bytes/sha256; totals 924 / 432,284,813 |
| Every archive's page count equals its image-entry count | CONFIRMED | 27/27, including covendasbruxonas 2/2 and azorafly 16/16 |
| The two `mangadl-short` markers are consistent with HEAD's packer | **WRONG (S3)** | `azorafly.com` has `pages=16 declared=16`; `packer/short.go:40-56` only mints the marker when `declared < 3`, so that archive cannot have come from the current binary |
| The short marker proves a chapter is genuinely complete | **WRONG (S2)** | `/tmp/verify-cbz` accepts `covendasbruxonas` 2-page archive at default; with `-min-pages 4` it fails. The number "declared" comes from the same page list the downloader fetched |
| The exact evidence build (`binary_sha256 712a4205...`) can be re-run | UNVERIFIABLE | no binary on disk has that sha (md4 e1dd3e, md5 976fb5, md6 833374, rc2 bf38c8, rc3 bc2e40, rc4 e07005) |

All 27 probes are reproduced in the hash table in §6.

### 3.2 L8 (two independent runs)

`regression-mvp2-20261203.jsonl` has 27 records.

| Claim | Verdict | Evidence |
|---|---|---|
| Each has `l8: true`, `identical_archive: true`, `differing_pages: 0` or `[]` | CONFIRMED | 27/27 |
| `run1_sha256 == run2_sha256` and page counts equal | CONFIRMED | 27/27 |
| Those runs can be independently re-compared from surviving run trees | UNVERIFIABLE | only 12/27 still have both run1/run2 trees: 108read, azorafly, covendasbruxonas, doujinx-h, jjmhw, kuroimanga, leemiau, leermanhwas, manga18fx, mangadass, mangadna, manwauu, speed-manga. All surviving pairs are byte-identical, but 15 cannot be rechecked |
| `jjmhw.cc` row metadata is truthful | **WRONG (S3)** | row says `timestamp 2026-12-03T18:00:00`, `git_head 503036b`; that commit was created 18:24:13. Actual run trees are 17:29:21/17:29:37 and both hash `0c0f369b...`. The files are genuine; the row time/head are backfilled. `binary_sha256 3ca566bf...` is not on disk |
| The sweep-family report's "108read already listed" statement is true | **WRONG (S3)** | `git show b6180b0:...site-test-matrix.csv` (233 rows) has no 108read row and no mvp2 domain at all; the two-run evidence for 108read is real, the duplicate rationale is not |

### 3.3 Independent-source recount

| Question | Verdict | Evidence |
|---|---|---|
| Is the "27" a deduplicated identity count? | **WRONG (S3)** | `tools/mvp2/report_numbers.py` computes `set(round hosts) - manual alias set`; it never imports or runs `dedupe.py`. The 27 is ledger arithmetic, not an identity-analysis result |
| Does `dedupe.py`'s clean set equal the 27? | **WRONG (S3)** | `identity-conflicts.csv` has 32 rows; its clean list includes `myreadingcomic.com` (not promoted) and omits `manwauu.cc`, `mangahub.us`, `jjmhw.cc`; the clean list is not the 27 |
| Do the 27 archives share a first page? | CONFIRMED no | 27 distinct first-page image hashes |
| Are the 27 distinct by CBZ sha256? | CONFIRMED | 27 distinct values; the six identical-sha pairs in the matrix are all older rounds |
| Is cross-round independence proven by content? | UNVERIFIABLE | only 145/203 LIVE archives are locatable by the `<domain>-*.cbz` glob; full image-set comparison across rounds was not possible, and a different CBZ hash is not proof |
| Are same-series/different-domain cases fully audited? | UNVERIFIABLE | `identity-manual.csv` (17 rows) and `identity-conflicts.csv` (32 rows) are consistent, but an exhaustive series-slug/image-content check was not completed |

Manual folds (7): `hentai20.ink→hentai20.io`, `jjmhw2.top/mxshm.top/mxs12.cc/ikanhm.top→jjmhw.cc`,
`mangafox.fun→mangahub.us`, `speed-manga.net→speed-manga.com`. `leemiau.com→leer.lectovela.com` is an
ENTRY_POINT, not a fold. Within the 27, the domains, shas and first pages are distinct; the claim that
this equals a completed independence analysis is not supported.

### 3.4 Matrix integrity

| Claim | Verdict | Evidence |
|---|---|---|
| CSV counts: 270 rows / 203 LIVE / 196 L8 / 197 distinct LIVE CBZ | CONFIRMED | Python scan and `matrix-summary.txt` agree |
| Summary text agrees with CSV | CONFIRMED | 270, 203 (38/161/4), L8 196, distinct 197, ALIAS 1 |
| `gen_matrix.py --check` says up to date | CONFIRMED | exit 0 |
| Round split: mvp2 = 27, older rounds separate | CONFIRMED | pre-round matrix 233 rows with none of the 27; 37 added = 27 mvp2 + 10 mvp |
| Any LIVE without verify-cbz pass | CONFIRMED none | 203/203 `verify_exit=0`, `cbz_on_disk` yes/archived |
| §7 duplicate-pair list is correct | **WRONG (S3)** | it lists `renrensm.com/.org` (shas `53350090...` vs `30610121...`, l8=no) and omits the real identical pair `aurorascans.com`/`qimanhwa.com` (`cd1fdb13...`). Real groups: aurorascans/qimanhwa, cnbzmg/twmanga, drakecomic.net/.org, genztoons/genzupdates, guya.cubari.moe/guya.moe, manhuabug/manhuathai |
| Download-row adapter attribution matches the matrix | **WRONG (S3)** | adapter is blank for 15 of 27 (108read, azorafly, covendasbruxonas, doujinmoon, hentai20.io, komiktap, kuroimanga, leermanhwas, manga18fx, mangadass, mangadistrict, mangadna, manhwaddict, petrotechsociety, topcomicporno), with `adapter_error` populated; §3 attributes tcb/plain-html to all of them |

### 3.5 Numbers in the reports vs the generators

`python3 tools/mvp2/report_numbers.py` (final HEAD) prints: matrix 270, LIVE 203
(GENERAL/ADULT/UNKNOWN **161/38/4**), L8 196, distinct CBZ in matrix 219, BLOCKED/HIST/UNREACH/ALIAS
24/22/20/1, ledger 3379, promoted 27, L8 records 27, new sources 27, pages/bytes **924 / 432,284,813**,
archives 27.

| Document claim | Generator | Verdict |
|---|---|---|
| `site-results.md:19-25`: 24 sources, 603 pages, 357,591,577 B, 24 archives | 27, 924, 432,284,813, 27 | **WRONG (S1)** — the same document's §3 table has 27 rows |
| `site-results.md:19-25`: GENERAL 158 | 161 (158+38+4=200, not 203) | **WRONG (S3)** |
| `README.md:23-25`: "This round contributed 24 of them" | 27 | **WRONG (S3)** |
| `README.md`: "164 already LIVE ... 29 no chapters" | ledger CLOSED_LIVE 42, CLOSED_LIVE_L7 119, CLOSED_LIVE_L8 51, CLOSED_NO_CHAPTERS 28 | **WRONG (S3)** |
| `site-results.md` §2: CLOSED_LIVE 164, CLOSED_LIVE_L8 37 | 42 and 51 (plus L7 119) | **WRONG (S3)** |
| L8 196, distinct LIVE 197, LIVE 203, matrix 270 | same | CONFIRMED |
| `build_all.py` stats `distinct_live_cbz_hashes` | 198 while matrix/report say 197; `verify_claims` only checks 196 grouped sites | **WRONG (S3)** |
| `build_all.py` + `verify_claims.py` pass | all checks passed, exit 0 | CONFIRMED |
| `make_sums.py --check` | 414 entries, 0 problems | CONFIRMED |
| The c72e3bb docs-only claim | `git diff ... -- '*.go'` empty; 17 changed files are docs/install/one-off scripts | CONFIRMED |

The mechanism of the S1 error is visible: `tools/mvp2/_update_numbers_final.py` (committed one-off)
does fixed-string substitutions on docs. It changed 24→27 in the §3 heading but left the §1 totals at
24/603, producing a document that contradicts itself.

### 3.6 Product claims (RC `c72e3bb`, `/tmp/mvp2-rc4/linux-amd64/manga-downloader`)

| Claim | Verdict | Evidence |
|---|---|---|
| `--version` = `Version: c72e3bb (v1.9.2-mvp2)` | CONFIRMED | exit 0 |
| `sites` in repo cwd = 282 rows | **WRONG (S3)** | 284 rows; 203 verified, matching the 270-row matrix |
| `sites` outside repo = 105 sites, 59 adapters | CONFIRMED | `env -i`, cwd `/tmp/audit-clean4`; digest `8f7344ca...` |
| `sites --content-rating all` / `ADULT` / `GENERAL` = 282 / 42 / 236 | CONFIRMED as behaviour (284 / 42 / 236 at final matrix) | doc's counts are one matrix revision stale |
| `sites --language zh-Hans` = 17 | CONFIRMED | 17 rows |
| `sites --status blocked` = 24 | CONFIRMED | 24 rows |
| `sites --json` exposes `generated_from`, `count`, `sites` | CONFIRMED | count 284 |
| Config rejects unknown keys | CONFIRMED | `json: unknown field "bogus_key"`, exit 1 |
| Config rejects credential-bearing proxy | CONFIRMED | exact plaintext-credentials refusal, exit 1 |
| Out-of-range chapter exits 1 with real bounds | CONFIRMED (exit/message) | `No chapters found ... "99": the series lists 25 chapter(s), 1..24` |
| The out-of-range message begins `Error:` | **WRONG (S3)** | no `Error:` prefix is printed |
| `--resume` on an archived chapter skips it | CONFIRMED | `already archived, skipping`, `skipped (--resume)`, exit 0 |
| Unrecognised URL exits 1 | CONFIRMED | `Error: site could not be identified: network or access error` |
| `output_dir` from config works and `-o` wins | CONFIRMED | 9,336,411 B, sha `73bb5827...`, verify OK, only flag dir written |

The install guide still advertises 57 adapters; the binary reports 59 (WRONG S3).

### 3.7 Code review

| Claim / question | Verdict | Evidence |
|---|---|---|
| Is the transform-validation order safe (packed bytes validated)? | CONFIRMED | `downloader/fetch.go:280` calls `fetchFileOnce(params, transform == nil)`, applies the transform, then `validateImage(...)` at `:295` on the transformed bytes |
| Are `Sec-Fetch-*` headers defensible (no cookie/token/JS challenge)? | CONFIRMED | `downloader/fetch.go:128-130`: static `Dest: image`, `Mode: no-cors`, `Site: same-site`; pinned in `fetch_accept_test.go`; no credentials or challenge handling |
| Is the Tcb page-loss guard bypassable? | **WRONG (S2)** | `grabber/tcb.go:218-221`: when `#single-pager option` is empty, `pageURLs = append(pageURLs, tchap.URL)`. A multi-page chapter whose list was not parsed becomes one page with `lostPages=0`, and the archive is accepted |
| Does the manhva REST path skip the guard? | **WRONG (S2)** | `grabber/tcb.go:195-207` returns a Chapter with `PagesCount: int64(len(apiPages))` before the guard can compare against anything |
| Is there any comparison with the chapter index expected page count? | **WRONG (S2)** | `grabber/tcb.go:286` sets `PagesCount: int64(len(pages))` from the same list; no independent expected count exists, so a truncated list is self-consistent |
| Can the short-chapter rule let a truncated chapter pass? | **WRONG (S2)** | `packer/short.go:40-56`: `declared := chapter.PagesCount`; marker minted when `declared<3`, `len(Pages)==declared`, `len(Files)==declared`. For Tcb `PagesCount` is derived from the fetched list, so 1–2 pages pass as a genuine short chapter, and `verify-cbz` accepts the marker at the default floor (proven with `covendasbruxonas`) |
| Does `progressMu` cover every write to `progressOutput`? | **WRONG (S4)** | `cmd/root.go:167-178` locks around `printProgress` only; mpb is built with `mpb.WithOutput(barOutput)` at `cmd/root.go:488-496`, and `barOutput == progressOutput` on a terminal, so the renderer writes outside the mutex |
| Do normal and race tests pass? | CONFIRMED | `go test ./...` all 17 packages ok; race subset ok |
| Any removed assertions / min-pages relaxation? | CONFIRMED none | diff `b6180b0..HEAD -- '*.go'` 31 files, +4610/−99; no `t.Skip`, no removed assertion |
| `cmd/sites.go` 747 lines; native 54→55 | **WRONG (S3)** | actual 745 lines; actual native fixture 53→55 |

The Tcb/short-marker pair is the most serious product defect: a reader that loses its page list can
still produce a small, internally consistent archive that every check accepts.

### 3.8 Fake evidence and historical protection

| Claim | Verdict | Evidence |
|---|---|---|
| No hardcoded numbers or unrun evidence | **WRONG (S2)** | no skipped tests or invented runs were found, but `tools/mvp2/_update_numbers_final.py` hardcodes doc replacements; it left the §1 totals at 24/603 while changing §3, so the published document contradicts the generator |
| No `min-pages` lowering | CONFIRMED | no such change in the diff; `verify-cbz` default remains 3 |
| P24/P25 archives and raw ledgers untouched | CONFIRMED | no p24/p25 path in `git diff b6180b0..HEAD`; dirs dated 04:48/11:33 have no file newer than 17:00 |
| No reset/clean/force-push | CONFIRMED | reflog has no reset/clean after 17:00 (last 2026-11-30); branch ahead of upstream, no push |
| `MangaResources` not written | CONFIRMED | `manga.db` 2026-11-29 01:03:55, `-wal` size 0 (11:21), only `-shm` 18:37:33 — read-only open, no data write |
| No secrets/cookies/tokens/private credentials | CONFIRMED | grep found none; proxy strings are `http://127.0.0.1:10808`; only noise is third-party HTML under `agents/unrecognised/_work/ajax/` |
| `_*.py` one-offs harmless and documented | **WRONG (S4)** | 22 committed one-offs; several mutate source/docs/ledgers if rerun (`_drop_mirrors.py` moves archives, `_revert_flatcard.py` edits `downloader/validate.go`, `_update_*` rewrite docs); only `_revert_flatcard` is mentioned in `engineering.md:51` |

### 3.9 Install claims

| Claim | Verdict | Evidence |
|---|---|---|
| `install.md` hashes match the shipped RC | CONFIRMED | linux `e070056e...` 27,635,901; arm64 `67906673...` 26,178,423; win `bfb2ec73...` 28,334,592; verify `d1483e22...` 12,921,982; verify.exe `151f8af6...` 13,386,240 |
| `sha256sums.txt` / `build-matrix.csv` match | CONFIRMED | same five values |
| Build is reproducible | CONFIRMED | rebuilding c72e3bb with `tools/mvp2/package/build.sh` produced exactly those hashes |
| arm64 is build-only | CONFIRMED | `file` = aarch64; execution = `Exec format error` (126); no qemu |
| Clean-env run is reproducible | CONFIRMED | `env -i HOME=/tmp/audit-home4` from `/tmp/audit-clean4`: version, 105 sites, download sha `73bb5827...`, verify OK; HOME stayed empty |
| `install-verification.md` header names the verified RC | **WRONG (S3)** | lines 8–9 say section 12 re-runs against `503036b`; §12's heading, hashes and build command are all `c72e3bb` |
| `build-info.txt` describes the shipped RC | **WRONG (S3)** | still embeds b6180b0 (mtime 17:18) |

## 4. Findings by severity

### S1 — breaks the delivery's truthfulness

1. **`site-results.md:19-25` understates the round's own evidence.** It says 24 sources, 603 pages,
   357,591,577 B, 24 archives, while the generator says 27 / 924 / 432,284,813 / 27 and the same
   file's §3 table lists 27 rows. Cause: `tools/mvp2/_update_numbers_final.py` patched the §3 heading
   but not the §1 totals. A reader of §1 would believe the round delivered 24 sources when it
   delivered 27, and would get the wrong byte/page totals.

### S2 — a real defect a user would hit

2. **Tcb page-loss guard can be bypassed (AUD-049).** `grabber/tcb.go:218-221`: if
   `#single-pager option` is empty, the URL list falls back to `append(tchap.URL)`, so a multi-page
   chapter with an unparsed reader becomes one page with `lostPages=0` and is archived. The guard at
   `grabber/tcb.go` only counts fetch/parse failures, never compares against the chapter index.
3. **Manhva REST path returns before the guard (AUD-049).** `grabber/tcb.go:195-207` builds
   `PagesCount: int64(len(apiPages))`; `grabber/tcb.go:286` derives `PagesCount` from the same list,
   so a truncated API response is self-consistent.
4. **Short-chapter marker is self-declared, not independent (AUD-006/AUD-050).**
   `packer/short.go:40-56` trusts `chapter.PagesCount`; Tcb sets it from the same page list. A 1–2
   page truncation mints `mangadl-short:v1 pages=N declared=N`, and `/tmp/verify-cbz` accepts it at
   the default floor. `-min-pages 4` is the only thing that rejects `covendasbruxonas` 2-page archive.
5. **Hardcoded doc patching produced false published numbers (AUD-056).**
   `tools/mvp2/_update_numbers_final.py` replaces fixed strings; one replacement changed §3's heading
   to 27 but left §1 at 24/603. This is the mechanism of the S1 finding.

### S3 — documentation inaccuracies

6. `site-results.md` §7 lists `renrensm.com/.org` as identical (shas differ) and omits the real
   `aurorascans.com`/`qimanhwa.com` pair (AUD-023).
7. `site-results.md` §1 content-rating GENERAL is 158 vs generator 161 (AUD-026).
8. `README.md` says the round contributed 24 of 27, and 164 LIVE / 29 no chapters vs ledger 42/51/28
   (AUD-027, AUD-028).
9. `site-results.md` §2 closure labels (CLOSED_LIVE 164, L8 37) do not match the ledger (42, 51)
   (AUD-029).
10. `build_all.py` stats says 198 distinct LIVE CBZs; matrix/report say 197 (AUD-030).
11. Matrix `adapter` is blank for 15 of 27 downloads, yet §3 attributes adapters to all (AUD-024).
12. `jjmhw.cc` ledger row timestamp/git_head predate the commit it names (AUD-010).
13. Sweep-family report's "108read already listed" is false against the pre-round matrix (AUD-011).
14. `report_numbers.py`'s "independent sources" is ledger arithmetic, not `dedupe.py` (AUD-013), and
    `dedupe.py`'s clean set is not the 27 (AUD-014).
15. `azorafly.com` carries a 16-page `mangadl-short` marker that HEAD's packer cannot emit (AUD-005).
16. `product-results.md` says 282 sites; binary says 284 (AUD-035).
17. Product §3 adds an `Error:` prefix that is not printed (AUD-043).
18. `cmd/sites.go` 745 not 747; native fixture 53→55 not 54→55 (AUD-054, AUD-055).
19. `install-verification.md` lines 8–9 say section 12 verifies `503036b`, while §12 is `c72e3bb`
    (AUD-066); `build-info.txt` still b6180b0 (AUD-067).
20. `install.md` says 57 adapters; binary says 59 (AUD-068).

### S4 — nits

21. `progressMu` does not cover mpb's `WithOutput(progressOutput)` writes (AUD-051).
22. 22 committed `_*.py` one-offs, several destructive if rerun, effectively undocumented beyond
    `_revert_flatcard` (AUD-061).

### UNVERIFIABLE

23. The exact evidence build `712a4205...` is gone; the 27 rows cannot be re-run with the binary
    that produced them (AUD-007).
24. 15 of 27 L8 run pairs have no surviving run trees (AUD-009).
25. Cross-round full-content independence is not checkable: only 145/203 archives are locatable by
    the archive-glob convention (AUD-016).
26. Same-series/different-domain exhaustion was not completed (AUD-017).

## 5. Independent-source recount

- Promoted rows: **27**. Ledger hosts: **27**. Distinct CBZ sha256: **27**. Distinct first-page
  image hashes: **27**.
- Manual alias folds: **7** (`hentai20.ink→hentai20.io`; four jjmhw mirrors; `mangafox.fun→mangahub.us`;
  `speed-manga.net→speed-manga.com`). `leemiau.com→leer.lectovela.com` is an entry point, and
  `leer.lectovela.com` is not one of the 27, so no double count arises from it.
- Matrix duplicate-sha groups are all cross-round and none contain an mvp2 row: aurorascans/qimanhwa,
  cnbzmg/twmanga, drakecomic.net/.org, genztoons/genzupdates, guya.cubari.moe/guya.moe,
  manhuabug/manhuathai.
- Within this round the 27 look independent by URL/domain, CBZ hash and first-page hash. They are
  **not** proven independent by content: re-encoded or repackaged same chapters would have different
  CBZ hashes, and the archive-glob convention only located 145 of 203 LIVE archives for cross-round
  comparison. The honest statement is "27 distinct promoted domains with distinct artifacts", not
  "27 independently verified sources".

## 6. Per-domain recomputed hash table (27 archives)

Recomputed with `docs/mvp2/audit/_table.py`; `verify` is `/tmp/verify-cbz` exit code. All rows also
matched the ledger's `cbz_bytes` and `cbz_sha256`.

| # | domain | pages | bytes | sha256 (recomputed) | verify |
|---|--------|-------|-------|---------------------|--------|
| 1 | 108read.com | 60 | 15597802 | `b90468e0dc1cb17c4a483f64e8cf42051740cbe26556548f1ad5c0b20d092490` | 0 |
| 2 | azorafly.com | 16 | 37964396 | `1b9ac6d47a5f1735e49401fd651f321fb34aa462d3830af7bb257cbd5025e133` | 0 |
| 3 | bymichiby.com | 54 | 10863811 | `fc7dcbc7b14c4f9fe825a3d21d0d99fbc5fb4594c2751d37b6bbd52d76d150bb` | 0 |
| 4 | cafecomyaoi.com.br | 37 | 18753355 | `fc832f754f899c8a72f506c9faf559da97664170f19aa6423b88cf9dba0d5008` | 0 |
| 5 | covendasbruxonas.com | 2 | 6955045 | `a2f826420738320e9ef2c9f0a41a9fe65d90791fe709c001aec8f234801c49d5` | 0 |
| 6 | doujinmoon.com | 46 | 22653472 | `3544da63df18007faa888ede0bc5ae62b4ed8c36e71fd50b53b9897926a94b0e` | 0 |
| 7 | doujinx-h.com | 60 | 13900323 | `beb3bd47a1640f794b47baf289adabf564349a106274fad20e46bf0bba30719e` | 0 |
| 8 | euphoriascan.com | 8 | 5565310 | `7eb0fb07209d92b10b75e9e6826bb34f83e92ac05d1d78523c40b757bafdc71d` | 0 |
| 9 | god-doujin.com | 7 | 32601309 | `bed789f35050d87c49ea55a28c9577939a53ffcccd4223d19a71f25aef2f9f69` | 0 |
| 10 | hentai20.io | 15 | 12324752 | `7b01d0f5fe655ede7abe2e6433d9e3c7f766b0620000528759cec857c818e0d0` | 0 |
| 11 | jjmhw.cc | 220 | 19940100 | `0c0f369b28845361ffed28ef7c3dcf1e4a1794a06e8241f34baeefcbe0957127` | 0 |
| 12 | komiktap.info | 13 | 8708279 | `6e98878bbbc1aea7115a773e4b7873a45b24a4da24a76f6f5cffeb3af41bbca7` | 0 |
| 13 | leemiau.com | 41 | 40852813 | `54eba63f43cffa8ba31e4acc896a2dc45750e9b5d2a14100c61a9f7c9297e001` | 0 |
| 14 | leermanhwas.com | 7 | 9251039 | `18dbec82b48f78281895a20e5362d0ad92259b2f94cc829e40560c34ac952a2d` | 0 |
| 15 | manga18fx.com | 20 | 6083994 | `70dcc569ffadbb54f6a881a811979982aa6a7147a18633480a78fd3a81640f9a` | 0 |
| 16 | mangadass.com | 24 | 7899108 | `d57842d6e8fe04bf1515670ffa21039c5a4b7828254c3b3cee5a3f76dcc7d8de` | 0 |
| 17 | mangadistrict.com | 45 | 41092907 | `5ddff5b44952faf0c13662cce010d3b4178107e62593ddbb64a4a7e8e8502bf9` | 0 |
| 18 | mangadna.com | 14 | 7127777 | `5149040ac4b3c696efdeb224fdffc1d4bae83369b562ccce776f7ec634e70b38` | 0 |
| 19 | mangahub.us | 6 | 1254223 | `0135520125e9c3fd27498c5fc1967c2fe1a5a63d0712850f33af440c4318c60c` | 0 |
| 20 | manhwaddict.com | 14 | 13369863 | `47f7fdb306d477de07ab8fc839ce3769bd4cb881c6608f3f948a78c24d5d6b99` | 0 |
| 21 | manwauu.cc | 60 | 9336411 | `73bb582783d22e6fb4886cec45b9a35f26f3d9e3cb261802479206e5c1eec37e` | 0 |
| 22 | mihentai.net | 65 | 14162976 | `4a912495d0f83481631aac02d6a20d3ecb2d907ec25970f9d48e90815c4603b1` | 0 |
| 23 | moondaisyscans.pro | 7 | 21273812 | `2f6c88a7e1ad0f107de10819c274d911df776cf8ec549dff4dff99b2890904b0` | 0 |
| 24 | petrotechsociety.org | 17 | 1185553 | `b3f8e7c0545000fe2fa03f06052a4fe3e3e0163469dbcaf92b3e8d50a29855f3` | 0 |
| 25 | speed-manga.com | 23 | 12156203 | `baca9683b04e6ceb727a1e995f39736ccc2647578ee6c972ab6f5813c0fd0b38` | 0 |
| 26 | topcomicporno.com | 39 | 12683210 | `4618b4593fc039513dfb597ab659f954579316b6429278b94a0891d8b6335e34` | 0 |
| 27 | www.kuroimanga.com | 4 | 28726970 | `6e37348e884a83b64b8d4330cc14d9090724ee4c7557ef507a7b82fba6c64998` | 0 |

## 7. Final verdict

The **files are real and internally consistent**: every one of the 27 archives exists, matches the
ledger byte-for-byte and hash-for-hash, passes `verify-cbz`, and has an L8 record whose two hashes
agree. The matrix, the generators, the release build and the clean-environment install all reproduce.
The product surface (version, site directory, filters, config validation, resume, error exits) largely
does what `product-results.md` says.

The **claims are not fully true**. `site-results.md` still publishes 24 sources / 603 pages /
357,591,577 B while its own §3 table and the generator say 27 / 924 / 432,284,813; the README repeats
the "24" and wrong closure counts; §7 names a non-identical mirror pair and misses a real one; 15
adapter cells are blank while the prose attributes adapters to them; and the ledger's `jjmhw.cc` row
carries a timestamp and commit that postdate the run it describes by 55 minutes. Worse than the
bookkeeping, the code has a real page-loss hole: the Tcb fallback can archive an unparsed multi-page
chapter as one page, the manhva path builds `PagesCount` from the same truncated list, and the
short-chapter marker then certifies the truncated result as complete. That is an S2 defect a user can
hit, not a documentation nit.

The 27 are distinct domains with distinct artifacts, but the round has not proved they are 27
independent sources: `report_numbers.py` counts ledger hosts minus manual aliases, `dedupe.py` was not
used for the claim, and cross-round content comparison is incomplete. **Verdict: the delivery's raw
evidence is genuine, but its headline numbers are wrong, its independence claim is overstated, and
its page-completeness guard has a bypass. It does not hold as stated.**

The one thing I am least sure about is the independence of the 27. The first-page hashes are all
distinct, but only 145 of 203 LIVE archives could be located for cross-round comparison, and a
re-encoded same chapter would have a different CBZ hash. A full image-set (or perceptual) comparison
across all rounds is what would settle it; I could not complete that within this audit.
