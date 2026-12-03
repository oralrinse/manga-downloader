#!/usr/bin/env python3
"""Find anchors whose href contains a substring; print ancestor chain + HTML."""
import os, sys
from bs4 import BeautifulSoup

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"


def chain(el, depth=6):
    parts, cur = [], el
    for _ in range(depth):
        cur = cur.parent
        if cur is None or cur.name == "[document]":
            break
        cid = ("#" + cur.get("id")) if cur.get("id") else ""
        cls = ".".join((cur.get("class") or [])[:3])
        parts.append("%s%s%s" % (cur.name, cid, ("." + cls) if cls else ""))
    return " < ".join(parts)


def main():
    dom, sub = sys.argv[1], sys.argv[2]
    suffix = sys.argv[3] if len(sys.argv) > 3 else ""
    n = int(sys.argv[4]) if len(sys.argv) > 4 else 2
    p = os.path.join(OUT, dom.replace("/", "_") + suffix + ".html")
    soup = BeautifulSoup(open(p, "rb").read().decode("utf-8", "replace"), "lxml")
    hits = [a for a in soup.find_all("a", href=True) if sub in a["href"]]
    print("== %s  href~%s  matches=%d" % (dom, sub, len(hits)))
    for a in hits[:n]:
        print("-- chain: %s" % chain(a))
        print(str(a)[:700].replace("\n", " "))
        print("   row-html:", str(a.parent)[:700].replace("\n", " "))
        print()


if __name__ == "__main__":
    main()
