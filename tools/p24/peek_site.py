import re
import subprocess
import sys

UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
PROXY = "http://127.0.0.1:10808"


def fetch(url: str) -> str:
    out = subprocess.run(
        ["curl", "-sS", "-x", PROXY, "--compressed", "-A", UA, "--max-time", "60", url],
        capture_output=True,
    )
    return (out.stdout or b"").decode("utf-8", "replace")


def main() -> int:
    series = sys.argv[1]
    s = fetch(series)
    print(f"series bytes={len(s)}")
    for marker in ("ts_reader", "reading-content", "chapter-item", "wp-manga-chapter", "data-src"):
        print(f"  {marker}: {s.count(marker)}")
    chapters = re.findall(r'href="([^"]*(?:chapter|capitulo|capítulo)[^"]*)"', s, re.I)[:5]
    print("  chapter hrefs:", chapters)
    if not chapters:
        return 0
    ch = chapters[0]
    if ch.startswith("/"):
        from urllib.parse import urlparse

        u = urlparse(series)
        ch = f"{u.scheme}://{u.netloc}{ch}"
    c = fetch(ch)
    print(f"chapter {ch} bytes={len(c)}")
    for marker in ("ts_reader", "reading-content", "readerarea", "data-src", "data-original", "cdn", "lazy"):
        print(f"  {marker}: {c.count(marker)}")
    imgs = re.findall(r"<img[^>]+>", c, re.I)
    print(f"  img tags: {len(imgs)}")
    for tag in imgs[:6]:
        print("   ", tag[:220].replace("\n", " "))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
