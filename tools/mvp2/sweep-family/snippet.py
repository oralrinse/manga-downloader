#!/usr/bin/env python3
"""Print context snippets around regex matches in a page (evidence for reports).

Usage: python3 snippet.py URL 'pattern' [--max 3] [--ctx 160]
"""
from __future__ import annotations

import argparse
import re

import requests

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("url")
    ap.add_argument("pattern")
    ap.add_argument("--max", type=int, default=3)
    ap.add_argument("--ctx", type=int, default=160)
    args = ap.parse_args()

    r = requests.get(args.url, headers={"User-Agent": UA},
                     proxies={"http": PROXY, "https": PROXY}, timeout=30,
                     verify=False, allow_redirects=True)
    html = r.text
    hits = list(re.finditer(args.pattern, html, re.S))
    print(f"status={r.status_code} bytes={len(html)} hits={len(hits)}")
    for m in hits[: args.max]:
        a = max(0, m.start() - args.ctx // 2)
        b = min(len(html), m.end() + args.ctx // 2)
        print("  ..." + re.sub(r"\s+", " ", html[a:b]) + "...")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
