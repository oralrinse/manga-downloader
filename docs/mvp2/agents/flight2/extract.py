#!/usr/bin/env python3
"""Join self.__next_f.push chunks of a Next.js page and report Flight chapter keys."""
import json, re, sys, os

PUSH = re.compile(r'self\.__next_f\.push\(\[1,\s*"((?:[^"\\]|\\.)*)"\s*\]\)', re.S)

def load(path):
    html = open(path, encoding='utf-8', errors='replace').read()
    chunks = []
    for m in PUSH.finditer(html):
        try:
            chunks.append(json.loads('"' + m.group(1) + '"'))
        except Exception:
            pass
    return html, ''.join(chunks)

def main(path):
    html, stream = load(path)
    host = os.path.basename(path).replace('.html', '')
    out = os.path.join(os.path.dirname(path), '..', 'payloads', host + '.txt')
    open(out, 'w', encoding='utf-8').write(stream)
    print(f'{host}: html={len(html)} stream={len(stream)} next_data={"__NEXT_DATA__" in html}')
    for key in ('chapters', 'initialChapters', 'episodes', 'capitulos', 'hasPart',
                'chapterPath', 'readerPath', 'chaptersTruncated', 'images', 'pages',
                'panels', 'chapterSlug', 'total_paginas'):
        n = len(re.findall(r'"' + key + r'"\s*:', stream))
        if n:
            print(f'  key {key}: {n}')
    # print short contexts for chapter-list keys
    for key in ('chapters', 'initialChapters', 'episodes', 'capitulos', 'hasPart'):
        for m in re.finditer(r'"' + key + r'"\s*:', stream):
            ctx = stream[m.start():m.start() + 220].replace('\n', ' ')
            print(f'  ctx {key}: {ctx}')

if __name__ == '__main__':
    for p in sys.argv[1:]:
        main(p)
