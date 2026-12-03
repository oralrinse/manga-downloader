#!/usr/bin/env python3
"""Peek at a URL through the proxy: status, final URL, size, markers, body head.

Usage: python3 peek.py URL [--body N]
Read-only; prints evidence, never writes.
"""
from __future__ import annotations

import argparse
import re

import requests
import urllib3

urllib3.disable_warnings()
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
MARKERS = ["wp-manga-chapter", "reading-content", "chapterlist", "readerarea",
           "madara", "mangathemesia", "ts_reader", "foolslide", "just a moment",
           "cf-chl", "challenge-platform", "captcha", "enable javascript"]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("url")
    ap.add_argument("--body", type=int, default=0)
    ap.add_argument("--no-proxy", action="store_true")
    args = ap.parse_args()
    proxies = None if args.no_proxy else {"http": PROXY, "https": PROXY}
    r = requests.get(args.url, headers={"User-Agent": UA,
                                        "Accept-Language": "en-US,en;q=0.9"},
                     proxies=proxies, timeout=25, verify=False, allow_redirects=True)
    t = r.text
    print(f"status={r.status_code} final={r.url} bytes={len(t)} ct={r.headers.get('content-type','')}")
    low = t.lower()
    print("markers:", {m: low.count(m) for m in MARKERS if low.count(m)})
    title = re.search(r"<title[^>]*>(.*?)</title>", t, re.S | re.I)
    print("title:", re.sub(r"\s+", " ", title.group(1)).strip()[:120] if title else "(none)")
    if args.body:
        print("---- body ----")
        print(t[: args.body])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
