#!/usr/bin/env python3
"""Report the genre line of two Madara series and whether it declares adult tags."""
import re
import urllib.request

UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/126.0 Safari/537.36"

URLS = [
    "https://gdscans.com/manga/zenryaku/",
    "https://ksgroupscans.com/manga/buta-kizoku-wa-mirai-wo-kiri-hiraku-you-desu/",
]


def fetch(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    with urllib.request.urlopen(req, timeout=25) as r:
        return r.read().decode("utf-8", "replace")


def main():
    for url in URLS:
        html = fetch(url)
        block = re.search(r'class="genres-content"[^>]*>(.*?)</div>', html, re.S)
        text = re.sub(r"<[^>]+>", " ", block.group(1)) if block else ""
        text = re.sub(r"\s+", " ", text).strip()
        adult = bool(re.search(r"\b(Adult|Smut|Hentai|Ecchi)\b", text))
        print(url.split("/")[2], "| genres:", text[:140], "| adult:", adult)


if __name__ == "__main__":
    main()
