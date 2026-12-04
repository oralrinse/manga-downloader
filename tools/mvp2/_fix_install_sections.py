#!/usr/bin/env python3
"""De-duplicate and tighten the release-candidate sections of install-verification.md.

Two defects came out of running update_install.py twice for the same candidate:
section 13 was appended a second time, and section 15 repeated its hash table
because the transcript carried one of its own. This script asserts the anchors
first and fails loudly if the file does not look the way it expects.
"""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
DOC = ROOT / "docs/mvp2/install/install-verification.md"

text = DOC.read_text(encoding="utf-8")

# 1. drop the duplicated section 13 (keep the first copy).
first = text.index("## 13. Release candidate `af36414`")
second = text.index("## 13. Release candidate `af36414`", first + 10)
nxt = text.index("## 14. Release candidate `ef29fea`", second)
dup = text[second:nxt]
if "Built from `af364144495b318606338cb2bc802f66f3aa8af0`" not in dup:
    sys.exit("second section 13 does not look like a duplicate; refusing")
text = text[:second] + text[nxt:]
print("removed duplicated section 13: %d bytes" % len(dup))

# 2. rebuild section 15 without the transcript's repeated table.
start = text.index("## 15. Release candidate `9e4a74a`")
clean = """## 15. Release candidate `9e4a74a`

Built from `9e4a74a29ad001a0333a2210aa897f3bf83cb46a` (tag `v1.9.6-mvp2`) by
`tools/mvp2/package/build.sh` from an independent `git archive` clone, not from
the worktree. Every binary reports `vcs.revision=9e4a74a…`,
`vcs.modified=false`, `-trimpath`, `-tags=nodynamic`, `CGO_ENABLED=0`.

```bash
REV=$(git rev-parse HEAD) VERSION=9e4a74a TAG=v1.9.6-mvp2 \\
  OUT=/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp2-dist-9e4a74a \\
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

### Not exercised on this candidate

linux/arm64 (built and statically linked, **not executed** — no aarch64 hardware
and no qemu/binfmt handler here); profile authentication; the BAC browser path;
`--convert-images`, `--allow-partial` and the interrupt path (exit 130) — all
unchanged this round and covered by the earlier candidates.
"""
text = text[:start] + clean
DOC.write_text(text, encoding="utf-8")
print("rewrote section 15; file now %d bytes" % len(text))
