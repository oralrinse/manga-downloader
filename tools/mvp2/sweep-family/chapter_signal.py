#!/usr/bin/env python3
"""Explain why a series page yields no chapters: count chapter-ish links and
report the theme markers that usually carry the chapter list.

Usage: python3 chapter_signal.py <series_url> [more...]
"""
from __future__ import annotations

import re
import sys
from collections import Counter

import requests

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
CHAPTERISH = re.compile(
    r"/(?:chapter|chapitre|capitulo|capítulo|bolum|bölüm|chap|ch)[-_ ]?\d+|/\d{1,4}/?$",
    re.I)
MARKERS = ["wp-manga-chapter", "listing-chapters", "c-tabs-item__content",
           "chapter-link", "chapters", "eplister", "bs-chapter", "entry-chapter",
           "manga-page", "wp-manga", "mangareader", "mangathemesia"]


def main() -> int:
    for url in sys.argv[1:]:
        try:
            r = requests.get(url, headers={"User-Agent": UA},
                             proxies={"http": PROXY, "https": PROXY},
                             timeout=30, allow_redirects=True, verify=False)
        except Exception as exc:  # noqa: BLE001
            print(f"== {url}\n   FETCH FAIL {type(exc).__name__}: {str(exc)[:120]}")
            continue
        html = r.text
        hrefs = re.findall(r"""href=["']([^"']+)["']""", html, re.I)
        chapters = [h for h in hrefs if CHAPTERISH.search(h)]
        theme = re.findall(r"/wp-content/themes/([A-Za-z0-9._-]+)/", html)
        print(f"== {url}\n   status={r.status_code} bytes={len(html)} "
              f"theme={Counter(theme).most_common(3)}")
        print(f"   chapterish_links={len(chapters)} sample={chapters[:4]}")
        present = [m for m in MARKERS if m in html]
        print(f"   markers={present}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
