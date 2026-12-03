#!/usr/bin/env python3
"""Mine repeated sibling DOM patterns that contain anchors (template detector).

Usage: mine.py <domain> [<suffix>]
Groups each parent's element children by (tag, class-signature) and reports
groups with >=5 members, each with a sample anchor href/text.
"""
import json, os, sys
from collections import Counter
from bs4 import BeautifulSoup

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"


def csig(el):
    cls = el.get("class") or []
    return el.name + ("." + ".".join(cls[:3]) if cls else "")


def mine(html, top=8):
    soup = BeautifulSoup(html, "lxml")
    for t in soup(["script", "style", "noscript"]):
        t.decompose()
    groups = []
    for el in soup.find_all(True):
        kids = [k for k in el.children if getattr(k, "name", None)]
        if len(kids) < 5:
            continue
        c = Counter(csig(k) for k in kids)
        for sig, n in c.most_common(3):
            if n < 5:
                continue
            sample = next(k for k in kids if csig(k) == sig)
            a = sample.find("a", href=True) or el.find("a", href=True)
            txt = sample.get_text(" ", strip=True)[:90]
            groups.append((n, sig, (a["href"][:110] if a else ""), txt))
    groups.sort(reverse=True)
    seen, out = set(), []
    for n, sig, href, txt in groups:
        key = (sig, href.split("/")[3] if href.count("/") > 2 else href)
        if key in seen:
            continue
        seen.add(key)
        out.append((n, sig, href, txt))
        if len(out) >= top:
            break
    return out


def main():
    dom = sys.argv[1]
    suffix = sys.argv[2] if len(sys.argv) > 2 else ""
    p = os.path.join(OUT, dom.replace("/", "_") + suffix + ".html")
    html = open(p, "rb").read().decode("utf-8", "replace")
    rows = mine(html)
    print("== %s (%d bytes)" % (dom, len(html)))
    for n, sig, href, txt in rows:
        print("%4d  %-42s %s" % (n, sig[:42], href))
        if txt:
            print("      | %s" % txt[:100])


if __name__ == "__main__":
    main()
