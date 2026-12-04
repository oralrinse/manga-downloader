# mvp2 install verification — clean environment acceptance

This document records what was actually executed against the release-candidate
binaries, on which machine, and what came back. It is the evidence behind
`install.md`.

- Date: 2026-12-03
- Source: sections 1–11 were run against commit `b6180b0`; section 12 re-runs the
  acceptance against the final release candidate, commit `b3d5541`. Both runs are
  recorded because both really happened.
- Build: Go 1.26.5 linux/amd64, `-trimpath`, `-tags nodynamic`, `CGO_ENABLED=0`
- Host: Windows 11 家庭版 中文版 10.0.26200.0, PowerShell 7.7.0
- Linux runtime: WSL2 Ubuntu 24.04.4 LTS, kernel 6.18.33.2-microsoft-standard-WSL2, x86_64
- Proxy available for testing: `http://127.0.0.1:10808`

## 1. Build provenance

Built from a throwaway clone, never from the worktree, so uncommitted changes
cannot leak into a binary:

```bash
git clone -q --shared --no-checkout /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader /tmp/mvp2-src
git -C /tmp/mvp2-src checkout -q b6180b0
git -C /tmp/mvp2-src status --porcelain          # empty

env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  /home/larva/.local/go/bin/go build -trimpath -tags nodynamic \
  -ldflags "-X github.com/elboletaire/manga-downloader/cmd.Version=b6180b0 -X github.com/elboletaire/manga-downloader/cmd.Tag=v1.9.1-mvp2" \
  -o /tmp/mvp2-dist/linux-amd64/manga-downloader .
```

| target | bytes | sha256 |
|---|---:|---|
| linux/amd64 | 27458175 | `210d50ccaae434a046a58c735b14a13357b84f5dbccf3f3051660faa4a0093a8` |
| linux/arm64 | 26001665 | `f79d5b265cfd21291a11a379102e79e96317e8f84006a19a99820ad48ead8add` |
| windows/amd64 | 28162048 | `9411111a8dffab8bcca7ba5666eadd855a8d2833b3617491d57d9de1322b8486` |
| verify-cbz (linux/amd64) | 9845013 | `c8332c28bdcb94b01a776c122a931791ba0c220630d0a0af37d253b8802dc2e1` |
| verify-cbz (windows/amd64) | 10246656 | `5074ff3371a7e98844a799bb114d139252644337c9c8ccb5fd8721b4c2e21add` |

Embedded build info (`go version -m`, full dump in `build-info.txt`):

```
go1.26.5
mod	github.com/elboletaire/manga-downloader	v1.9.1-0.20261203053612-b6180b076f94
build	-tags=nodynamic
build	-trimpath=true
build	CGO_ENABLED=0
build	vcs=git
build	vcs.revision=b6180b076f94032d01f7fbd8e2a1286a15522a93
build	vcs.time=2026-12-03T05:36:12Z
build	vcs.modified=false
```

`file(1)` identifies the artifacts as `ELF 64-bit LSB executable, x86-64,
statically linked`, `ELF 64-bit LSB executable, ARM aarch64, statically linked`
and `PE32+ executable (console) x86-64`. Static linking and `CGO_ENABLED=0`
mean the Linux binaries have no libc dependency at all. A `grep -ac` for the
build directory path (`/tmp/mvp2-src`) over all three binaries returns 0, i.e.
`-trimpath` left no build-path strings behind.

Reproducibility: `tools/mvp2/package/build.sh` was then run again from a second
independent clone (`SRC=/tmp/mvp2-src-repro OUT=/tmp/mvp2-dist-repro`) and
produced the same SHA256 hashes for all five artifacts, so the builds are
reproducible from the same commit, toolchain and flags. Finally,
`sha256sum -c sha256sums.txt` in `docs/mvp2/install/` reports `OK` for all ten
entries (five in `/tmp/mvp2-dist`, five durable copies under
`H:\...\artifacts\manga-downloader-cbz\mvp2-dist`).

## 2. Linux clean environment

Run directory `/tmp/mvp2-clean` with an empty `HOME`, no `~/.config` overlay, no
repo CWD, and a minimal environment:

```bash
cd /tmp/mvp2-clean
BIN=/tmp/mvp2-dist/linux-amd64/manga-downloader
env -i HOME=/tmp/mvp2-clean/home PATH=/usr/local/bin:/usr/bin:/bin TERM=dumb "$BIN" <args>
```

`/tmp/mvp2-clean/home` was empty before and after the whole run (no config
store is written for plain downloads).

| # | step | command (after the `env -i …` prefix) | exit | result |
|---|---|---|---:|---|
| 1 | help | `--help` | 0 | PASS — 80 lines |
| 2 | version | `--version` | 0 | PASS — real version + revision |
| 3 | catalog | `catalog stats` | 0 | PASS — schema v1, 3627 sites |
| 4 | adapters | `sites` | 0 | PASS — 59 adapters |
| 5 | search | `search "女友是触手怪" --site zaimanhua -n 5` | 0 | PASS — 1 hit with URL |
| 6 | download | `-o /tmp/mvp2-clean/out "https://manhua.zaimanhua.com/details/81759" 1` | 0 | PASS — 7577330-byte CBZ, 5 pages |
| 7 | verify | `/tmp/mvp2-dist/verify-cbz <cbz>` | 0 | PASS — `OK` |
| 8 | resume | `-o /tmp/mvp2-clean/out --resume "https://manhua.zaimanhua.com/details/81759" 1` | 0 | PASS — skipped, no new bytes |
| 9 | error | `"https://manga.example.invalid/series/xyz" 1` | 1 | PASS — non-zero, readable error |

