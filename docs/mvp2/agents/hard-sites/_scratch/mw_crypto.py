#!/usr/bin/env python3
import re

paths = ["/tmp/mw_chapter.js", "/tmp/mw_ch.html"]
for p in paths:
    s = open(p, encoding="utf-8", errors="replace").read()
    print("=====", p, len(s))
    for pat in ("en_images", "worker", "crypto", "AES", "subtle", "xor", "charCodeAt", "fromCharCode", "key"):
        print(f"  -- {pat}: {s.count(pat)}")
        for m in list(re.finditer(re.escape(pat), s))[:2]:
            print("   ", repr(s[max(0, m.start() - 120):m.start() + 180]))

# tail bytes of the image
d = open("/tmp/mw0.jpg", "rb").read()
print("tail:", d[-16:].hex())
print("entropy sample:", len(set(d)))
