#!/usr/bin/env python3
"""Look for reader-link shapes inside the saved series-page HTML (no JS)."""
import gzip
import os
import re
import sys

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))
PAGES = os.path.join(HERE, "pages")

HREF_RE = re.compile(r'href="([^"]+)"')
CTX_RE = re.compile(r'(?:chapter|bolum|episode|capitulo|read|ler)[-/_][A-Za-z0-9._/-]{0,60}', re.I)


def main(only=None):
    for name in sorted(os.listdir(PAGES)):
        domain = name.replace(".html.gz", "")
        if only and domain not in only:
            continue
        html = gzip.open(os.path.join(PAGES, name), "rb").read().decode("utf-8", "replace")
        hrefs = HREF_RE.findall(html)
        chap = [h for h in hrefs if re.search(r"chapter|bolum|episode|capitulo|/read|reader", h, re.I)]
        print(f"\n=== {domain}  html={len(html)}B  hrefs={len(hrefs)}  chapterish_hrefs={len(chap)}")
        for h in chap[:6]:
            print("   href:", h[:160])
        ctxs = []
        for m in CTX_RE.finditer(html):
            s = max(0, m.start() - 50)
            ctxs.append(html[s:m.end() + 20].replace("\n", " "))
            if len(ctxs) >= 4:
                break
        for c in ctxs:
            print("   ctx:", c[:170])


if __name__ == "__main__":
    main(set(sys.argv[1:]) or None)
