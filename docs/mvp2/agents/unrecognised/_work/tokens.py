#!/usr/bin/env python3
"""Print DOM tokens containing 'chapter'/'chap' for each fetched page."""
import json, os, re, collections
from bs4 import BeautifulSoup

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"
META = ROOT + "/_work/meta.jsonl"

only = os.environ.get("ONLY")


def tokens(soup):
    c = collections.Counter()
    for el in soup.find_all(True):
        for attr in ("class", "id"):
            v = el.get(attr)
            if not v:
                continue
            vals = v if isinstance(v, list) else v.split()
            for x in vals:
                lx = x.lower()
                if "chapter" in lx or lx.startswith("chap") or "episode" in lx or "capitulo" in lx:
                    c[attr + "=" + x] += 1
    return c


def main():
    meta = [json.loads(l) for l in open(META)]
    for r in meta:
        if only and only not in r["domain"]:
            continue
        name = r["domain"].replace("/", "_") + r.get("tag", "") + ".html"
        p = os.path.join(OUT, name)
        if not os.path.exists(p):
            continue
        html = open(p, "rb").read().decode("utf-8", "replace")
        soup = BeautifulSoup(html, "lxml")
        c = tokens(soup)
        top = " ".join("%s*%d" % (k, v) for k, v in c.most_common(8))
        print("%-32s %s" % (r["domain"], top))


if __name__ == "__main__":
    main()
