#!/usr/bin/env python3
"""Print raw <li class=wp-manga-chapter> markup to see nested title elements."""
import re
import subprocess
import sys

url = sys.argv[1]
out = subprocess.run(
    ["curl", "-sSL", "--compressed", "--max-time", "40", "-x", "http://127.0.0.1:10808",
     "-A", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 "
           "(KHTML, like Gecko) Chrome/126.0 Safari/537.36", url],
    capture_output=True, text=True).stdout
rows = re.findall(r'<li[^>]*wp-manga-chapter[^>]*>(.*?)</li>', out, re.S | re.I)
print("rows", len(rows))
for row in rows[:3]:
    print("---")
    print(row.strip()[:300])
