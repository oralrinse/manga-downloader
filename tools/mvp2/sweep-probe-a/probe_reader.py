#!/usr/bin/env python3
"""Look for real page images / readers on chapter pages of remaining candidates."""
import re
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
PROXY = "http://127.0.0.1:10808"

SITES = [
    ("zazamanga", "https://www.zazamanga.com/manga/confessional-sex"),
    ("hentaireader", "https://hentaireader.org/read/57011"),
    ("shirodoujin", "https://shirodoujin.com/series/taming-a-female-bully/"),
    ("manhuascans", "https://manhuascans.org/manga/timid-palette"),
    ("kitsunedawn", "https://kitsunedawn.com/read/90783bf4-712c-4b85-892b-1aae3de780b1"),
]


def get(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with op.open(req, timeout=25) as r:
        return r.geturl(), r.read(1_200_000).decode("utf-8", "replace")


for name, url in SITES:
    print("====", name, url)
    try:
        final, body = get(url)
    except Exception as exc:  # noqa: BLE001
        print("ERR", exc)
        continue
    print("final", final, "bytes", len(body))
    for kw in ("ts_reader", "readerarea", "reading-content", "page-break", "chapter-images",
               "data-src=", "iframe", "wp-manga-chapter", "eplister"):
        print(f"   {kw}: {body.count(kw)}")
    imgs = re.findall(r"<img\b[^>]*>", body, re.I)
    pageish = [i for i in imgs if re.search(r"(data-src|data-lazy-src|srcset)?=\"[^\"]*\.(jpe?g|png|webp|avif)", i, re.I)
               and not re.search(r"(cover|thumb|logo|avatar|banner|icon)", i, re.I)]
    print("   imgs", len(imgs), "pageish", len(pageish))
    if pageish:
        print("   FIRST:", re.sub(r"\s+", " ", pageish[0])[:260])
