# Release-candidate acceptance — `9e4a74a`, tag `v1.9.6-mvp2`

Artifacts built from the shipped commit by `tools/mvp2/package/build.sh` from an
independent clone; every binary reports `vcs.revision=9e4a74a…`,
`vcs.modified=false`, `-trimpath`, `-tags=nodynamic`, `CGO_ENABLED=0`.

| target | bytes | sha256 |
|---|---:|---|
| linux/amd64 | 27,988,961 | `c393facbe3939b5b63a569ed85aeafe6d4eed36cbcca58260459b8bcb8a34567` |
| linux/arm64 | 26,476,875 | `380ab8bb3c04d1d33ebd470404dbef2ab6b479c5c3e0fa8e7573acb4b1d2d2d9` |
| windows/amd64 | 28,695,040 | `ee5b17227163141ea09302b2f9055efb1acc4212b2083d68b0e05aa46bc448c9` |
| verify-cbz linux/amd64 | 12,959,993 | `7d62c4fcab8cf6b52ece70f562c6bda71532a04baf7edd7d27393c781b5f6392` |
| verify-cbz windows/amd64 | 13,419,520 | `e1412e3028375cf4b78461e727aa2d99d5e1359a6eae2882530bc34b26501157` |

Published to `artifacts/manga-downloader-cbz/mvp2-dist-9e4a74a/` with
`linux-amd64/`, `linux-arm64/`, `windows-amd64/` and the shipped names, so both
this file's hashes and `build.log` verify in place.

## Clean environment, Linux/amd64

`env -i HOME=/tmp/clean7/home PATH=/usr/bin:/bin`, cwd `/tmp/clean7/work` — no
repo, no `/tmp` history, no config, no profile store.

| check | result |
|---|---|
| `--version` | exit 0, `Version: 9e4a74a (v1.9.6-mvp2)` (the upstream update check reports 28.0.0; cosmetic) |
| `sites` | exit 0, table prints (no matrix file → identified sites only) |
| download `clanmanhwa.com` ch.1 | exit 0, `Selected 1 of 45 listed chapter(s): 1`, saved one CBZ |
| whole-archive sha256 | `8516573f6bcf4e19…` — identical to the promoted evidence |
| `verify-cbz` | `OK` |
| config written into `HOME` | none (`find $HOME -mindepth 1` → 0 entries) |

## Clean environment, Windows/amd64 (native, not WSL)

Run from PowerShell with a throwaway `USERPROFILE`:

| check | result |
|---|---|
| `--version` | `Version: 9e4a74a (v1.9.6-mvp2)` |
| download `clanmanhwa.com` ch.1 | exit 0, one CBZ |
| whole-archive sha256 | `8516573f6bcf4e19…` — byte-identical to the Linux build |
| native `verify-cbz.exe` | `OK` |

The only stderr line was the update check (`403 API rate limit exceeded` from
GitHub), which is the client's own optional version probe, not the download.

## Not exercised on this candidate

- linux/arm64: built and statically linked, **not executed** — this machine has
  no aarch64 hardware and no qemu/binfmt handler.
- Profile activation, BAC browser rendering, `--convert-images`, `--allow-partial`
  and the interrupt path (exit 130): unchanged by this round and covered by the
  earlier candidate's acceptance, not re-run here.
