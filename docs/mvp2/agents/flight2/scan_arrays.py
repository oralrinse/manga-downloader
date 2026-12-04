import json, re, sys

def balanced(s, start):
    depth = 0; i = start; instr = False; esc = False
    while i < len(s):
        c = s[i]
        if instr:
            if esc: esc = False
            elif c == '\\': esc = True
            elif c == '"': instr = False
        else:
            if c == '"': instr = True
            elif c in '[{': depth += 1
            elif c in ']}':
                depth -= 1
                if depth == 0: return s[start:i+1]
        i += 1

for h in sys.argv[1:]:
    s = open(f'payloads/{h}-reader.txt', encoding='utf-8').read()
    print('====', h, len(s))
    # every array of strings or objects, summarised
    for m in re.finditer(r'\[', s):
        raw = balanced(s, m.start())
        if not raw or len(raw) < 40: continue
        head = raw[1:].lstrip()
        if not head or head[0] not in '"{[': continue
        try: val = json.loads(raw)
        except Exception: continue
        if isinstance(val, list) and val and isinstance(val[0], (dict, str)):
            if isinstance(val[0], dict):
                keys = set(val[0])
                if keys & {'url', 'src', 'image', 'imageUrl', 'path', 'file', 'page'}:
                    print(' ARR', len(val), json.dumps(val[0], ensure_ascii=False)[:220])
            elif len(val) > 3 and all(isinstance(x, str) for x in val):
                if any(re.search(r'\.(jpg|jpeg|png|webp)|/img/|/uploads/', x) for x in val):
                    print(' STRARR', len(val), val[:3])
