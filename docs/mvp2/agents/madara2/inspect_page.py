#!/usr/bin/env python3
"""Show where 'chapter', 'wp-manga' and 'manga-title' occur in a dumped page."""
import os, re, sys, html as htmlmod
HERE = os.path.dirname(os.path.abspath(__file__))
name = sys.argv[1]
path = os.path.join(HERE, "raw", name + ".html")
s = open(path, encoding="utf-8", errors="replace").read()
print("file", path, "bytes", len(s))
for needle in ("chapterlist", "wp-manga-chapter", "listing-chapters", "manga-title", "wp-manga"):
    print("\n### %s occurrences: %d" % (needle, s.lower().count(needle)))
    for m in list(re.finditer(re.escape(needle), s, re.I))[:6]:
        a = max(0, m.start() - 160); b = min(len(s), m.end() + 200)
        print("---", re.sub(r"\s+", " ", s[a:b]))
print("\n### script srcs")
for m in re.finditer(r'<script[^>]+src=["\']([^"\']+)', s, re.I):
    print(" ", m.group(1))
print("\n### hrefs containing chapter (first 8)")
for m in re.finditer(r'href=["\']([^"\']*chapter[^"\']*)', s, re.I):
    print(" ", htmlmod.unescape(m.group(1)))
    if m.start() > 0 and len(re.findall(r'href=["\'][^"\']*chapter', s[:m.end()], re.I)) >= 8:
        break
