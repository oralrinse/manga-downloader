#!/usr/bin/env python3
"""Per-host Flight payload shape: arrays, first entry, reader route hints."""
import json, re, sys, os

PUSH = re.compile(r'self\.__next_f\.push\(\[1,\s*"((?:[^"\\]|\\.)*)"\s*\]\)', re.S)
KEYS = ('chapters', 'initialChapters', 'episodes', 'capitulos', 'hasPart')

def load(path):
    html = open(path, encoding='utf-8', errors='replace').read()
    chunks = []
    for m in PUSH.finditer(html):
        try:
            chunks.append(json.loads('"' + m.group(1) + '"'))
        except Exception:
            pass
    return html, ''.join(chunks)

def scalar_arrays(stream):
    """Yield (key, offset) for key:[...] where the value is a real array."""
    for key in KEYS:
        for m in re.finditer(r'"' + key + r'"\s*:\s*\[', stream):
            start = stream.index('[', m.start())
            # balanced scan
            depth = 0; i = start; instr = False; esc = False
            while i < len(stream):
                c = stream[i]
                if instr:
                    if esc: esc = False
                    elif c == '\\': esc = True
                    elif c == '"': instr = False
                else:
                    if c == '"': instr = True
                    elif c == '[': depth += 1
                    elif c == ']':
                        depth -= 1
                        if depth == 0:
                            yield key, stream[start:i+1]
                            break
                i += 1

for path in sys.argv[1:]:
    host = os.path.basename(path).replace('.html', '')
    html, stream = load(path)
    print('=' * 20, host)
    for key, raw in scalar_arrays(stream):
        arr = json.loads(raw)
        print(f'ARRAY {key}: len={len(arr)}')
        if arr:
            first = json.dumps(arr[0], ensure_ascii=False)
            print('FIRST:', first[:700])
    # route templates in same object: show context
    for key in ('chapterPath', 'readerPath', 'chaptersTruncated', 'totalChapters', 'total_chapters'):
        for m in re.finditer(r'"' + key + r'"\s*:', stream):
            print(f'HINT {key}:', stream[m.start():m.start()+160].replace('\n', ' '))
    # DOM chapter links
    links = re.findall(r'href="([^"]+)"', html)
    seen = set(); chap = []
    for l in links:
        if re.search(r'(chapter|chap|episode|bolum|capitulo|/read/|reader/)', l, re.I):
            if l not in seen:
                seen.add(l); chap.append(l)
    print('DOM chapterish links:', len(chap))
    for l in chap[:8]:
        print('  ', l)
    # pageCount values in first array entries
    for key, raw in scalar_arrays(stream):
        arr = json.loads(raw)
        pcs = [e.get('pageCount') for e in arr if isinstance(e, dict)]
        print(f'PAGECOUNTS {key}:', pcs[:10])
