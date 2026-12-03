#!/usr/bin/env python3
"""Print domain + status + series_url for the domains given as arguments.

Usage: python3 show_series.py tiraninha.world leemiau.com ...
"""
from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"


def main() -> int:
    want = set(sys.argv[1:])
    for line in (AG / "results.jsonl").read_text(encoding="utf-8").splitlines():
        if not line.strip():
            continue
        r = json.loads(line)
        if r["domain"] in want:
            print(f"{r['domain']:24s} {r['status']:14s} series={r['series_url']}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
