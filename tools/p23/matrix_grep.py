"""Print matrix rows whose domain contains any of the given substrings.

Kept as a file because heredocs with escaped quotes do not survive the
PowerShell -> wsl -> bash -> python quoting chain.

Usage: matrix_grep.py SUBSTRING [SUBSTRING ...]
"""
import csv
import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MATRIX = os.path.join(ROOT, "docs", "site-integration", "inventory", "site-test-matrix.csv")


def main():
    needles = [a.lower() for a in sys.argv[1:]]
    if not needles:
        print("usage: matrix_grep.py SUBSTRING ...", file=sys.stderr)
        return 2
    rows = list(csv.DictReader(open(MATRIX, encoding="utf-8")))
    for row in rows:
        domain = row["domain"].lower()
        if any(n in domain for n in needles):
            print("{:<34} {:<18} {:<26} l7={} l8={} ev={} {}".format(
                row["domain"], row["adapter"], row["status"], row["l7"], row["l8"],
                row.get("evidence_level", ""), (row.get("notes") or "")[:70]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
