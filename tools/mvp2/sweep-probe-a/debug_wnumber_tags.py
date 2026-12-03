#!/usr/bin/env python3
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify_gap_lib import get_html

for label, url in [
    ("tog", "https://w85.thetowerofgod.com/manga/tower-of-god-chapter-327/"),
    ("maid", "https://w14.maid-sama.com/manga/maid-sama-chapter-45/"),
    ("tbat", "https://w22.thebeginningaftertheendmanga.com/manga/the-beginning-after-the-end-chapter-209/"),
]:
    st, final, html = get_html(url)
    tags = re.findall(r"<img\b[^>]*>", html, re.I)
    print(f"\n### {label} {st} imgs={len(tags)}")
    shown = 0
    for t in tags:
        if ("googleusercontent" in t) or ("data-src" in t and "lazy_placeholder" not in t):
            print("  TAG400:", re.sub(r"\s+", " ", t)[:400])
            shown += 1
            if shown >= 3:
                break
    print("  count data-src=", html.count("data-src"), " blogger=", html.count("googleusercontent"),
          " placeholder=", html.count("lazy_placeholder"), " lazy=", html.count("data-lazy"),)
