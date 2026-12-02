#!/usr/bin/env python3
"""Second-chance series discovery for home pages that expose no series link.

WordPress/Madara sites almost always publish a sitemap even when the home page is
JS-rendered or lists chapters rather than series. This tries the usual sitemap
entry points and takes the first URL that matches a known series shape.

Usage: sitemap_series.py --in preflight.csv --out preflight-fixed.csv [--proxy P] [--workers 6]
Only domains with code 200 and no series_url are retried; everything else is
copied through unchanged.
"""
from __future__ import annotations

import argparse
import csv
import re
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from sweep import SERIES_PATTERNS, NOT_SERIES, fetch  # noqa: E402

SITEMAP_CANDIDATES = [
    "/sitemap_index.xml",
    "/wp-sitemap.xml",
    "/sitemap.xml",
    "/manga-sitemap.xml",
    "/series-sitemap.xml",
    "/comic-sitemap.xml",
]


def series_from_xml(xml: str, origin: str) -> str | None:
    locs = re.findall(r"<loc>\s*([^<\s]+)\s*</loc>", xml)
    # A sitemap index only points at more sitemaps: follow one level that looks
    # like it holds manga/series URLs.
    nested = [l for l in locs if l.endswith(".xml")]
    return _match(locs, origin), nested


def _match(urls, origin):
    for prefix, slug_rx in SERIES_PATTERNS:
        rx = re.compile(re.escape(prefix) + "(" + slug_rx + ")")
        for u in urls:
            path = re.sub(r"^https?://[^/]+", "", u)
            if not path.startswith(prefix):
                continue
            m = rx.search(path)
            if not m:
                continue
            slug = m.group(1).lower()
            if slug in NOT_SERIES or slug.isdigit():
                continue
            return origin + prefix + m.group(1) + "/"
    return None


def retry(domain: str, proxy: str | None) -> tuple[str, str, str]:
    origin = f"https://{domain}"
    tried = []
    for sm in SITEMAP_CANDIDATES:
        code, final, body = fetch(origin + sm, proxy)
        tried.append(f"{sm}:{code}")
        if code != 200 or "<loc>" not in body:
            continue
        hit, nested = _match_xml(body, origin)
        if hit:
            return hit, f"sitemap {sm}", ";".join(tried)
        # one level into a sitemap index
        for n in nested[:6]:
            if not re.search(r"(manga|series|comic|manhua|post)", n):
                continue
            c2, _, b2 = fetch(n, proxy)
            if c2 != 200:
                continue
            hit, _ = _match_xml(b2, origin)
            if hit:
                return hit, f"sitemap {sm} -> {n.rsplit('/', 1)[-1]}", ";".join(tried)
    return "", "", ";".join(tried)


def _match_xml(xml: str, origin: str):
    locs = re.findall(r"<loc>\s*([^<\s]+)\s*</loc>", xml)
    nested = [l for l in locs if l.endswith(".xml")]
    return _match(locs, origin), nested


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--in", dest="inp", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default="")
    ap.add_argument("--workers", type=int, default=6)
    args = ap.parse_args()

    rows = list(csv.DictReader(open(args.inp, encoding="utf-8", newline="")))
    todo = [r["domain"] for r in rows if r["code"] == "200" and not r["series_url"]]
    print(f"retrying {len(todo)} unresolved home pages", file=sys.stderr)

    fixed = {}
    def work(d):
        s, how, tried = retry(d, args.proxy or None)
        print(f"{'HIT ' if s else 'miss'} {d:32s} {s or tried}", file=sys.stderr, flush=True)
        return d, s, how

    with ThreadPoolExecutor(max_workers=args.workers) as ex:
        for d, s, how in ex.map(work, todo):
            if s:
                fixed[d] = (s, how)

    for r in rows:
        if r["domain"] in fixed:
            r["series_url"], r["note"] = fixed[r["domain"]]
    with open(args.out, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=["domain", "code", "final_url", "host_match", "series_url", "note"])
        w.writeheader()
        w.writerows(rows)
    print(f"recovered {len(fixed)} series links", file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
