#!/usr/bin/env python3
"""Show ancestor chain + outer HTML for rows matching a CSS selector."""
import os, sys
from bs4 import BeautifulSoup

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"


def chain(el, depth=5):
    parts = []
    cur = el
    for _ in range(depth):
        cur = cur.parent
        if cur is None or cur.name == "[document]":
            break
        cid = ("#" + cur.get("id")) if cur.get("id") else ""
        cls = ".".join((cur.get("class") or [])[:3])
        parts.append("%s%s%s" % (cur.name, cid, ("." + cls) if cls else ""))
    return " < ".join(parts)


def main():
    dom, sel = sys.argv[1], sys.argv[2]
    suffix = sys.argv[3] if len(sys.argv) > 3 else ""
    n = int(sys.argv[4]) if len(sys.argv) > 4 else 2
    p = os.path.join(OUT, dom.replace("/", "_") + suffix + ".html")
    soup = BeautifulSoup(open(p, "rb").read().decode("utf-8", "replace"), "lxml")
    hits = soup.select(sel)
    print("== %s  sel=%s  matches=%d" % (dom, sel, len(hits)))
    for el in hits[:n]:
        print("-- parent chain: %s" % chain(el))
        print(str(el)[:900].replace("\n", " "))
        print()


if __name__ == "__main__":
    main()
