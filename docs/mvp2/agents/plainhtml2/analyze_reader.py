#!/usr/bin/env python3
"""Structure of a WordPress reader page: headings, image containers, lazy attrs."""
import re
import sys


def clean(s):
    return re.sub(r'\s+', ' ', re.sub(r'<[^>]+>', '', s)).strip()


def main(path):
    h = open(path, encoding='utf-8', errors='replace').read()
    print('== bytes', len(h))
    for m in re.finditer(r'<h1[^>]*>(.*?)</h1>', h, re.S | re.I):
        print('H1', re.sub(r'\s+', ' ', m.group(0))[:200], '=>', clean(m.group(1))[:100])
    print('h1 count', len(re.findall(r'<h1[\s>]', h, re.I)))
    # first real image and 1200 chars before it
    m = re.search(r'<img[^>]+(?:bloggerusercontent|wp-content/uploads)[^>]*>', h)
    if m:
        print('== first content img ==')
        print(h[max(0, m.start() - 1500):m.start() + 400])
    print('== img classes ==')
    classes = re.findall(r'<img[^>]+class="([^"]*)"', h)
    from collections import Counter
    for c, n in Counter(classes).most_common(10):
        print(n, c)
    print('== containers with many imgs ==')
    for pat in [r'<div[^>]+class="([^"]*)"[^>]*>', r'<article[^>]*>', r'<section[^>]+class="([^"]*)"[^>]*>']:
        pass
    # nearest preceding div with class for each of first 3 data-src imgs
    for m in list(re.finditer(r'<img[^>]+data-src="([^"]+)"', h))[:2]:
        pre = h[max(0, m.start() - 3000):m.start()]
        divs = re.findall(r'<div[^>]+class="([^"]*)"[^>]*>', pre)
        print('PRE-DIVS', divs[-8:])


if __name__ == '__main__':
    main(sys.argv[1])
