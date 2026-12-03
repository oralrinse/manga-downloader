#!/usr/bin/env python3
"""Point install.md's quoted transcripts at the final RC and append the RC3 run."""
import pathlib
import re

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
INSTALL = REPO / "docs/mvp2/install"

md = INSTALL / "install.md"
text = md.read_text(encoding="utf-8")
text = text.replace(
    "Version: b6180b0 (v1.9.1-mvp2) - App is outdated. Download latest (28.0.0) from:",
    "Version: 503036b (v1.9.2-mvp2) - App is outdated. Download latest (28.0.0) from:",
)
text = text.replace(
    "| `--version` | 0 | `b6180b0 (v1.9.1-mvp2)` |",
    "| `--version` | 0 | `503036b (v1.9.2-mvp2)` |",
)
md.write_text(text, encoding="utf-8")

ver = INSTALL / "install-verification.md"
text = ver.read_text(encoding="utf-8")
text = text.replace(
    "- Source: commit `b6180b076f94032d01f7fbd8e2a1286a15522a93` (HEAD `b6180b0`), clean worktree",
    "- Source: sections 1–11 were run against commit `b6180b0`; section 12 re-runs the\n"
    "  acceptance against the final release candidate, commit `503036b`. Both runs are\n"
    "  recorded because both really happened.",
)

section = """
## 12. Final release candidate — `503036b`

The MVP round ended on a different commit, so the acceptance was re-run against
a fresh build of the final tree. Nothing in sections 1–11 was edited: it remains
the transcript of the `b6180b0` build.

- Source: commit `503036bff25298646789cf074921b0342b926ec0` (HEAD `503036b`), clean worktree
- Build: `REV=$(git rev-parse HEAD) VERSION=503036b TAG=v1.9.2-mvp2 OUT=/tmp/mvp2-rc3 SRC=/tmp/mvp2-src-rc3 bash tools/mvp2/package/build.sh`
- Build script clones `git archive` of the revision into `SRC` and never reads the
  worktree, so uncommitted edits cannot leak in. Every artifact reports
  `vcs.revision=503036bff252…`, `vcs.modified=false`, `-trimpath`, `-tags=nodynamic`,
  `CGO_ENABLED=0`, Go 1.26.5.
- Durable copies: `artifacts/manga-downloader-cbz/mvp2-dist-503036b/` (with `build.log`).

| target | size | sha256 |
|---|---:|---|
| linux/amd64 | 27635901 | `bc2e408ec0d63c3c04452f13eb3bc844d216428b9c2d19b07d6412fe1df738eb` |
| linux/arm64 | 26178423 | `5dbf050e94dc8f6041fa21a99f8db590798bd07780d9a2131afc6bd1399dee2b` |
| windows/amd64 | 28334592 | `238fdd7911d48702bc082e0f0cb89a04692795411ab2466168bb4b73fff151bc` |
| verify-cbz (linux/amd64) | 9845013 | `55286ccc647a2c8e883d21a2d2a56df564cf3ca53b6c803e971126b93c5fa1e6` |
| verify-cbz (windows/amd64) | 10246656 | `38e12f91e6ada458aafe772c323858509fecadeb273fe9692266cca03b00ab49` |

Clean run, empty `HOME=/tmp/cleanhome3`, `env -i`, cwd `/tmp/clean3`:

| step | exit | observed |
|---|---:|---|
| `--version` | 0 | `Version: 503036b (v1.9.2-mvp2)` |
| `sites` (no matrix file) | 0 | `105 site(s) · identified 105` |
| MANWA chapter 1 download | 0 | 60 pages, sha256 `73bb582783d22e6fb4886cec45b9a35f26f3d9e3cb261802479206e5c1eec37e` |
| `verify-cbz` on that archive | 0 | `OK` |
| `--resume` on the same chapter | 0 | `1 of 1 chapters were already archived and were skipped` |
| out-of-range chapter `99` | 1 | `No chapters found for the specified ranges "99": the series lists 25 chapter(s), 1..24` |

`HOME` was still empty afterwards (the binary writes no config unless asked), and
the downloaded archive is byte-identical to the archive recorded in
`docs/site-integration/raw/downloads-mvp2-20261203.jsonl`, which is what makes
this an acceptance test rather than a smoke test.

Unchanged from section 11: arm64 is **build-only** on this machine (no qemu or
binfmt handler), exit codes 3 and 130 are documented but were not observed, and
there is no installer or code signing.
"""

if "## 12. Final release candidate" not in text:
    text = text.rstrip("\n") + "\n" + section
ver.write_text(text, encoding="utf-8")
print("install.md transcripts updated; section 12 appended")
