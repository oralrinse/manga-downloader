#!/usr/bin/env python3
"""Print selected matrix rows (exact domain match) for alias accounting.

Usage: matrix_rows.py domain [domain ...]
"""
import csv
import sys

MATRIX = "docs/site-integration/inventory/site-test-matrix.csv"


def main(argv):
    want = set(argv)
    for r in csv.DictReader(open(MATRIX, encoding="utf-8")):
        if r["domain"] in want:
            print("{:<22} {:<26} base={:<16} round={:<16} sha={}".format(
                r["domain"], r["status"], r.get("baseline_status", ""),
                r.get("round", ""), (r.get("cbz_sha256") or "")[:12]))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
