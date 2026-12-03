#!/usr/bin/env python3
"""One-off: make the RC provenance statement exact about the two revisions."""
import pathlib

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")

install = REPO / "docs/mvp2/install/install.md"
t = install.read_text(encoding="utf-8")
old = """`vcs.modified=false`. Verify an artifact with `sha256sum` (Linux) or
`Get-FileHash -Algorithm SHA256` (Windows); full hashes are in
`sha256sums.txt`, build metadata in `build-info.txt`."""
new = """`vcs.modified=false`. The binaries were built from `c72e3bb`; the commit that
ships them (`0c4ae97`) changes only these install pages, the checksum manifest,
`engineering.md` and the one-off updater script, so no Go source differs between
the two. Verify an artifact with `sha256sum` (Linux) or
`Get-FileHash -Algorithm SHA256` (Windows); full hashes are in
`sha256sums.txt`, build metadata in `build-info.txt`."""
assert old in t, "provenance paragraph not found in install.md"
install.write_text(t.replace(old, new, 1), encoding="utf-8")

ver = REPO / "docs/mvp2/install/install-verification.md"
vt = ver.read_text(encoding="utf-8")
old2 = (
    "`c72e3bb` is the closure commit: it adds the generated reports, the checksum\n"
    "manifest and the tooling, and changes no Go source, so the binary's behaviour is\n"
    "the same one that was regression-tested."
)
new2 = old2 + (
    " The commit that carries these pages\n"
    "(`0c4ae97`) differs from it only in documentation, the checksum manifest and the\n"
    "updater script: `git diff --stat c72e3bb 0c4ae97` touches no Go file."
)
assert old2 in vt, "section 12 preamble not found"
ver.write_text(vt.replace(old2, new2, 1), encoding="utf-8")
print("provenance statements made precise")
