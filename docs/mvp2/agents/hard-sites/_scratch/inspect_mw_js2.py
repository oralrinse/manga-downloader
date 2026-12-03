#!/usr/bin/env python3
import re

js = open("/tmp/mw_chapter.js", encoding="utf-8", errors="replace").read()
for pat in ("API_BASE", "pageSize", "cleanChapterId", "renderVerticalMode", "renderP"):
    print(f"===== {pat}: {js.count(pat)}")
    for m in list(re.finditer(re.escape(pat), js))[:5]:
        print(repr(js[max(0, m.start() - 180):m.start() + 260]))
        print()

m = re.search(r"renderVerticalMode\s*\([^)]*\)\s*\{", js)
if m:
    print("=== renderVerticalMode body")
    print(js[m.start():m.start() + 1200])
