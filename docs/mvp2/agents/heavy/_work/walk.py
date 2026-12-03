import json
import sys
import time
import urllib.request

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def get(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    opener = urllib.request.build_opener(
        urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with opener.open(req, timeout=40) as r:
        return r.read()


def fetch(url):
    return json.loads(get(url))["readableProduct"]


def main():
    start = sys.argv[1]
    limit = int(sys.argv[2]) if len(sys.argv) > 2 else 30
    rp = fetch(start)
    # walk back first
    back = 0
    cur = rp
    while cur.get("prevReadableProductUri") and back < limit:
        cur = fetch(cur["prevReadableProductUri"] + ".json")
        back += 1
    first = cur
    print("walked back", back, "to number", first.get("number"), first.get("id"))
    # walk forward from first
    n = 0
    cur = first
    while True:
        print("  ep", cur.get("number"), cur.get("id"),
              "public", cur.get("isPublic"), "purchased", cur.get("hasPurchased"),
              "pages", len((cur.get("pageStructure") or {}).get("pages") or []))
        nxt = cur.get("nextReadableProductUri")
        if not nxt or n >= limit:
            break
        cur = fetch(nxt + ".json")
        n += 1
    print("forward count", n + 1)


if __name__ == "__main__":
    t = time.time()
    main()
    print("elapsed %.1fs" % (time.time() - t))
