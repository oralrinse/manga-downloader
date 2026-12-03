#!/usr/bin/env python3
import re

h = open("/tmp/mw_ch.html", encoding="utf-8", errors="replace").read()
print("LEN", len(h))
print("TITLE", re.search(r"<title>(.*?)</title>", h, re.S).group(1).strip()[:160])
print("img tags:", re.findall(r"<img[^>]*>", h)[:8])
print("data-orig:", re.findall(r"data-(?:orig\w*|src\w*|lazy\w*)=\"[^\"]*\"", h)[:10])
print()
for pat in ("CHAPTER_ID", "chapter_id", "COMIC_ID", "images", "/api/", "chapter.js", "image_source", "page_size"):
    print(f"===== {pat}: {h.count(pat)}")
    for m in list(re.finditer(re.escape(pat), h))[:3]:
        print(repr(h[max(0, m.start() - 250):m.start() + 350]))
        print()
