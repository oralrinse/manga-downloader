#!/usr/bin/env python3
"""Dump chosen fields of a JSONL file: python3 view_jsonl.py <file> [fields...]."""
from __future__ import annotations

import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
fields = sys.argv[2:] or ["domain", "status", "notes"]
for line in path.read_text(encoding="utf-8").splitlines():
    if not line.strip():
        continue
    rec = json.loads(line)
    print(" | ".join(f"{f}={str(rec.get(f))[:220]}" for f in fields))
