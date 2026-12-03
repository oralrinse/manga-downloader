#!/usr/bin/env python3
"""Check whether a reader page embeds the full page-image list (monomanga)."""
import re
import sys

import requests

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
PROXY = {"http": "http://127.0.0.1:10808", "https": "http://127.0.0.1:10808"}

URLS = ["https://monomanga.com.tr/manga/tomodachi-game/bolum-1"]

CDN_RE = re.compile(r"https://cdn\.monomanga\.com\.tr/chapters/[^\"'\\\s)]+")


def main():
    s = requests.Session()
    s.headers.update({"User-Agent": UA})
    s.proxies.update(PROXY)
    for u in URLS:
        r = s.get(u, timeout=40)
        urls = sorted(set(CDN_RE.findall(r.text)))
        print(f"{u} -> {r.status_code} {len(r.content)}B chapter_cdn_urls={len(urls)}")
        for x in urls[:8]:
            print("  ", x[:170])


if __name__ == "__main__":
    main()
