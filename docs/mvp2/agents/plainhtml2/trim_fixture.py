#!/usr/bin/env python3
"""Trim a saved page to the fragment a fixture test needs.

Keeps the original head title, every <h1 class="entry-title"> and the complete
div selected by id/class, copied byte-for-byte (including nested tags), so the
fixture keeps the live structure without the rest of the theme chrome.
"""
import re
import sys


def extract_div(h, open_re):
    m = re.search(open_re, h, re.S | re.I)
    if not m:
        raise SystemExit('div not found: ' + open_re)
    start = m.start()
    depth = 1
    i = m.end()
    for t in re.finditer(r'<div\b|</div\s*>', h[i:], re.I):
        if t.group(0).lower().startswith('</'):
            depth -= 1
            if depth == 0:
                return start, i + t.end()
        else:
            depth += 1
    raise SystemExit('unclosed div: ' + open_re)


def main(src, dst, kind):
    h = open(src, encoding='utf-8', errors='replace').read()
    if kind == 'series':
        s, e = extract_div(h, r"<div[^>]*id=['\"]Chapters_List['\"][^>]*>")
        body = h[s:e]
        title = re.search(r'<title>(.*?)</title>', h, re.S)
        h1 = re.search(r'<h1[^>]*class="entry-title"[^>]*>.*?</h1>', h, re.S)
        out = ('<!DOCTYPE html><html><head><meta charset="utf-8"><title>%s</title></head><body>\n'
               % (title.group(1) if title else 'fixture'))
        if h1:
            out += h1.group(0) + '\n'
        out += body + '\n</body></html>\n'
    elif kind == 'series_no_id':
        # w22/w5 use no #Chapters_List: keep the <main>/<article> body instead.
        m = re.search(r'<article\b[^>]*>', h, re.I) or re.search(r'<main\b[^>]*>', h, re.I)
        if not m:
            raise SystemExit('no article/main')
        s = m.start()
        e = h.find('</article>', s)
        if e < 0:
            e = h.find('</main>', s)
        if e < 0:
            raise SystemExit('unclosed article/main')
        h1 = re.search(r'<h1[^>]*class="entry-title"[^>]*>.*?</h1>', h, re.S)
        out = ('<!DOCTYPE html><html><head><meta charset="utf-8"></head><body>\n'
               + (h1.group(0) + '\n' if h1 else '') + h[s:e + 10] + '\n</body></html>\n')
    elif kind == 'reader':
        s, e = extract_div(h, r'<div[^>]*class="[^"]*entry-content[^"]*"[^>]*>')
        h1 = re.search(r'<h1[^>]*class="entry-title"[^>]*>.*?</h1>', h, re.S)
        out = ('<!DOCTYPE html><html><head><meta charset="utf-8"></head><body>\n'
               + (h1.group(0) + '\n' if h1 else '')
               + h[s:e] + '\n</body></html>\n')
    else:
        raise SystemExit('kind must be series|series_no_id|reader')
    open(dst, 'w', encoding='utf-8').write(out)
    print(dst, len(out), 'bytes (from', len(h), ')')


if __name__ == '__main__':
    main(sys.argv[1], sys.argv[2], sys.argv[3])
