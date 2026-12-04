#!/usr/bin/env python3
"""Reader page: where do image URLs live?"""
import json, re, sys, os

PUSH = re.compile(r'self\.__next_f\.push\(\[1,\s*"((?:[^"\\]|\\.)*)"\s*\]\)', re.S)

def balanced(stream, start):
    depth = 0; i = start; instr = False; esc = False
    while i < len(stream):
        c = stream[i]
        if instr:
            if esc: esc = False
            elif c == '\\': esc = True
            elif c == '"': instr = False
        else:
            if c == '"': instr = True
            elif c in '[{': depth += 1
            elif c in ']}':
                depth -= 1
                if depth == 0: return stream[start:i+1]
        i += 1
    return None

for path in sys.argv[1:]:
    host = os.path.basename(path).replace('.html', '')
    html = open(path, encoding='utf-8', errors='replace').read()
    chunks = []
    for m in PUSH.finditer(html):
        try: chunks.append(json.loads('"' + m.group(1) + '"'))
        except Exception: pass
    stream = ''.join(chunks)
    open(os.path.join('payloads', host + '-reader.txt'), 'w', encoding='utf-8').write(stream)
    print('=' * 20, host, 'html', len(html), 'stream', len(stream))
    for key in ('images', 'pages', 'panels', 'imageUrls', 'image_urls', 'chapterImages', 'content'):
        for m in re.finditer(r'"' + key + r'"\s*:\s*([\[\{"])', stream):
            ch = m.group(1)
            start = stream.index(ch, m.start())
            raw = balanced(stream, start) if ch in '[{' else None
            if raw is None: continue
            try: val = json.loads(raw)
            except Exception: continue
            if isinstance(val, list):
                print(f'KEY {key}: array len={len(val)}')
                for v in val[:3]:
                    print('   ', json.dumps(v, ensure_ascii=False)[:260])
            elif isinstance(val, dict):
                print(f'KEY {key}: object keys={list(val)[:12]}')
            elif isinstance(val, str):
                print(f'KEY {key}: string {val[:200]}')
    # devalue/flight ref style e.g. "images":"$2b"
    for m in re.finditer(r'"(images|pages|panels)"\s*:\s*"(\$[^"]+)"', stream):
        print(f'REF {m.group(1)} -> {m.group(2)}')
    # DOM imgs
    imgs = re.findall(r'<img[^>]+(?:src|data-src)="([^"]+)"', html)
    print('DOM img count:', len(imgs))
    for i in imgs[:6]: print('   ', i[:160])
    # canonical/JSON-LD
    for m in re.finditer(r'<script type="application/ld\+json"[^>]*>(.*?)</script>', html, re.S):
        print('LDJSON:', m.group(1)[:400].replace('\n', ' '))
