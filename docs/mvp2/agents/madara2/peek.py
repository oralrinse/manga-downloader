#!/usr/bin/env python3
"""Print the head of an archived raw page plus Madara/challenge markers.

Usage: python3 peek.py <domain> [domain...]
"""
import re
import sys
from pathlib import Path

RAW = Path(__file__).resolve().parent / "raw"

MARKERS = ("wp-manga", "madara", "chapter", "admin-ajax", "wp-json",
           "cf_chl", "challenge", "cloudflare", "just a moment", "enable javascript")


def main():
    for domain in sys.argv[1:]:
        path = RAW / f"{domain}.html"
        text = path.read_text(encoding="utf-8", errors="ignore")
        print(f"===== {domain}  bytes={len(text)}")
        print(text[:1200].replace("\n", " ")[:1200])
        print("-- markers:", {m: text.lower().count(m) for m in MARKERS})
        for m in re.finditer(r"<title[^>]*>(.*?)</title>", text, re.I | re.S):
            print("-- title:", " ".join(m.group(1).split())[:120])
            break
        print()


if __name__ == "__main__":
    main()
