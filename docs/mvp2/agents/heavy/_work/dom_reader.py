from html.parser import HTMLParser
import sys
import urllib.request

PROXY = "http://127.0.0.1:10808"
op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
op.addheaders = [("User-Agent", "Mozilla/5.0 (X11; Linux x86_64)")]


class P(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.stack = []  # (tag, is_target)
        self.depth_target = None
        self.imgs = []

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag in ("img", "br", "hr", "meta", "link", "input", "source"):
            if self.depth_target is not None:
                if tag == "img":
                    self.imgs.append((a.get("data-src"), a.get("src")))
            return
        is_target = a.get("id") == "readerImages"
        self.stack.append((tag, is_target))
        if is_target and self.depth_target is None:
            self.depth_target = len(self.stack)

    def handle_endtag(self, tag):
        while self.stack:
            t, is_target = self.stack.pop()
            if t == tag:
                if is_target and self.depth_target is not None:
                    self.depth_target = None
                break


h = op.open(sys.argv[1], timeout=30).read().decode("utf-8", "replace")
p = P()
p.feed(h)
print("imgs inside #readerImages:", len(p.imgs))
for ds, src in p.imgs:
    print(" ", (ds or src or "NONE")[:100], "| data-src" if ds else "| src-only")
