#!/usr/bin/env python3
"""Classify the sites no adapter recognised, from evidence already on disk.

The `unrecognised-triage` agent died before writing its report; this tool
finishes that job without touching the network. It reads every agent's
`results.jsonl`, keeps the rows whose status is not a closed success, and turns
the recorded markers, status and notes into a taxonomy:

* ``wall``           – the site answered with a challenge or a hard block
* ``no-series``      – the homepage had no series link to test
* ``chapter-list``   – the series page parsed but listed no chapters
* ``reader``         – chapters were listed but the reader could not be read
* ``next-flight``    – a Next.js/Nuxt payload appears to hold the catalogue
* ``wordpress``      – WordPress/Madara markup without a matching adapter
* ``unknown``        – nothing in the evidence points at a cause

It writes ``docs/mvp2/agents/unrecognised/triage.csv`` and prints the counts.
This is a classifier, not a verdict: a row is only here because no download
proved the site, and the taxonomy says what to try next, not that the site is
worth adapting.

Usage:
    python3 tools/mvp2/triage_unrecognised.py [--json]
"""
import argparse
import csv
import glob
import json
import os
import sys

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT = os.path.join(REPO, "docs/mvp2/agents/unrecognised/triage.csv")

# A status that means "we have an archive for this site" — those are not part of
# the unrecognised pool no matter which agent wrote the row.
CLOSED_OK = {"LIVE", "LIVE_PARTIAL", "LIVE_L7", "LIVE_L8"}


def classify(row):
    status = (row.get("status") or "").upper()
    markers = set(row.get("markers") or [])
    notes = (row.get("notes") or "").lower()

    if status == "BLOCKED":
        return "wall", "the sweep recorded a block"
    if "cloudflare" in markers or "attention required" in notes or "cf-ray" in notes:
        return "wall", "cloudflare marker or challenge text"
    if status == "NO_SERIES_LINK":
        return "no-series", "homepage had no series-shaped link"
    if status == "NO_CHAPTERS":
        if "next" in markers or "nuxt" in markers:
            return "next-flight", "chapters are not in the HTML and the page carries a framework payload"
        if "wp_manga" in markers or "madara" in markers:
            return "wordpress", "WordPress/Madara markup, but the chapter list did not parse"
        return "chapter-list", "series page parsed, chapter list did not"
    if status in ("CHAPTER_FAIL", "CHAPTER_404", "SHORT_CHAPTER"):
        return "reader", f"chapter was listed but not downloadable ({status.lower()})"
    if status == "UNRECOGNISED":
        if "next" in markers or "nuxt" in markers:
            return "next-flight", "no adapter matched; the page carries a Next/Nuxt payload"
        if "wp_manga" in markers or "madara" in markers or "mangathemesia" in markers:
            return "wordpress", "no adapter matched, but WordPress/Madara markup is present"
        if "cloudflare" in markers:
            return "wall", "no adapter matched and a cloudflare marker is present"
        return "unknown", "no adapter matched and the markers name no framework"
    if status in ("UNREACHABLE", "SWEEP_ERROR"):
        return "no-series", f"sweep could not complete ({status.lower()})"
    return "unknown", f"status {status.lower() or 'empty'}"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--json", action="store_true", help="print JSON instead of a table")
    args = ap.parse_args()

    rows = {}
    for path in sorted(glob.glob(os.path.join(REPO, "docs/mvp2/agents/*/results.jsonl"))):
        for line in open(path, encoding="utf-8"):
            line = line.strip()
            if not line:
                continue
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if (row.get("status") or "").upper() in CLOSED_OK:
                continue
            domain = row.get("domain")
            if domain and domain not in rows:
                row["_source"] = os.path.basename(os.path.dirname(path))
                rows[domain] = row

    out = []
    for domain, row in sorted(rows.items()):
        bucket, reason = classify(row)
        out.append(
            {
                "domain": domain,
                "bucket": bucket,
                "reason": reason,
                "status": row.get("status", ""),
                "markers": "|".join(row.get("markers") or []),
                "series_url": row.get("series_url", ""),
                "agent": row.get("_source", ""),
            }
        )

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", newline="", encoding="utf-8") as fh:
        writer = csv.DictWriter(fh, fieldnames=["domain", "bucket", "reason", "status", "markers", "series_url", "agent"])
        writer.writeheader()
        writer.writerows(out)

    counts = {}
    for row in out:
        counts[row["bucket"]] = counts.get(row["bucket"], 0) + 1

    if args.json:
        print(json.dumps({"total": len(out), "buckets": counts}, indent=2))
        return
    print(f"{len(out)} sites without an archived download, written to {os.path.relpath(OUT, REPO)}")
    for bucket, n in sorted(counts.items(), key=lambda kv: -kv[1]):
        print(f"  {n:4d}  {bucket}")


if __name__ == "__main__":
    sys.exit(main())
