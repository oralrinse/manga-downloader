#!/usr/bin/env python3
"""P23 preflight: fast parallel reachability + series-link discovery for a domain list.

Writes one CSV row per domain so the expensive download sweep only ever touches
domains that answered a real 200 and exposed a series link. curl is used for the
same reason as in sweep.py: a few of these hosts fail this box's Go/openssl TLS
handshake but answer curl.

Usage: preflight.py --domains-file in.csv --out out.csv [--workers 8] [--proxy P]
                     [--column domain]
"""
from __future__ import annotations

import argparse
import csv
import json
import re
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from sweep import UA, discover_series, fetch  # noqa: E402


def probe(domain: str, proxy: str | None) -> dict:
    row = {"domain": domain, "code": 0, "final_url": "", "host_match": "", "series_url": "", "note": ""}
    code, final, body = fetch(f"https://{domain}/", proxy)
    row["code"] = code
    row["final_url"] = final
    fhost = re.sub(r"^https?://", "", final).split("/")[0].lower()
    row["host_match"] = "same" if fhost in (domain.lower(), "www." + domain.lower()) else "differs"
    if code != 200:
        row["note"] = f"http {code}"
        return row
    if row["host_match"] == "differs":
        row["note"] = f"redirected to {fhost}"
    series = discover_series(body, final)
    row["series_url"] = series or ""
    if not series:
        row["note"] = (row["note"] + "; no series link").strip("; ")
    return row


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--domains-file", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--column", default="domain")
    ap.add_argument("--workers", type=int, default=8)
    ap.add_argument("--proxy", default="")
    args = ap.parse_args()

    rows = list(csv.DictReader(open(args.domains_file, encoding="utf-8", newline="")))
    domains = [r[args.column].strip() for r in rows if r.get(args.column, "").strip()]
    print(f"probing {len(domains)} domains with {args.workers} workers", file=sys.stderr)

    out = []
    with ThreadPoolExecutor(max_workers=args.workers) as ex:
        for row in ex.map(lambda d: probe(d, args.proxy or None), domains):
            out.append(row)
            print(f"{row['code']:>3} {row['host_match']:8s} {row['domain']:34s} {row['series_url'] or row['note']}",
                  file=sys.stderr, flush=True)

    with open(args.out, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=["domain", "code", "final_url", "host_match", "series_url", "note"])
        w.writeheader()
        w.writerows(out)

    live = [r for r in out if r["code"] == 200 and r["series_url"]]
    print(json.dumps({
        "total": len(out),
        "http200": sum(1 for r in out if r["code"] == 200),
        "same_host_200": sum(1 for r in out if r["code"] == 200 and r["host_match"] == "same"),
        "with_series_link": len(live),
    }), file=sys.stderr)
    return 0


if __name__ == "__main__":
    sys.exit(main())
