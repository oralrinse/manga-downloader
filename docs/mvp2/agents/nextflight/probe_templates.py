#!/usr/bin/env python3
"""Verify reader-URL templates for the strongest bucket-(b) candidates.

For each candidate we try a small list of URL shapes built from what the
series page payload gives us (series slug + chapter number/slug) and record
HTTP status, size, <title>, and how many image URLs the reader HTML carries.
No JS.
"""
import json
import os
import re
import sys

import requests
from requests.adapters import HTTPAdapter
from urllib3.util.retry import Retry

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))
PROXY = {"http": "http://127.0.0.1:10808", "https": "http://127.0.0.1:10808"}
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")

# host -> list of (label, url) candidate reader pages for chapter 1 (or the
# oldest chapter the payload exposes).
CANDIDATES = {
    "monomanga.com.tr": [
        ("manga/bolum-N", "https://monomanga.com.tr/manga/tomodachi-game/bolum-1"),
        ("bolum/slug", "https://monomanga.com.tr/bolum/tomodachi-game/bolum-1"),
        ("manga/read-N", "https://monomanga.com.tr/manga/tomodachi-game/1"),
    ],
    "asuratoons.info": [
        ("manga/chapter/N", "https://www.asuratoons.info/manga/my-girlfriend-was-already-fully-trained/chapter/1"),
        ("chapter/N", "https://www.asuratoons.info/chapter/1"),
    ],
    "toon-hub.com": [
        ("comics/episode-N", "https://toon-hub.com/comics/sing-me-under/episode-1"),
    ],
    "philiascans.org": [
        ("series/chapter-N", "https://philiascans.org/series/the-unnoticeable-ladys-romantic-circumstances-when-i-discovered-my-masters-secret-he-started-doting-on-me/chapter-1"),
    ],
    "silentquill.net": [
        ("series/slug", "https://silentquill.net/series/the-slave-reversing-rebel-demon-king-how-a-devil-of-the-weakest-race-builds-a-forbidden-ha-chapter-1"),
    ],
    "yaoiflix.fit": [
        ("manga/bolum-N", "https://yaoiflix.nl/manga/borderline-1/bolum-1"),
        ("read", "https://yaoiflix.nl/manga/borderline-1/1"),
    ],
    "hyakuro.net": [
        ("manga/chapter-N", "https://hyakuro.net/manga/my-stepmother-s-love-isn-t-going-how-i-thought/chapter-9"),
        ("manga/N", "https://hyakuro.net/manga/my-stepmother-s-love-isn-t-going-how-i-thought/9"),
    ],
}

IMG_RE = re.compile(r"""(?:src|data-src|data-lazy-src|content)=["'](https?://[^"']+\.(?:jpe?g|png|webp|avif)[^"']*)["']""", re.I)
TITLE_RE = re.compile(r"<title[^>]*>(.*?)</title>", re.S | re.I)


def session():
    s = requests.Session()
    s.headers.update({"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"})
    s.proxies.update(PROXY)
    s.mount("https://", HTTPAdapter(max_retries=Retry(total=1, status_forcelist=[429, 500, 502, 503, 504])))
    return s


def main():
    s = session()
    out = []
    for host, cands in CANDIDATES.items():
        print(f"\n=== {host}")
        for label, url in cands:
            row = {"host": host, "label": label, "url": url}
            try:
                r = s.get(url, timeout=30, allow_redirects=True)
                row["status"] = r.status_code
                row["final_url"] = r.url
                row["bytes"] = len(r.content)
                t = TITLE_RE.search(r.text)
                row["title"] = (t.group(1).strip()[:120] if t else "")
                imgs = IMG_RE.findall(r.text)
                row["img_hits"] = len(imgs)
                row["img_sample"] = imgs[:6]
                row["has_next_f"] = "self.__next_f" in r.text
                print(f"  {label:14s} {r.status_code} {len(r.content):8d}B imgs={len(imgs):4d} "
                      f"next_f={row['has_next_f']} title={row['title'][:60]!r}")
                if imgs:
                    print(f"      {imgs[0][:150]}")
            except requests.RequestException as exc:
                row["error"] = str(exc)[:200]
                print(f"  {label:14s} ERROR {exc}")
            out.append(row)
    with open(os.path.join(HERE, "templates.jsonl"), "w", encoding="utf-8") as fh:
        for r in out:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")


if __name__ == "__main__":
    main()
