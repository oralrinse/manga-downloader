#!/usr/bin/env python3
"""Fetch manwauu homepage and print internal links to find a series."""
import re

h = open("/tmp/mw_home.html", encoding="utf-8", errors="replace").read()
print("LEN", len(h))
print("TITLE", re.search(r"<title>(.*?)</title>", h, re.S).group(1).strip()[:120])
links = sorted(set(re.findall(r'href="(/comic/\d+[^"]*)"', h)))
print("SERIES LINKS", len(links), links[:10])
links2 = sorted(set(re.findall(r'href="([^"]+)"', h)))
print("ALL INTERNAL", len(links2))
for l in links2[:60]:
    print("  ", l)
