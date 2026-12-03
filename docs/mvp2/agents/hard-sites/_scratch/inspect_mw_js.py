#!/usr/bin/env python3
import re

js = open("/tmp/mw_chapter.js", encoding="utf-8", errors="replace").read()
print("LEN", len(js))
for pat in ("/api/", "images", "page_size", "image_source", "total_pages", "ajax", "fetch("):
    print(f"===== {pat}: {js.count(pat)}")
    for m in list(re.finditer(re.escape(pat), js))[:6]:
        print(repr(js[max(0, m.start() - 220):m.start() + 320]))
        print()
