"""Print the matrix rows for one round, one per line (used when writing reports)."""

import csv
import sys

ROUND = sys.argv[1] if len(sys.argv) > 1 else "p24-20261203"
path = "docs/site-integration/inventory/site-test-matrix.csv"
rows = list(csv.DictReader(open(path, encoding="utf-8")))
sel = [r for r in rows if r.get("round") == ROUND]
print(f"{len(sel)} rows in {ROUND}")
for r in sorted(sel, key=lambda x: x["domain"]):
    print(
        "%-32s %-24s %-24s l7=%s l8=%s pages=%s"
        % (r["domain"], r["adapter"], r["status"], r["l7"], r["l8"], r["pages_downloaded"])
    )
