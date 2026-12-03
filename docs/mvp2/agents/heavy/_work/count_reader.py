import re
import sys
import urllib.request

PROXY = "http://127.0.0.1:10808"
op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
op.addheaders = [("User-Agent", "Mozilla/5.0 (X11; Linux x86_64)")]

url = sys.argv[1]
h = op.open(url, timeout=30).read().decode("utf-8", "replace")
i = h.find('id="readerImages"')
seg = h[i:i + 120000]
srcs = re.findall(r'img data-src="([^"]+)"', seg)
print("reader imgs", len(srcs))
for s in srcs:
    print(" ", s)
