"""How many sites are left after striking off the non-viable buckets.

Reads the remaining ledger and the unrecognised triage, then reports:
  * the ledger closure totals,
  * what is left once dead / broken / no-series / walled / unreachable rows and
    the already-LIVE and alias rows are struck off,
  * how those leftovers split by triage bucket (what kind of work remains).
"""
import collections
import csv
import os
import sys

REPO = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))

LIVE = {"CLOSED_LIVE", "CLOSED_LIVE_L7", "CLOSED_LIVE_L8"}
NO_VALUE = {
    "DEAD",
    "BROKEN",
    "CLOSED_NO_SERIES",
    "CLOSED_BLOCKED",
    "CLOSED_UNREACHABLE",
    "NOT_REACHABLE",
    "CLOSED_OTHER",
}
ACTIONABLE = {
    "CLOSED_UNRECOGNISED",
    "CLOSED_NO_CHAPTERS",
    "CLOSED_FAILED",
    "CLOSED_SHORT_CHAPTER",
    "HISTORICAL",
}

# The rows the recovery round explicitly struck off, with the reason recorded in
# docs/mvp2/remaining-issues.md and docs/mvp2/recovery-report.md.
STRUCK = {
    "manhuagui.com": "packed eval() reader, zero <img>",
    "dashumanhua.com": "packed eval() reader, zero <img>",
    "hentaireader.org": "gallery built by an obfuscated script",
    "pie.co.jp": "chapters link out to yondemill / Amazon",
    "matogrosso.jp": "site announces it stopped updating",
    "thebeginningaftertheendmanga.com": "lists 102 of 259 chapters, no pagination",
    "theexiledheavyknight.com": "different template, not the w-number shape",
}


def read_csv(path):
    with open(path, newline="", encoding="utf-8") as fh:
        return list(csv.DictReader(fh))


def main():
    ledger_path = os.path.join(REPO, "docs/mvp2/remaining-ledger.csv")
    triage_path = os.path.join(REPO, "docs/mvp2/agents/unrecognised/triage.csv")
    rows = read_csv(ledger_path)
    triage = {r["domain"]: r for r in read_csv(triage_path)}

    closures = collections.Counter((r.get("closure") or "").upper() for r in rows)
    total = len(rows)

    live_rows = sum(n for c, n in closures.items() if c in LIVE)
    alias_rows = closures.get("CLOSED_ALIAS", 0)
    dead_rows = sum(n for c, n in closures.items() if c in NO_VALUE)
    actionable_rows = [r for r in rows if (r.get("closure") or "").upper() in ACTIONABLE]

    struck_hits = [
        r for r in actionable_rows if (r.get("domain") or "").strip().lower() in STRUCK
    ]
    remaining = len(actionable_rows) - len(struck_hits)

    print("ledger rows: %d" % total)
    for name in sorted(closures, key=lambda k: -closures[k]):
        print("  %-24s %5d" % (name, closures[name]))
    print()
    print("already LIVE rows:        %5d" % live_rows)
    print("alias rows (not sources): %5d" % alias_rows)
    print("no further value:         %5d  (dead, broken rule, no series link,"
          " walled, unreachable, not a site)" % dead_rows)
    print("left to decide/process:   %5d" % len(actionable_rows))
    print("struck off by evidence:   %5d" % len(struck_hits))
    for r in struck_hits:
        print("   - %-40s %s" % (r["domain"], STRUCK[r["domain"].strip().lower()]))
    print("remaining after strike-off: %d" % remaining)
    print()

    buckets = collections.Counter()
    unmatched = []
    for r in actionable_rows:
        dom = (r.get("domain") or "").strip().lower()
        if dom in STRUCK:
            continue
        t = triage.get(dom)
        if t is None:
            # ledger rows outside the triage population (e.g. historical rows
            # that had an archived download at some point)
            unmatched.append((dom, (r.get("closure") or "").upper()))
            continue
        buckets[t["bucket"]] += 1
    print("remaining %d split by what the work actually is:" % remaining)
    for name, n in buckets.most_common():
        print("  %-12s %4d" % (name, n))
    if unmatched:
        extra = collections.Counter(c for _, c in unmatched)
        print("  outside triage: %d %s" % (len(unmatched), dict(extra)))


if __name__ == "__main__":
    sys.exit(main())
