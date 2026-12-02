#!/usr/bin/env python3
"""Merge the ad-hoc L8 regression ledgers into the repo's raw evidence file.

Usage: mk_regression.py --out docs/site-integration/raw/regression-p23-20261203.jsonl \
                        /tmp/p23/regress-1.jsonl /tmp/p23/regress-native.jsonl ...
"""
from __future__ import annotations

import argparse
import json
import sys

CHUNK_FIELDS = ("site", "round", "git_head", "chapter", "series_url", "run1_cbz",
                "run2_cbz", "run1_sha256", "run2_sha256", "pages_run1", "pages_run2",
                "same_page_names", "differing_pages", "identical_archive",
                "verify_exit", "l8", "network", "method", "timestamp")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    ap.add_argument("ledgers", nargs="+")
    args = ap.parse_args()

    seen: dict[str, dict] = {}
    for path in args.ledgers:
        for line in open(path, encoding="utf-8", errors="replace"):
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError:
                continue
            site = rec.get("site")
            if not site:
                continue
            prev = seen.get(site)
            # keep the strongest evidence per site
            if prev is None or (bool(rec.get("l8")) and not prev.get("l8")):
                seen[site] = rec

    with open(args.out, "w", encoding="utf-8") as fh:
        for site in sorted(seen):
            rec = {"kind": "l8-rerun"}
            rec.update({k: seen[site].get(k) for k in CHUNK_FIELDS if k in seen[site]})
            fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
    print(f"wrote {args.out} ({len(seen)} sites, l8={sum(1 for r in seen.values() if r.get('l8'))})")
    return 0


if __name__ == "__main__":
    sys.exit(main())
