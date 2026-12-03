#!/usr/bin/env python3
"""Print targeted structural details for selected domains."""
import os, re, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"

doms = sys.argv[1:]
for d in doms:
    p = os.path.join(OUT, d + ".html")
    if not os.path.exists(p):
        print("MISSING", d)
        continue
    h = open(p, encoding="utf-8", errors="replace").read()
    print("=" * 30, d, len(h))
    m = re.search(r"<title[^>]*>(.*?)</title>", h, re.S)
    print("TITLE:", m.group(1).strip()[:120] if m else "")
    m = re.search(r"<body[^>]*>", h)
    print("BODY:", m.group(0)[:300] if m else "")
    for m in list(re.finditer(r'<a[^>]+href="[^"]*"[^>]*>[^<]{0,50}[Cc]hapter[^<]{0,50}</a>', h))[:4]:
        print("A:", re.sub(r"\s+", " ", m.group(0))[:280])
    print("SCRIPT_SRC:", re.findall(r'<script[^>]+src="([^"]+)"', h)[:4])
    for pat in ["chapter-list", "chapterlist", "list-chapter", "chapter-item"]:
        i = h.find(pat)
        if i >= 0:
            print("CTX[%s]:" % pat, re.sub(r"\s+", " ", h[max(0, i - 200):i + 500])[:700])
            break
