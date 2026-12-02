"""Compare two discovery runs over the same host list.

Used to judge whether widening detailPathRe actually finds more real series pages
instead of only more candidates: the only number that matters is hosts with at
least one candidate, and the shapes those candidates have.
"""

import json
import sys
from collections import Counter


def load(path):
    hosts = {}
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                d = json.loads(line)
            except json.JSONDecodeError:
                continue
            url = d.get("url") or d.get("host") or ""
            cands = d.get("candidates") or d.get("series") or []
            urls = []
            for c in cands:
                if isinstance(c, dict):
                    u = c.get("url") or c.get("series_url") or ""
                else:
                    u = str(c)
                if u:
                    urls.append(u)
            hosts[url] = urls
    return hosts


def shape(url):
    from urllib.parse import urlparse

    segs = [p for p in urlparse(url).path.split("/") if p]
    if not segs:
        return "(root)"
    return segs[0]


def main():
    if len(sys.argv) < 3:
        print("usage: disc_compare.py <old.jsonl> <new.jsonl>")
        return 2
    old, new = load(sys.argv[1]), load(sys.argv[2])
    for name, data in (("old", old), ("new", new)):
        withc = [h for h, u in data.items() if u]
        print(f"{name}: hosts={len(data)} with_candidates={len(withc)} candidates={sum(len(u) for u in data.values())}")
    only_new = sorted(h for h, u in new.items() if u and not old.get(h))
    lost = sorted(h for h, u in old.items() if u and not new.get(h))
    print(f"hosts only the new run found: {len(only_new)}")
    shapes = Counter(shape(new[h][0]) for h in only_new)
    print("first-segment shapes of those:", dict(shapes.most_common(10)))
    for h in only_new[:15]:
        print("  +", h, "->", new[h][0])
    print(f"hosts the new run lost: {len(lost)}")
    for h in lost[:10]:
        print("  -", h, "->", old[h][0])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
