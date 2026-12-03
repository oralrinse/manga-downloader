#!/usr/bin/env python3
"""Why do three readfairytail-family CDNs answer 403 while readjujutsukaisen
serves the same kind of reader fine? Try the plausible header sets (no Referer,
reader Referer, origin Referer) and a cookie-jar run that visits the chapter
page first, the way a browser would.
"""

import http.cookiejar
import sys
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
PROXY = "http://127.0.0.1:10808"

CASES = [
    ("readfairytail", "https://cdn.readfairytail.com/file/mangap/1166/10273000/1.jpg",
     "https://ww9.readfairytail.com/chapter/fairy-tail-chapter-273/", "https://ww9.readfairytail.com/"),
    ("read7deadlysins", "https://cdn.readneverland.com/file/mangap/7014/10017000/1.jpeg",
     "https://ww8.read7deadlysins.com/chapter/mayoe-nanatsu-no-taizai-gakuen-chapter-017/",
     "https://ww8.read7deadlysins.com/"),
    ("readkingdom", "https://cdn.readkingdom.com/file/mangap/2026/24/9992/10064000/"
     "019eac4b-e6e5-7aed-87f8-d14b7e784b94/1.png",
     "https://ww6.readkingdom.com/chapter/kingdom-official-japanese-version-chapter-64/",
     "https://ww6.readkingdom.com/"),
    ("readjujutsukaisen(control)", "https://cdn.readjujutsukaisen.com/file/AnimeRleases/jjk_C_129.1_1.jpg",
     "https://ww6.readjujutsukaisen.com/chapter/jujutsu-kaisen-colored-chapter-129.5/",
     "https://ww6.readjujutsukaisen.com/"),
]


def opener(jar=None):
    handlers = [urllib.request.ProxyHandler({"http": PROXY, "https": PROXY})]
    if jar is not None:
        handlers.append(urllib.request.HTTPCookieProcessor(jar))
    return urllib.request.build_opener(*handlers)


def get(op, url, referer=None, accept="image/avif,image/webp,image/apng,*/*;q=0.8"):
    h = {"User-Agent": UA, "Accept": accept}
    if referer:
        h["Referer"] = referer
    try:
        with op.open(urllib.request.Request(url, headers=h), timeout=30) as r:
            body = r.read()
            return r.status, r.headers.get("Content-Type", ""), len(body), body[:64]
    except urllib.error.HTTPError as e:
        return e.code, e.headers.get("Content-Type", ""), 0, e.read()[:120]
    except Exception as e:  # noqa: BLE001
        return "ERR", type(e).__name__, 0, str(e)[:120].encode()


for label, img, reader, origin in CASES:
    print(f"\n### {label} {img}")
    op = opener()
    for name, ref in (("none", None), ("reader", reader), ("origin", origin)):
        st, ct, n, head = get(op, img, referer=ref)
        print(f"  referer={name:7s} -> {st} {ct} {n}B {head[:40]!r}")
    # cookie-jar run: visit chapter page then image, keep cookies
    jar = http.cookiejar.CookieJar()
    cop = opener(jar)
    st, ct, n, _ = get(cop, reader, accept="text/html,*/*;q=0.8")
    print(f"  chapter visit -> {st} {ct} {n}B cookies={[c.name for c in jar]}")
    st, ct, n, head = get(cop, img, referer=reader)
    print(f"  image w/ jar  -> {st} {ct} {n}B {head[:40]!r}")
