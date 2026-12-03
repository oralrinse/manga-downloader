#!/usr/bin/env python3
"""Annotate known 18+ LIVE hosts in results.jsonl (rating mismatch vs queue DB) and re-emit."""
import json

ADULT = {"topcomicporno.com", "hentai20.io", "manhwaddict.com", "komiktap.info", "god-doujin.com"}
path = "docs/mvp2/agents/sweep-probe-a/results.jsonl"
rows = [json.loads(l) for l in open(path, encoding="utf-8") if l.strip()]
for r in rows:
    if r["domain"] in ADULT:
        r["adult"] = True
        r["rating_note"] = "18+ series; queue.csv rates GENERAL"
with open(path, "w", encoding="utf-8") as fh:
    for r in rows:
        fh.write(json.dumps(r, ensure_ascii=False) + "\n")
print("annotated", sum(1 for r in rows if r.get("adult")), "of", len(rows))
