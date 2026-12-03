import json
import sys
import urllib.request

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def get(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    opener = urllib.request.build_opener(
        urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with opener.open(req, timeout=40) as r:
        return r.status, r.headers.get("Content-Type"), r.read()


def main():
    mode = sys.argv[1]
    if mode == "json":
        for url in sys.argv[2:]:
            try:
                st, ct, body = get(url)
            except Exception as e:  # noqa: BLE001
                print("ERR", url, e)
                continue
            print("==", st, ct, len(body), url)
            try:
                data = json.loads(body)
            except Exception as e:  # noqa: BLE001
                print("  not json:", body[:200], e)
                continue
            rp = data.get("readableProduct", data)
            for k in ("id", "number", "nextReadableProductUri",
                      "previousReadableProductUri", "isPublic", "hasPurchased",
                      "title", "subTitle"):
                if k in rp:
                    print("  ", k, "=", rp[k])
            series = rp.get("series") or {}
            for k in ("id", "title", "episodeCount"):
                if k in series:
                    print("   series." + k, "=", series[k])
            ps = (rp.get("pageStructure") or {}).get("pages") or []
            mains = [p for p in ps if p.get("type") == "main"]
            print("   pages total/main:", len(ps), len(mains))
            print("   first src:", (mains[0]["src"] if mains else None))
            print("   keys:", sorted(rp.keys()))
    else:
        print("unknown mode")


if __name__ == "__main__":
    main()
