#!/usr/bin/env python3
"""Summarise results.jsonl: status counts, LIVE table, rows worth a second look.

Usage: python3 summarize.py [--all]
"""
from __future__ import annotations

import json
import re
import sys
from collections import Counter
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
RESULTS = ROOT / "docs" / "mvp2" / "agents" / "sweep-family" / "results.jsonl"


def load():
    rows = []
    for line in RESULTS.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if line:
            try:
                rows.append(json.loads(line))
            except json.JSONDecodeError:
                pass
    return rows


def main() -> int:
    rows = load()
    print(f"rows={len(rows)} unique_domains={len({r['domain'] for r in rows})}")
    c = Counter(r["status"] for r in rows)
    for k, v in c.most_common():
        print(f"  {k:16s} {v}")

    print("\nLIVE / LIVE_PARTIAL / SHORT_CHAPTER:")
    for r in rows:
        if r["status"] in ("LIVE", "LIVE_PARTIAL", "SHORT_CHAPTER"):
            print(f"  {r['domain']:26s} {r['status']:13s} pages={r['pages']:3d} "
                  f"l8={str(r['l8']):5s} sha={r['cbz_sha256'][:16]} ser={r['series_url'][:70]}")

    print("\nbig NO_SERIES_LINK homepages (>25KB body) worth a heuristic look:")
    for r in rows:
        if r["status"] == "NO_SERIES_LINK":
            m = re.search(r"home 200 \((\d+) bytes\)", r.get("notes", ""))
            if m and int(m.group(1)) > 25000:
                print(f"  {r['domain']:26s} home={m.group(1)}B final={r['final_host']}")

    print("\nCHAPTER_FAIL / UNRECOGNISED / TIMEOUT / NO_CHAPTERS:")
    for r in rows:
        if r["status"] in ("CHAPTER_FAIL", "UNRECOGNISED", "TIMEOUT", "NO_CHAPTERS"):
            print(f"  {r['domain']:26s} {r['status']:14s} pages={r['pages']:3d} "
                  f"ser={r['series_status']} | {r.get('notes','')[:130]}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
