# Installing and running manga-downloader (mvp2 release candidate)

This is a single static binary. There is nothing to install: copy one file,
run it, done. This document covers the five release-candidate artifacts. All
commands and flag combinations below were exercised during acceptance testing
(see `install-verification.md`); the paths shown are the ones used in that run,
substitute your own.

| target | artifact | size | sha256 |
|---|---|---:|---|
| Windows x86-64 | `manga-downloader-windows-amd64.exe` | 28700160 | `ea9cc5036c9beacb664ee36ddc0b2e2373d1054b1240b2cc8b36fb253ec6e1d5` |
| Linux x86-64 | `manga-downloader-linux-amd64` | 27999130 | `ceb850876a01477956d510ba9391ec6410539b507a14fd4051c90217da386c40` |
| Linux arm64 | `manga-downloader-linux-arm64` | 26478492 | `a13cc5c425d09fb6cf33d428aa6738b9a5a0477b262d38e9bed2430277f750ef` |
| verify-cbz Linux x86-64 | `verify-cbz` | 12959993 | `6b4e631619592395e67b384d12d65474869679837aedc34872a0f058e2d31f03` |
| verify-cbz Windows x86-64 | `verify-cbz.exe` | 13419520 | `5abf172dbbff6cf7c31df50661892949acdf5e5129139388c8dc5da353df7d17` |

Archive verification tool built from the same commit:
`verify-cbz` (`6b4e631619592395e67b384d12d65474869679837aedc34872a0f058e2d31f03`)
and `verify-cbz.exe` (`5abf172dbbff6cf7c31df50661892949acdf5e5129139388c8dc5da353df7d17`).

Build provenance: commit `7b4c1fa` (`7b4c1faafa6a6846b953bb8c8b49093c986c6d65`), tag stamp `v1.9.9-mvp2`, Go 1.26.5,
`-trimpath`, `-tags nodynamic`, `CGO_ENABLED=0`; all artifacts report
`vcs.modified=false`. The usage transcripts further down were recorded against
an earlier candidate; the hash table above is the only description of the
artifacts in this document. Verify an artifact with `sha256sum` (Linux) or
`Get-FileHash -Algorithm SHA256` (Windows); full hashes are in
`sha256sums.txt`, build metadata in `build-info.txt`.

## Windows

