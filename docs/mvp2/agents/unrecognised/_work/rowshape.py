#!/usr/bin/env python3
"""For each page, find the densest cluster of chapter-ish anchors and print
the ancestor chain + a representative row, to design a selector."""
import json, os, re, sys
from bs4 import BeautifulSoup
from urllib.parse import urljoin

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"
CHAP = re.compile(r"(chapter|chapitre|cap[ií]tulo|episode|第\s*\d+\s*[话話章集回]|ตอนที่)", re.I)


def score_group(anchors):
    nums = []
    for a in anchors:
        t = a.get_text(" ", strip=True)
        m = re.search(r"(\d+(?:\.\d+)?)", t)
        if m:
            nums.append(float(m.group(1)))
    return len(anchors), len(set(nums))


def main(doms):
    for d in doms:
        p = os.path.join(OUT, d + ".html")
        if not os.path.exists(p):
            print("MISSING", d)
            continue
        soup = BeautifulSoup(open(p, "rb").read().decode("utf-8", "replace"), "lxml")
        groups = {}
        for a in soup.find_all("a", href=True):
            t = a.get_text(" ", strip=True)
            if not (CHAP.search(t) or CHAP.search(a["href"])):
                continue
            # group key: parent chain up to 3 levels
            chain = []
            par = a.parent
            for _ in range(3):
                if par is None or par.name in ("body", "html", "[document]"):
                    break
                chain.append(par.name + "." + ".".join(par.get("class", [])[:2]))
                par = par.parent
            key = " < ".join(chain)
            groups.setdefault(key, []).append(a)
        best = max(groups.items(), key=lambda kv: len(kv[1]), default=(None, []))
        print("=" * 20, d, "groups=%d best=%s n=%d uniqnum=%d" % (
            len(groups), best[0], len(best[1]), score_group(best[1])[1]))
        if best[1]:
            a = best[1][0]
            row = a
            for _ in range(2):
                if row.parent is not None and row.parent.name not in ("body", "html", "[document]"):
                    row = row.parent
            s = str(row)
            print("ROW:", re.sub(r"\s+", " ", s)[:600])


if __name__ == "__main__":
    main(sys.argv[1:])
