#!/usr/bin/env python3
"""Collect the numbers the mvp2 reports quote, from the authoritative files.

Everything here is derived, never typed by hand: the matrix, the remaining-site
ledger, the queue, the raw evidence ledgers and the identity decisions. The
output is a Markdown fragment (and the same data as JSON with --json) that the
reports include, so a stale number cannot survive a rerun.

Usage:
    python3 tools/mvp2/report_numbers.py
    python3 tools/mvp2/report_numbers.py --json > docs/mvp2/numbers.json
"""
import argparse
import collections
import csv
import hashlib
import json
import os
import sys

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MATRIX = os.path.join(REPO, "docs/site-integration/inventory/site-test-matrix.csv")
LEDGER = os.path.join(REPO, "docs/mvp2/remaining-ledger.csv")
QUEUE = os.path.join(REPO, "docs/mvp2/queue.csv")
RAW = os.path.join(REPO, "docs/site-integration/raw")
IDENTITY = os.path.join(REPO, "docs/mvp2/identity-manual.csv")
ARCHIVE_ROOT = "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz"


def read_csv(path):
    if not os.path.exists(path):
        return []
    with open(path, encoding="utf-8", newline="") as fh:
        return list(csv.DictReader(fh))


def read_jsonl(path):
    rows = []
    if not os.path.exists(path):
        return rows
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if line:
                rows.append(json.loads(line))
    return rows


def current_round():
    """Read the round the matrix generator treats as current.

    The reports quote "this round" numbers, so the round must come from the one
    file that also decides which rows count as current evidence. Reading it here
    keeps the two in step after a new evidence round is added.
    """
    gen = os.path.join(REPO, "tools/site-matrix/gen_matrix.py")
    with open(gen, encoding="utf-8") as fh:
        for line in fh:
            if line.startswith("CURRENT_ROUND = "):
                return line.split("=", 1)[1].strip().strip('"')
    raise SystemExit("could not read CURRENT_ROUND from tools/site-matrix/gen_matrix.py; pass --round")


