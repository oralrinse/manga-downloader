#!/usr/bin/env python3
import re
for path in ("/tmp/mhg_m.html", "/tmp/mhg_ch.html"):
    h = open(path, encoding="utf-8", errors="replace").read()
    print("=====", path, "LEN", len(h))
    print("imgs:", re.findall(r"<img[^>]*>", h)[:6])
    print("data-src:", re.findall(r"data-[a-z]+=\"[^\"]*\"", h)[:8])
    for m in re.finditer(r"<script([^>]*)>(.*?)</script>", h, re.S):
        b = m.group(2).strip()
        if b:
            print("INLINE LEN", len(b))
            print(b[:800])
            print("...")
