#!/usr/bin/env python3
"""Work out, per w-number host, the exact reader markup: which attribute holds
the real page URL, what the container element is, and how many page images the
chapter actually has (their alt text names the chapter and page number)."""

import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify_gap_lib import get_html

CHAPTERS = [
    ("w85.thetowerofgod.com", "https://w85.thetowerofgod.com/manga/tower-of-god-chapter-327/", 327),
    ("w14.maid-sama.com", "https://w14.maid-sama.com/manga/maid-sama-chapter-45/", 45),
    ("w22.thebeginningaftertheendmanga.com",
     "https://w22.thebeginningaftertheendmanga.com/manga/the-beginning-after-the-end-chapter-209/", 209),
    ("w5.theexiledheavyknight.com",
     "https://w5.theexiledheavyknight.com/manga/the-exiled-heavy-knight-knows-how-to-game-the-system-chapter-95/", 95),
]

for label, url, num in CHAPTERS:
    st, final, html = get_html(url)
    tags = re.findall(r"<img\b[^>]*>", html, re.I)
    pat = re.compile(r"chapter[\s-]*%d\s*-\s*(\d+)" % num, re.I)
    pages = []
    for t in tags:
        alt = (re.search(r'\balt="([^"]*)"', t) or [None, ""])[1]
        src = (re.search(r'\bsrc="([^"]*)"', t) or [None, ""])[1]
        dsrc = (re.search(r'\bdata-src="([^"]*)"', t) or [None, ""])[1]
        cand = src if src and not src.startswith("data:") else dsrc
        if pat.search(alt) or re.search(r"/chapter-%d/" % num, cand or ""):
            pages.append((alt, cand, t))
    nums = sorted({int(m.group(1)) for _, _, t in pages
                   for m in [pat.search((re.search(r'\balt="([^"]*)"', t) or [None, ""])[1])] if m})
    print(f"\n### {label} status={st} imgs={len(tags)} page_imgs={len(pages)} "
          f"page_nums={nums[:3]}..{nums[-3:] if nums else []}")
    for alt, cand, t in pages[:2]:
        print("  ALT:", alt)
        print("  CAND:", (cand or "")[:160])
        print("  TAG:", re.sub(r"\s+", " ", t)[:400])
    # nearest container around the first page image
    if pages:
        idx = html.find(pages[0][2])
        before = html[:idx]
        containers = re.findall(r'<(div|section)[^>]*(id|class)="[^"]*(reader|chapter|content)[^"]*"[^>]*>',
                                before, re.I)
        print("  LAST CONTAINERS:", [" ".join(c)[:120] for c in containers[-3:]])
