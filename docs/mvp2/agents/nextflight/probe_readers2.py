#!/usr/bin/env python3
"""Second-pass reader probes for hosts whose first guess 404'd or lacked images."""
import gzip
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

TRIES = [
    ("astramanga.org", "https://astramanga.org/manga/vozrozhdenie-huashan/chapter-1/"),
    ("astramanga.org", "https://astramanga.org/manga/vozrozhdenie-huashan/1"),
    ("nuviatoon.org", "https://nuviatoon.org/comics/i-only-need-the-duke-s-child/1"),
    ("nuviatoon.org", "https://nuviatoon.org/read/i-only-need-the-duke-s-child/1"),
    ("punkrecordz.com", "https://punkrecordz.com/manga/one-piece/1"),
    ("punkrecordz.com", "https://punkrecordz.com/chapter/1"),
    ("renascans.net", "https://renascans.net/manga/a-single-dad-in-another-world/1"),
    ("revivalscans.com", "https://revivalscans.com/series/beautiful-days/102"),
    ("rocksmanga.com", "https://rocksmanga.com/manga/even-if-i-fall-into-a-horror-story-i-still-have-to-go-to-work/1"),
    ("9grid.cc", "https://9grid.cc/read/17610/1"),
    ("webnex.cc", "https://webnex.cc/read/19k26bghum-9meu3whc"),
    ("kairatoon.net", "https://kairatoon.net/webtoon/idol-oyunda/1"),
    ("readhindimanga.app", "https://readhindimanga.app/manga/20th-century-boys/chapter-2"),
    ("toonx.to", "https://toonx.to/comic/my-virgin-sister/1"),
    ("webtoonclub.com", "https://webtoonclub.com/webtoon/a-pervert-who-only-picks-and-devours-other-perverts/29"),
]


def session():
    s = requests.Session()
    s.headers.update({"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"})
    s.proxies.update(PROXY)
    s.mount("https://", HTTPAdapter(max_retries=Retry(total=1, status_forcelist=[429, 500, 502, 503, 504])))
    return s


def flight(html):
    out = []
    for c in PUSH_RE.findall(html):
        try:
            out.append(json.loads('"' + c + '"'))
        except json.JSONDecodeError:
            pass
    return "".join(out)


def arrays(stream):
    res = []
    for m in re.finditer(r'"(images|pages|panels|imageUrls|pageUrls|chapterImages)"\s*:\s*\[', stream, re.I):
        start = m.end() - 1
        depth, q, esc = 0, False, False
        end = None
        for i in range(start, len(stream)):
            ch = stream[i]
            if q:
                if esc:
                    esc = False
                elif ch == "\\":
                    esc = True
                elif ch == '"':
                    q = False
                continue
            if ch == '"':
                q = True
            elif ch in "[{":
                depth += 1
            elif ch in "]}":
                depth -= 1
                if depth == 0:
                    end = i + 1
                    break
        if not end:
            continue
        try:
            arr = json.loads(stream[start:end])
        except json.JSONDecodeError:
            continue
        if isinstance(arr, list) and arr:
            res.append((m.group(1), len(arr), json.dumps(arr[0], ensure_ascii=False)[:140]))
    return res


def main():
    s = session()
    for host, url in TRIES:
        try:
            r = s.get(url, timeout=40)
        except requests.RequestException as exc:
            print(f"{host:24s} ERROR {exc}")
            continue
        st = flight(r.text)
        arrs = arrays(st)
        title = re.search(r"<title[^>]*>(.*?)</title>", r.text, re.S)
        imgs = len(re.findall(r"\.(?:jpe?g|png|webp|avif)", r.text, re.I))
        print(f"{host:24s} {r.status_code} {len(r.content):7d}B imgs~{imgs:4d} "
              f"title={(title.group(1).strip()[:50] if title else '')!r}")
        for k, n, smp in arrs[:3]:
            print(f"    {k} n={n} {smp}")


if __name__ == "__main__":
    main()
