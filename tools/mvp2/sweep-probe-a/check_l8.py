#!/usr/bin/env python3
"""Independent L8 cross-check: recompute sha256 of run1/run2 archives for each LIVE host
and compare page-name lists, straight from disk."""
import hashlib
import json
import os
import zipfile

ROOT = "/tmp/mvp2/sweep-probe-a"
rows = [json.loads(l) for l in open("docs/mvp2/agents/sweep-probe-a/results.jsonl", encoding="utf-8")]
live = [r for r in rows if r["status"] == "LIVE"]
print("results", len(rows), "live", len(live))

for r in live:
    d = r["domain"]
    a, b = f"{ROOT}/{d}/run1", f"{ROOT}/{d}/run2"
    out = []
    for run in (a, b):
        cbz = None
        for base, _, files in os.walk(run):
            for f in files:
                if f.endswith(".cbz"):
                    cbz = os.path.join(base, f)
        if not cbz:
            out.append("MISSING")
            continue
        h = hashlib.sha256(open(cbz, "rb").read()).hexdigest()
        with zipfile.ZipFile(cbz) as z:
            pages = sorted(os.path.basename(n) for n in z.namelist() if not n.endswith("/"))
        out.append((h, pages, os.path.getsize(cbz)))
    if out[0] == "MISSING" or out[1] == "MISSING":
        print(d, "ARCHIVE MISSING", out)
        continue
    same_hash = out[0][0] == out[1][0]
    same_pages = out[0][1] == out[1][1]
    print(f"{d:22s} run1={out[0][0][:16]} run2={out[1][0][:16]} same_sha={same_hash} "
          f"same_pages={same_pages} pages={len(out[0][1])} bytes={out[0][2]}")
