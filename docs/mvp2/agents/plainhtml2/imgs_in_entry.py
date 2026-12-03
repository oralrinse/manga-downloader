#!/usr/bin/env python3
"""List the <img> tags inside the first div.entry-content, with attributes."""
import re
import sys
from html.parser import HTMLParser

VOID = {'img', 'br', 'hr', 'meta', 'link', 'input'}


class P(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.depth = 0
        self.in_entry = False
        self.entry_depth = 0
        self.imgs = []

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag == 'div' and not self.in_entry and 'entry-content' in a.get('class', ''):
            self.in_entry = True
            self.entry_depth = self.depth
        if tag not in VOID:
            self.depth += 1
        if self.in_entry and tag == 'img':
            self.imgs.append(a)

    def handle_endtag(self, tag):
        if tag in VOID:
            return
        self.depth -= 1
        if self.in_entry and self.depth == self.entry_depth:
            self.in_entry = False


def main(path):
    p = P()
    p.feed(open(path, encoding='utf-8', errors='replace').read())
    print('imgs in entry-content:', len(p.imgs))
    from collections import Counter
    print('with data-src:', sum(1 for a in p.imgs if a.get('data-src')))
    print('with src:', sum(1 for a in p.imgs if a.get('src')))
    print('src placeholder:', sum(1 for a in p.imgs if 'lazy_placeholder' in a.get('src', '')))
    print('src real:', sum(1 for a in p.imgs if a.get('src') and 'lazy_placeholder' not in a['src']))
    print('classes:', Counter(a.get('class', '') for a in p.imgs))
    for a in p.imgs[:4]:
        print('IMG', {k: (v[:90] if isinstance(v, str) else v) for k, v in a.items()})


if __name__ == '__main__':
    main(sys.argv[1])
