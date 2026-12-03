#!/usr/bin/env python3
"""Replace the README ledger bullet with the exact ledger counts (one-off).

The counts must sum to the ledger row count; the script asserts that so the
sentence can never drift again.
"""
import csv
import collections
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
LEDGER = ROOT / "docs/mvp2/remaining-ledger.csv"
README = ROOT / "docs/mvp2/README.md"

counts = collections.Counter()
with LEDGER.open(newline="", encoding="utf-8") as f:
    for row in csv.DictReader(f):
        counts[(row.get("closure") or row.get("status") or "").upper()] += 1

total = sum(counts.values())
live = counts["CLOSED_LIVE"] + counts["CLOSED_LIVE_L7"] + counts["CLOSED_LIVE_L8"]
line = (
    f"- **{total:,} sites closed**, **0 unprocessed**: {counts['DEAD']:,} dead, "
    f"{counts['CLOSED_NO_SERIES']:,} no series link,\n"
    f"  {counts['CLOSED_BLOCKED']:,} blocked, {counts['CLOSED_UNRECOGNISED']:,} "
    f"unrecognised, {counts['BROKEN']:,} broken rule/adapter,\n"
    f"  {live} LIVE ({counts['CLOSED_LIVE']} earlier rounds, "
    f"{counts['CLOSED_LIVE_L7']} at L7, {counts['CLOSED_LIVE_L8']} at L8), "
    f"{counts['CLOSED_UNREACHABLE']:,} unreachable,\n"
    f"  {counts['CLOSED_NO_CHAPTERS']} no chapters, {counts['CLOSED_FAILED']} failed, "
    f"{counts['HISTORICAL']} historical, {counts['NOT_REACHABLE']} not reachable,\n"
    f"  {counts['CLOSED_ALIAS']} alias, {counts['CLOSED_SHORT_CHAPTER']} short chapter, "
    f"{counts['CLOSED_OTHER']} not a site."
)
named = [
    "DEAD", "CLOSED_NO_SERIES", "CLOSED_BLOCKED", "CLOSED_UNRECOGNISED", "BROKEN",
    "CLOSED_LIVE", "CLOSED_LIVE_L7", "CLOSED_LIVE_L8", "CLOSED_UNREACHABLE",
    "CLOSED_NO_CHAPTERS", "CLOSED_FAILED", "HISTORICAL", "NOT_REACHABLE",
    "CLOSED_ALIAS", "CLOSED_SHORT_CHAPTER", "CLOSED_OTHER",
]
assert sum(counts[k] for k in named) == total, "ledger has an unlisted closure state"

text = README.read_text(encoding="utf-8")
start = text.index("- **3,379 sites closed**")
end = text.index("chapters, 28 failed, 22 historical, 11 alias, 5 short chapter, 2 not a site.")
end = text.index("\n", end) + 1
README.write_text(text[:start] + line + "\n" + text[end:], encoding="utf-8")
print(line)
