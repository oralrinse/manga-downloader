#!/usr/bin/env python3
import re

h = open("/tmp/mw_series.html", encoding="utf-8", errors="replace").read()
print("LEN", len(h))
print("TITLE", re.search(r"<title>(.*?)</title>", h, re.S).group(1).strip()[:120])
for pat in ("chapter-item", "chapter-list", "detail-list", "comic-name", "book-name", "<h1"):
    idx = h.find(pat)
    print(f"--- {pat} at {idx}")
    if idx >= 0:
        print(repr(h[max(0, idx - 300):idx + 500]))
print("chapter hrefs:", len(re.findall(r'href="(/chapter/[^"]+)"', h)))
print(sorted(set(re.findall(r'href="(/chapter/[^"]+)"', h)))[:8])
print("comic hrefs:", len(re.findall(r'href="(/comic/[^"]+)"', h)))
