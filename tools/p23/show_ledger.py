#!/usr/bin/env python3
"""Print one line per ledger record: status, site, adapter/pages and the reason."""
import glob
import json
import sys

for pattern in sys.argv[1:]:
    for path in sorted(glob.glob(pattern)):
        for line in open(path, encoding="utf-8"):
            line = line.strip()
            if not line:
                continue
            try:
                r = json.loads(line)
            except json.JSONDecodeError:
                continue
            note = (r.get("notes") or r.get("cli_tail") or "")
            if isinstance(note, list):
                note = " | ".join(str(x) for x in note)
            note = " ".join(str(note).split())[:110]
            print("%-14s %-26s %-12s p=%-4s %s" % (
                r.get("status", "?"), r.get("site", "?"), r.get("adapter") or "-",
                r.get("pages_downloaded") or "-", note))
