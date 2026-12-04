# Windows regression gate defects

## Per-site results

No site reached execution, so this session produced no `DIFF` or per-site `FAIL` verdict to classify as site drift, bad evidence, or product defect.

## Gate blocker: published candidate missing

- Verdict: test-infrastructure/input blocker; not enough evidence to call this a product defect.
- Evidence: the required path `artifacts\manga-downloader-cbz\mvp2-dist-d186901\manga-downloader-windows-amd64.exe` does not exist under the target repository. The exact invocation terminated at the gate's binary-existence check before any network request.
- Reproduction: `& .\tools\mvp2\regress.ps1 -Binary 'artifacts\manga-downloader-cbz\mvp2-dist-d186901\manga-downloader-windows-amd64.exe' -OutRoot "$env:TEMP\gate-out"`

No recorded expected hash was changed.

