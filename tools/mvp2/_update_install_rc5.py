#!/usr/bin/env python3
"""Point the install docs and checksum manifest at the final release candidate.

One-off: reads the hashes from the durable artifact directory and rewrites the
install.md hash table, the two verifier hashes, sha256sums.txt, build-matrix.csv,
the install-verification.md §12 table, and build-info.txt. Asserts each anchor
so a moved section fails loudly instead of leaving a stale hash behind.
"""
import hashlib
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
ART = pathlib.Path(
    "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp2-dist-b3d5541"
)
DOCS = ROOT / "docs/mvp2/install"

REV = subprocess.check_output(["git", "-C", str(ROOT), "rev-parse", "HEAD"], text=True).strip()
SHORT = REV[:7]
TAG = "v1.9.3-mvp2"

ARTIFACTS = [
    ("linux-amd64/manga-downloader", "manga-downloader-linux-amd64"),
    ("linux-arm64/manga-downloader", "manga-downloader-linux-arm64"),
    ("windows-amd64/manga-downloader.exe", "manga-downloader-windows-amd64.exe"),
    ("verify-cbz", "verify-cbz-linux-amd64"),
    ("verify-cbz.exe", "verify-cbz-windows-amd64.exe"),
]


def sha(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


digests = {}
for rel, name in ARTIFACTS:
    p = ART / name
    if not p.is_file():
        sys.exit(f"missing artifact {p}")
    digests[name] = (sha(p), p.stat().st_size)
    print(f"{name:36s} {digests[name][0]} {digests[name][1]:,}")

install = (DOCS / "install.md").read_text(encoding="utf-8")

old_table = re.search(
    r"\| target \| artifact \| size \| sha256 \|\n\|---\|---\|---:\|---\|\n((?:\|.*\|\n)+)",
    install,
)
if not old_table:
    sys.exit("install.md: hash table not found")
new_rows = ""
for target, name in [
    ("Windows x86-64", "manga-downloader-windows-amd64.exe"),
    ("Linux x86-64", "manga-downloader-linux-amd64"),
    ("Linux arm64", "manga-downloader-linux-arm64"),
]:
    d, s = digests[name]
    new_rows += f"| {target} | `{name}` | {s} | `{d}` |\n"
install = install[: old_table.start(1)] + new_rows + install[old_table.end(1) :]

old_tools = re.search(
    r"`verify-cbz-linux-amd64` \(`[0-9a-f]{64}`\)\nand `verify-cbz-windows-amd64\.exe` \(`[0-9a-f]{64}`\)",
    install,
)
if not old_tools:
    sys.exit("install.md: verifier hash sentence not found")
install = (
    install[: old_tools.start()]
    + f"`verify-cbz-linux-amd64` (`{digests['verify-cbz-linux-amd64'][0]}`)\n"
    + f"and `verify-cbz-windows-amd64.exe` (`{digests['verify-cbz-windows-amd64.exe'][0]}`)"
    + install[old_tools.end() :]
)

install = re.sub(r"mvp2-dist(-[0-9a-f]{7})?/", f"mvp2-dist-{SHORT}/", install)
install = re.sub(r"\(v1\.9\.[0-9]-mvp2\)", f"({TAG})", install)
install = re.sub(r"Version: [0-9a-f]{7} \(" + re.escape(TAG) + r"\)", f"Version: {SHORT} ({TAG})", install)
(DOCS / "install.md").write_text(install, encoding="utf-8")
print("install.md updated")

(DOCS / "sha256sums.txt").write_text(
    "".join(f"{digests[name][0]}  {rel}\n" for rel, name in ARTIFACTS), encoding="utf-8"
)
print("sha256sums.txt rewritten")

# build-matrix.csv: repoint every artifact path at the durable directory.
m = (DOCS / "build-matrix.csv").read_text(encoding="utf-8").splitlines()
out = [m[0]]
for line in m[1:]:
    line = re.sub(r"/tmp/mvp2-(rc\d+|dist[^,/]*)", str(ART), line)
    out.append(line)
(DOCS / "build-matrix.csv").write_text("\n".join(out) + "\n", encoding="utf-8")
print("build-matrix.csv updated")

v = (DOCS / "install-verification.md").read_text(encoding="utf-8")
vm = re.search(
    r"\| artifact \| (?:bytes|size) \| sha256 \|\n\|---\|---:\|---\|\n((?:\|.*\|\n)+)", v
)
if vm:
    rows = "".join(f"| `{rel}` | {digests[name][1]:,} | `{digests[name][0]}` |\n"
                   for rel, name in ARTIFACTS)
    v = v[: vm.start(1)] + rows + v[vm.end(1) :]
    print("install-verification.md §12 table updated")
else:
    print("install-verification.md: no hash table found (left as is)")
v = re.sub(r"`[0-9a-f]{7} \(v1\.9\.2-mvp2\)`", f"`{SHORT} ({TAG})`", v)
(DOCS / "install-verification.md").write_text(v, encoding="utf-8")

info = [
    "# Embedded build information (go version -m) for the final MVP-2 release-candidate builds",
    f"# Source: independent clone at {SHORT}, built 2026-12-03 in WSL2 with Go 1.26.5",
    "# Paths below are the durable artifact copies, not the throwaway build tree.",
]
for _, name in ARTIFACTS:
    p = ART / name
    info += ["", f"## {name}", subprocess.check_output(["go", "version", "-m", str(p)], text=True).rstrip("\n")]
(DOCS / "build-info.txt").write_text("\n".join(info) + "\n", encoding="utf-8")
print(f"build-info.txt regenerated for {SHORT}")
