#!/usr/bin/env python3
"""Show the dominant first-path-segment shapes for several homepages at once.

Useful when a site has no /manga/ link: prints path-prefix counts so the real
series slug base becomes obvious (e.g. /truyen/, /seri/, /catalogue/).

Usage: python3 shapes.py host1 [host2 ...]     (bare domains, https assumed)
"""
from __future__ import annotations

import re
import sys
from collections import Counter
from urllib.parse import urljoin, urlsplit

import requests

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def main() -> int:
    for dom in sys.argv[1:]:
        url = dom if "://" in dom else f"https://{dom}/"
        try:
            r = requests.get(url, headers={"User-Agent": UA},
                             proxies={"http": PROXY, "https": PROXY},
                             timeout=25, allow_redirects=True, verify=False)
        except Exception as exc:  # noqa: BLE001
            print(f"== {dom}: FETCH FAIL {type(exc).__name__}: {str(exc)[:90]}")
            continue
        html = r.text
        hrefs = re.findall(r"""href=["']([^"']+)["']""", html, re.I)
        seeds = Counter()
        same_depth2 = Counter()
        host = urlsplit(r.url).netloc.lower().removeprefix("www.")
        for h in hrefs:
            p = urlsplit(urljoin(r.url, h))
            if p.netloc.lower().removeprefix("www.") != host:
                continue
            parts = [x for x in p.path.split("/") if x]
            if not parts:
                continue
            seeds["/" + parts[0] + "/"] += 1
            if len(parts) >= 2:
                same_depth2["/" + "/".join(parts[:2])[:40]] += 1
        print(f"== {dom}: {r.status_code} {len(html)}B final={r.url}")
        print("   seg1:", ", ".join(f"{k}={v}" for k, v in seeds.most_common(8)))
        print("   d2  :", ", ".join(f"{k}={v}" for k, v in same_depth2.most_common(6)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
