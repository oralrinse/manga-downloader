#!/usr/bin/env python3
"""Dump __NEXT_DATA__ pageProps for the four pages-router hosts (no JS)."""
import gzip
import json
import os
import re
import sys

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))
HOSTS = ["hyakuro.net", "keikomik.net", "kairatoon.net", "to-corona-ex.com"]
CHAP_KEY = re.compile(r"chapter|episode|bolum|capitulo|issue|panel|page", re.I)


def extract(html):
    m = re.search(r'<script id="__NEXT_DATA__" type="application/json">(.*?)</script>', html, re.S)
    if not m:
        return None
    try:
        return json.loads(m.group(1))
    except json.JSONDecodeError:
        return None


def walk(node, path="$", depth=0, out=None):
    if out is None:
        out = []
    if depth > 30:
        return out
    if isinstance(node, dict):
        for k, v in node.items():
            p = f"{path}.{k}"
            if isinstance(v, list) and v:
                if CHAP_KEY.search(k) and all(isinstance(x, (dict, str, int)) for x in v):
                    out.append((p, k, len(v), v[:2]))
            walk(v, p, depth + 1, out)
    elif isinstance(node, list):
        for i, v in enumerate(node[:80]):
            walk(v, f"{path}[{i}]", depth + 1, out)
    return out


def main():
    for host in HOSTS:
        p = os.path.join(HERE, "pages", host + ".html.gz")
        html = gzip.open(p, "rb").read().decode("utf-8", "replace")
        nd = extract(html)
        print(f"\n=== {host}  next_data={'yes' if nd else 'no'}")
        if not nd:
            continue
        print("  page:", nd.get("page"), "buildId:", nd.get("buildId"))
        pp = (nd.get("props") or {}).get("pageProps", {})
        print("  pageProps keys:", sorted(pp.keys()))
        hits = walk(nd)
        if not hits:
            print("  (no chapter-ish arrays)")
        for path, key, n, sample in hits[:8]:
            s = json.dumps(sample, ensure_ascii=False)[:260]
            print(f"  {path}  key={key} n={n}\n      {s}")


if __name__ == "__main__":
    main()