def raw_round(prefix, round_name):
    return read_jsonl(os.path.join(RAW, f"{prefix}-{round_name}.jsonl"))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--json", action="store_true", help="print the raw numbers as JSON")
    ap.add_argument("--round", default=None,
                    help="evidence round; defaults to CURRENT_ROUND in tools/site-matrix/gen_matrix.py")
    args = ap.parse_args()
    if not args.round:
        args.round = current_round()

    matrix = read_csv(MATRIX)
    ledger = read_csv(LEDGER)
    queue = read_csv(QUEUE)

    status = collections.Counter(r["status"] for r in matrix)
    rating = collections.Counter(r.get("content_rating") or "UNKNOWN" for r in matrix)
    l8 = sum(1 for r in matrix if (r.get("l8") or "").lower() == "yes")
    shas = {r["cbz_sha256"] for r in matrix if r.get("cbz_sha256")}
    live = [r for r in matrix if r["status"] == "LIVE_DOWNLOAD_VERIFIED"]

    ledger_state = collections.Counter(
        (r.get("closure") or r.get("status") or "").upper() for r in ledger
    )
    queue_tier = collections.Counter(
        r.get("tier", "") for r in queue if (r.get("state") or "") == "QUEUED_ELIGIBLE"
    )

    downloads = raw_round("downloads", args.round)
    regressions = raw_round("regression", args.round)
    round_hosts = [d.get("host") or d.get("domain") for d in downloads if d.get("kind") == "download"]

    manual = {r["domain"]: r for r in read_csv(IDENTITY)}
    relations = collections.Counter((r.get("relation") or "").upper() for r in manual.values())
    # A domain folds into another only when the counterpart also carries an
    # archived row. `leemiau.com` is an entry point to `leer.lectovela.com`, and
    # `leer.lectovela.com` has no row of its own, so folding `leemiau.com` would
    # silently drop a real source from the count. The identity record still
    # prevents anyone from counting both.
    row_hosts = set(round_hosts)
    foldable = ("ALIAS", "MIRROR", "ENTRY_POINT", "DUPLICATE")
    aliased = sorted(
        d
        for d, r in manual.items()
        if (r.get("relation") or "").upper() in foldable
        and (r.get("canonical") or "").lower() in row_hosts
    )

    # Independent sources added this round: a promoted host counts once, and a
    # host that identity-manual.csv marks as an alias/mirror/entry point of
    # another domain does not add a content source.
    new_sources = sorted(set(round_hosts) - set(aliased))
    new_pages = sum(int(d.get("pages_downloaded") or 0) for d in downloads if (d.get("host") or d.get("domain")) in new_sources)
    new_bytes = sum(int(d.get("cbz_bytes") or 0) for d in downloads if (d.get("host") or d.get("domain")) in new_sources)

    archives = []
    if os.path.isdir(ARCHIVE_ROOT):
        for name in sorted(os.listdir(os.path.join(ARCHIVE_ROOT, args.round)) if os.path.isdir(os.path.join(ARCHIVE_ROOT, args.round)) else []):
            if name.endswith(".cbz"):
                archives.append(name)

    numbers = {
        "round": args.round,
        "matrix": {
            "rows": len(matrix),
            "status": dict(status),
            "live": len(live),
            "live_by_rating": dict(collections.Counter(r.get("content_rating") or "UNKNOWN" for r in live)),
            "l8": l8,
            "distinct_cbz": len(shas),
            "rating_all_rows": dict(rating),
        },
        "ledger": {"rows": len(ledger), "state": dict(ledger_state)},
        "queue": {"rows": len(queue), "tier": dict(queue_tier)},
        "raw_round": {
            "downloads": len([d for d in downloads if d.get("kind") == "download"]),
            "l8_reruns": len([r for r in regressions if r.get("kind") == "l8-rerun"]),
            "hosts": sorted(set(round_hosts)),
            "new_independent": len(new_sources),
            "new_sources": new_sources,
            "new_pages": new_pages,
            "new_bytes": new_bytes,
            "aliased": aliased,
            "relations": dict(relations),
        },
        "archives": {"count": len(archives), "names": archives},
    }

    if args.json:
        json.dump(numbers, sys.stdout, indent=2, ensure_ascii=False)
        sys.stdout.write("\n")
        return

    live_rating = numbers["matrix"]["live_by_rating"]
    print("# numbers (generated by tools/mvp2/report_numbers.py)")
    print()
    print(f"round: `{args.round}`")
    print()
    print("| metric | value |")
    print("|---|---:|")
    print(f"| canonical matrix rows | {len(matrix)} |")
    print(f"| LIVE_DOWNLOAD_VERIFIED (all rounds) | {len(live)} |")
    print(f"| ... GENERAL / ADULT / UNKNOWN | {live_rating.get('GENERAL', 0)} / {live_rating.get('ADULT', 0)} / {live_rating.get('UNKNOWN', 0)} |")
    print(f"| L8 (two independent runs) | {l8} |")
    print(f"| distinct CBZ sha256 in the matrix | {len(shas)} |")
    print(f"| BLOCKED / HISTORICAL / UNREACHABLE / ALIAS | {status.get('BLOCKED', 0)} / {status.get('LIVE_HISTORICAL_2026-11-29', 0)} / {status.get('UNREACHABLE', 0)} / {status.get('ALIAS', 0)} |")
    print(f"| remaining-site ledger rows | {len(ledger)} |")
    print(f"| queue rows / tiers | {len(queue)} / {dict(queue_tier)} |")
    print(f"| promoted download rows this round | {numbers['raw_round']['downloads']} |")
    print(f"| L8 rerun records this round | {numbers['raw_round']['l8_reruns']} |")
    print(f"| new independent sources this round | {numbers['raw_round']['new_independent']} |")
    print(f"| pages / bytes across those sources | {new_pages} / {new_bytes} |")
    print(f"| archives on disk this round | {len(archives)} |")
    print()
    print("## ledger states")
    print()
    print("| state | sites |")
    print("|---|---:|")
    for name, count in sorted(ledger_state.items(), key=lambda kv: -kv[1]):
        print(f"| {name} | {count} |")
    print()
    print("## new independent sources this round")
    print()
    print("| site | pages | bytes | sha256 |")
    print("|---|---:|---:|---|")
    for row in downloads:
        host = row.get("host") or row.get("domain")
        if host in new_sources:
            print(f"| {host} | {row.get('pages_downloaded', '')} | {row.get('cbz_bytes', '')} | `{(row.get('cbz_sha256') or '')[:16]}` |")
    if aliased:
        print()
        print("Folded as alias/mirror/entry point (not counted): " + ", ".join(f"`{d}`" for d in aliased))


if __name__ == "__main__":
    main()
