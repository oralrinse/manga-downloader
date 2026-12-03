#!/usr/bin/env python3
import re, json

h = open("/tmp/mw_ch.html", encoding="utf-8", errors="replace").read()
m = re.search(r"window\.IMAGE_SOURCES\s*=\s*(\[.*?\]);", h, re.S)
print(m.group(1) if m else "NOT FOUND")
