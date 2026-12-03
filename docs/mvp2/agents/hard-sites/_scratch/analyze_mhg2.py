#!/usr/bin/env python3
"""Locate the manhuagui reader entry points in core_*.js."""
import re

core = open("/tmp/mhg_core.js", encoding="utf-8", errors="replace").read()

for pat in ("getPath", "imgData", ".B=", "B:function", "cInfo", "SMH."):
    print(f"=== {pat}")
    for m in list(re.finditer(re.escape(pat), core))[:6]:
        s = max(0, m.start() - 160)
        print(repr(core[s:m.start() + 260]))
        print()
