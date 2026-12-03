#!/usr/bin/env python3
import re

h = open("/tmp/mw_series.html", encoding="utf-8", errors="replace").read()
body = h[h.find("<body"):]

for pat in ("chapter-grid", "chapter-item", "data-chapter", "jumpModal", "chapterData", "chapList", "comic_id", "comicId"):
    print(f"===== {pat}: {body.count(pat)} occurrences")
    for m in list(re.finditer(re.escape(pat), body))[:3]:
        print(repr(body[max(0, m.start() - 200):m.start() + 400]))
        print()

# any JSON-looking arrays with chapter ids
print("=== inline scripts")
for m in re.finditer(r"<script([^>]*)>(.*?)</script>", body, re.S):
    b = m.group(2).strip()
    if b and ("chapter" in b or "comic" in b or "var " in b):
        print("LEN", len(b), "HEAD:", b[:400].replace("\n", " "))
        print()
