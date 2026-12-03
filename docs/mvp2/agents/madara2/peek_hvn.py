#!/usr/bin/env python3
"""Inspect the heavenmanga.com page: what URL does /manga/one-piece actually serve?"""
import re

h = open("raw/heavenmanga.com.html", encoding="utf-8", errors="ignore").read()

links = [u for u in re.findall(r'href="([^"]+)"', h) if "one-piece" in u.lower()]
print("one-piece links:", len(links))
for u in links[:15]:
    print("  ", u)

print("h1:", re.findall(r"<h1[^>]*>(.*?)</h1>", h, re.S)[:2])
print("title:", re.findall(r"<title[^>]*>(.*?)</title>", h, re.S)[:1])

i = h.find("manga-page")
print("manga-page ctx:", " ".join(h[max(0, i - 300):i + 500].split()))

# any chapter anchors at all?
chap = re.findall(r'href="([^"]*chapter[^"]*)"', h, re.I)
print("chapter hrefs:", len(chap), chap[:5])

# canonical / og:url
for pat in [r'<link rel="canonical" href="([^"]+)"', r'<meta property="og:url" content="([^"]+)"']:
    print(pat, re.findall(pat, h)[:2])
