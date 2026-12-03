#!/usr/bin/env python3
"""Second-wave candidate extraction for JS/SPA homepages.

The homepage probe only recognises /manga/, /webtoon/, /series/... shapes.
Many ranked hits are SPA/JS sites whose series links use /title/, /read/,
/manhua/... . This script re-fetches those homepages, extracts a plausible
series URL, confirms the target page actually lists chapters, and writes
candidates2.csv in the same shape as candidates.csv.

Usage:
  python3 tools/mvp2/sweep-probe-b/extend_b.py \
      --probe docs/mvp2/agents/sweep-probe-b/probe.jsonl \
      --out docs/mvp2/agents/sweep-probe-b/candidates2.csv \
      --limit 40
"""

import argparse
import csv
import json
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
PROXY = "http://127.0.0.1:10808"
CHAP = re.compile(r"(chapter|chap[-_]?\d|ch[-_]?\d|/c/\d)", re.I)
BAD_SEG = {"chapter", "chapters", "ch", "read-chapter", "view", "login",
           "register", "signup", "search", "genre", "genres", "category",
           "categories", "list", "latest", "popular", "news", "about",
           "contact", "privacy", "terms", "user", "profile", "cart", "shop",
           "store", "tag", "tags", "author", "authors", "random"}
GOOD_SEG = {"title": 10, "series": 9, "manga": 8, "manhua": 7, "manhwa": 7,
            "comic": 6, "comics": 6, "book": 5, "webtoon": 5, "toon": 4,
            "read": 3}


def fetch(url, timeout=15):
    req = urllib.request.Request(url, headers={
        "User-Agent": UA, "Accept": "text/html,application/xhtml+xml",
        "Accept-Language": "en-US,en;q=0.9,zh-CN;q=0.8"})
    opener = urllib.request.build_opener(
        urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with opener.open(req, timeout=timeout) as resp:
        return resp.geturl(), resp.read(700_000).decode("utf-8", "replace")


def chapter_count(body):
    seen = set()
    for h in re.findall(r'href="([^"]+)"', body):
        if CHAP.search(h):
            seen.add(h)
    return len(seen)


def pick_series(final, body):
    best = None
    for href in re.findall(r'href="([^"]+)"', body):
        if href.startswith(("mailto:", "javascript:", "#")):
            continue
        u = urllib.parse.urljoin(final, href)
        parts = urllib.parse.urlsplit(u)
        segs = [s for s in parts.path.split("/") if s]
        if len(segs) < 2 or len(segs) > 4:
            continue
        if any(s.lower() in BAD_SEG for s in segs):
            continue
        if re.search(r"\.(jpe?g|png|gif|webp|css|js|svg|ico)$", parts.path, re.I):
            continue
        # find a good segment, prefer the earliest strong one
        score = 0
        for i, s in enumerate(segs):
            if s.lower() in GOOD_SEG:
                score = max(score, GOOD_SEG[s.lower()] - i)
        if score <= 0:
            continue
        key = (score, -len(segs))
        if best is None or key > best[0]:
            best = (key, u)
    return best[1] if best else ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--probe", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--limit", type=int, default=40)
    args = ap.parse_args()

    rows = [json.loads(line) for line in open(args.probe, encoding="utf-8")]
    pool = [r for r in rows if r["home_status"] == 200 and not r["series_count"]
            and set(r["markers"]) & {"next", "astro", "svelte", "nuxt"}
            and "cloudflare" not in r["markers"] and r["bytes"] > 10000]
    pool.sort(key=lambda r: -r["bytes"])
    print(f"pool={len(pool)}", file=sys.stderr)

    out = []
    for r in pool:
        if len(out) >= args.limit:
            break
        url = f"https://{r['domain']}/"
        try:
            final, body = fetch(url)
        except Exception as exc:  # noqa: BLE001 - recorded
            print(f"  {r['domain']}: fetch {type(exc).__name__}", file=sys.stderr)
            continue
        series = pick_series(final, body)
        if not series:
            print(f"  {r['domain']}: no series candidate", file=sys.stderr)
            continue
        try:
            sfinal, sbody = fetch(series)
        except Exception as exc:  # noqa: BLE001
            print(f"  {r['domain']}: series fetch {type(exc).__name__}", file=sys.stderr)
            continue
        n = chapter_count(sbody)
        if n < 1:
            print(f"  {r['domain']}: {series} has no chapter links", file=sys.stderr)
            continue
        out.append({
            "rank": 1000 + len(out), "domain": r["domain"],
            "final_host": urllib.parse.urlsplit(final).netloc.lower(),
            "home_status": 200,
            "markers": "|".join(r["markers"]),
            "series_pattern": "extracted",
            "series_count": n,
            "series_url": sfinal if sfinal else series,
            "title": r["title"],
            "score": 300,
            "reason": "E_js-extracted",
        })
        print(f"  + {r['domain']} -> {series} ({n} chapter links)", file=sys.stderr)

    with open(args.out, "w", encoding="utf-8", newline="") as fh:
        w = csv.DictWriter(fh, fieldnames=list(out[0].keys()) if out else
                           ["rank", "domain", "series_url"])
        w.writeheader()
        w.writerows(out)
    print(f"wrote {len(out)} candidates to {args.out}", file=sys.stderr)


if __name__ == "__main__":
    main()
