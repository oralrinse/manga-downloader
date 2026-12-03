#!/usr/bin/env python3
"""Fetch one reader page per candidate host and count the actual page images.

Decisive evidence for "cheap to adapt": a chapter list is only useful if the
reader page exposes its page images over plain HTTP.  We look at both the
Flight payload (arrays under images/pages/panels/...) and raw <img> tags.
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

PUSH_RE = re.compile(r'self\.__next_f\.push\(\[1,"(.*?)"\]\)', re.S)
IMG_ATTR_RE = re.compile(
    r"""<(?:img|source)\b[^>]*?(?:data-src|data-lazy-src|src|srcset)=["']([^"']+)["']""", re.I)
PAGE_ARR_RE = re.compile(r'"(images|pages|panels|imageUrls|pageUrls|contents)"\s*:\s*\[', re.I)

READERS = {
    "monomanga.com.tr": "https://monomanga.com.tr/manga/tomodachi-game/bolum-1",
    "asuratoons.info": "https://www.asuratoons.info/chapter/my-girlfriend-was-already-fully-trained-chapter-1",
    "toon-hub.com": "https://toon-hub.com/comics/sing-me-under/episode-1",
    "philiascans.org": "https://philiascans.org/series/the-unnoticeable-ladys-romantic-circumstances-when-i-discovered-my-masters-secret-he-started-doting-on-me/chapter-1",
    "yaoiflix.fit": "https://yaoiflix.nl/manga/borderline-1/bolum-1",
    "silentquill.net": "https://silentquill.net/the-slave-reversing-rebel-demon-king-how-a-devil-of-the-weakest-race-builds-a-forbidden-ha-chapter-1/",
    "toongrab.com": "https://toongrab.com/manga/log-into-the-future/chapter-1",
    "rocksmanga.com": "https://rocksmanga.com/manga/even-if-i-fall-into-a-horror-story-i-still-have-to-go-to-work/chapter-1",
    "nuviatoon.org": "https://nuviatoon.org/comics/i-only-need-the-duke-s-child/chapter-1",
    "9grid.cc": "https://9grid.cc/issue/185793/",
    "manhwashot.lat": "https://manhwashot.lat/manga/emperador-magico-magic-emperor/1/",
    "revivalscans.com": "https://revivalscans.com/series/beautiful-days/1",
    "renascans.net": "https://renascans.net/manga/a-single-dad-in-another-world/56",
    "astramanga.org": "https://astramanga.org/manga/vozrozhdenie-huashan/1/",
    "mangamori.dev": "https://mangamori.dev/truyen/mokushiroku-no-yonkishi/1",
    "punkrecordz.com": "https://punkrecordz.com/manga/one-piece/1200",
    "toonx.to": "https://toonx.to/comic/my-virgin-sister",
    "webtoonclub.com": "https://webtoonclub.com/webtoon/a-pervert-who-only-picks-and-devours-other-perverts/",
    "readhindimanga.app": "https://readhindimanga.app/manga/20th-century-boys/chapter-002",
}


def session():
    s = requests.Session()
    s.headers.update({"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"})
    s.proxies.update(PROXY)
    s.mount("https://", HTTPAdapter(max_retries=Retry(total=1, status_forcelist=[429, 500, 502, 503, 504])))
    return s


def flight_stream(html):
    parts = []
    for chunk in PUSH_RE.findall(html):
        try:
            parts.append(json.loads('"' + chunk + '"'))
        except json.JSONDecodeError:
            pass
    return "".join(parts)


def balanced(s, start):
    depth = 0
    q = False
    esc = False
    for i in range(start, len(s)):
        c = s[i]
        if q:
            if esc:
                esc = False
            elif c == "\\":
                esc = True
            elif c == '"':
                q = False
            continue
        if c == '"':
            q = True
        elif c in "[{":
            depth += 1
        elif c in "]}":
            depth -= 1
            if depth == 0:
                return s[start:i + 1]
    return ""


def analyze(html):
    stream = flight_stream(html)
    out = {"has_next_f": bool(stream), "stream_bytes": len(stream), "arrays": []}
    for m in PAGE_ARR_RE.finditer(stream):
        raw = balanced(stream, m.end() - 1)
        if not raw:
            continue
        try:
            arr = json.loads(raw)
        except json.JSONDecodeError:
            continue
        if not isinstance(arr, list) or not arr:
            continue
        strings = [x for x in arr if isinstance(x, str)]
        objs = [x for x in arr if isinstance(x, dict)]
        sample = objs[0] if objs else (strings[0] if strings else None)
        out["arrays"].append({"key": m.group(1), "n": len(arr),
                              "strings": len(strings), "objects": len(objs),
                              "sample": json.dumps(sample, ensure_ascii=False)[:220]})
    imgs = [u for u in IMG_ATTR_RE.findall(html)]
    out["img_tags"] = len(imgs)
    out["img_sample"] = imgs[:5]
    # count image-ish urls that look like page scans
    out["img_like"] = sum(1 for u in imgs if re.search(r"\.(jpe?g|png|webp|avif)", u, re.I))
    return out


def main():
    s = session()
    rows = []
    for host, url in READERS.items():
        print(f"\n=== {host} {url}")
        row = {"host": host, "reader_url": url}
        try:
            r = s.get(url, timeout=40, allow_redirects=True)
            row.update({"status": r.status_code, "final_url": r.url, "bytes": len(r.content)})
            a = analyze(r.text)
            row.update(a)
            print(f"  {r.status_code} {len(r.content)}B stream={a['stream_bytes']} "
                  f"img_tags={a['img_tags']} img_like={a['img_like']}")
            for arr in a["arrays"]:
                print(f"    arr {arr['key']} n={arr['n']} str={arr['strings']} obj={arr['objects']}")
                print(f"        {arr['sample'][:160]}")
            for u in a["img_sample"][:3]:
                print("    img:", u[:150])
        except requests.RequestException as exc:
            row["error"] = str(exc)[:200]
            print(f"  ERROR {exc}")
        rows.append(row)
    with open(os.path.join(HERE, "readers.jsonl"), "w", encoding="utf-8") as fh:
        for r in rows:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")


if __name__ == "__main__":
    main()
