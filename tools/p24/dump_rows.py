#!/usr/bin/env python3
"""Dump the chapter rows the TCB adapter sees, for one series URL."""
import re
import subprocess
import sys

url = sys.argv[1]
proxy = "http://127.0.0.1:10808"
out = subprocess.run(
    ["curl", "-sSL", "--compressed", "--max-time", "40", "-x", proxy,
     "-A", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 "
           "(KHTML, like Gecko) Chrome/126.0 Safari/537.36", url],
    capture_output=True, text=True).stdout
rows = re.findall(r'<li[^>]*wp-manga-chapter[^>]*>(.*?)</li>', out, re.S | re.I)
print("body bytes", len(out), "rows", len(rows))
for row in rows[:8]:
    href = re.search(r'href="([^"]*)"', row)
    text = re.sub(r"<[^>]+>", " ", row)
    text = " ".join(text.split())
    print("  href=%r text=%r" % (href.group(1) if href else None, text[:80]))