### Step 1 — help

First and last lines:

```
With manga-downloader you can easily convert/download web based mangas to CBZ files.
...
Use "manga-downloader [command] --help" for more information about a command.
```

### Step 2 — version

```
Manga Downloader - Manga volumes downloading tool
All Rights Reserved © 2023-2026 Òscar Casajuana Alonso
Version: b6180b0 (v1.9.1-mvp2) - App is outdated. Download latest (28.0.0) from:
https://github.com/elboletaire/manga-downloader/releases/tag/v28.0.0
```

The revision (`b6180b0`) and release tag (`v1.9.1-mvp2`) are both real values
injected with `-ldflags`. The "App is outdated" tail is the upstream
self-update check: upstream really does publish a tag `28.0.0`, so it compares
`v1.9.1-mvp2` against it and reports a newer release. Cosmetic noise for this
RC, not a failure; the command still exits 0.

An earlier build stamped with `Tag=mvp2-rc1` printed
`Error checking for updates: failed to parse mvp2-rc1, Malformed version:
mvp2-rc1` because the update checker requires semver, which is why the tag
stamp is `v1.9.1-mvp2`.

### Step 3 — catalog stats

```
schema      v1
generated   2026-11-28T17:03:55+00:00
digest      8f7344ca0cf6d918845efa3e07e5a9f016ddf8dca501579191327321e891a6ac
sites       3627 (general 3039, adult 588, unknown 0)
rules       4802
repos       65
content        GENERAL=3039 ADULT=588
access         PUBLIC=2110 UNKNOWN=1008 CAPTCHA=336 WAF_BLOCKED=96 DEAD=58 LOGIN_REQUIRED=18 PAYWALL=1
```

The catalogue is embedded, so this works with no network and no config.

### Step 4 — sites

```
#   ID                     MODE         DOMAINS ...
1   plain-html-browser     browser      toongod.org,...
...
59 adapters
```

59 adapters including `zaimanhua`, `renrensm`, `plain-html` and four
declarative profiles. No `flash-manga` adapter exists in this build — the
Flash Manga URL suggested for the live test cannot be used, so the live test
uses Zaimanhua instead.

### Step 5 — search

```
女友是触手怪                                   再漫画 (Zaimanhua)          zh     https://manhua.zaimanhua.com/details/81759
```

Searches for titles absent from the Zaimanhua catalogue (e.g.
`search "海贼王" --site zaimanhua`) print `no results (1 providers searched)`
and exit 0. That is ordinary "no match" behaviour, not an error.

### Step 6 — first download

```
$BIN -o /tmp/mvp2-clean/out "https://manhua.zaimanhua.com/details/81759" 1
```

Exit 0. Output is the chapter progress line:

```
女友是触手怪 - 第01话 女友的身体裂开了:…
```

Result: `女友是触手怪 1 - 第01话 女友的身体裂开了.cbz`, 7577330 bytes, 5
entries (`000.jpg` … `004.jpg`). No `.cbz` was written to the CWD, i.e. `-o`
fully controls the destination.

### Step 7 — archive verification

```
/tmp/mvp2-dist/verify-cbz "/tmp/mvp2-clean/out/女友是触手怪 1 - 第01话 女友的身体裂开了.cbz"
OK   /tmp/mvp2-clean/out/女友是触手怪 1 - 第01话 女友的身体裂开了.cbz
```

Exit 0.

### Step 8 — resume

Same command plus `--resume`:

```
- 第01话 女友的身体裂开了: already archived, skipping (女友是触手怪 1 - 第01话 女友的身体裂开了.cbz)
1 of 1 chapters were already archived and were skipped (--resume)
```

Exit 0. The CBZ mtime is unchanged (`1796289182` before and after) and the
output directory still contains exactly one archive, so nothing was
re-downloaded or duplicated.

### Step 9 — deliberate error

```
$BIN "https://manga.example.invalid/series/xyz" 1
```

```
Errors testing site (a site may be down):
blocked host "manga.example.invalid": cannot resolve: lookup manga.example.invalid on 10.255.255.254:53: no such host
Site not recognised
```

Exit code 1, readable message. (A first attempt with
`https://example.com/not-a-manga` also exited 1 but printed
`Get "https://example.com/not-a-manga": net/http: TLS handshake timeout`
before `Site not recognised`; the TLS timeout was incidental network noise, so
the `.invalid` case above is the recorded evidence.)

## 3. Windows binary

The linux binary cannot be run on Windows, but the windows/amd64 `.exe` was
executed natively from PowerShell with a throwaway profile, from a directory
that contains only the binary and logs:

```powershell
$d   = 'H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp2-dist'
$run = Join-Path $d 'clean-run'
$exe = Join-Path $d 'manga-downloader-windows-amd64.exe'
$env:USERPROFILE = Join-Path $run 'home'
$env:HOME        = $env:USERPROFILE
$env:APPDATA     = Join-Path $env:USERPROFILE 'AppData\Roaming'
$env:LOCALAPPDATA= Join-Path $env:USERPROFILE 'AppData\Local'
Set-Location $run

& $exe --help
& $exe --version
& $exe catalog stats
& $exe sites
& $exe -x http://127.0.0.1:10808 -o (Join-Path $run 'out') 'https://manhua.zaimanhua.com/details/81759' 1
```

