#!/usr/bin/env python3
"""Dump link shapes from a homepage/series page for heuristic tuning.

Usage: python3 dump_links.py URL [--limit N]
Prints the distinct path shapes of every href, grouped by first two segments.
"""
from __future__ import annotations

import re
import sys
from collections import Counter
from urllib.parse import urlsplit

import requests
import urllib3

urllib3.disable_warnings()
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def main() -> int:
    url = sys.argv[1]
    limit = 60
    r = requests.get(url, headers={"User-Agent": UA}, proxies={"http": PROXY, "https": PROXY},
                     timeout=25, verify=False)
    print(f"status={r.status_code} final={r.url} bytes={len(r.text)}")
    shapes = Counter()
    samples = {}
    for h in re.findall(r"""href=["']([^"']+)["']""", r.text, re.I):
        p = urlsplit(h)
        path = p.path or ""
        segs = [s for s in path.split("/") if s]
        key = "/" + "/".join(segs[:2]) + ("/…" if len(segs) > 2 else "")
        shapes[key] += 1
        samples.setdefault(key, h)
    for k, v in shapes.most_common(limit):
        print(f"{v:5d}  {k:45s} {samples[k][:100]}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
