#!/usr/bin/env python3
"""Focused analysis of hentaireader.org saved pages."""
import re
import sys


def clean(s):
    return re.sub(r'\s+', ' ', re.sub(r'<[^>]+>', '', s)).strip()


def series(path):
    h = open(path, encoding='utf-8', errors='replace').read()
    print('== bytes', len(h))
    for u in sorted(set(re.findall(r'https://[a-z0-9.]*giolandscaping\.com[^"\' <>]+', h))):
        print('IMG', u, 'count', h.count(u))
    i = h.find('id="chapterlist"')
    print('chapterlist at', i)
    seg = h[i:i + 200000] if i >= 0 else ''
    rows = re.findall(r'<a href="([^"]+)"[^>]*>\s*<div alt="([^"]+)"', seg)
    print('rows', len(rows))
    for href, alt in rows[:15]:
        print('ROW', href, '|', alt)
    print('eplister rows', len(re.findall(r'<div class="bs styletere">', seg)))
    for m in re.finditer(r'<meta[^>]+(?:property|name)="(og:[^"]+)"[^>]+content="([^"]*)"', h):
        print('META', m.group(1), m.group(2)[:160])
    for m in re.finditer(r'<h1[^>]*>(.*?)</h1>', h, re.S):
        print('H1', clean(m.group(1))[:160])


def reader(path):
    h = open(path, encoding='utf-8', errors='replace').read()
    print('== bytes', len(h))
    for pat in ['readerarea', 'reader-blob', 'admin-ajax', 'ajaxurl', 'manga_ID', 'page_speed',
                'select-paged', 'data-src', 'data-page', 'data-id', 'giolandscaping']:
        print('MARK', pat, h.count(pat))
    for m in re.finditer(r'<img[^>]+>', h):
        print('IMG', re.sub(r'\s+', ' ', m.group(0))[:300])
    for m in re.finditer(r'<div class="page_speed_[^"]*"[^>]*>.*?</div>', h, re.S):
        print('PAGE_SPEED', clean(m.group(0))[:200])
    # print any inline json-ish attributes
    for m in re.finditer(r'data-[a-z-]+="[^"]{20,200}"', h):
        print('DATAATTR', m.group(0)[:220])


if __name__ == '__main__':
    {'series': series, 'reader': reader}[sys.argv[1]](sys.argv[2])
