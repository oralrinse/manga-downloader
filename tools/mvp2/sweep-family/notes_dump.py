#!/usr/bin/env python3
"""Print status/pages/notes for the given domains."""
from __future__ import annotations

import json
import sys
from pathlib import Path

RESULTS = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/mvp2/agents/sweep-family/results.jsonl")
want = set(sys.argv[1:])
for line in RESULTS.read_text(encoding="utf-8").splitlines():
    if not line.strip():
        continue
    r = json.loads(line)
    if want and r["domain"] not in want:
        continue
    print(f"{r['domain']} [{r['status']}] pages={r.get('pages')} exit={r.get('exit_code')} host={r.get('final_host')}")
    print(f"   {(r.get('notes') or '')[:300]}")
