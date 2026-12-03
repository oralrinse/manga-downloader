#!/usr/bin/env python3
"""Print compact structural snippets for one saved page (no network)."""
import re
import sys


def show(html, pattern, before=200, after=400, limit=3):
    print(f"--- pattern: {pattern} (limit {limit}) ---")
    n = 0
    for m in re.finditer(pattern, html, re.S | re.I):
        a = max(0, m.start() - before)
        b = min(len(html), m.end() + after)
        seg = re.sub(r'\s+', ' ', html[a:b])
        print(seg[:before + after + 200])
        n += 1
        if n >= limit:
            break
    if n == 0:
        print("(no match)")


def anchors(html, pat=r'<a\s[^>]*href=["\']([^"\']+)["\'][^>]*>(.*?)</a>', limit=8):
    print("--- anchors ---")
    rows = re.findall(pat, html, re.S | re.I)
    print("total", len(rows))
    for href, label in rows[:limit]:
        label = re.sub(r'<[^>]+>', ' ', label)
        label = re.sub(r'\s+', ' ', label).strip()
        print(f"{href}  ||  {label[:60]}")


if __name__ == '__main__':
    path = sys.argv[1]
    html = open(path, encoding='utf-8', errors='replace').read()
    for arg in sys.argv[2:]:
        if arg.startswith('a:'):
            anchors(html, limit=int(arg[2:]))
        elif arg.startswith('ac:'):
            rows = re.findall(r'<a\s[^>]*href=["\']([^"\']*chapter[^"\']*)["\'][^>]*>(.*?)</a>', html, re.S | re.I)
            print("--- chapter anchors ---", len(rows))
            for href, label in rows[:int(arg[3:])]:
                label = re.sub(r'<[^>]+>', ' ', label)
                label = re.sub(r'\s+', ' ', label).strip()
                print(f"{href}  ||  {label[:70]}")
        elif arg.startswith('s:'):
            show(html, arg[2:])
        else:
            show(html, arg)
