#!/usr/bin/env python3
"""Collect sweep rows whose markers contain 'next' and status is UNRECOGNISED/NO_CHAPTERS."""
import csv
import glob
import json
import os

ROOT = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(ROOT, "..", "..", "..", ".."))

rows = []
seen = set()
for path in sorted(glob.glob(os.path.join(REPO, "docs", "mvp2", "agents", "*", "results.jsonl"))):
    with open(path, encoding="utf-8") as fh:
        for lineno, line in enumerate(fh, 1):
            line = line.strip()
            if not line:
                continue
            try:
                obj = json.loads(line)
            except json.JSONDecodeError:
                continue
            markers = obj.get("markers") or []
            if "next" not in markers:
                continue
            status = obj.get("status", "")
            if status not in ("UNRECOGNISED", "NO_CHAPTERS"):
                continue
            domain = obj.get("domain") or obj.get("final_host") or ""
            key = (domain, status, obj.get("series_url", ""))
            if key in seen:
                continue
            seen.add(key)
            rows.append({
                "domain": domain,
                "series_url": obj.get("series_url", "") or "",
                "status": status,
                "pages": obj.get("pages", 0),
                "bytes": obj.get("bytes", 0),
                "title": obj.get("title", ""),
                "markers": ",".join(markers),
                "final_host": obj.get("final_host", ""),
                "home_status": obj.get("home_status", ""),
                "source": os.path.relpath(path, REPO).replace("\\", "/") + f":{lineno}",
            })

def normalize(url):
    """Repair the sweep rows whose series_url captured an href="..." fragment."""
    if 'href="' in url:
        import re
        m = re.search(r'href="+"?([^"]+)"', url)
        if m:
            path = m.group(1).strip('"')
            if not path.startswith("/"):
                path = "/" + path
            base = re.match(r"(https?://[^/]+)", url).group(1)
            return base + path
    return url


for r in rows:
    raw = r["series_url"]
    r["series_url_raw"] = raw
    r["series_url"] = normalize(raw)

rows.sort(key=lambda r: (r["status"], r["domain"]))
with open(os.path.join(ROOT, "targets.csv"), "w", newline="", encoding="utf-8") as fh:
    w = csv.DictWriter(fh, fieldnames=["domain", "series_url", "status", "pages", "bytes",
                                       "home_status", "final_host", "markers", "title",
                                       "series_url_raw", "source"])
    w.writeheader()
    w.writerows(rows)

print(f"{len(rows)} rows -> targets.csv")
from collections import Counter
print("status:", dict(Counter(r["status"] for r in rows)))
print("domains:", len({r["domain"] for r in rows}))
