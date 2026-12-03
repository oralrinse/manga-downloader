#!/usr/bin/env python3
"""Quick manual probe: homepage -> series link -> chapter-link count.

Read-only reconnaissance helper for the C1_FAMILY_PROFILE sweep. It uses the
same series-link heuristics as tools/mvp/probe.py so the sweep driver and this
probe agree on what a candidate series URL is.

Usage: python3 probe_home.py domain [domain ...]
"""
from __future__ import annotations

import re
import sys
from urllib.parse import urljoin, urlsplit

import requests
import urllib3

urllib3.disable_warnings()

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

SERIES_PATH = re.compile(
    r"^/(?:manga|webtoon|manhwa|comics?|series|book|mangas?)/[^/?#]+/?$", re.I)


def get(url: str):
    return requests.get(url, headers={"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"},
                        proxies={"http": PROXY, "https": PROXY}, timeout=25,
                        verify=False, allow_redirects=True)


def main() -> int:
    for d in sys.argv[1:]:
        for scheme in ("https", "http"):
            try:
                r = get(f"{scheme}://{d}/")
            except Exception as exc:  # noqa: BLE001
                print(f"{d} {scheme} ERR {type(exc).__name__}: {exc}")
                continue
            print(f"{d} {scheme} -> {r.status_code} {r.url} bytes={len(r.text)}")
            hrefs = re.findall(r'href="([^"]+)"', r.text, re.I)
            cand, seen = [], set()
            for h in hrefs:
                u = urljoin(r.url, h)
                p = urlsplit(u)
                if SERIES_PATH.match(p.path) and u not in seen:
                    seen.add(u)
                    cand.append(u)
            print(f"  series_candidates={len(cand)} first={cand[:5]}")
            if cand:
                sr = get(cand[0])
                ch = re.findall(r'href="([^"]*(?:chapter|/ch/|/read/)[^"]*)"', sr.text, re.I)
                print(f"  {cand[0]} -> {sr.status_code} bytes={len(sr.text)} chapter_hrefs={len(ch)}")
            break
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
