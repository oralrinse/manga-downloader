#!/usr/bin/env python3
"""Print a jsonl file's selected fields."""
import json
import sys

path = sys.argv[1]
fields = sys.argv[2:] or ["domain", "series_url"]
for line in open(path, encoding="utf-8"):
    line = line.strip()
    if not line:
        continue
    r = json.loads(line)
    print(" | ".join(str(r.get(f, "")) for f in fields))
