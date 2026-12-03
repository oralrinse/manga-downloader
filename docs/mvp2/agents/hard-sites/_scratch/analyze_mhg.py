#!/usr/bin/env python3
"""Analyze manhuagui reader assets: base64 blob + core/config js endpoints."""
import base64
import re
import sys

html = open("/tmp/mhg_ch.html", encoding="utf-8", errors="replace").read()
core = open("/tmp/mhg_core.js", encoding="utf-8", errors="replace").read()
cfg = open("/tmp/mhg_config.js", encoding="utf-8", errors="replace").read()

m = re.search(r"'([A-Za-z0-9+/]{300,}={0,2})'", html)
print("base64 found:", bool(m), "len", len(m.group(1)) if m else 0)
if m:
    raw = base64.b64decode(m.group(1) + "=" * (-len(m.group(1)) % 4))
    print("decoded len", len(raw))
    print("hex head", raw[:32].hex())
    print("repr head", repr(raw[:200]))
    try:
        print("text", raw.decode("utf-8")[:400])
    except UnicodeDecodeError as e:
        print("not utf8:", e)
    # try zlib/gzip
    import zlib
    for name, fn in (("zlib", zlib.decompress), ("gzip", lambda b: __import__("gzip").decompress(b))):
        try:
            print(name, repr(fn(raw)[:400]))
        except Exception as e:  # noqa: BLE001
            print(name, "fail", e)

for name, blob in (("core", core), ("config", cfg)):
    print(f"--- {name} len", len(blob))
    for pat in ("hamreus", "atob", "base64", "/api", "json", "chapterUrl", "var C", "window.C"):
        hits = [mm.start() for mm in re.finditer(re.escape(pat), blob)]
        print(f"  {pat}: {len(hits)}")
        for h in hits[:3]:
            print("   ", repr(blob[max(0, h - 100):h + 160]))

print("--- all script srcs in chapter html")
for s in re.findall(r"<script[^>]*src=\"([^\"]+)\"", html):
    print(" ", s)
