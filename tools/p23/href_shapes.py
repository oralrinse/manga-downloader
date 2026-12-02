"""Dump the dominant href path shapes on a set of home pages, to extend discovery.

Keeps only the first two path segments so repeated route families collapse.
"""
import re
import sys
from collections import Counter
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from sweep import fetch  # noqa: E402


def shapes(html: str) -> Counter:
    c = Counter()
    for h in re.findall(r'''href=["']([^"'#]{2,300})["']''', html):
        path = re.sub(r"^https?://[^/]+", "", h.strip())
        if not path.startswith("/") or path.startswith("//"):
            continue
        parts = [p for p in path.split("/") if p]
        if not parts:
            continue
        key = "/" + parts[0] + "/"
        if len(parts) >= 2 and re.match(r"^[a-z]{2,3}$", parts[0]):
            key += parts[1] + "/"
        c[key] += 1
    return c


def main():
    domains = sys.argv[2:]
    proxy = sys.argv[1] if len(sys.argv) > 1 else None
    for d in domains:
        code, final, body = fetch(f"https://{d}/", proxy)
        print(f"\n=== {d} http={code} final={final} bytes={len(body)}")
        for k, n in shapes(body).most_common(8):
            print(f"   {n:4d} {k}")


if __name__ == "__main__":
    main()
