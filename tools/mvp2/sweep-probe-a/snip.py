#!/usr/bin/env python3
"""Print the exact DOM around a chapter link (series page) and a chapter image."""
import re
import sys
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
PROXY = "http://127.0.0.1:10808"


def get(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with op.open(req, timeout=25) as r:
        return r.geturl(), r.read(900_000).decode("utf-8", "replace")


def show(series, anchor_re, chap_url):
    final, body = get(series)
    m = re.search(anchor_re, body)
    print("SERIES", series, "->", final)
    if m:
        a = m.start()
        print("ANCHOR SNIP:", re.sub(r"\s+", " ", body[max(0, a - 250):a + 350])[:600])
    else:
        print("NO ANCHOR MATCH", anchor_re)
    try:
        ch, cb = get(chap_url)
        print("CHAPTER", ch)
        imgs = [i for i in re.findall(r"<img\b[^>]*>", cb, re.I)
                if not re.search(r"(logo|icon|avatar|placeholder|/ads?/|feed)", i, re.I)]
        print("REAL IMGS", len(imgs))
        for tag in imgs[:3]:
            print("  ", re.sub(r"\s+", " ", tag)[:280])
    except Exception as exc:  # noqa: BLE001
        print("CHAPTER ERR", exc)


show("https://w85.thetowerofgod.com/",
     r'href="[^"]*/manga/tower-of-god-chapter-6\d\d/?"',
     "https://w85.thetowerofgod.com/manga/tower-of-god-chapter-650/")
show("https://ragnarscans2.com/manga/yuce-savas-dunyasi-tek-basina-uc-bin-imparatoru-silip-supurmek/",
     r'href="[^"]*(bolum|chapter)[^"]*"',
     "https://ragnarscans2.com/manga/yuce-savas-dunyasi-tek-basina-uc-bin-imparatoru-silip-supurmek/bolum-1/")
