# Windows first-use transcript — candidate `7b4c1fa` (v1.9.9-mvp2)

Run in a fresh directory (`%TEMP%\first-use-1595380932`) containing only the two
published files, copied there the way a user who unzipped the release would have
them. Nothing from the repository, no `HOME`/`USERPROFILE` overlay, no config
file. Proxy at `http://127.0.0.1:10808` because this machine reaches the sites
through it; a user without a proxy simply omits `-x`.

```
> manga-downloader-windows-amd64.exe --version
Manga Downloader - Manga volumes downloading tool
All Rights Reserved © 2023-2026 Òscar Casajuana Alonso
Version: 7b4c1fa (v1.9.9-mvp2) - App is outdated. Download latest (28.0.0) from:
https://github.com/elboletaire/manga-downloader/releases/tag/v28.0.0
exit 0
```

The "outdated" line is the upstream release check: this is still the
`elboletaire/manga-downloader` module path, so the binary compares itself with
the project it forked. It is cosmetic, it is not a failure, and it does not
appear when the machine cannot reach GitHub.

```
> manga-downloader-windows-amd64.exe status
catalog      3627 sites, 4802 rules, 65 repos (schema v1)
adapters     63 total (59 native, 4 declarative families)
profiles     682 total, 1 verified, 1 enabled
search       2 site(s): 1 native searcher(s), 1 enabled profile(s)
download     native adapters + enabled profiles only; catalog entries are not download targets
exit 0

> manga-downloader-windows-amd64.exe sites
DOMAIN                  ALIASES         ADAPTER                                   RATING   LANG     SEARCH   DOWNLOAD  STATE        EVIDENCE
108read.com             -               -                                         GENERAL  th       unknown  yes       verified     L8 2026-12-03
3asq.online             -               PlainHTML (generic CSS selectors)         GENERAL  ar       no       yes       verified     L8 2026-12-01
…
exit 0

> manga-downloader-windows-amd64.exe search "女友是触手怪" --site zaimanhua -n 2 -x http://127.0.0.1:10808
女友是触手怪                                   再漫画 (Zaimanhua)          zh     https://manhua.zaimanhua.com/details/81759
exit 0
```

Note what `status` says: **682 profiles, 1 verified, 1 enabled**. A fresh install
can download from native adapters and curated entries, not from the 682 bundled
profiles, because a profile has to be enabled first. That is the next paragraph's
finding, and it is the one real surprise of this check.

```
> manga-downloader-windows-amd64.exe "https://komiku.org/manga/kingdom/" 1 -o "My Manga" -x http://127.0.0.1:10808
Error: site not recognised: no adapter matches "https://komiku.org/manga/kingdom/"
Run `manga-downloader sites` to see the recognised domains.
exit 1
```

`komiku.org` is a LIVE site in the matrix and downloads fine on the gate machine,
but it is served by the `MangaReader` **declarative profile**, which is disabled
by default. The error message is honest and actionable ("run `sites` to see the
recognised domains"), and enabling the profile is a documented step
(`manga-downloader profiles enable <id>`), but the docs must say it in the quick
start instead of leaving a new user to discover it. Recorded in
`remaining-issues.md` and in the install page's first-download section.

```
> manga-downloader-windows-amd64.exe "https://manhua.zaimanhua.com/details/81759" 1 -o "My Manga" -x http://127.0.0.1:10808 -r 2 --timeout 5m
Selected 1 of 30 listed chapter(s): 1
- saved file 女友是触手怪 1 - 第01话 女友的身体裂开了.cbz
exit 0

> verify-cbz.exe "My Manga\女友是触手怪 1 - 第01话 女友的身体裂开了.cbz"
OK   C:\Users\larva\AppData\Local\Temp\first-use-1595380932\My Manga\女友是触手怪 1 - 第01话 女友的身体裂开了.cbz
exit 0
```

Archive: 7,577,330 bytes, sha256
`bc4868b2e6d7c2f1e36d9ccd02c8db67b304836a2875f619f8f16c277004b183`.
The output path contains a space, the series name and the chapter name contain
CJK, and the file name the site supplied contains CJK punctuation — all three
were preserved, which is what the `SanitizeFilenamePath` fix was for.

## What this run establishes

1. The shipped Windows binary, run from a clean directory, does the four things
   the page promises: it reports its version, lists the catalogue, searches one
   site, and downloads a chapter with a byte-identical archive.
2. The shipped `verify-cbz.exe` accepts that archive without flags.
3. A profile-backed site fails honestly on a fresh install, and the docs, not the
   code, are what needs the fix.
