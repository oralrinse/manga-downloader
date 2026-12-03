#!/usr/bin/env python3
"""Print outerHTML of elements matched by a CSS selector (first N)."""
import os, re, sys
from bs4 import BeautifulSoup

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"

dom = sys.argv[1]
sel = sys.argv[2]
n = int(sys.argv[3]) if len(sys.argv) > 3 else 2
p = os.path.join(OUT, dom + ".html")
soup = BeautifulSoup(open(p, "rb").read().decode("utf-8", "replace"), "lxml")
els = soup.select(sel)
print("%s  sel=%s  count=%d" % (dom, sel, len(els)))
for e in els[:n]:
    print(re.sub(r"\s+", " ", str(e))[:1500])
    print("-" * 60)
