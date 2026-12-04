# Release-candidate acceptance — `43417d4`, tag `v1.9.7-mvp2`

Artifacts built from the shipped commit by `tools/mvp2/package/build.sh` from an
independent clone; every binary reports `vcs.revision=43417d4c3f751d2ab38011d3f719182ff0b35cdd`,
`vcs.modified=false`, `-trimpath`, `-tags=nodynamic`, `CGO_ENABLED=0`.

| target | bytes | sha256 |
|---|---:|---|
| linux/amd64 | 27,997,804 | `384430e4a5c902a623ddbbd8f4307fe57607ce540c2368eca30b6e425efd7042` |
| linux/arm64 | 26,477,438 | `2767142a7789051c0b272997be81fd3881d2e4841f14a927cbb419dcc2504507` |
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
