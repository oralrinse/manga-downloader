# Windows-native release-candidate acceptance

Run: 2026-12-04, PowerShell 7.7.0, branch `ai/rework`, repository HEAD `eca8193b17336be16d097b08bc8ba8fa8d24d08d`.

Candidate: `v1.9.6-mvp2`, build `9e4a74a`.

Command variables below expand exactly as follows: `$exe` = `H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp2-dist-9e4a74a\manga-downloader-windows-amd64.exe`; `$verify` = the adjacent `verify-cbz.exe`; `$url` = `https://manhua.zaimanhua.com/details/81759`; `$proxy` = `http://127.0.0.1:10808`. Path placeholders expand under `C:\Users\larva\AppData\Local\Temp\manga win 验收\`: `<selection>`, `<audit-bundle>`, `<audit-quarantine>`, and `<temp>` are their same-named subdirectories. `<config.json>` and `<bad-config.json>` were the temporary files `docs\mvp2\agents\codex\win\acceptance-config.json` and `acceptance-config-unknown.json`, removed after the run. The transcript records every literal expanded invocation.

The read-only working-tree evidence CSV had advanced before this acceptance: 286 data rows, 219 `LIVE_DOWNLOAD_VERIFIED`, 212 `l8=yes`, exactly one above the requested frozen reference (285 / 218 / 211). The observed `sites` footer is therefore 316/219. This is an input-baseline FAIL, not a product defect; no matrix or ledger file was modified here.

## Version/help

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Version | `& $exe --version` | 0 | `Version: 9e4a74a (v1.9.6-mvp2)` | PASS | — |
| Outdated notice | `& $exe --version` | 0 | `App is outdated. Download latest (28.0.0)` | PASS | Non-blocking. |
| Root help | `& $exe --help` | 0 | `Usage: manga-downloader [flags] [url] [ranges]` | PASS | — |
| Top-level helps | `& $exe <catalog|completion|help|profiles|search|sites|status|version> --help` | 0 each | All eight printed usage. | PASS | — |

## Site directory

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Default | `& $exe sites` | 0 | `316 site(s) · verified 219 · historical 22 · identified 31 · blocked 24 · unreachable 20` | PASS | Matches current input. |
| Frozen counts | `& $exe sites` plus read-only CSV count | 0 | Current 286/219/212; requested 285/218/211. | FAIL | Evidence input advanced by one. |
| Verified | `& $exe sites --status verified` | 0 | `219 site(s) · verified 219` | PASS | — |
| Adult | `& $exe sites --content-rating ADULT` | 0 | `46 site(s) · verified 39 · identified 5 · blocked 1 · unreachable 1` | PASS | — |
| All | `& $exe sites --content-rating all` | 0 | Same 316-site footer. | PASS | — |
| TCB | `& $exe sites --adapter tcb` | 0 | `49 site(s) · verified 49` | PASS | — |
| zh-Hans | `& $exe sites --language zh-Hans` | 0 | `17 site(s) · verified 5 · identified 9 · blocked 2 · unreachable 1` | PASS | — |
| JSON | `& $exe sites --json` | 0 | `"count": 316`, `"adapter_count": 63` | PASS | — |
| Evidence copy | `& $exe sites --evidence-csv "$env:TEMP\manga-downloader-site-test-matrix-win-acceptance.csv"` | 0 | Same 316/219 footer. | PASS | — |

## Search

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Real title | `& $exe search '女友是触手怪' --site zaimanhua` | 0 | Returned `details/81759`. | PASS | — |
| No result | `& $exe search 'QZXJ987654321NOEXIST' --site zaimanhua` | 0 | `no results (1 providers searched)` | PASS | Success by contract. |
| Search proxy | `& $exe search '女友是触手怪' --site zaimanhua -x $proxy` | 1 | `unknown shorthand flag: 'x'` | FAIL | Search does not accept the product proxy flag. |

## Chapter selection

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| `1` | `& $exe -x $proxy -o <selection> --resume $url 1` | 0 | `Selected 1 of 30 ...: 1` | PASS | — |
| `1-2` | Same with `1-2` | 0 | `Selected 2 ...: 1-2` | PASS | — |
| `2,4` | Same with `2,4` | 0 | `Selected 2 ...: 2, 4` | PASS | — |
| `4-2` | Same with `4-2` | 0 | `Selected 3 ...: 2-4` | PASS | Normalized. |
| `24.3` | Same with `24.3` | 1 | `No chapters found` | PASS | — |
| `999` | Same with `999` | 1 | `No chapters found` | PASS | — |
| Missing integer `31` | Same with `31` | 1 | No match although listed bounds are `1..32`. | PASS | — |

## Download

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Single, CJK/space path | `& $exe -x $proxy -o "$env:TEMP\manga win 验收\selection" $url 1` | 0 | Saved `女友是触手怪 1 - 第01话 女友的身体裂开了.cbz`. | PASS | — |
| Bundle | `& $exe -x $proxy -o <audit-bundle> -b $url 1-2` | 0 | Saved `女友是触手怪 1-2 - bundle.cbz`. | PASS | — |

## Resume

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Skip/no rewrite | `& $exe -x $proxy -o <selection> --resume $url 1` | 0 | `already archived, skipping`; `MTIME_UNCHANGED: True` | PASS | — |

## Quarantine

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| 128-byte existing CBZ | `& $exe -x $proxy -o <audit-quarantine> --resume $url 1` | 0 | Moved to `.cbz.corrupt`, then saved a 7,577,330-byte replacement; corrupt copy stayed 128 bytes. | PASS | — |

## Config precedence

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| File over default | `& $exe --config <config.json> --resume $url 1` | 0 | File output contains CBZ; file proxy worked without `-x`. | PASS | — |
| Env over file | Set `MANGA_DOWNLOADER_OUTPUT_DIR`, `...CONCURRENCY=3`, `...PROXY`; run preceding command. | 0 | Environment output contains CBZ. | PASS | — |
| CLI over env | `& $exe --config <config.json> -o <cli-output> --resume $url 1` | 0 | CLI output selected and skipped there. | PASS | — |
| Unknown key | `& $exe --config <bad-config.json> $url 1` | 1 | `json: unknown field "unknown_key_for_acceptance"` | PASS | — |

## Exit codes

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Success | `& $exe --version` | 0 | Version printed. | PASS | — |
| Failure | `& $exe -x $proxy https://example.invalid/not-a-manga 1` | 1 | `site could not be identified` | PASS | — |
| Partial | No safe known mixed-success public range was available within budget. | — | No exit-3 run. | NOT-TESTED | Needs Lead's known evidence case. |
| Error-with-zero audit | All exercised error/FAIL paths | 0/1 | Every error returned 1; no tested error returned 0. | PASS | Scoped to tested paths. |

