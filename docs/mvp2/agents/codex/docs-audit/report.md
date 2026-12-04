# Windows install / quick-start documentation audit

Audited on Windows 11 with PowerShell 7.7.0 from a fresh download-only directory:

`C:\Users\larva\AppData\Local\Temp\docs-audit\bin`

Candidate: `manga-downloader-windows-amd64.exe` and `verify-cbz.exe` from `mvp2-dist-119734f`. Network calls used `-x http://127.0.0.1:10808` whenever the documented command supplied a proxy or a Windows-native equivalent was tested. Five chapter downloads were performed. No login, paywall, CAPTCHA, age gate, BAC, profile, Go, WSL, or arm64 path was exercised.

Verdict meanings: WORKS means the Windows command, or a clearly documented path substitution, ran successfully. WRONG means the documented Windows step cannot produce its stated result. MISSING-WINDOWS-NOTE means the only shown command is Unix-oriented or assumes a renamed/PATH-installed executable without telling a download-only Windows reader. UNTESTABLE covers source builds, Linux/arm64, placeholders, BAC/profiles, or claims not executable in this environment.

## `docs/mvp2/install/install.md`

| line | documented step | actually run | exit | verdict | observed line |
|---:|---|---|---:|---|---|
| 38 | `& $exe --help` | copied exe with `--help` | 0 | WORKS | `Usage: manga-downloader [flags] [url] [ranges]` |
| 39 | `& $exe --version` | copied exe with `--version` | 0 | WORKS | `Version: 119734f (v1.9.8-mvp2) - App is outdated...` |
| 56 | `& $exe catalog stats` | copied exe `catalog stats` | 0 | WORKS | `sites       3627 (general 3039, adult 588, unknown 0)` |
| 57 | `& $exe sites` | copied exe `sites` | 0 | WORKS | `131 site(s) · identified 131` |
| 58 | `& $exe search '女友是触手怪' --site zaimanhua -n 5` | exactly those arguments | 0 | WORKS | `女友是触手怪 ... https://manhua.zaimanhua.com/details/81759` |
| 71 | proxied chapter 1 download | copied exe, distinct `%TEMP%` output | 0 | WORKS | `- saved file 女友是触手怪 1 - 第01话 女友的身体裂开了.cbz` |
| 80 | “First download” | copied exe, distinct `%TEMP%` output | 0 | WORKS | `Selected 1 of 30 listed chapter(s): 1` |
| 96 | `$v = Join-Path $d 'verify-cbz-windows-amd64.exe'` | `$d` substituted with the fresh bin | n/a | WRONG | `$v = ...\verify-cbz-windows-amd64.exe` (file is absent) |
| 97 | `$out = Join-Path $d 'clean-run\out'` | exactly as written after substituting `$d` | n/a | WRONG | `$out = ...\bin\clean-run\out` (never created by the prior download) |
| 98 | find the first CBZ under `$out` | exactly as written | PS error | WRONG | `找不到路径“...\bin\clean-run\out”，因为该路径不存在。` |
| 99 | `& $v $cbz` | exactly as written | PS launch error | WRONG | `...verify-cbz-windows-amd64.exe ...不会被识别...` |
| 115–141 | Linux copy/PATH/download/verify/resume blocks | not run: no WSL and explicitly Linux | — | UNTESTABLE | `wsl.exe` unavailable per task boundary |
| 153–157 | arm64 execution status | not run | — | UNTESTABLE | no arm64 runtime |

The corrected verifier command, `& .\verify-cbz.exe $cbz` with `$cbz` selected from the actual `-o` directory, exited 0 and printed `OK   ...女友是触手怪 1 - 第01话 女友的身体裂开了.cbz`.

Two adjacent factual descriptions also drifted: line 57 comments “57 site adapters”, line 62 says 62 adapters, while `status` reports `63 total (59 native, 4 declarative families)`. The `sites` command itself prints 131 site rows in a download-only installation, not an adapter list.

## `docs/mvp2/install/install-verification.md` — candidate `119734f` only

| line | documented step/claim | actually run | exit | verdict | observed line |
|---:|---|---|---:|---|---|
| 568–570 | Bash source-build command | not run: source build/WSL excluded | — | UNTESTABLE | Windows candidate was audited as shipped |
| 575 / 591 | Windows exe size/hash | `Get-FileHash` on fresh copy | 0 | WORKS | `03EB283A...E8A323` |
| 579 / 593 | Windows verifier size/hash | `Get-FileHash` on fresh copy | 0 | WORKS | `0FBBD58A...17F516` |
| 609 | `-t '{{.Series}}/{{.Number}}'` download | copied exe with proxy and isolated output | 0 | WORKS | `- saved file 女友是触手怪/1.cbz` |
| 610 | proxied Zaimanhua search | copied exe with documented arguments | 0 | WORKS | one matching URL printed |
| 611 | `-t '../../{{.Series}} {{.Number}}'` containment | copied exe with proxy and isolated output | 0 | WORKS | `- saved file 女友是触手怪 1.cbz` inside output directory |
| 620–627 | arm64, profiles, BAC and unrepeated matrices | not run per scope | — | UNTESTABLE | excluded by task boundary |

