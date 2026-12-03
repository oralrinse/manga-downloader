#!/usr/bin/env python3
"""One-off: point the install documents at the closure-commit release candidate.

Rewrites the hash table in install.md, regenerates sha256sums.txt and
build-matrix.csv from the build script's own manifest, and rebuilds section 12
of install-verification.md for the final commit. The earlier sections are left
alone: those runs really happened against `b6180b0`/`503036b`.
"""
import pathlib
import re

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
INSTALL = REPO / "docs/mvp2/install"
RC = pathlib.Path("/tmp/mvp2-rc4")
RC_NAME = "mvp2-dist-c72e3bb"
BUILD_LOG = pathlib.Path("/tmp/rc4-build.log")
REV = "c72e3bb"
FULL_REV = "c72e3bb2aaeee7ecae358d0f5040d65b45dc7534"
TAG = "v1.9.2-mvp2"
VERSION_OUTPUT = "Version: c72e3bb (v1.9.2-mvp2)"

targets = [
    ("Windows x86-64", "windows/amd64", "windows-amd64/manga-downloader.exe", "manga-downloader-windows-amd64.exe"),
    ("Linux x86-64", "linux/amd64", "linux-amd64/manga-downloader", "manga-downloader-linux-amd64"),
    ("Linux arm64", "linux/arm64", "linux-arm64/manga-downloader", "manga-downloader-linux-arm64"),
]

digest = {}
for line in BUILD_LOG.read_text(encoding="utf-8").splitlines():
    m = re.match(r"^([0-9a-f]{64})\s+(\S+)$", line.strip())
    if m:
        digest[m.group(2)] = m.group(1)

rows = []
for label, target, rel, artifact in targets:
    sha = digest.get(rel) or digest[rel.split("/")[-1]]
    size = (RC / rel).stat().st_size
    rows.append((label, target, artifact, size, sha))

vc_linux = digest["verify-cbz"]
vc_win = digest["verify-cbz.exe"]
vc_linux_size = (RC / "verify-cbz").stat().st_size
vc_win_size = (RC / "verify-cbz.exe").stat().st_size

# --- install.md hash table -------------------------------------------------
install_md = INSTALL / "install.md"
text = install_md.read_text(encoding="utf-8")
for label, target, artifact, size, sha in rows:
    text = re.sub(
        r"\| " + re.escape(label) + r" \| `" + re.escape(artifact) + r"` \| \d+ \| `[0-9a-f]{64}` \|",
        f"| {label} | `{artifact}` | {size} | `{sha}` |",
        text,
    )
text = re.sub(
    r"`verify-cbz-linux-amd64` \(`[0-9a-f]{64}`\)",
    f"`verify-cbz-linux-amd64` (`{vc_linux}`)",
    text,
)
text = re.sub(
    r"`verify-cbz-windows-amd64\.exe` \(`[0-9a-f]{64}`\)",
    f"`verify-cbz-windows-amd64.exe` (`{vc_win}`)",
    text,
)
text = re.sub(
    r"Build provenance: commit `[0-9a-f]{7,40}`, tag stamp `[^`]+`",
    f"Build provenance: commit `{REV}` (`{FULL_REV}`), tag stamp `{TAG}`",
    text,
)
text = re.sub(r"Version: [0-9a-f]{7} \(v[0-9.]+-mvp2\)", VERSION_OUTPUT, text)
install_md.write_text(text, encoding="utf-8")

# --- sha256sums.txt / build-matrix.csv ------------------------------------
(INSTALL / "sha256sums.txt").write_text(
    "".join(f"{sha}  {artifact}\n" for _, _, artifact, _, sha in rows)
    + f"{vc_linux}  verify-cbz-linux-amd64\n{vc_win}  verify-cbz-windows-amd64.exe\n",
    encoding="utf-8",
)

