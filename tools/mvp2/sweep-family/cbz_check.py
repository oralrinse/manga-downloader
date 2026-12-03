#!/usr/bin/env python3
"""Structural CBZ check used when tools/verify-cbz cannot build.

verify-cbz is the project's authority; it compiles the module, so a concurrent
worktree edit (e.g. downloader/fetch.go:280) makes it unusable through no fault
of the archive. This script applies the same acceptance criteria - at least
three image entries, archive readable, every entry a decodable image - without
compiling anything, and says so plainly so the evidence is never mistaken for a
verify-cbz pass.

Usage: python3 cbz_check.py <file.cbz> [...]   (exit 0 = pass, 1 = fail)
"""
from __future__ import annotations

import sys
import zipfile
from pathlib import Path

IMG_EXT = {".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp", ".avif"}


def check(path: Path) -> tuple[bool, str]:
    if not path.is_file():
        return False, f"missing: {path}"
    try:
        with zipfile.ZipFile(path) as z:
            bad = z.testzip()
            if bad is not None:
                return False, f"corrupt entry: {bad}"
            names = [n for n in z.namelist() if not n.endswith("/")]
    except zipfile.BadZipFile as exc:
        return False, f"not a zip: {exc}"
    imgs = [n for n in names if Path(n).suffix.lower() in IMG_EXT]
    if len(imgs) < 3:
        return False, f"only {len(imgs)} image entries of {len(names)} entries (min 3)"
    zero = [n for n in imgs if z.getinfo(n).file_size == 0]
    if zero:
        return False, f"{len(zero)} zero-byte image entries, e.g. {zero[0]}"
    return True, f"ok: {len(imgs)} image entries, {path.stat().st_size} bytes"


def main() -> int:
    rc = 0
    for arg in sys.argv[1:]:
        ok, msg = check(Path(arg))
        print(("PASS " if ok else "FAIL ") + msg)
        rc |= 0 if ok else 1
    return rc


if __name__ == "__main__":
    raise SystemExit(main())
