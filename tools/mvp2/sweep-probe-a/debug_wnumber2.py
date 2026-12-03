#!/usr/bin/env python3
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify_gap_lib import get_html

st, final, html = get_html("https://w85.thetowerofgod.com/manga/tower-of-god-chapter-327/")
for t in re.findall(r"<img\b[^>]*>", html, re.I):
    if "lazy_placeholder" in t:
        print("TOG LAZY:", re.sub(r"\s+", " ", t)[:500])
        m = re.search(r'data-src="([^"]+)"', t)
        print("  data-src host:", m.group(1)[:120] if m else None)
        break

st, final, html = get_html("https://w22.thebeginningaftertheendmanga.com/manga/the-beginning-after-the-end-chapter-209/")
tags = re.findall(r"<img\b[^>]*>", html, re.I)
pages = []
for t in tags:
    m = re.search(r'data-src="([^"]+)"', t)
    if not m:
        continue
    w = re.search(r'\bwidth="(\d+)"', t)
    w = int(w.group(1)) if w else 0
    if w >= 600 or re.search(r"/uploads/\d", m.group(1)):
        pages.append((w, m.group(1), t))
print("\nTBATE candidate page imgs:", len(pages))
for w, u, t in pages[:3]:
    print("  W", w, "URL", u[:120])
print("  unique urls:", len({u for _, u, _ in pages}))
