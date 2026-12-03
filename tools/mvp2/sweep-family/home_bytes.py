#!/usr/bin/env python3
"""Bucket NO_SERIES_LINK rows by homepage size so placeholders are separated
from real pages that may hide a series base the heuristic does not know.

Usage: python3 home_bytes.py [--status=NO_SERIES_LINK] [--min=8000]
"""
from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"


def main() -> int:
    status = "NO_SERIES_LINK"
    minimum = 8000
    for a in sys.argv[1:]:
        if a.startswith("--status="):
            status = a.split("=", 1)[1]
        if a.startswith("--min="):
            minimum = int(a.split("=", 1)[1])
    rows = [json.loads(l) for l in (AG / "results.jsonl").read_text(encoding="utf-8").splitlines() if l.strip()]
    buckets = {}
    hits = []
    for r in rows:
        if r["status"] != status:
            continue
        m = re.search(r"home 200 \((\d+) bytes\)", r.get("notes", ""))
        if not m:
            buckets["no-size-note"] = buckets.get("no-size-note", 0) + 1
            continue
        n = int(m.group(1))
        b = ("<2K" if n < 2000 else "2-8K" if n < 8000 else "8-25K" if n < 25000 else ">=25K")
        buckets[b] = buckets.get(b, 0) + 1
        if n >= minimum:
            hits.append((n, r["domain"], r["final_host"]))
    print(f"{status} size buckets: {json.dumps(buckets, sort_keys=True)}")
    for n, d, fh in sorted(hits, reverse=True):
        print(f"  {n:7d}B {d:28s} final={fh}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
