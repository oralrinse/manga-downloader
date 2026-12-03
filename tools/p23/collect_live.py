#!/usr/bin/env python3
"""Collect every LIVE record from the p23 ledgers and derive the L8 work queue.

Usage:
  collect_live.py <ledger-dir> [--l8-jobs OUT] [--summary OUT] [--round ROUND]
"""
import argparse
import glob
import json
import os
import sys

ADULT_WORDS = ("porn", "hentai", "sex", "adult", "18+", "xxx", "nsfw",
               "doujin", "lewd", "smut", "milf", "hentaideck", "cabaret")


def is_adult(site):
    s = (site or "").lower()
    return any(w in s for w in ADULT_WORDS)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("ledger_dir")
    ap.add_argument("--l8-jobs", default="")
    ap.add_argument("--summary", default="")
    args = ap.parse_args()

    live = {}
    l8 = {}
    for path in sorted(glob.glob(os.path.join(args.ledger_dir, "*.jsonl"))):
        if os.path.basename(path).startswith("regress"):
            for line in open(path, encoding="utf-8"):
                line = line.strip()
                if not line:
                    continue
                try:
                    r = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if r.get("l8"):
                    l8[r.get("site")] = r
            continue
        for line in open(path, encoding="utf-8"):
            line = line.strip()
            if not line:
                continue
            try:
                r = json.loads(line)
            except json.JSONDecodeError:
                continue
            if r.get("status") != "LIVE":
                continue
            site = r.get("site")
            prev = live.get(site)
            if prev is None or (r.get("pages_downloaded") or 0) > (prev.get("pages_downloaded") or 0):
                live[site] = r

    rows = []
    for site, r in sorted(live.items()):
        rows.append({
            "site": site,
            "adult": is_adult(site),
            "adapter": r.get("adapter"),
            "series_url": r.get("series_url"),
            "chapter": r.get("chapter"),
            "pages": r.get("pages_downloaded"),
            "bytes": r.get("cbz_bytes"),
            "sha256": r.get("cbz_sha256"),
            "verify_exit": r.get("verify_exit"),
            "network": r.get("network"),
            "ledger": os.path.basename(r.get("_ledger", "")) or None,
            "l8": site in l8,
        })

    print(f"live sites: {len(rows)}  (adult {sum(1 for r in rows if r['adult'])})  "
          f"l8 done: {sum(1 for r in rows if r['l8'])}")
    for r in rows:
        flag = "L8" if r["l8"] else "  "
        adult = "ADULT" if r["adult"] else ""
        print(f"  {flag} {r['site']:32} {str(r['adapter']):12} p={r['pages']} {adult}")

    if args.summary:
        with open(args.summary, "w", encoding="utf-8") as fh:
            for r in rows:
                fh.write(json.dumps(r, ensure_ascii=False) + "\n")
        print(f"wrote {args.summary}")

    if args.l8_jobs:
        # P25.1: the L8 backlog is every download that has not been reproduced yet.
        # The adult flag is still *recorded* on each row but must not shrink the
        # backlog: adult sites are held to the same L8 bar as everything else.
        jobs = [{"site": r["site"], "series_url": r["series_url"], "chapter": r["chapter"]}
                for r in rows if not r["l8"] and r["series_url"]]
        with open(args.l8_jobs, "w", encoding="utf-8") as fh:
            json.dump(jobs, fh, ensure_ascii=False, indent=1)
        print(f"wrote {args.l8_jobs} ({len(jobs)} sites)")


if __name__ == "__main__":
    sys.exit(main())
