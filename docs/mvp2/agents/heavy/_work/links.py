import re
import sys

path = sys.argv[1]
h = open(path, encoding="utf-8", errors="replace").read()
pat = sys.argv[2] if len(sys.argv) > 2 else r'href="([^"]+)"'
seen = []
for m in re.finditer(pat, h):
    u = m.group(1)
    if u not in seen:
        seen.append(u)
print(len(seen))
for u in seen[:80]:
    print(u)
