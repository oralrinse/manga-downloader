#!/usr/bin/env python3
"""Patch one row's status/notes in results.jsonl (keeps the rest byte-identical).

Usage: python3 set_status.py <domain> <status> [--note TEXT] [--replace-note]
"""
from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"
RESULTS = AG / "results.jsonl"


def main() -> int:
    domain, status = sys.argv[1], sys.argv[2]
    note = ""
    replace = "--replace-note" in sys.argv
    for a in sys.argv[3:]:
        if a.startswith("--note="):
            note = a.split("=", 1)[1]
    rows = [json.loads(l) for l in RESULTS.read_text(encoding="utf-8").splitlines() if l.strip()]
    hit = 0
    for rec in rows:
        if rec["domain"] != domain:
            continue
        hit += 1
        rec["status"] = status
        if note:
            rec["notes"] = note if replace else (f"{rec['notes']} | {note}" if rec.get("notes") else note)
    if not hit:
        print(f"no row for {domain}")
        return 1
    tmp = RESULTS.with_suffix(".jsonl.tmp")
    with tmp.open("w", encoding="utf-8") as fh:
        for rec in rows:
            fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
    tmp.replace(RESULTS)
    print(f"patched {domain} -> {status} (rows={len(rows)})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
