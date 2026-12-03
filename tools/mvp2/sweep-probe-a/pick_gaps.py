#!/usr/bin/env python3
"""Pull candidate gap sites: results status + series page anchors + chapter page real images."""
import json
import re
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
PROXY = "http://127.0.0.1:10808"
ROOT = "docs/mvp2/agents/sweep-probe-a"


def get(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with op.open(req, timeout=25) as r:
        return r.status, r.geturl(), r.read(900_000).decode("utf-8", "replace")


def analyse(url):
    try:
        st, final, body = get(url)
    except Exception as exc:  # noqa: BLE001
        return f"ERR {type(exc).__name__}: {exc}"
    anchors = re.findall(r'<a\b[^>]*href="([^"]+)"', body, re.I)
    chap = [a for a in anchors if re.search(r"(chapter|bolum|b\xf6l\xfcm|/read/|/oku/|capitulo|episode|/manga/)", a, re.I)]
    imgs = re.findall(r'<img\b[^>]*>', body, re.I)
    real = [i for i in imgs if not re.search(r"(logo|icon|avatar|placeholder|spinner|loading|/ads?/)", i, re.I)]
    return f"{st} {final} anchors={len(anchors)} chapish={len(chap)} imgs={len(imgs)} realish={len(real)}"

print("### results statuses (all 90)")
for line in open(f"{ROOT}/results.jsonl"):
    r = json.loads(line)
    print(f"{r['domain']:32s} {r['status']:14s} exit={r.get('exit_code')} pages={r.get('pages')} v={r.get('verify_exit')} l8={r.get('l8')} url={r.get('series_url')}")

print("\n### extra fetches")
for u in ["https://w85.thetowerofgod.com/",
          "https://w14.maid-sama.com/",
          "https://hentailek.com/manga/eolgulcheonjaega-chukgureul-jalham/chapter-1",
          "https://korelimanga.com/manga/kan-bagiyla-borclu/bolum-1/",
          "https://kitsunedawn.com/read/90783bf4-712c-4b85-892b-1aae3de780b1"]:
    print(u, "->", analyse(u))