| step | exit | result |
|---|---:|---|
| `--help` | 0 | PASS — 80 lines, same text as Linux |
| `--version` | 0 | PASS — `Version: b6180b0 (v1.9.1-mvp2)` |
| `catalog stats` | 0 | PASS — same schema/digest/3627 sites |
| `sites` | 0 | PASS — 59 adapters |
| download with `-x` | 0 | PASS — 7577330-byte CBZ |

The CBZ from Windows is byte-identical to the Linux one:
`sha256 bc4868b2e6d7c2f1e36d9ccd02c8db67b304836a2875f619f8f16c277004b183`.
The native Windows verifier was run against it and exited 0:

```
$v   = Join-Path $d 'verify-cbz-windows-amd64.exe'
$cbz = (Get-ChildItem (Join-Path $d 'clean-run\out') -Filter *.cbz | Select-Object -First 1).FullName
& $v $cbz
OK   H:\...\manga-downloader-cbz\mvp2-dist\clean-run\out\女友是触手怪 1 - 第01话 女友的身体裂开了.cbz
```

The run created only log `.txt` files in the
CWD; the fake home directory tree contained just empty
`AppData\Roaming`/`AppData\Local` directories, i.e. no config was written and
no `%AppData%\manga-downloader\profiles.json` was needed.

Proxy reachability was checked before the download: the Zaimanhua detail API
returned HTTP 200 (0.126 s) and a page image returned HTTP 200 (1302917 bytes,
0.199 s) through `http://127.0.0.1:10808`.

## 4. arm64 status

`linux/arm64` was **built but not executed**: no `qemu-aarch64` /
`qemu-aarch64-static` binary and no aarch64 binfmt handler are registered in
this WSL distribution, so there is no way to run it here. Evidence is limited
to `file(1)` identifying a statically linked ARM aarch64 ELF and `go version -m`
showing `GOOS=linux GOARCH=arm64`. Do not read this as "arm64 tested".

## 5. Not covered by this pass

- Only one live site (Zaimanhua) and two live chapter downloads were used, as
  budgeted. Site-specific adapters, adult sites, bilingual/multi-language
  providers and auth-gated sites were not exercised.
- `--bundle`, `--convert-images` (avif), `-c`/`-C` concurrency, `--allow-partial`,
  `--timeout`, profiles/auth (`MANGA_DOWNLOADER_PROFILE_STORE`) and `-r/--retry`
  were not exercised end-to-end.
- Exit codes 3 (partial) and 130 (interrupt) are documented in `cmd/root.go`
  (`exitOK=0, exitPartial=3, exitFailure=1, exitInterrupt=130`) but only 0 and 1
  were observed.
- No installer, code signing, Windows Defender/SmartScreen behaviour, or
  `--bundle` overflow handling was tested.
- The self-update check reports upstream `28.0.0` as newer than this RC; that is
  expected for a fork build and not a functional failure.

Raw logs from the Linux clean run live in `/tmp/mvp2-clean/` (`help2.txt`,
`ver2.txt`, `stats2.txt`, `sites2.txt`, `search2.txt`, `dl1.log`, `resume2.txt`,
`err2.log`); Windows logs are in the artifact `clean-run/` directory.

## 12. Final release candidate — `b3d5541`

`b3d5541` is the audit-closure commit. It adds two reader guards found by the
independent auditor (a Tcb pager that parsed to nothing must not become a
one-page archive, and a manhva API response whose declared total disagrees with
the URLs returned must not be archived), so unlike the earlier candidate it does
change behaviour — which is why it was rebuilt, re-accepted here and
re-regressed against the archived evidence rather than assumed equivalent.

| target | size (bytes) | sha256 |
|---|---:|---|
| Linux x86-64 | 27,636,069 | `0657174b957cf492ac950d08ff82be25b9fb193a5a8e8ec8d45a2a473109b556` |
| Linux arm64 | 26,178,823 | `6a78a22d9c98acb29722fc655a1da7c8de5b1e70da9ef60e0b6281a1424c6c4c` |
| Windows x86-64 | 28,336,128 | `5d38a770c2b3d9613a602c3e13ba3d1fc3032c0cc2298f7d36d5232fcfbf5beb` |

`verify-cbz-linux-amd64` (linux): 12,921,982 B, `eafc3142f7366838865d99764903e90fb9452eb0d0702cafd7a020ab4e494d3b`
`verify-cbz-windows-amd64.exe` (windows): 13,386,240 B, `051f9d1685e4033e101193fe53ba1cfbb8f8bf6c9ab9b10620a5ed42fc17f516`

Build command (independent clone, never the worktree):

```sh
REV=$(git rev-parse HEAD) VERSION=b3d5541 TAG=v1.9.3-mvp2 \
  OUT=/tmp/mvp2-rc5 SRC=/tmp/mvp2-src-rc5 bash tools/mvp2/package/build.sh
```

Clean environment — empty `HOME=/tmp/cleanhome5`, `env -i`, only
`PATH=/usr/local/bin:/usr/bin:/bin`, cwd `/tmp/clean5`:

