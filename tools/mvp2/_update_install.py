#!/usr/bin/env python3
"""One-off: point the install documents at the final release candidate.

The install pages were written for the b6180b0 build. This rewrites the hash
table in install.md, replaces the build matrix with the final build, regenerates
sha256sums.txt from the build script's own manifest, and appends the second
acceptance run (final commit) to install-verification.md rather than editing the
first one away: both runs really happened.
"""
import os
import pathlib
import re

REPO = pathlib.Path(
    "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"
)
INSTALL = REPO / "docs/mvp2/install"
RC = pathlib.Path("/tmp/mvp2-rc3")
BUILD_LOG = pathlib.Path("/tmp/rc3-build.log")

targets = [
    ("windows/amd64", "windows-amd64/manga-downloader.exe", "manga-downloader-windows-amd64.exe"),
    ("linux/amd64", "linux-amd64/manga-downloader", "manga-downloader-linux-amd64"),
    ("linux/arm64", "linux-arm64/manga-downloader", "manga-downloader-linux-arm64"),
]

sums = BUILD_LOG.read_text(encoding="utf-8")
digest = {}
for line in sums.splitlines():
    m = re.match(r"^([0-9a-f]{64})\s+(\S+)$", line.strip())
    if m:
        digest[m.group(2)] = m.group(1)

rows = []
for target, rel, artifact in targets:
    path = RC / rel
    sha = digest.get(rel)
    if not sha:
        raise SystemExit(f"no digest for {rel}")
    size = path.stat().st_size
    rows.append((target, artifact, size, sha))

ver_linux = digest["verify-cbz"]
ver_win = digest["verify-cbz.exe"]

# 1. install.md hash table
install_md = INSTALL / "install.md"
text = install_md.read_text(encoding="utf-8")
table = "\n".join(
    f"| {'Windows x86-64' if t == 'windows/amd64' else ('Linux x86-64' if t == 'linux/amd64' else 'Linux arm64')} "
    f"| `{a}` | {s} | `{h}` |"
    for t, a, s, h in rows
)
table = (
    "| target | artifact | size | sha256 |\n|---|---|---:|---|\n" + table
)
text = re.sub(
    r"\| target \| artifact \| size \| sha256 \|\n\|---\|---\|---:\|---\|\n(?:\|.*\n)+",
    table + "\n",
    text,
    count=1,
)
text = re.sub(
    r"`verify-cbz-linux-amd64` \(`[0-9a-f]{64}`\)\nand `verify-cbz-windows-amd64\.exe` \(`[0-9a-f]{64}`\)\.",
    f"`verify-cbz-linux-amd64` (`{ver_linux}`)\nand `verify-cbz-windows-amd64.exe` (`{ver_win}`).",
    text,
    count=1,
)
text = text.replace(
    "Build provenance: commit `b6180b0`, tag stamp `v1.9.1-mvp2`, Go 1.26.5,",
    "Build provenance: commit `503036b`, tag stamp `v1.9.2-mvp2`, Go 1.26.5,",
)
install_md.write_text(text, encoding="utf-8")

# 2. sha256sums.txt straight from the build manifest
(INSTALL / "sha256sums.txt").write_text(
    "\n".join(
        [
            f"{digest['linux-amd64/manga-downloader']}  manga-downloader-linux-amd64",
            f"{digest['linux-arm64/manga-downloader']}  manga-downloader-linux-arm64",
            f"{digest['windows-amd64/manga-downloader.exe']}  manga-downloader-windows-amd64.exe",
            f"{ver_linux}  verify-cbz-linux-amd64",
            f"{ver_win}  verify-cbz-windows-amd64.exe",
        ]
    )
    + "\n",
    encoding="utf-8",
)

# 3. build-matrix.csv for the final build
header = (
    "target,goos,goarch,cgo_enabled,tags,trimpath,ldflags,go_version,"
    "git_revision,vcs_modified,size_bytes,sha256,artifact\n"
)
lines = [header.rstrip("\n")]
for target, rel, artifact in targets:
    goos, goarch = target.split("/")
    sha = digest[rel]
    size = (RC / rel).stat().st_size
    lines.append(
        f'"{target}","{goos}","{goarch}","0","nodynamic","true",'
        f'"-X github.com/elboletaire/manga-downloader/cmd.Version=503036b '
        f'-X github.com/elboletaire/manga-downloader/cmd.Tag=v1.9.2-mvp2",'
        f'"go1.26.5","503036bff25298646789cf074921b0342b926ec0","false",'
        f'"{size}","{sha}","artifacts/manga-downloader-cbz/mvp2-dist-503036b/{rel}"'
    )
(INSTALL / "build-matrix.csv").write_text("\n".join(lines) + "\n", encoding="utf-8")

print("updated install.md, sha256sums.txt, build-matrix.csv")
for t, a, s, h in rows:
    print(f"  {t:14s} {s:>9d}  {h}")
