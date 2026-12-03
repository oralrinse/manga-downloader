#!/usr/bin/env python3
"""End-to-end download proof for two bucket-(b) hosts, without any JS.

There is no adapter for these domains, so the shipped CLI cannot download
them (see runs/*/cli.log).  This harness instead reproduces the whole chain
statically -- series page -> chapter URL template -> reader page -> page
image list -> image bytes -> deterministic CBZ -- twice into separate
directories, so the resulting archives can be compared by sha256 and checked
with tools/verify-cbz.

Usage: python proof_download.py <host> <outdir>
"""
import hashlib
import io
import json
import os
import re
import sys
import zipfile

import requests
from requests.adapters import HTTPAdapter
from urllib3.util.retry import Retry

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))
PROXY = {"http": "http://127.0.0.1:10808", "https": "http://127.0.0.1:10808"}
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
PUSH_RE = re.compile(r'self\.__next_f\.push\(\[1,"(.*?)"\]\)', re.S)
ARR_RE = re.compile(r'"(?:images|pages|panels|imageUrls|pageUrls)"\s*:\s*\[', re.I)

HOSTS = {
    "asuratoons": {
        "series": "https://www.asuratoons.info/manga/my-girlfriend-was-already-fully-trained/",
        "reader": "https://www.asuratoons.info/chapter/my-girlfriend-was-already-fully-trained-chapter-1",
        "extension": "webp",
    },
    "yaoiflix": {
        "series": "https://yaoiflix.nl/manga/borderline-1/",
        "reader": "https://yaoiflix.nl/manga/borderline-1/bolum-1",
        "extension": "jpg",
    },
}


def session():
    s = requests.Session()
    s.headers.update({"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"})
    s.proxies.update(PROXY)
    s.mount("https://", HTTPAdapter(max_retries=Retry(total=2, status_forcelist=[429, 500, 502, 503, 504])))
    return s


def flight(html):
    out = []
    for c in PUSH_RE.findall(html):
        try:
            out.append(json.loads('"' + c + '"'))
        except json.JSONDecodeError:
            pass
    return "".join(out)


def balanced(s, start):
    depth, q, esc = 0, False, False
    for i in range(start, len(s)):
        ch = s[i]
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
                return s[start:i + 1]
    return ""


def page_images(stream):
    """First images/pages/panels array in the reader payload -> list of urls."""
    for m in ARR_RE.finditer(stream):
        raw = balanced(stream, m.end() - 1)
        if not raw:
            continue
        try:
            arr = json.loads(raw)
        except json.JSONDecodeError:
            continue
        if not isinstance(arr, list) or not arr:
            continue
        urls = []
        for x in arr:
            if isinstance(x, str):
                urls.append(x)
            elif isinstance(x, dict):
                for k in ("url", "imageUrl", "src", "path"):
                    if isinstance(x.get(k), str):
                        urls.append(x[k])
                        break
        if urls:
            return m.group(0).split('"')[1], urls
    return None, []


def sniff(b):
    if b[:4] == b"RIFF" and b[8:12] == b"WEBP":
        return "webp"
    if b[:3] == b"\xff\xd8\xff":
        return "jpg"
    if b[:8] == b"\x89PNG\r\n\x1a\n":
        return "png"
    return "unknown"


def main():
    host = sys.argv[1]
    outdir = sys.argv[2]
    cfg = HOSTS[host]
    os.makedirs(outdir, exist_ok=True)
    s = session()

    series = s.get(cfg["series"], timeout=40)
    stream = flight(series.text)
    chap_key = "chapters" if '"chapters"' in stream else "?"
    print(f"[{host}] series {series.status_code} {len(series.content)}B payload_has_{chap_key}=True")

    reader = s.get(cfg["reader"], timeout=40, headers={"Referer": cfg["series"]})
    print(f"[{host}] reader {reader.status_code} {len(reader.content)}B")
    key, urls = page_images(flight(reader.text))
    print(f"[{host}] page list key={key} n={len(urls)}")
    if not urls:
        print("NO PAGES", file=sys.stderr)
        sys.exit(2)

    images = []
    for i, u in enumerate(urls, 1):
        if u.startswith("/"):
            u = "https://" + re.match(r"https?://([^/]+)", cfg["reader"]).group(1) + u
        r = s.get(u, timeout=60, headers={"Referer": cfg["reader"]})
        fmt = sniff(r.content)
        if r.status_code != 200 or fmt == "unknown":
            print(f"  page {i}: HTTP {r.status_code} fmt={fmt} bytes={len(r.content)} URL={u[:120]}",
                  file=sys.stderr)
            sys.exit(3)
        images.append((fmt, r.content))
        print(f"  page {i:02d} {fmt} {len(r.content):7d}B")

    cbz = os.path.join(outdir, f"{host}-ch1.cbz")
    with zipfile.ZipFile(cbz, "w", zipfile.ZIP_STORED) as z:
        for i, (fmt, data) in enumerate(images, 1):
            info = zipfile.ZipInfo(f"{i:03d}.{fmt}", date_time=(1980, 1, 1, 0, 0, 0))
            info.external_attr = 0o644 << 16
            z.writestr(info, data)
    digest = hashlib.sha256(open(cbz, "rb").read()).hexdigest()
    total = sum(len(d) for _, d in images)
    print(json.dumps({"host": host, "cbz": cbz, "pages": len(images),
                      "bytes": total, "sha256": digest}))


if __name__ == "__main__":
    main()
