import subprocess

UA = (
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
    "(KHTML, like Gecko) Chrome/126.0 Safari/537.36"
)
PROXY = "http://127.0.0.1:10808"


def get(url: str) -> str:
    out = subprocess.run(
        ["curl", "-sS", "-x", PROXY, "--compressed", "-A", UA, "-L",
         "--max-time", "60", url],
        capture_output=True,
    )
    return (out.stdout or b"").decode("utf-8", "replace")


def show(url: str) -> None:
    h = get(url)
    print(f"{url} -> {len(h)} bytes")
    for token in ("id=\"nextPage\"", "nextPage", "img.lazy", "data-original",
                  "onerror", "pageselector", "chapterImages"):
        print(f"   {token!r}: {h.count(token)}")
    import re
    m = re.search(r"<a[^>]*id=\"nextPage\"[^>]*>", h)
    print("   nextPage tag:", m.group(0) if m else None)
    imgs = re.findall(r"<img[^>]*data-original=\"([^\"]+)\"", h)[:3]
    print("   first images:", imgs)


for u in (
    "https://hxy4.com/chapter/1653628",
    "https://hxy4.com/manhua/125930",
):
    show(u)
