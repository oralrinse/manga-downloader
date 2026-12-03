#!/usr/bin/env python3
"""Compact one-line-per-site structural fingerprint."""
import json, os, re, collections
from bs4 import BeautifulSoup

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"


def toks(soup, n=4):
    c = collections.Counter()
    for el in soup.find_all(True):
        for attr in ("class", "id"):
            v = el.get(attr)
            if not v:
                continue
            for x in (v if isinstance(v, list) else v.split()):
                lx = x.lower()
                if "chapter" in lx or lx.startswith("chap") or "episode" in lx:
                    c[x] += 1
    return ",".join("%s*%d" % (k, v) for k, v in c.most_common(n))


for line in open(ROOT + "/_work/signals.jsonl"):
    s = json.loads(line)
    p = os.path.join(OUT, s["domain"] + ".html")
    html = open(p, "rb").read().decode("utf-8", "replace")
    soup = BeautifulSoup(html, "lxml")
    print("%-32s %-3s wp=%-1d gen=%-18s theme=%-16s | %s" % (
        s["domain"], s["status"], s["is_wp"], s["generator"][:18], s["theme"][:16], toks(soup)))
