#!/usr/bin/env python3
"""Inspect the <img> markup of a reader page: which hosts/attributes carry the
real pages, and whether an inline JS array or an iframe does instead."""

import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify_gap_lib import get_html

url = sys.argv[1]
ref = sys.argv[2] if len(sys.argv) > 2 else None
st, final, html = get_html(url, referer=ref)
print("STATUS", st, "FINAL", final, "BYTES", len(html))
tags = re.findall(r"<img\b[^>]*>", html, re.I)
print("IMG TAGS", len(tags))
for t in tags[:12]:
    print("  ", re.sub(r"\s+", " ", t)[:220])
for pat in ("ts_reader", "var pages", "var images", "chapter_images", "data-lazy-src",
            "data-src", "blogspot", "blogger", "googleusercontent", "iframe"):
    print(f"{pat!r}: {html.count(pat)}")
m = re.search(r"<iframe[^>]*>", html, re.I)
if m:
    print("IFRAME", m.group(0)[:300])
body = re.sub(r"<script\b.*?</script>", "", html, flags=re.S | re.I)
text = re.sub(r"<[^>]+>", " ", body)
text = re.sub(r"\s+", " ", text)
print("TEXT around first 600 chars of body text:", text[:600])
