#!/usr/bin/env python3
"""Count <a href*="chapter-"> inside #Chapters_List, show first/last, and h1s."""
import re
import sys


def seg(h):
    m = re.search(r"<div[^>]*id=['\"]Chapters_List['\"][^>]*>", h)
    if not m:
        return ''
    start = m.start()
    # naive: up to the next <h1 or footer or 300k chars
    end = h.find('<h1', m.end())
    return h[start:end if end > 0 else start + 300000]


def main(path):
    h = open(path, encoding='utf-8', errors='replace').read()
    s = seg(h)
    anchors = re.findall(r'<a[^>]+href="([^"]*chapter-[^"]*)"[^>]*>(.*?)</a>', s, re.S)
    print(path, 'bytes', len(h), 'segment', len(s), 'chapter anchors', len(anchors))
    for href, text in anchors[:3] + anchors[-3:]:
        print(' ', re.sub(r'<[^>]+>', ' ', text).strip()[:70], '->', href)
    hrefs = [a[0] for a in anchors]
    print('unique hrefs', len(set(hrefs)))
    for m in re.finditer(r'<h1[^>]*class="([^"]*)"', h):
        print('H1 class:', m.group(1))


if __name__ == '__main__':
    for p in sys.argv[1:]:
        main(p)