The `.exe` is self-contained: no Go toolchain, no runtime to install, just one
file. Copy it anywhere (e.g. `%LOCALAPPDATA%\Programs\manga-downloader\`) and
run it from PowerShell:

```powershell
$d   = $PWD  # the folder holding the two downloaded executables
$exe = Join-Path $d 'manga-downloader-windows-amd64.exe'
& $exe --help
& $exe --version
```

`--version` prints the injected revision and tag:

```
Version: b3d5541 (v1.9.3-mvp2) - App is outdated. Download latest (28.0.0) from:
https://github.com/elboletaire/manga-downloader/releases/tag/v28.0.0
```

The "App is outdated" tail is the upstream update check comparing against the
real upstream tag `28.0.0`; it is noise for this fork build and does not change
the exit code (0).

Inspect what the binary can reach before downloading anything:

```powershell
& $exe catalog stats     # embedded catalogue: schema, digest, 3627 sites
& $exe sites             # supported-site rows this build can describe
& $exe search '女友是触手怪' --site zaimanhua -n 5
```

`catalog stats` and `sites` describe different things: the catalogue is a
static index of 3627 known sites, while `sites` lists catalog rows and
`status` names the 63 adapters this binary carries (59 native plus four
declarative profile families). Without the evidence matrix, the rows are
identified rather than verified.

### Proxy

Pass the proxy per invocation with `-x`/`--proxy`; the environment variables
`HTTP_PROXY`/`HTTPS_PROXY` are not consulted:

```powershell
& $exe -x http://127.0.0.1:10808 -o "$env:TEMP\mvp2-out" 'https://manhua.zaimanhua.com/details/81759' 1
```

`http://` and `socks5h://` proxy URLs are accepted.

### First download

```powershell
$out = Join-Path $env:TEMP 'mvp2-out'
& $exe -x http://127.0.0.1:10808 -o $out 'https://manhua.zaimanhua.com/details/81759' 1
```

- `-o` is the output directory (created if missing); the plain `1` is the chapter range.
- Result: `女友是触手怪 1 - 第01话 女友的身体裂开了.cbz` (7577330 bytes).
- With the default `-o ./` the archive lands in the current directory.
- The run writes nothing to `%AppData%`; a freshly bootstrapped profile tree
  stays empty for plain downloads.

**Sites served by a bundled profile need one extra step.** `status` prints
`profiles 682 total, 1 verified, 1 enabled`: the 682 profiles ship disabled, so a
fresh install can download from the native adapters and the curated directory
entries but not from a profile-backed site. Asking for one fails honestly:

```powershell
& $exe 'https://komiku.org/manga/kingdom/' 1 -o $out
# Error: site not recognised: no adapter matches "https://komiku.org/manga/kingdom/"
# Run `manga-downloader sites` to see the recognised domains.
```

- Check what serves the domain: `& $exe sites | Select-String komiku`.
- Enable the profile it names, then retry: `& $exe profiles enable <id>`.
- This is a deliberate default, not a defect: an enabled profile is code-like
  configuration the user chose, and a fresh binary should not silently run 682 of
  them.

### Verify the archive

`verify-cbz` is built and shipped beside the binaries from the same commit, for
both Linux and Windows (flags: `-min-pages N`, default 3; `-allow-avif`). On
Windows, run it natively against the produced archive:

```powershell
$v   = Join-Path $d 'verify-cbz.exe'
$out = Join-Path $env:TEMP 'mvp2-out'
$cbz = (Get-ChildItem $out -Filter *.cbz | Select-Object -First 1).FullName
& $v $cbz
# OK   H:\...\clean-run\out\女友是触手怪 1 - 第01话 女友的身体裂开了.cbz
```

It prints `OK   <path>` and exits 0, or names the failing entry and exits 1.

`--resume` uses the same syntax on Windows and Linux; it was verified in the
Linux acceptance run (see below).

## Linux

The Linux binaries are statically linked (`CGO_ENABLED=0 -tags nodynamic`), so
they run on any x86-64/arm64 distribution — no glibc version check, no
dependencies. Copy it to a directory on `PATH`, make it executable, and run it.
This exact flow was verified with a scratch install directory:

```bash
mkdir -p /tmp/mvp2-path/bin
cp /tmp/mvp2-dist-b3d5541/linux-amd64/manga-downloader /tmp/mvp2-path/bin/
chmod +x /tmp/mvp2-path/bin/manga-downloader
export PATH=/tmp/mvp2-path/bin:$PATH
manga-downloader --help
manga-downloader --version
manga-downloader catalog stats
manga-downloader sites
manga-downloader search '女友是触手怪' --site zaimanhua -n 5
```

Proxy selection uses the same `-x`/`--proxy` flag on Linux; proxy-routed
traffic was exercised in the Windows acceptance run. The Linux acceptance run
went direct:

```bash
/tmp/mvp2-dist-b3d5541/linux-amd64/manga-downloader -o /tmp/mvp2-clean/out \
  'https://manhua.zaimanhua.com/details/81759' 1
```

Verify the archive, then run the resume pass (the exact acceptance sequence):

```bash
/tmp/mvp2-dist-b3d5541/verify-cbz "/tmp/mvp2-clean/out/女友是触手怪 1 - 第01话 女友的身体裂开了.cbz"
/tmp/mvp2-dist-b3d5541/linux-amd64/manga-downloader -o /tmp/mvp2-clean/out --resume \
  'https://manhua.zaimanhua.com/details/81759' 1
```

```
- 第01话 女友的身体裂开了: already archived, skipping (女友是触手怪 1 - 第01话 女友的身体裂开了.cbz)
1 of 1 chapters were already archived and were skipped (--resume)
```

Nothing was re-downloaded: the CBZ mtime stayed the same and the output
directory still held exactly one archive. `--resume` applies to
single-chapter invocation (`URL <n>`), not to full-series ranges.

### arm64

`manga-downloader-linux-arm64` was cross-compiled and is reported by `file(1)`
as a statically linked ARM aarch64 ELF, but it was **not executed** — this
machine has no aarch64 emulator. Treat it as build-only, untested on hardware.

## Where configuration lives

The binary keeps no config for ordinary downloads. An optional profile store
(path from `profile/store.go`, `StorePath()`) holds saved site profiles/auth:

| platform | default path |
|---|---|
| Windows | `%AppData%\manga-downloader\profiles.json` |
| Linux | `$XDG_CONFIG_HOME/manga-downloader/profiles.json`, normally `~/.config/manga-downloader/profiles.json` |

Set `MANGA_DOWNLOADER_PROFILE_STORE=/path/to/profiles.json` to override the
location entirely (`$env:MANGA_DOWNLOADER_PROFILE_STORE` in PowerShell) —
useful for portable setups and for keeping test runs isolated. Unless you use
profiles, no such file is created; the clean-env run left `$HOME` empty.

## Common errors

| symptom | meaning / fix |
|---|---|
| `Site not recognised` and exit 1 | The URL does not match any adapter in this build (`status` prints how many it carries). Check `sites`. |
| `Errors testing site (a site may be down):` followed by a resolver/`blocked host` message, then `Site not recognised`, exit 1 | The host could not be reached or resolves to a blocked address; the site probe failed before adapter selection. |
| `Get "…": net/http: TLS handshake timeout` | Network/proxy problem, not an archive problem. Retry, or set `-x`. |
| `no results (1 providers searched)` and exit 0 | The catalogue has no match for that query on that site; not an error. |
| `Version: … App is outdated. Download latest (28.0.0)` | Upstream self-update check; expected for this fork build, exit code stays 0. |
| exit 3 | Partial success (some chapters failed); inspect per-chapter lines. |
| exit 130 | Interrupted (Ctrl-C). |

Only exit codes 0 and 1 were observed in acceptance; 3 and 130 come from the
constants in `cmd/root.go` (`exitOK=0, exitPartial=3, exitFailure=1,
exitInterrupt=130`).

## Known limits of this RC

- `--bundle`, `--convert-images` (avif), `-c`/`-C` concurrency, `--allow-partial`,
  `--timeout`, `-r/--retry` and profile auth were not exercised in acceptance.
- Live testing covered one site (Zaimanhua) and two chapter downloads only.
- There is no Flash Manga adapter in this build; that suggested URL cannot work.
- The Windows binary is unsigned; SmartScreen behaviour was not tested.
- Binaries are not stripped (~26–28 MB) and carry full build/VCS info, by design
  for an RC.
- The self-update check points at upstream releases and will always look "outdated"
  for a fork version.

## Clean environment acceptance (summary)

A fresh run directory (`/tmp/mvp2-clean`) with an empty `HOME`, no repo CWD and
only `PATH=/usr/local/bin:/usr/bin:/bin` was used with the real linux/amd64
binary of the `b6180b0` build. All steps passed (the final release candidate
was re-run the same way; see `install-verification.md` §12):

| step | exit | outcome |
|---|---:|---|
| `--help` | 0 | 80-line help |
| `--version` | 0 | `b6180b0 (v1.9.1-mvp2)` |
| `catalog stats` | 0 | schema v1, 3627 sites, digest printed |
| `sites` | 0 | site rows, not adapters |
| `search` | 0 | found `https://manhua.zaimanhua.com/details/81759` |
| download ch. 1 | 0 | 7577330-byte CBZ, 5 pages |
| `verify-cbz` | 0 | `OK` |
| `--resume` | 0 | skipped, mtime unchanged, one file |
| unrecognised URL | 1 | `Site not recognised` |

The windows/amd64 `.exe` was run on Windows and passed `--help`, `--version`,
`catalog stats`, `sites` and a live download through `-x
http://127.0.0.1:10808`; its CBZ was byte-identical to the Linux one and passed
the native Windows `verify-cbz`. Full commands, output excerpts and gaps are in
`install-verification.md`.
