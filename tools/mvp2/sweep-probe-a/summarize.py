#!/usr/bin/env python3
"""Summarise probe.jsonl: counts by kind/marker/status and a ranked candidate list."""
import argparse
import json
from collections import Counter


def load(path):
    recs = []
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                recs.append(json.loads(line))
            except json.JSONDecodeError:
                pass
    return recs


def rank(rec):
    """Higher is better. Mirrors STEP 2 of the sweep brief."""
    m = set(rec.get("markers") or [])
    sc = 0
    if rec.get("site_kind") in ("parked", "blog", "redirect-other", "error"):
        return -100
    if "cloudflare" in m and rec.get("series_count", 0) == 0 and rec.get("chapter_links", 0) == 0:
        return -50
    wp = ("wp_manga" in m) or ("madara_theme" in m)
    if wp and rec.get("series_count", 0) >= 1:
        sc += 100
    if "mangastream" in m and rec.get("chapter_links", 0) >= 3:
        sc += 60
    if rec.get("series_count", 0) >= 2:
        sc += 40
    if rec.get("series_count", 0) >= 1:
        sc += 20
    if "mangathemesia" in m:
        sc += 25
    if "foolslide" in m:
        sc += 15
    if rec.get("chapter_links", 0) >= 10:
        sc += 10
    if rec.get("home_status") == 200:
        sc += 5
    return sc


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("path")
    ap.add_argument("--top", type=int, default=120)
    args = ap.parse_args()
    recs = load(args.path)
    print(f"records: {len(recs)}")
    print(f"home_status: {Counter(r.get('home_status') for r in recs).most_common()}")
    print(f"site_kind: {Counter(r.get('site_kind') for r in recs).most_common()}")
    mc = Counter()
    for r in recs:
        for m in r.get("markers") or []:
            mc[m] += 1
    print(f"markers: {mc.most_common()}")
    scored = sorted(((rank(r), r) for r in recs), key=lambda t: -t[0])
    print("--- top ---")
    shown = 0
    for sc, r in scored:
        if sc <= 0 or shown >= args.top:
            break
        shown += 1
        print(f"{sc:4d} {r['domain']:32s} {r.get('home_status')} "
              f"-> {r.get('final_host'):24s} kind={r.get('site_kind'):9s} "
              f"ser={r.get('series_pattern')}/{r.get('series_count')} "
              f"ch={r.get('chapter_pattern')}/{r.get('chapter_links')} "
              f"m={','.join(r.get('markers') or [])} | {r.get('title','')[:50]}")


if __name__ == "__main__":
    main()
