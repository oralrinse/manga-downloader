import json
import sys
import urllib.request

PROXY = "http://127.0.0.1:10808"
opener = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
opener.addheaders = [("User-Agent", "Mozilla/5.0")]

for u in sys.argv[1:]:
    try:
        r = opener.open(u, timeout=30)
        body = r.read()
        print(u, "->", r.status, r.headers.get("content-type"), len(body))
        print(body[:300])
    except Exception as e:
        print(u, "-> ERR", e)
    print()
