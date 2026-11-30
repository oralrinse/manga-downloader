#!/usr/bin/env python3
"""Print API-ish URLs, /api/ paths and chapter-like tokens found in an HTML file.

Scratch diagnostic used during per-site recon (tools/ only, not business code).
Usage: python3 tools/site-audit/inspect_html.py /tmp/page.html
"""
import re
import sys
from pathlib import Path

html = Path(sys.argv[1]).read_text(encoding="utf-8", errors="replace")

patterns = {
    "api_urls": r"https?://[^\"'\s>]*api[^\"'\s>]*",
    "api_paths": r"\"(/api/[^\"\s]*)\"",
    "chapter_hrefs": r"href=\"([^\"]*chapter[^\"]*)\"",
    "json_keys": r"\"(chapters?|pages?|images?|series|slug|title)\"\s*:",
}

for name, pat in patterns.items():
    hits = sorted(set(re.findall(pat, html)))
    print(f"== {name}: {len(hits)}")
    for h in hits[:12]:
        print("  ", h[:160])

print("== chapter word count:", html.lower().count("chapter"))