## `verify-cbz.exe`

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Good | `& $verify <good.cbz>` | 0 | `OK` | PASS | — |
| Truncated | `& $verify <128-byte.cbz>` | 1 | `not a valid zip file` | PASS | — |
| Ordinary 2-page | `& $verify <ordinary-2-page.cbz>` | 1 | `only 2 image entries, expected at least 3` | PASS | — |
| Declared 2-page/default | `& $verify <declared-short.cbz>` | 0 | `short chapter: 2 page(s), declared by the site reader` | PASS | — |
| Declared 2-page/explicit 3 | `& $verify -min-pages 3 <declared-short.cbz>` | 0 | Same acceptance. | PASS | Help confirms 3 is the default floor. |
| Bundle | `& $verify <bundle.cbz>` | 0 | `OK` | PASS | — |

## Unicode/space paths

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| CJK, emoji, long path | `& $exe -x $proxy -o <319-char-CJK-path> -t '{{.Series}} 😀 {{.Number}}' $url 1`; verify result | 0/0 | Saved `女友是触手怪 😀 1.cbz`; verifier `OK`; full path length 335. | PASS | — |
| `:*?` filename characters | `& $exe -x $proxy -o <temp> -t '{{.Series}} 😀 :*? {{.Number}}' $url 1` | 1 | Rename: `The parameter is incorrect`; zero-byte `.女友是触手怪 😀 ` remained. | FAIL | No Windows filename sanitization; residue left. |

## Proxy handling

| Check | Exact command | Exit | Observed output | Verdict | Cause |
|---|---|---:|---|---|---|
| Working proxy | Downloads with `-x http://127.0.0.1:10808` | 0 | Archives saved. | PASS | — |
| Dead proxy | `& $exe -x http://127.0.0.1:1 -o <temp> $url 1` | 1 | `proxyconnect tcp ... actively refused` | PASS | Proves routing. |
| Unsupported scheme | `& $exe -x ftp://127.0.0.1:10808 -o <temp> $url 1` | 1 | `unsupported proxy scheme "ftp"` | PASS | — |

## Totals

PASS: 41  
FAIL: 3  
NOT-TESTED: 1

Least-certain PASS: config precedence. Output routing and proxy selection were directly proven, but concurrency 1/2/3 is not printed, so its precedence is inferred from accepted configuration rather than observable scheduling.
