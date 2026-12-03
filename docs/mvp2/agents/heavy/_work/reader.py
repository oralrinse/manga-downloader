import re
import sys

path = sys.argv[1]
h = open(path, encoding="utf-8", errors="replace").read()
print("len", len(h))
print("title", re.findall(r"<title>(.*?)</title>", h)[:1])
i = h.find('id="readerImages"')
print("readerImages at", i)
seg = h[i:i + 3000] if i >= 0 else ""
print(repr(seg[:1500]))
srcs = re.findall(r'<img[^>]*data-src="([^"]+)"[^>]*>', h)
print("imgs", len(srcs))
for s in srcs[:6]:
    print(" ", s)
print("no-image count", h.count("no-image"))
print("404 markers", h.count("Bulunamad"))
