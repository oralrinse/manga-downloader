#!/usr/bin/env python3
"""Compare two independent downloads of the same chapter (L8 evidence).

Why not compare archive bytes: a CBZ stores file timestamps, so two runs with
identical pages still produce different archives. Compare page names and
per-page sha256 instead.

L8 requires: same page-name set, zero pages whose content differs, both runs
non-empty. The page count alone is not enough (a page could be swapped).

Usage:
  python3 tools/site-matrix/compare_runs.py run1.cbz run2.cbz [--json]
Exit code 0 when the two runs are equivalent, 1 otherwise.
"""
from __future__ import annotations

import hashlib
import json
import os
import sys
import zipfile


def pages(path: str) -> dict[str, str]:
    out = {}
    with zipfile.ZipFile(path) as zf:
        for info in zf.infolist():
            if info.is_dir():
                continue
            out[os.path.basename(info.filename)] = hashlib.sha256(zf.read(info.filename)).hexdigest()
    return out


def main(argv: list[str]) -> int:
    args = [a for a in argv[1:] if not a.startswith("--")]
    if len(args) != 2:
        print(__doc__.strip().splitlines()[0], file=sys.stderr)
        print("usage: compare_runs.py run1.cbz run2.cbz [--json]", file=sys.stderr)
        return 2
    first, second = args
    for path in (first, second):
        if not os.path.isfile(path):
            print(f"missing archive: {path}", file=sys.stderr)
            return 2

    p1, p2 = pages(first), pages(second)
    only_first = sorted(set(p1) - set(p2))
    only_second = sorted(set(p2) - set(p1))
    differing = sorted(n for n in p1 if n in p2 and p1[n] != p2[n])
    same_names = not only_first and not only_second
    identical = same_names and not differing and bool(p1)

    report = {
        "run1": first,
        "run2": second,
        "pages_run1": len(p1),
        "pages_run2": len(p2),
        "same_page_names": same_names,
        "only_in_run1": only_first[:10],
        "only_in_run2": only_second[:10],
        "differing_pages": len(differing),
        "differing_sample": differing[:10],
        "l8": identical,
    }
    if "--json" in argv:
        print(json.dumps(report, indent=2, ensure_ascii=False))
    else:
        print(f"pages: {len(p1)} vs {len(p2)}")
        print(f"same page names: {same_names}")
        if only_first:
            print(f"only in run1: {', '.join(only_first[:10])}")
        if only_second:
            print(f"only in run2: {', '.join(only_second[:10])}")
        print(f"differing pages: {len(differing)}")
        for name in differing[:10]:
            print(f"  {name}")
        print("L8:", "YES" if identical else "NO")
    return 0 if identical else 1


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
