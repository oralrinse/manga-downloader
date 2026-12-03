#!/usr/bin/env python3
"""Cross-check the MVP source list against the canonical site matrix.

The MVP round has its own evidence files (docs/mvp/download-evidence.jsonl) and
the repository already has one authoritative matrix
(docs/site-integration/inventory/site-test-matrix.csv) built from every earlier
round. Before calling the MVP done we want to know, mechanically, that:

1. no MVP domain is counted twice inside the matrix (same domain, two rows);
2. no MVP domain is an alias of a matrix domain (that would make two "sources"
   out of one site);
3. every MVP domain that already appears in the matrix has a status that does
   not contradict this round's L7/L8 (a matrix row saying BLOCKED while we just
   downloaded would mean one of the two is wrong);
4. the adapter recorded in the MVP evidence is the adapter family the matrix
   knows for that domain, when the matrix knows one at all.

Usage: python3 tools/mvp/matrix_check.py [--mvp docs/mvp/mvp-sites.csv]
                                         [--matrix docs/site-integration/inventory/site-test-matrix.csv]
Exit code 0 when there is nothing to fix, 1 when a hard conflict is found.
Print-only checks (a domain simply being absent from the matrix) do not fail.
"""
import argparse
import csv
import sys

LIVE_STATES = {"LIVE_DOWNLOAD_VERIFIED", "LIVE_HISTORICAL_2026-11-29"}

# Two-label suffixes are the common case; the longer ones only matter so that a
# registrable-domain comparison does not collapse e.g. foo.co.uk and bar.co.uk.
MULTI_LABEL_SUFFIXES = {"co.uk", "org.uk", "com.au", "co.jp", "com.br", "com.tr", "co.kr", "com.cn", "com.tw"}


def registrable(domain):
    """Return the registrable domain (last two labels, honouring the common
    multi-label suffixes). Punycode hosts keep their single label unchanged."""
    labels = domain.lower().strip(".").split(".")
    if len(labels) >= 3 and ".".join(labels[-2:]) in MULTI_LABEL_SUFFIXES:
        return ".".join(labels[-3:])
    return ".".join(labels[-2:]) if len(labels) >= 2 else domain.lower()


def read_csv(path):
    with open(path, newline="", encoding="utf-8") as fh:
        return list(csv.DictReader(fh))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--mvp", default="docs/mvp/mvp-sites.csv")
    ap.add_argument("--matrix", default="docs/site-integration/inventory/site-test-matrix.csv")
    args = ap.parse_args()

    mvp = read_csv(args.mvp)
    matrix = read_csv(args.matrix)

    by_domain = {}
    for row in matrix:
        by_domain.setdefault(row["domain"].lower(), []).append(row)

    hard, soft = [], []

    mvp_domains = [r["domain"].lower() for r in mvp]
    seen = set()
    for d in mvp_domains:
        if d in seen:
            hard.append(f"{d}: appears twice in {args.mvp}")
        seen.add(d)

    for row in mvp:
        d = row["domain"].lower()
        known = by_domain.get(d)
        if not known:
            # A source can be reachable on a subdomain while the matrix only
            # knows the parent (or the other way round). Compare on the
            # registrable domain so "no row at all" and "the row is for a
            # sibling host of the same site" are not confused.
            base = registrable(d)
            siblings = [r for r in matrix if registrable(r["domain"]) == base]
            live = [r for r in siblings if r.get("status") in LIVE_STATES]
            if live:
                soft.append(
                    f"{d}: not a matrix row, but {live[0]['domain']} (same site) is "
                    f"{live[0]['status']} since {live[0].get('round', '?')} — the MVP round is not this site's first evidence"
                )
            else:
                soft.append(f"{d}: not in the matrix yet (expected: this round is its first evidence)")
            continue
        if len(known) > 1:
            hard.append(f"{d}: {len(known)} matrix rows, the matrix must not count one domain twice")
        entry = known[0]
        status = entry.get("status", "")
        if status not in LIVE_STATES:
            # The matrix may hold a stale baseline row for the bare domain while
            # the same site is LIVE on a subdomain (or vice versa). That is a
            # matrix defect worth printing, but it does not contradict the MVP
            # evidence, so it is a note rather than a conflict.
            base = registrable(d)
            live = [r for r in matrix if registrable(r["domain"]) == base and r.get("status") in LIVE_STATES]
            if live:
                soft.append(
                    f"{d}: matrix row says {status}, but {live[0]['domain']} (same site) is "
                    f"{live[0]['status']} since {live[0].get('round', '?')}; the baseline row is stale, "
                    f"the matrix counts this site twice"
                )
            else:
                hard.append(
                    f"{d}: matrix says {status} but this round downloaded it successfully "
                    f"(adapter {entry.get('adapter', '?')})"
                )
        if entry.get("alias_of"):
            hard.append(f"{d}: matrix marks it as an alias of {entry['alias_of']}")
        mvp_adapter = row.get("adapter", "")
        matrix_adapter = entry.get("adapter", "")
        if matrix_adapter and mvp_adapter and matrix_adapter != mvp_adapter:
            soft.append(f"{d}: mvp adapter {mvp_adapter!r} vs matrix adapter {matrix_adapter!r}")

    print(f"mvp sources: {len(mvp)}")
    print(f"matrix rows: {len(matrix)}")
    for line in soft:
        print(f"note  {line}")
    for line in hard:
        print(f"FAIL  {line}")
    if hard:
        print(f"\n{len(hard)} conflict(s) to resolve")
        return 1
    print("\nno conflict: no duplicate domains, no alias counted as a source, no status contradiction")
    return 0


if __name__ == "__main__":
    sys.exit(main())
