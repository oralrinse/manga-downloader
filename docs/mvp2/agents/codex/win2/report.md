# Windows re-acceptance on candidate 43417d4

Run on 2026-12-04 with PowerShell 7.7.0 (`PSNativeCommandArgumentPassing=Windows`), branch `ai/rework`, repository HEAD `aa94503d288f42a3c2f8700d4e7bda572a7e6069`.

Candidate: `H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp2-dist-43417d4\manga-downloader-windows-amd64.exe`. The adjacent verifier was used. `$exe`, `$verify`, `$url`, `$proxy`, and `$work` below expand to that executable, the adjacent `verify-cbz.exe`, `https://manhua.zaimanhua.com/details/81759`, `http://127.0.0.1:10808`, and `C:\Users\larva\AppData\Local\Temp\manga-win2-acceptance`. Every expanded invocation and raw output is in `transcript.log`.

The reference inputs matched: matrix 286 rows / 219 LIVE / 212 L8 / 213 distinct LIVE CBZ hashes; ledger 3,379 rows / 0 unprocessed / 228 `CLOSED_LIVE*` rows.

| Area | Check | Exact command | Exit | Quoted observed line | Verdict | Cause if FAIL |
|---|---|---|---:|---|---|---|
| Candidate | Version block | `& $exe --version` | 0 | `Version: 43417d4 (v1.9.7-mvp2)` | PASS | — |
| Honesty | SHA-256 manifest match | `Get-FileHash -Algorithm SHA256 -LiteralPath $exe` and compare with `sha256sums.txt` entry `windows-amd64/manga-downloader.exe` | 0 | `76599ec498e393f6fc1cfbfe3a7048a73eb24278e45f537a06b9a4f76e57e4ca` | PASS | — |
| Honesty | Top-level and nested EXEs are real, same bytes | `Get-Item -LiteralPath $exe,(Join-Path $artifact 'windows-amd64\manga-downloader.exe') -Force; Get-FileHash ...` | 0 | `TOP_LENGTH: 28697088`; `TOP_LINKTYPE:` empty; nested length and hash identical | PASS | — |
| Search fix | Short proxy flag | `& $exe search '女友是触手怪' --site zaimanhua -n 2 -x $proxy` | 0 | `女友是触手怪 ... https://manhua.zaimanhua.com/details/81759` | PASS | — |
| Search fix | Long proxy flag | `& $exe search '女友是触手怪' --site zaimanhua -n 2 --proxy $proxy` | 0 | `女友是触手怪 ... https://manhua.zaimanhua.com/details/81759` | PASS | — |
| Search fix | Bogus proxy scheme | `& $exe search '女友是触手怪' --site zaimanhua -n 2 -x 'ftp://127.0.0.1:10808'` | 1 | `Error: unsupported proxy scheme "ftp" (use http, https, socks5 or socks5h)` | PASS | — |
| Template fix | Literal Windows-illegal characters | `& $exe -x $proxy -o "$work\template-illegal" -t '{{.Series}} 😀 :*? {{.Number}}' $url 1` | 0 | `- saved file 女友是触手怪 😀 ;_¿ 1.cbz` | PASS | — |
| Template fix | Exactly one playable file, no residue | `& $verify "$work\template-illegal\女友是触手怪 😀 ;_¿ 1.cbz"; Get-ChildItem "$work\template-illegal" -Recurse -File` | 0 | `OK ...女友是触手怪 😀 ;_¿ 1.cbz`; `FILE_COUNT: 1` | PASS | — |
| Template regression | Subdirectory template | `& $exe -x $proxy -o "$work\template-subdir" -t '{{.Series}}/{{.Number}}' $url 1` | 1 | `open ...\template-subdir\女友是触手怪\.1.cbz.part-3257179644: The system cannot find the path specified.` | **FAIL** | The rendered parent directory is not created before opening the temporary archive. No file was produced. |
| Template security | Refuse output escape | `& $exe -x $proxy -o "$work\template-escape" -t '../../{{.Number}}' $url 1` | 0 | `- saved file 1.cbz`; `OUTSIDE_1_CBZ_COUNT: 0` | PASS | — |
| Download regression | Default template | `& $exe -x $proxy -o "$work\default" $url 1` | 0 | `- saved file 女友是触手怪 1 - 第01话 女友的身体裂开了.cbz` | PASS | — |
| Download regression | Default CBZ playable | `& $verify "$work\default\女友是触手怪 1 - 第01话 女友的身体裂开了.cbz"` | 0 | `OK ...女友是触手怪 1 - 第01话 女友的身体裂开了.cbz` | PASS | — |
| Resume | Skip and preserve mtime | `& $exe -x $proxy -o "$work\default" --resume $url 1` | 0 | `already archived, skipping`; `MTIME_UNCHANGED: True` | PASS | — |
| Config | File `output_dir` honored | `& $exe --config "$work\config.json" $url 1` | 0 | `CBZ_COUNT: 1` under `$work\cfg-file` | PASS | — |
| Config | Environment overrides file | `$env:MANGA_DOWNLOADER_OUTPUT_DIR="$work\cfg-env"; & $exe --config "$work\config.json" $url 1` | 0 | `CBZ_COUNT: 1` under `$work\cfg-env` | PASS | — |
| Config | CLI `-o` overrides environment and file | `$env:MANGA_DOWNLOADER_OUTPUT_DIR="$work\cfg-env"; & $exe --config "$work\config.json" -o "$work\cfg-cli" $url 1` | 0 | `CBZ_COUNT: 1` under `$work\cfg-cli` | PASS | — |
| Config | Unknown key rejected | `& $exe --config "$work\bad-config.json" $url 1` | 1 | `json: unknown field "unknown_key_for_acceptance"` | PASS | — |
| Sites | Default footer | `& $exe sites` | 0 | `316 site(s) · verified 219 · historical 22 · identified 31 · blocked 24 · unreachable 20` | PASS | — |
| Sites | Evidence CSV footer | `& $exe sites --evidence-csv 'H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\site-integration\inventory\site-test-matrix.csv'` | 0 | `316 site(s) · verified 219 · historical 22 · identified 31 · blocked 24 · unreachable 20` | PASS | — |
| Sites | Adult rating accepted | `& $exe sites --content-rating ADULT` | 0 | `46 site(s) · verified 39 · identified 5 · blocked 1 · unreachable 1` | PASS | — |
| Sites | All ratings accepted | `& $exe sites --content-rating all` | 0 | `316 site(s) · verified 219 · historical 22 · identified 31 · blocked 24 · unreachable 20` | PASS | — |
| Sites | Verified status accepted | `& $exe sites --status verified` | 0 | `219 site(s) · verified 219` | PASS | — |
| Output errors | Uncreatable output directory | `& $exe -x $proxy -o "$work\output-blocker\child" $url 1` | 1 | `Error: cannot create output directory ... The system cannot find the path specified.` | PASS | — |
| Exit code | Partial success | `& $exe -x $proxy -o "$work\partial-attempt-1" --timeout 90s 'https://mundomanhwa.com/manga/primavera-para-blossom/' 1-2` | 3 | `1 of 3 chapters failed`; two `- saved file` lines | PASS | First of at most five allowed attempts produced the real condition, so no further series were tried. No login, paywall, captcha, or age gate was bypassed. |

## Result

PASS: 23  
FAIL: 1  
NOT-TESTED: 0

The original search-proxy defect is fixed. The illegal-character residue defect is fixed for the literal template requested, but the touched template path regressed subdirectory templates, so this candidate does not fully pass re-acceptance.
