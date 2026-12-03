#!/usr/bin/env python3
"""Dump raw tail of the manhuagui packed script to see the real dictionary."""
import re

html = open("/tmp/mhg_ch.html", encoding="utf-8", errors="replace").read()
m = re.search(r"window\[\"\\x65\\x76\\x61\\x6c\"\]\((.*?)\)\s*</script>", html, re.S)
call = m.group(1)
print("TAIL REPR:")
print(repr(call[-900:]))
print()
print("TAIL RAW:")
print(call[-900:])
