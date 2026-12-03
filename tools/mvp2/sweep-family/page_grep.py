#!/usr/bin/env python3
"""Print regex hits from a live page - a quick way to name a parser signal.

Usage: python3 page_grep.py <url> <regex> [--max=10] [--count-only]
"""
from __future__ import annotations

import re
import sys

import requests

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def main() -> int:
    url, pattern = sys.argv[1], sys.argv[2]
    limit = 10
    count_only = False
    for a in sys.argv[3:]:
        if a.startswith("--max="):
            limit = int(a.split("=", 1)[1])
        if a == "--count-only":
            count_only = True
    r = requests.get(url, headers={"User-Agent": UA},
                     proxies={"http": PROXY, "https": PROXY},
                     timeout=30, allow_redirects=True, verify=False)
    hits = re.findall(pattern, r.text, re.I | re.S)
    print(f"{url} status={r.status_code} bytes={len(r.text)} hits={len(hits)}")
    if count_only:
        return 0
    seen = set()
    for h in hits:
        s = h if isinstance(h, str) else " | ".join(h)
        s = " ".join(s.split())
        if s in seen:
            continue
        seen.add(s)
        print(f"  {s[:200]}")
        if len(seen) >= limit:
            break
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
