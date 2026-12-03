#!/usr/bin/env python3
"""One-off: settle kalango.org as CHAPTER_FAIL with its 404 evidence and print counts."""
from __future__ import annotations

import json
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"
RESULTS = AG / "results.jsonl"

NOTE = (
    "homepage /home/ lists 142 /manga/<slug> links, but every series URL tried returns 404 for both a "
    "browser UA and the Go UA (stale links after a rebuild); direct probe of /manga/falling-blue/ got 404 "
    "then 'Site not recognised'"
)

rows = [json.loads(l) for l in RESULTS.read_text(encoding="utf-8").splitlines() if l.strip()]
for rec in rows:
    if rec["domain"] == "kalango.org":
        rec["status"] = "CHAPTER_FAIL"
        rec["notes"] = NOTE

tmp = RESULTS.with_suffix(".jsonl.tmp")
with tmp.open("w", encoding="utf-8") as fh:
    for rec in rows:
        fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
tmp.replace(RESULTS)

counts = {}
for rec in rows:
    counts[rec["status"]] = counts.get(rec["status"], 0) + 1
print(f"rows={len(rows)}")
print(json.dumps(dict(sorted(counts.items())), indent=1))
print("tls_bad=", sum(1 for r in rows.values() if False) if isinstance(rows, dict) else sum(1 for r in rows if r.get("tls_bad")))
