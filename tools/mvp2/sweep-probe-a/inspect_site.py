#!/usr/bin/env python3
"""Fetch a series page and its first chapter, print structural evidence:
chapter-anchor hrefs + the HTML around the first real row + chapter image srcs.
Usage: inspect_site.py URL [proxy]
"""

import re
import sys
import urllib.parse
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def fetch(url, proxy):
    req = urllib.request.Request(url, headers={"User-Agent": UA,
                                               "Accept": "text/html,*/*;q=0.8"})
    op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": proxy, "https": proxy}))
    with op.open(req, timeout=25) as r:
        return r.status, r.geturl(), r.read(600_000).decode("utf-8", "replace")


def main():
    url = sys.argv[1]
    proxy = sys.argv[2] if len(sys.argv) > 2 else "http://127.0.0.1:10808"
    st, final, body = fetch(url, proxy)
    print(f"STATUS {st} FINAL {final} BYTES {len(body)}")
    t = re.search(r"<title[^>]*>(.*?)</title>", body, re.S | re.I)
    print("TITLE", re.sub(r"\s+", " ", t.group(1)).strip()[:120] if t else "")
    anchors = []
    for m in re.finditer(r'<a\b[^>]*href="([^"]+)"[^>]*>(.*?)</a>', body, re.S | re.I):
        href, inner = m.group(1), m.group(2)
        text = re.sub(r"<[^>]+>", " ", inner)
        text = re.sub(r"\s+", " ", text).strip()
        if re.search(r"(chapter|bolum|bölüm|/read/|/oku/|capitulo|episode)", href, re.I) or \
           re.search(r"(chapter|bolum|bölüm|capitulo|episod)", text, re.I):
            anchors.append((href, text[:60], m.start()))
    print(f"CHAPTER ANCHORS {len(anchors)}")
    for h, tx, _ in anchors[:6]:
        print("  ", h, "|", tx)
    if anchors:
        pos = anchors[0][2]
        snip = body[max(0, pos - 300):pos + 400]
        print("ROW SNIPPET:", re.sub(r"\s+", " ", snip)[:700])
        chap = urllib.parse.urljoin(final, anchors[0][0])
        try:
            st2, final2, body2 = fetch(chap, proxy)
            imgs = re.findall(r'<img\b[^>]*>', body2, re.I)
            print(f"CHAPTER {st2} {final2} IMG_TAGS {len(imgs)}")
            for tag in imgs[:6]:
                print("  IMG", re.sub(r"\s+", " ", tag)[:300])
            m = re.search(r'(?:var\s+)?(?:chapter_?images|pages|images)\s*=\s*(\[.{0,600})', body2, re.I | re.S)
            if m:
                print("JS ARRAY:", re.sub(r"\s+", " ", m.group(1))[:400])
        except Exception as exc:  # noqa: BLE001
            print("CHAPTER ERROR", type(exc).__name__, exc)


if __name__ == "__main__":
    main()
