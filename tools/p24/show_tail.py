#!/usr/bin/env python3
"""Print status + tail of every record in a sweep ledger."""
import json
import sys

path = sys.argv[1]
for line in open(path, encoding="utf-8"):
    try:
        r = json.loads(line)
    except json.JSONDecodeError:
        continue
    tail = r.get("cli_tail") or r.get("notes") or ""
    if isinstance(tail, list):
        tail = " | ".join(str(t) for t in tail)
    tail = tail.strip().replace("\n", " | ")
    print("%-14s %-24s %s" % (r.get("status", ""), r.get("site", ""), tail[:600]))
