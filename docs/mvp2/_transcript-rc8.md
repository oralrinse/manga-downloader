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
