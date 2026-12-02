#!/usr/bin/env python3
"""Compute the *real* remaining frontier queue after P23, with reasons.

P23 probed part of docs/p23/frontier-ok.csv and recorded the outcome in several
ledgers (sweep runs, preflight CSVs, sitemap pass, family retries). Those files
are the only honest source for "already processed": the task book says the
remaining count must not be assumed.

Every domain is placed in exactly one bucket, in this order:
  live            a verified download (LIVE status in any ledger)
  failed_download site identified or discoverable but the download failed
  no_series_link  homepage reachable, no series-shaped link found
  unreachable     preflight / sweep could not fetch the site
  unprobed        never seen by any P23 artefact  -> this is the pending queue

Usage: frontier_queue.py [--out docs/p24/frontier-pending.csv]
"""
from __future__ import annotations

import argparse
import csv
import glob
import json
import os
import sys

FRONTIER = "docs/p23/frontier-ok.csv"


def ledger_sites() -> dict[str, str]:
    """site -> bucket, from every P23 sweep/L8 ledger."""
    seen: dict[str, str] = {}
    files = sorted(glob.glob("/tmp/p23/*ledger*.jsonl")) + sorted(glob.glob("/tmp/p23-native/*.jsonl"))
    for path in files:
        try:
            with open(path, encoding="utf-8") as fh:
                for line in fh:
                    try:
                        rec = json.loads(line)
                    except json.JSONDecodeError:
                        continue
                    site = rec.get("site") or rec.get("host") or ""
                    if not site:
                        continue
                    status = (rec.get("status") or "").upper()
                    if status == "LIVE":
                        seen[site] = "live"
                    elif rec.get("l8") is True:
                        seen[site] = "live"
                    elif seen.get(site) != "live":
                        seen[site] = {
                            "FAILED": "failed_download",
                            "VERIFY_FAILED": "failed_download",
                            "ACTIVATE_FAILED": "failed_download",
                            "NO_SERIES_LINK": "no_series_link",
                            "UNREACHABLE": "unreachable",
                        }.get(status, "failed_download")
        except OSError:
            continue
    return seen


def preflight_buckets() -> dict[str, str]:
    """domain -> bucket from the P23 preflight CSVs (cheap reachability truth)."""
    out: dict[str, str] = {}
    for path in sorted(glob.glob("/tmp/p23/*preflight*.csv")):
        try:
            with open(path, encoding="utf-8") as fh:
                for row in csv.DictReader(fh):
                    dom = (row.get("domain") or "").strip()
                    if not dom:
                        continue
                    code = (row.get("code") or "").strip()
                    if code == "200":
                        out[dom] = "reachable"
                    elif code in ("", "0"):
                        out.setdefault(dom, "unreachable")
                    else:
                        out[dom] = "unreachable"
        except OSError:
            continue
    return out


def main(argv: list[str]) -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default="docs/p24/frontier-pending.csv")
    args = ap.parse_args(argv)

    rows = list(csv.DictReader(open(FRONTIER, encoding="utf-8")))
    seen = ledger_sites()
    pre = preflight_buckets()

    buckets: dict[str, list[dict]] = {}
    for row in rows:
        dom = row["primary_domain"].strip()
        if dom in seen:
            bucket = seen[dom]
        elif dom in pre and pre[dom] == "reachable":
            # Preflight only proves the homepage answered; it never looked for a
            # series link. Treating that as "no series link found" is what hid
            # 317 never-discovered domains behind a claim of exhaustive probing.
            bucket = "unprobed"
        elif dom in pre:
            bucket = "unreachable"
        else:
            bucket = "unprobed"
        buckets.setdefault(bucket, []).append(row)

    order = ["live", "failed_download", "no_series_link", "unreachable", "unprobed"]
    total = sum(len(buckets.get(b, [])) for b in order)
    print(f"frontier rows: {total}")
    for b in order:
        print(f"  {b:16s} {len(buckets.get(b, [])):5d}")

    pending = buckets.get("unprobed", [])
    os.makedirs(os.path.dirname(args.out), exist_ok=True)
    if pending:
        with open(args.out, "w", encoding="utf-8", newline="") as fh:
            w = csv.DictWriter(fh, fieldnames=list(pending[0].keys()))
            w.writeheader()
            w.writerows(pending)
    print(f"wrote {args.out} ({len(pending)} pending)")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
