# Documentation defects that can waste a Windows user's time

## 1. The install guide's verification block cannot follow its own download block

`docs/mvp2/install/install.md:96-99` names `verify-cbz-windows-amd64.exe`, but the requested download-only pair contains `verify-cbz.exe`. It also changes the output directory from `%TEMP%\mvp2-out` to `$d\clean-run\out`, which was never created. The CBZ lookup fails first, and the verifier launch then fails.

Fix both variables: use `verify-cbz.exe` and reuse the same `$out` passed to the downloader.

## 2. The README quick start cannot launch from a fresh Windows download

`README.md:24-29` shows only `manga-downloader ...`. A fresh Windows user has `manga-downloader-windows-amd64.exe`, it is not on `PATH`, and PowerShell does not implicitly execute programs from the current directory. The result is “term not recognized,” not ten CBZ files.

Add a Windows PowerShell quick start using `& .\manga-downloader-windows-amd64.exe` (and a proxied example where appropriate). Do not promise exact live filenames unless that exact command is re-accepted.

## 3. The product-results verifier command fails on PowerShell

`docs/mvp2/product-results.md:14` uses `verify-cbz /tmp/clean2/out/*.cbz`. Even after translating the executable and directory, PowerShell passes `*.cbz` literally to this native program. The verifier exited 1 with `cannot open as zip`.

Resolve a concrete CBZ with `Get-ChildItem` and pass its `.FullName` to `verify-cbz.exe`.

## 4. Adapter/site-directory counts and evidence semantics are stale

The candidate reports `63 total (59 native, 4 declarative families)`, not 62. In the download-only environment, `sites` printed `131 site(s) · identified 131`; it was not a verified matrix view. Describing it as “62 adapters” or as generated from the verification matrix can send a user toward entries that have no current live-download evidence.

Describe `status` as the adapter-count command and state that the download-only `sites` view is identified capability data unless a separate evidence matrix is present.

