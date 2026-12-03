#!/usr/bin/env python3
"""Find a series page on a Madara site that has a plain chapter-1 link.

Some sites number chapters in the listing but build chapter URLs from a title
that ends in a different number ("Bolum 134 Yan Hikaye 1"), which makes the
downloader's chapter-number match land on a 404. This scans listed series for
one whose chapter list contains a plain "<prefix>-1/" href.

Usage: python3 find_plain_series.py <site_root> <series_path_prefix> [max]
   e.g. python3 find_plain_series.py https://webtoontr.net /webtoon/
"""
from __future__ import annotations

import re
import sys
from urllib.parse import urljoin, urlsplit

import requests

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def get(url: str) -> str:
    try:
        r = requests.get(url, headers={"User-Agent": UA},
                         proxies={"http": PROXY, "https": PROXY},
                         timeout=30, allow_redirects=True, verify=False)
        return r.text if r.status_code == 200 else ""
    except Exception:  # noqa: BLE001 - a dead series page is just skipped
        return ""


def main() -> int:
    root = sys.argv[1]
    prefix = sys.argv[2]
    limit = int(sys.argv[3]) if len(sys.argv) > 3 else 8
    html = get(root)
    if not html:
        print(f"home fetch failed: {root}")
        return 1
    host = urlsplit(root).netloc.lower().removeprefix("www.")
    seen, slugs = set(), []
    for h in re.findall(r"""href=["']([^"']+)["']""", html, re.I):
        p = urlsplit(urljoin(root, h))
        if p.netloc.lower().removeprefix("www.") != host:
            continue
        if not p.path.startswith(prefix):
            continue
        parts = [x for x in p.path.split("/") if x]
        if len(parts) != 2:
            continue
        if parts[1] in seen:
            continue
        seen.add(parts[1])
        slugs.append(f"{p.scheme}://{p.netloc}{p.path.rstrip('/')}/")
    print(f"{len(slugs)} series candidates on {root}")
    for s in slugs[:limit]:
        page = get(s)
        if not page:
            print(f"  {s} -> dead")
            continue
        ch1 = re.findall(r"""href=["']([^"']*(?:bolum|chapter|capitulo|chapitre|cap)[-_]?1/?["'])""",
                        page, re.I)
        n = len(re.findall(r"""href=["'][^"']*/(?:bolum|chapter|capitulo|chapitre)[-_]?\d+""", page, re.I))
        print(f"  {s} chapters={n} plain1={ch1[:2]}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