## `README.md` quick start and Supported sites

| line | documented step/claim | actually run | exit | verdict | observed line |
|---:|---|---|---:|---|---|
| 25 | `manga-downloader ...one-piece 1-10` | verbatim in fresh Windows bin | PS launch error | MISSING-WINDOWS-NOTE | `'manga-downloader' ...不会被识别...` |
| 28–29 | ten named CBZs appear in current folder | command could not start as shown | — | WRONG | no files were produced |
| 34 / 47–49 | 62 adapters | compared with shipped `status` | 0 | WRONG | `adapters     63 total (59 native, 4 declarative families)` |
| 51–53 | `manga-downloader sites` is authoritative and generated from verification matrix | verbatim command fails without PATH; copied exe was also run | PS error / 0 | WRONG | copied exe: `131 site(s) · identified 131`, all without matrix evidence |
| 55–148 | hand-maintained supported-site list | live-checking every host would exceed scope/download budget | — | UNTESTABLE | only the shipped `sites` output was audited |

The quick start needs an explicit Windows command using the actual shipped name and a proxy example for the intended mainland-network audience. Its MangaDex result/title promise was not classified as a dead-host defect because the shown command never launched on the fresh Windows install.

## `docs/mvp2/product-results.md` — commands and flags only

| line | documented step | actually run | exit | verdict | observed line |
|---:|---|---|---:|---|---|
| 11 | Unix-style `manga-downloader ... -o /tmp/...` | Windows-native equivalent with copied exe, `%TEMP%` output and proxy | 0 | MISSING-WINDOWS-NOTE | `- saved file Mr. A's Farm (台版) 1 - 第1话.cbz` |
| 14 | `verify-cbz /tmp/clean2/out/*.cbz` | copied `verify-cbz.exe` with a PowerShell wildcard path | 1 | MISSING-WINDOWS-NOTE | `FAIL ...\*.cbz: cannot open as zip` |
| 25 | `manga-downloader sites` | copied exe equivalent | 0 | MISSING-WINDOWS-NOTE | `131 site(s) · identified 131` |
| 63 | `<series> 3-5,9 …` | placeholder is not executable | — | UNTESTABLE | literal placeholder/ellipsis |
| 65 | `<series> 99 …` | real URL substituted only to validate flag behavior | 1 | WORKS | `No chapters found ... series lists 25 chapter(s), 1..24` |
| 67 | `echo $?` | not Windows shell syntax | — | MISSING-WINDOWS-NOTE | PowerShell equivalent is `$LASTEXITCODE` |
| 89–92 | range, bundle, none and WebP conversion examples | placeholders; would add many downloads | — | UNTESTABLE | kept within download budget |
| 93 | `--convert-images jpeg` | real URL substituted; validation occurs before download | 1 | WORKS | `valid formats are "avif", "webp" or "none"` |
| 104–106 | `cat /tmp/mvp2.json` and config invocation with `<series>` | Unix path/syntax plus placeholder | — | MISSING-WINDOWS-NOTE | no Windows config-file creation example |
| 138–144 | resume/rerun/damaged/SIGINT prose | no complete command; SIGINT excluded | — | UNTESTABLE | no executable step in this section |
| 181–189 | filename-template command fragments | candidate containment commands covered above | 0 | WORKS | traversal stayed within output; subdirectory was created |

The Windows correction for line 14 must resolve a concrete file first; PowerShell does not expand `*.cbz` for this native program. The explicit file invocation exited 0: `OK   ...\Mr. A's Farm (台版) 1 - 第1话.cbz`.

## What a Windows user actually needs

From the folder containing the two downloaded files:

```powershell
$exe = Join-Path $PWD 'manga-downloader-windows-amd64.exe'
$verify = Join-Path $PWD 'verify-cbz.exe'
$out = Join-Path $env:TEMP 'manga-downloader-out'

Get-FileHash -Algorithm SHA256 $exe
Get-FileHash -Algorithm SHA256 $verify

& $exe -x http://127.0.0.1:10808 -o $out 'https://manhua.zaimanhua.com/details/81759' 1
if ($LASTEXITCODE -ne 0) { throw "download failed: $LASTEXITCODE" }

$cbz = (Get-ChildItem -LiteralPath $out -Filter '*.cbz' | Select-Object -First 1).FullName
& $verify $cbz
if ($LASTEXITCODE -ne 0) { throw "verification failed: $LASTEXITCODE" }
```

Expected final line: `OK   <full path to the CBZ>`.

## Counts

- WORKS: 15
- WRONG: 7
- MISSING-WINDOWS-NOTE: 6
- UNTESTABLE: 8
