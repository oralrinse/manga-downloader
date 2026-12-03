#!/usr/bin/env python3
import re

for name in ("/tmp/mw_lazy-loader.js", "/tmp/mw_source-selector.js"):
    js = open(name, encoding="utf-8", errors="replace").read()
    print("=====", name, "LEN", len(js))
    for pat in ("decrypt", "atob", "Uint8Array", "fetch(", "XMLHttpRequest", "canvas", "createImageBitmap", "blob", "responseType", "arrayBuffer"):
        print(f"  -- {pat}: {js.count(pat)}")
        for m in list(re.finditer(re.escape(pat), js))[:3]:
            print("   ", repr(js[max(0, m.start() - 140):m.start() + 200]))
    print()