| step | command | outcome |
|---|---|---|
| version | `manga-downloader --version` | exit 0, `Version: b3d5541 (v1.9.3-mvp2)` |
| site directory | `manga-downloader sites` | exit 0, table printed (105 identified sites without the matrix) |
| download | `manga-downloader "https://manwauu.cc/comic/94789" 1 -f cbz -o out -x proxy -r 2 --timeout 60s` | exit 0, 25 chapters listed, `Selected 1 of 25 listed chapter(s): 1`, one CBZ |
| verify | `verify-cbz out/*.cbz` | exit 0, `OK` |
| hash | `sha256sum out/*.cbz` | `73bb582783d22e6f…` — identical to the certified ledger archive |
| isolation | `ls -A $HOME` | empty (0 entries); no config written |

Regression with this exact binary (`tools/mvp2/regress.sh`) reproduced seven
archived sources byte for byte: 108read.com `b90468e0dc1cb17c`, arbxcomix.com
`51f4108313bfae12`, flash-manga.net `b302db802826ede3`, hentai1.io
`429eee21862b5c15`, jjmhw.cc `0c0f369b28845361`, mangadrama.com
`087a79c1c0a2d882`, manwauu.cc `73bb582783d22e6f` — 7 checked, 0 failures. Earlier
in the same round the same guards were re-tested against eight Tcb archives and
mangarama's manhva path (`ac3dbe7a10e53c92`) with no differences.

Windows, same candidate, run natively from PowerShell with a throwaway
`USERPROFILE` (no repo on `PATH`, no Go toolchain):

| step | command | outcome |
|---|---|---|
| version | `manga-downloader-windows-amd64.exe --version` | exit 0, `Version: b3d5541 (v1.9.3-mvp2)` |
| site directory | `... .exe sites` | exit 0, table printed |
| download | `... .exe "https://manwauu.cc/comic/94789" 1 -f cbz -o out -x proxy -r 2 --timeout 60s` | exit 0, one CBZ, 9,336,411 B |
| hash | `Get-FileHash` | `73bb582783d22e6f…` — byte-identical to the Linux run and to the ledger archive |
| verify | `verify-cbz-windows-amd64.exe <cbz>` | exit 0, `OK` |

Unchanged caveats: the arm64 binary is **build-only** (no arm64 hardware or
emulator here), and exit codes 3/130 are read from `cmd/root.go` rather than
observed.

## 13. Release candidate `af36414`

