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
        return r.status, r.read()


def main():
    url = sys.argv[1]
    st, body = get(url)
    data = json.loads(body)
    rp = data["readableProduct"]
    print("toc type:", type(rp.get("toc")))
    print(json.dumps(rp.get("toc"), ensure_ascii=False, indent=1)[:4000])
    print("permalink:", rp.get("permalink"))
    print("typeName:", rp.get("typeName"))
    print("publishedAt:", rp.get("publishedAt"))


if __name__ == "__main__":
    main()
