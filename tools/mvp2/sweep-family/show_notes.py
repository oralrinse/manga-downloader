#!/usr/bin/env python3
"""Print compact rows from a results jsonl file.

Usage: python3 show_notes.py [path] [--status=NAME] [--width=160]
"""
from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"


def main() -> int:
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    status = ""
    width = 160
    for a in sys.argv[1:]:
        if a.startswith("--status="):
            status = a.split("=", 1)[1]
        if a.startswith("--width="):
            width = int(a.split("=", 1)[1])
    path = Path(args[0]) if args else AG / "results.jsonl"
    for line in path.read_text(encoding="utf-8").splitlines():
        if not line.strip():
            continue
        r = json.loads(line)
        if status and r.get("status") != status:
            continue
        print(f"{r['domain']:26s} {r['status']:14s} home={r.get('home_status')} "
              f"final={r.get('final_host','')[:28]:28s} pages={r.get('pages')} "
              f"| {(r.get('notes') or '')[:width]}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