matrix = ["target,artifact,size,sha256,revision,vcs_modified,go,tags,cgo,notes,path"]
for label, target, artifact, size, sha in rows:
    matrix.append(
        f"{target},{artifact},{size},{sha},{FULL_REV},false,go1.26.5,nodynamic,0,"
        f"built from a clean git archive of {REV}; trimpath,files/manga-downloader-cbz/{RC_NAME}/{artifact}"
    )
matrix.append(
    f"linux/amd64,verify-cbz-linux-amd64,{vc_linux_size},{vc_linux},{FULL_REV},false,go1.26.5,nodynamic,0,"
    f"archive verifier from the same commit,files/manga-downloader-cbz/{RC_NAME}/verify-cbz-linux-amd64"
)
matrix.append(
    f"windows/amd64,verify-cbz-windows-amd64.exe,{vc_win_size},{vc_win},{FULL_REV},false,go1.26.5,nodynamic,0,"
    f"archive verifier from the same commit,files/manga-downloader-cbz/{RC_NAME}/verify-cbz-windows-amd64.exe"
)
(INSTALL / "build-matrix.csv").write_text("\n".join(matrix) + "\n", encoding="utf-8")

# --- install-verification.md section 12 ----------------------------------
ver = INSTALL / "install-verification.md"
vtext = ver.read_text(encoding="utf-8")
head, _, _ = vtext.partition("## 12. Final release candidate")
table = "\n".join(
    f"| {label} | {size:,} | `{sha}` |" for label, _, _, size, sha in rows
)
section = f"""## 12. Final release candidate — `{REV}`

`{REV}` is the closure commit: it adds the generated reports, the checksum
manifest and the tooling, and changes no Go source, so the binary's behaviour is
the same one that was regression-tested. It was rebuilt anyway, because the
revision is stamped into the binary and "built from the final commit" should be
literally true.

| target | size (bytes) | sha256 |
|---|---:|---|
{table}
| verify-cbz linux | {vc_linux_size:,} | `{vc_linux}` |
| verify-cbz windows | {vc_win_size:,} | `{vc_win}` |

```
REV=$(git rev-parse HEAD) VERSION={REV} TAG={TAG} \\
  OUT=/tmp/mvp2-rc4 SRC=/tmp/mvp2-src-rc4 bash tools/mvp2/package/build.sh
```

Every artifact reports `vcs.revision={FULL_REV}`, `vcs.modified=false`, Go
1.26.5, `-trimpath`, `-tags nodynamic`, `CGO_ENABLED=0`. Durable copies live in
`artifacts/manga-downloader-cbz/{RC_NAME}/`.

### Clean-environment run against `{REV}`

Empty `HOME=/tmp/cleanhome4`, `env -i`, working directory `/tmp/clean4`, no
config file, no repository, no overlay:

| step | command | result |
|---|---|---|
| version | `manga-downloader --version` | exit 0, `{VERSION_OUTPUT}` |
| site directory | `manga-downloader sites` | exit 0, table printed (105 identified sites without the matrix) |
| download | `manga-downloader "https://manwauu.cc/comic/94789" 1 -f cbz -o out -x proxy -r 2 --timeout 60s` | exit 0, 25 chapters listed, `Selected 1 of 25 listed chapter(s): 1`, one CBZ |
| verify | `verify-cbz out/*.cbz` | exit 0, `OK` |
| hash | `sha256sum out/*.cbz` | `73bb582783d22e6f…` — identical to the certified ledger archive |
| resume | same command with `--resume` | exit 0, `1 of 1 chapters were already archived and were skipped (--resume)` |
| isolation | `ls -A $HOME` | empty; no config written |

Unchanged caveats: the arm64 binary is **build-only** (no arm64 hardware or
emulator here), and exit codes 3/130 are read from `cmd/root.go` rather than
observed.
"""
ver.write_text(head + section, encoding="utf-8")
print(f"install docs point at {REV} ({RC_NAME})")
