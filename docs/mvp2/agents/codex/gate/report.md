# Windows-native MVP2 regression gate report

## Outcome

`tools/mvp2/regress.ps1` implements the Windows-native archive-byte regression gate. It resolves the repository from `$PSScriptRoot`, reads `downloads-*.jsonl` in filename order with the last record per normalized host winning, runs targets sequentially with a 900-second process timeout, captures downloader output per host, hashes the first produced CBZ, and treats only an exact SHA-256 prefix match as `SAME`.

The required live regression did not start because the specified published candidate is absent. There are no PASS/SAME claims in this report.

## Exact command run

Working directory: `H:\PersonalComputerSoftware\Code\repository\manga-downloader`

```powershell
& .\tools\mvp2\regress.ps1 -Binary 'artifacts\manga-downloader-cbz\mvp2-dist-d186901\manga-downloader-windows-amd64.exe' -OutRoot "$env:TEMP\gate-out"
```

The command failed at the binary-existence check for:

```text
H:\PersonalComputerSoftware\Code\repository\manga-downloader\artifacts\manga-downloader-cbz\mvp2-dist-d186901\manga-downloader-windows-amd64.exe
```

The complete observed output is in `transcript.log`.

## Result table

| Host | Expected SHA16 | Result | Note |
|---|---:|---|---|
| manwauu.cc | 73bb582783d22e6f | NOT-RUN | Candidate missing |
| jjmhw.cc | 0c0f369b28845361 | NOT-RUN | Candidate missing |
| flash-manga.net | b302db802826ede3 | NOT-RUN | Candidate missing |
| inu-manga.net | 5e58896860e50754 | NOT-RUN | Candidate missing |
| asuratoons.info | 0f025824e115d66a | NOT-RUN | Candidate missing |
| readfairytail.com | a045528de5ec0dcd | NOT-RUN | Candidate missing |
| webtoonoku.org | 97c5e5b2c0aa3289 | NOT-RUN | Candidate missing |
| tonarinoyj.jp | e5c29cbe155e8bd3 | NOT-RUN | Candidate missing |
| hentaimanga.me | c0d173c4e31bb578 | NOT-RUN | Candidate missing |
| manhwabuddy.com | d1a535b82df0ab92 | NOT-RUN | Candidate missing |
| mangadrama.com | 087a79c1c0a2d882 | NOT-RUN | Candidate missing |
| zazamanga.com | 4419cfeb7456e594 | NOT-RUN | Candidate missing |

## Windows validation and untested boundaries

- Verified: `regress.ps1` parses successfully with the PowerShell 7.7 parser.
- Verified: the mandated command reaches the explicit missing-binary guard and reports the resolved absolute path.
- Not tested: downloader launch, 900-second termination, per-host combined log capture, archive discovery, SHA comparison, result exit codes, and live proxy/site behavior, because the mandated executable was unavailable.
- NOT-TESTED (needs WSL — Lead): Go compilation, formatting, vet, and unit tests. These were explicitly out of scope and were not invoked.
- No alternative executable from `dist\` or the repository root was substituted for the named published candidate.

## Counts

Checked: **0**; same: **0**; diff: **0**; fail: **0**; skip: **0**; not-run: **12**.

Least-certain result: all site outcomes are equally uncertain because none ran; `manwauu.cc` is listed as the representative least-certain row.
