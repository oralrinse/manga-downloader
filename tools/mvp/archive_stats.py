#!/usr/bin/env python3
"""Print page count, size and sha256 for CBZ archives.

    python3 tools/mvp/archive_stats.py <path-or-glob> [...]
"""

import glob
import hashlib
import os
import sys
import zipfile


def stats(path):
    with zipfile.ZipFile(path) as zf:
        pages = len([n for n in zf.namelist() if not n.endswith("/")])
    digest = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            digest.update(chunk)
    return pages, os.path.getsize(path), digest.hexdigest()


def main():
    paths = []
    for arg in sys.argv[1:]:
        paths.extend(sorted(glob.glob(arg)) or [])
    if not paths:
        sys.exit("no archives matched")
    for path in paths:
        try:
            pages, size, sha = stats(path)
        except Exception as exc:  # noqa: BLE001 - reported, not hidden
            print(f"ERR {path}: {exc}")
            continue
        print(f"{pages:4d}p {size:10d} {sha[:16]} {sha} {path}")


if __name__ == "__main__":
    main()
