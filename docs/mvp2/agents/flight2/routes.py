#!/usr/bin/env python3
"""Find reader-route hints: URL-like strings, next/link hrefs, ids around chapter entries."""
import re, sys, os

PUSH = re.compile(r'self\.__next_f\.push\(\[1,\s*"((?:[^"\\]|\\.)*)"\s*\]\)', re.S)
host = sys.argv[1]
path = f'pages/{host}.html'
html = open(path, encoding='utf-8', errors='replace').read()
chunks = []
for m in PUSH.finditer(html):
    import json
    try: chunks.append(json.loads('"' + m.group(1) + '"'))
    except Exception: pass
stream = ''.join(chunks)

print('--- URL-like strings in flight stream (unique, <=160 chars)')
urls = []
for m in re.finditer(r'"(/[^"\\\s]{3,160})"', stream):
    u = m.group(1)
    if re.search(r'(chapter|read|comic|series|manga|episode|viewer|reader)', u, re.I):
        if u not in urls: urls.append(u)
for u in urls[:40]:
    print(' ', u)

print('--- hrefs in raw HTML containing slug/id hints')
slug = sys.argv[2] if len(sys.argv) > 2 else ''
hrefs = []
for m in re.finditer(r'href="([^"]{2,200})"', html):
    h = m.group(1)
    if (slug and slug in h) or re.search(r'(chapter|read|episode|viewer)', h, re.I):
        if h not in hrefs: hrefs.append(h)
for h in hrefs[:30]:
    print(' ', h)

print('--- occurrences of first chapter id')
ids = sys.argv[3:]
for cid in ids:
    for m in re.finditer(re.escape(cid), stream):
        print(f'  [{cid}]', stream[max(0,m.start()-120):m.start()+160].replace('\n',' '))
        break
