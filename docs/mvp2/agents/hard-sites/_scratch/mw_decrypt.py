#!/usr/bin/env python3
import re

js = open("/tmp/mw_chapter.js", encoding="utf-8", errors="replace").read()
i = js.find("AES-CBC")
print(js[max(0, i - 2600):i + 1500])

print("\n\n=== getSecureImageUrl in base.js")
b = open("/tmp/mw_base.js", encoding="utf-8", errors="replace").read()
for m in list(re.finditer(r"getSecureImageUrl", b))[:3]:
    print(b[max(0, m.start() - 300):m.start() + 600])
    print("---")