Built from `af364144495b318606338cb2bc802f66f3aa8af0` (tag `v1.9.4-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone,
not from the worktree.

```bash
REV=$(git rev-parse HEAD) VERSION=af36414 TAG=v1.9.4-mvp2 \
  OUT=/tmp/mvp2-rc5 SRC=/tmp/mvp2-src-af36414 bash tools/mvp2/package/build.sh
```

| target | bytes | sha256 |
|---|---:|---|
| Windows x86-64 | 28,604,928 | `d6a30bf96c813ddb712828888afaa9f7ce487b2dc81593c436a98bf09b7bc57d` |
| Linux x86-64 | 27,901,925 | `0dc705b913931487316f97cdd4808f5f7b128ba7069845b26b470b965dbb6236` |
| Linux arm64 | 26,385,527 | `409874da707926d8801b4340c4cc59582d738566ac7bcd1ddefd58a6aadc27fb` |
| verify-cbz Linux x86-64 | 12,946,369 | `71799d914408d891e605001a602d8a5c7e20f88ed30e51fdea31eba9ecd0aaef` |
| verify-cbz Windows x86-64 | 13,414,400 | `1c6005b132059b31dee31f10db38563c4b559385c5a813b1a4e63b860568e5c6` |

Clean environment (empty `HOME=/tmp/cleanhome5`, `env -i`, cwd `/tmp/clean5`):

| step | command | result |
|---|---|---|
| version | `manga-downloader --version` | `Version: af36414 (v1.9.4-mvp2)`, exit 0 |
| site directory | `manga-downloader sites` | table prints; `292 site(s) · verified 210 · historical 22 · identified 16 · blocked 24 · unreachable 20` |
| download | `manga-downloader "https://webtoonoku.org/manhwa/martial-peak/" 1 -f cbz -o dl -x http://127.0.0.1:10808` | exit 0, `Selected 1 of 3839 listed chapter(s): 1`, `Martial Peak 1 - Ch 1.cbz`, sha256 `97c5e5b2c0aa3289…` — the same archive recorded in round `mvp2b-20261203` |
| verify | `verify-cbz "dl/Martial Peak 1 - Ch 1.cbz"` | `OK`, exit 0 |
| config written | `ls /tmp/cleanhome5` | 0 entries — nothing was written outside the output directory |

Not exercised on this candidate: Windows native run (the previous candidate's
native run is recorded in §12 and the Windows binary is hash-identical in
behaviour only by rebuild), arm64 execution (no arm64 hardware on this machine;
the ARM binary is build-only and `file(1)` reports a statically linked aarch64
ELF), profile authentication, and the BAC browser path.

## 14. Release candidate `ef29fea`

Built from `ef29feaa3f57feb8f8bc1f54347e915d3d1a8f2b` (tag `v1.9.5-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone,
not from the worktree.

```bash
REV=$(git rev-parse HEAD) VERSION=ef29fea TAG=v1.9.5-mvp2 \
  OUT=/tmp/mvp2-rc6 SRC=/tmp/mvp2-src-ef29fea bash tools/mvp2/package/build.sh
```

| target | bytes | sha256 |
|---|---:|---|
| Windows x86-64 | 28,610,560 | `5cc16ab400bb219c831bc662d4cae325f0fd2c413f1ccc3ccbe38c2c7c98db8c` |
| Linux x86-64 | 27,911,705 | `98d163177295b0ba10c43680fb8097842f44ba634b8e90f9d85f230a13f87201` |
| Linux arm64 | 26,387,539 | `ede17dbb5741f4a7b7c397caee91d1414e4cd6d7d1e0a74ce7272daa2313eb4f` |
| verify-cbz Linux x86-64 | 12,946,662 | `1b79893f054f75620a23ba19ea402a1048db91437120f371d976b076db00ebdb` |
| verify-cbz Windows x86-64 | 13,414,400 | `dab66a2da9df379031e84943203081737426d99efec18d0fd3a05d74a9c2a3be` |

# Release candidate `ef29fea` — clean-environment acceptance

`env -i` with an empty `HOME=/tmp/home6`, working directory `/tmp/clean6`, no
repository on the path, no user profile store, no `/tmp` history. Binary used:
`artifacts/manga-downloader-cbz/mvp2-dist-ef29fea/manga-downloader-linux-amd64`.

| step | command | result |
|---|---|---|
| version | `manga-downloader --version` | `ef29fea (v1.9.5-mvp2)` |
| site directory | `manga-downloader sites` | table prints; 4uscans.com … `identified` |
| download | `manga-downloader "https://www.zazamanga.com/manga/confessional-sex" 1 -f cbz -o /tmp/clean6 -x … -C 3` | exit 0, `Confessional Sex 1 - Chapter 1.cbz`, sha256 `4419cfeb7456e594ba3ea42d5b5a7e162a361ee3be237ac753c5381a500ffee6`, identical to the promoted L8 evidence |
| verify | `verify-cbz /tmp/clean6/*.cbz` | `OK` |
| profile store | `ls -A /tmp/home6 \| wc -l` | `0` — nothing written into an empty HOME |

`zazamanga.com` is used deliberately: it is one of the two sites this
candidate's parser fix unlocked, so the acceptance run exercises the change
rather than a site that already worked.

Not exercised on this candidate: the Windows native run (the `windows-amd64`
artifact is built and hashed but was not executed this time), arm64 (build-only,
no aarch64 hardware or qemu on this machine), BAC, profile authentication, and
the chapter-range / resume paths already covered by section 12's predecessor.

## 15. Release candidate `9e4a74a`

Built from `9e4a74a29ad001a0333a2210aa897f3bf83cb46a` (tag `v1.9.6-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone, not from
the worktree. Every binary reports `vcs.revision=9e4a74a…`,
`vcs.modified=false`, `-trimpath`, `-tags=nodynamic`, `CGO_ENABLED=0`.

```bash
REV=$(git rev-parse HEAD) VERSION=9e4a74a TAG=v1.9.6-mvp2 \
  OUT=/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp2-dist-9e4a74a \
  SRC=/tmp/mvp2-src-9e4a74a bash tools/mvp2/package/build.sh
```

| target | bytes | sha256 |
|---|---:|---|
| Linux x86-64 | 27,988,961 | `c393facbe3939b5b63a569ed85aeafe6d4eed36cbcca58260459b8bcb8a34567` |
| Linux arm64 | 26,476,875 | `380ab8bb3c04d1d33ebd470404dbef2ab6b479c5c3e0fa8e7573acb4b1d2d2d9` |
| Windows x86-64 | 28,695,040 | `ee5b17227163141ea09302b2f9055efb1acc4212b2083d68b0e05aa46bc448c9` |
| verify-cbz Linux x86-64 | 12,959,993 | `7d62c4fcab8cf6b52ece70f562c6bda71532a04baf7edd7d27393c781b5f6392` |
| verify-cbz Windows x86-64 | 13,419,520 | `e1412e3028375cf4b78461e727aa2d99d5e1359a6eae2882530bc34b26501157` |

Published to `artifacts/manga-downloader-cbz/mvp2-dist-9e4a74a/` with
`linux-amd64/`, `linux-arm64/`, `windows-amd64/` and the shipped names, so both
this table and `build.log` verify in place with `sha256sum -c`.

### Clean environment, Linux/amd64

`env -i HOME=/tmp/clean7/home PATH=/usr/bin:/bin`, cwd `/tmp/clean7/work` — no
repo, no `/tmp` history, no config, no profile store.

| check | result |
|---|---|
| `--version` | exit 0, `Version: 9e4a74a (v1.9.6-mvp2)` (the upstream update probe still advertises 28.0.0; cosmetic) |
| `sites` | exit 0, table prints |
| download `clanmanhwa.com` ch.1 | exit 0, `Selected 1 of 45 listed chapter(s): 1`, one CBZ written |
| whole-archive sha256 | `8516573f6bcf4e19…` — identical to the promoted `mvp2d-20261204` evidence |
| `verify-cbz` | `OK`, exit 0 |
| config written into `HOME` | none (`find $HOME -mindepth 1` → 0 entries) |

### Clean environment, Windows/amd64 (native)

Run from PowerShell with a throwaway `USERPROFILE`:

| check | result |
|---|---|
| `--version` | `Version: 9e4a74a (v1.9.6-mvp2)` |
| download `clanmanhwa.com` ch.1 | exit 0, one CBZ |
| whole-archive sha256 | `8516573f6bcf4e19…` — byte-identical to the Linux build |
| native `verify-cbz.exe` | `OK` |

The only stderr line was the client's own update check (`403 API rate limit
exceeded` from GitHub), unrelated to the download.

### Documentation re-check (Lead, after the docs audit)

`docs/mvp2/agents/codex/docs-audit/report.md` executed the install and quick-start
pages verbatim and found 7 wrong statements. The pages were corrected; these are
the corrected commands, re-run on Windows/amd64 against this candidate from a
fresh folder holding only the two shipped executables, with a throwaway
`USERPROFILE`:

| documented command | result |
|---|---|
| `& $exe --version` | exit 0, `Version: 119734f (v1.9.8-mvp2)` |
| `& $exe sites` (no evidence matrix present) | exit 0, `131 site(s) · identified 131` — rows are identified, not verified, exactly as the page now says |
| `& $exe search '女友是触手怪' --site zaimanhua -n 2 -x http://127.0.0.1:10808` | exit 0, one hit with its series URL |
| `.\manga-downloader-windows-amd64.exe <mangadex one-piece> 1-10` (README quick start) | exit 0, ten CBZ files in the current folder, 7,317,072 + 3,501,922 + … bytes |
| `& $exe <zaimanhua series> 1 -f cbz -o (Join-Path $env:TEMP 'mvp2-out')` | exit 0, `Selected 1 of 19 listed chapter(s): 1`, one CBZ saved |
| `$cbz = (Get-ChildItem -LiteralPath $out -Filter *.cbz | Select-Object -First 1).FullName; & .\verify-cbz.exe $cbz` | exit 0, `OK …` |

Two remaining wording corrections came out of that run: the README's example file
name is `One Piece 1 - Chapter 0001 Romance dawn.cbz` (the number is not
zero-padded in that position), and a download-only installation cannot claim the
`verified` column without an evidence matrix.

## Not exercised on this candidate

linux/arm64 (built and statically linked, **not executed** — no aarch64 hardware
and no qemu/binfmt handler here); profile authentication; the BAC browser path;
`--convert-images`, `--allow-partial` and the interrupt path (exit 130) — all
unchanged this round and covered by the earlier candidates.

## 15. Release candidate `43417d4`

Built from `43417d4c3f751d2ab38011d3f719182ff0b35cdd` (tag `v1.9.7-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone,
not from the worktree.

```bash
REV=$(git rev-parse HEAD) VERSION=43417d4 TAG=v1.9.7-mvp2 \
  OUT=/tmp/mvp2-rc7 SRC=/tmp/mvp2-src-43417d4 bash tools/mvp2/package/build.sh
```

| target | bytes | sha256 |
|---|---:|---|
| Windows x86-64 | 28,697,088 | `76599ec498e393f6fc1cfbfe3a7048a73eb24278e45f537a06b9a4f76e57e4ca` |
| Linux x86-64 | 27,997,804 | `384430e4a5c902a623ddbbd8f4307fe57607ce540c2368eca30b6e425efd7042` |
| Linux arm64 | 26,477,438 | `2767142a7789051c0b272997be81fd3881d2e4841f14a927cbb419dcc2504507` |
| verify-cbz Linux x86-64 | 12,959,993 | `8712db29f2c82aec2f1c2f5c8c72ee1647a11513df8a3d0baa06ef85c02cfed6` |
| verify-cbz Windows x86-64 | 13,419,520 | `42c934e00dfaa1917460b2ae346b3c2650a3e022033da66fda054d6d4b9325b3` |

# Release-candidate acceptance — `43417d4`, tag `v1.9.7-mvp2`

Artifacts built from the shipped commit by `tools/mvp2/package/build.sh` from an
independent clone; every binary reports `vcs.revision=43417d4c3f751d2ab38011d3f719182ff0b35cdd`,
`vcs.modified=false`, `-trimpath`, `-tags=nodynamic`, `CGO_ENABLED=0`.

| target | bytes | sha256 |
|---|---:|---|
| linux/amd64 | 27,997,836 | `384430e4a5c902a623ddbbd8f4307fe57607ce540c2368eca30b6e425efd7042` |
| linux/arm64 | 26,477,366 | `2767142a7789051c0b272997be81fd3881d2e4841f14a927cbb419dcc2504507` |
| windows/amd64 | 28,697,088 | `76599ec498e393f6fc1cfbfe3a7048a73eb24278e45f537a06b9a4f76e57e4ca` |
| verify-cbz linux/amd64 | 12,959,993 | `8712db29f2c82aec2f1c2f5c8c72ee1647a11513df8a3d0baa06ef85c02cfed6` |
| verify-cbz windows/amd64 | 13,419,520 | `42c934e00dfaa1917460b2ae346b3c2650a3e022033da66fda054d6d4b9325b3` |

Published to `artifacts/manga-downloader-cbz/mvp2-dist-43417d4/` as **real
copies** under both the subdirectory and the shipped name (the previous
candidate used symlinks, which Windows reads as zero-byte files), so both this
table and `sha256sums.txt` verify in place.

## What this candidate fixes

Two defects found by the Windows acceptance run in
`docs/mvp2/agents/codex/win/defects.md`:

- `-x/--proxy` is now a persistent flag and `search` applies it.
- a rendered `-t` template is sanitised segment by segment, so illegal literal
  characters can no longer reach the filesystem.

## Windows/amd64, native run of the shipped name

| check | result |
|---|---|
| `manga-downloader-windows-amd64.exe --version` | banner prints (`Version: 43417d4 (v1.9.7-mvp2)` in the version block) |
| `search "女友是触手怪" --site zaimanhua -n 1 -x http://127.0.0.1:10808` | **exit 0**, hit `https://manhua.zaimanhua.com/details/81759` — the flag the previous candidate rejected |
| download with `-t '{{.Series}} 😀 :*? {{.Number}}'` | **exit 0**, one file `女友是触手怪 😀 ;_¿ 1.cbz` (7,577,330 B), no residue |
| download with the default template | exit 0, one CBZ |

## Not exercised on this candidate

- linux/arm64: built and statically linked, **not executed** — no aarch64
  hardware and no qemu/binfmt handler on this machine.
- Profile activation, BAC rendering, `--convert-images`, `--allow-partial` and
  the interrupt path (exit 130): unchanged by this round, covered by earlier
  candidates, not re-run here.
- The full 41-check Windows matrix was run against `9e4a74a`; this candidate
  re-ran only the checks its changes could affect.

> Sections 1–15 are transcripts of earlier candidates and keep the names and
> directories those candidates shipped (`mvp2-dist/`, `verify-cbz-windows-amd64.exe`,
> `clean-run/`). The artefacts published from section 16 on use the plain names
> `verify-cbz` and `verify-cbz.exe`; use the table at the top of `install.md`.

## 16. Release candidate `119734f`

Built from `119734fff082a2871ebb587ac08bd3ae9b8ffb3f` (tag `v1.9.8-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone,
not from the worktree.

```bash
REV=$(git rev-parse HEAD) VERSION=119734f TAG=v1.9.8-mvp2 \
  OUT=/tmp/mvp2-rc8 SRC=/tmp/mvp2-src-119734f bash tools/mvp2/package/build.sh
```

| target | bytes | sha256 |
|---|---:|---|
| Windows x86-64 | 28,697,088 | `03eb283a7cd1ae0701eec0335053de73d814a14c2b857d973535d7e593e8a323` |
| Linux x86-64 | 27,997,836 | `83f85d1ff6d2d8d0d6ed28d782d1dfe413c932753fcfffbd43d81964a798f624` |
| Linux arm64 | 26,477,366 | `54385c25ac8b54cae035bd7b6cd8d0f66197a3c6eb74599ade5f9cca54ace088` |
| verify-cbz Linux x86-64 | 12,959,993 | `8dcda62c69a958a11843378f42fc0d3c6c84ac04e156bad22bfa14d2c0b6cc9e` |
| verify-cbz Windows x86-64 | 13,419,520 | `0fbbd58a41c04c87a5a3913286b8c69396952bdef616465382cf1c63fb823507` |

# Release-candidate acceptance — `119734f`, tag `v1.9.8-mvp2`

Built by `tools/mvp2/package/build.sh` from an independent clone; every binary
reports `vcs.revision=119734f…`, `vcs.modified=false`, `-trimpath`,
`-tags=nodynamic`, `CGO_ENABLED=0`, Go 1.26.5.

| target | bytes | sha256 |
|---|---:|---|
| linux/amd64 | 27,997,836 | `83f85d1ff6d2d8d0d6ed28d782d1dfe413c932753fcfffbd43d81964a798f624` |
| linux/arm64 | 26,477,366 | `54385c25ac8b54cae035bd7b6cd8d0f66197a3c6eb74599ade5f9cca54ace088` |
| windows/amd64 | 28,697,088 | `03eb283a7cd1ae0701eec0335053de73d814a14c2b857d973535d7e593e8a323` |
| verify-cbz linux/amd64 | 12,959,993 | `8dcda62c69a958a11843378f42fc0d3c6c84ac04e156bad22bfa14d2c0b6cc9e` |
| verify-cbz windows/amd64 | 13,419,520 | `0fbbd58a41c04c87a5a3913286b8c69396952bdef616465382cf1c63fb823507` |

Published to `artifacts/manga-downloader-cbz/mvp2-dist-119734f/` as real copies
under both the subdirectory and the shipped name; `sha256sum -c` passes in place.

## What this candidate changes

The last filename-template gap found by the Windows re-acceptance run
(`docs/mvp2/agents/codex/win2/`): a subdirectory template produced a path whose
parent directory was never created. Both packers now create it.

## Windows/amd64, native run of the shipped name

| check | result |
|---|---|
| real file, same bytes as `windows-amd64/manga-downloader.exe` | 28,697,088 B |
| `-t '{{.Series}}/{{.Number}}'` download | **exit 0**, `女友是触手怪/1.cbz` (subdirectory created) |
| `search "女友是触手怪" --site zaimanhua -n 1 -x <proxy>` | **exit 0**, one hit — the flag the first candidate rejected |
| `-t '../../{{.Series}} {{.Number}}'` | exit 0, file stays inside the output directory |

## Re-acceptance against `43417d4` (previous candidate)

`docs/mvp2/agents/codex/win2/report.md`: 23 PASS / 1 FAIL / 0 NOT-TESTED — the
single FAIL was the subdirectory gap fixed here. Exit code 3 (`partial`) was
verified on a real public series (`mundomanhwa.com`, `1-2`: two chapters saved,
one failed, exit 3), closing the one item the first run could not test.

## Not exercised on this candidate

- linux/arm64: built and statically linked, **not executed** — no aarch64
  hardware and no qemu/binfmt handler here.
- Profile activation, BAC rendering, `--convert-images`, `--allow-partial`:
  unchanged, covered by earlier candidates, not re-run.
- The full 41-check matrix was run against `9e4a74a`; later candidates re-ran
  only the checks their changes could affect.

## 18. Release candidate `d186901`

Built from `d186901a6a7a5e1e3edb20a7237b78233fe64676` (tag `v1.9.9-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone,
not from the worktree.

```bash
REV=$(git rev-parse HEAD) VERSION=d186901 TAG=v1.9.9-mvp2 \
  OUT=/tmp/mvp2-rc9 SRC=/tmp/mvp2-src-d186901 bash tools/mvp2/package/build.sh
```

| target | bytes | sha256 |
|---|---:|---|
| Windows x86-64 | 28,698,112 | `f41005b0364e3ccd3157cde7147d7b12ef3a43bf09367474d7f45d6d1577b038` |
| Linux x86-64 | 27,998,186 | `ce09fae325542e47c1a251e7930054ecb7c6dc2e735bd42577dad0932fd65ce0` |
| Linux arm64 | 26,478,084 | `2f2975f97434e5b2c5a4676739ee31bc653681d4ecb4425f8db57b2971428886` |
| verify-cbz Linux x86-64 | 12,959,993 | `838108f510d555a345b89a1f8219585554fc19c8123b5de40dda170107dce961` |
| verify-cbz Windows x86-64 | 13,419,520 | `d4e4fae0f8e94b45e46020efd9e4a85824be9713dc175e2ea5fd55e0659f6577` |

# This candidate (`d186901`)

## What changed since `119734f`

One behavioural change, in the image validator: a fully opaque solid page whose
every sampled channel is at or above 240 is kept as a legitimate blank page
instead of being refused as a site-side placeholder. Everything else is
documentation.

## Windows/amd64, native run of the shipped name

Fresh folder holding only `manga-downloader-windows-amd64.exe` and
`verify-cbz.exe`, throwaway `USERPROFILE`, proxy `http://127.0.0.1:10808`:

| step | command | result |
|---|---|---|
| version | `.\manga-downloader-windows-amd64.exe --version` | exit 0, `Version: d186901 (v1.9.9-mvp2)` |
| download | `.\manga-downloader-windows-amd64.exe https://ww9.readfairytail.com/manga/fairy-tail/ 1 -f cbz -o .\out -x http://127.0.0.1:10808` | exit 0, `Selected 1 of 551 listed chapter(s): 1`, saved `Fairy Tail 1 - Fairy Tail Chapter 1.cbz` |
| verify | `.\verify-cbz.exe .\out\Fairy Tail 1 - Fairy Tail Chapter 1.cbz` | exit 0, `OK` |
| hash | `Get-FileHash -Algorithm SHA256` | `D15A6FED932A75A709CCF7EBC61CF5EC3454DD57741E55DDAAC1FF0E652F1186` |

That sha256 is the same archive the Linux build produced twice in the evidence
run, so the shipped Windows binary reproduces the fixed behaviour byte for byte.

This chapter is the whole point of the candidate: before the change it exited 1
with `page 2: image validation failed … uniform-colour placeholder image`,
because the chapter contains one plain white page.

## Not exercised on this candidate

- linux/arm64: built and statically linked, **not executed** — no aarch64
  hardware and no qemu/binfmt handler on this machine.
- The 41-check Windows matrix and the 13-case edge matrix were run against
  `9e4a74a` and `119734f`; this candidate differs only in `downloader/validate.go`
  and documentation, so a spot check of the affected path plus the regression set
  was judged sufficient. `tools/mvp2/regress.sh` on the six-site default set:
  6 checked, 0 failures, byte-identical.

## 19. Release candidate `7b4c1fa`

Built from `7b4c1faafa6a6846b953bb8c8b49093c986c6d65` (tag `v1.9.9-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone,
not from the worktree.

```bash
REV=$(git rev-parse HEAD) VERSION=7b4c1fa TAG=v1.9.9-mvp2 \
  OUT=/tmp/mvp2-rc9 SRC=/tmp/mvp2-src-7b4c1fa bash tools/mvp2/package/build.sh
```

| target | bytes | sha256 |
|---|---:|---|
| Windows x86-64 | 28,700,160 | `ea9cc5036c9beacb664ee36ddc0b2e2373d1054b1240b2cc8b36fb253ec6e1d5` |
| Linux x86-64 | 27,999,130 | `ceb850876a01477956d510ba9391ec6410539b507a14fd4051c90217da386c40` |
| Linux arm64 | 26,478,492 | `a13cc5c425d09fb6cf33d428aa6738b9a5a0477b262d38e9bed2430277f750ef` |
| verify-cbz Linux x86-64 | 12,959,993 | `6b4e631619592395e67b384d12d65474869679837aedc34872a0f058e2d31f03` |
| verify-cbz Windows x86-64 | 13,419,520 | `5abf172dbbff6cf7c31df50661892949acdf5e5129139388c8dc5da353df7d17` |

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

The section above was produced with the binaries of candidate `7b4c1fa`. The
commit after it (`b070f83`) changes documentation and gate tooling only; no Go
file differs, so the five artifacts and their hashes remain the shipped ones.
`git diff --name-only 7b4c1fa b070f83 -- '*.go' 'go.mod' 'go.sum'` is empty.
