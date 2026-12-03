#!/usr/bin/env python3
"""Integrity check for the delivered sweep artefacts."""
from __future__ import annotations

import csv
import json
from collections import Counter
from pathlib import Path

AG = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/mvp2/agents/sweep-family")
rows = [json.loads(l) for l in (AG / "results.jsonl").read_text(encoding="utf-8").splitlines() if l.strip()]
domains = [r["domain"] for r in rows]
print(f"rows={len(rows)} unique_domains={len(set(domains))} dupes={[d for d, c in Counter(domains).items() if c > 1]}")
print("status:", dict(sorted(Counter(r["status"] for r in rows).items())))
print("l8 rows:", [r["domain"] for r in rows if r.get("l8")])
print("missing fields:", [r["domain"] for r in rows if not all(k in r for k in
      ("domain", "final_host", "home_status", "series_url", "series_source", "probe_chapters",
       "exit_code", "pages", "bytes", "cbz_sha256", "verify_exit", "l7", "l8", "status", "notes"))])
plan = list(csv.DictReader((AG / "live-plan.csv").read_text(encoding="utf-8").splitlines()))
print(f"live-plan rows={len(plan)}: {[p['domain'] for p in plan]}")
print(f"report bytes={(AG / 'report.md').stat().st_size}")
