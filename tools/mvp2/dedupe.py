#!/usr/bin/env python3
"""Decide whether each agent-reported LIVE is a new independent source.

An agent says "LIVE" when a chapter downloaded and verified. That is not the same
as "new independent content source". Three things can make a LIVE a duplicate:

* the series URL it actually read lives on a different registrable domain than
  the queue row (the queue domain was a redirect or an alias entry point);
* its whole-archive sha256 already exists in the project's evidence (same bytes
  from a different host);
* another queue row with a different name resolves to the same registrable
  domain (folding happens in build_queue.py, so this should be empty, but it is cheap
  to check).

Writes ``docs/mvp2/identity-conflicts.csv`` and prints a short summary. Rows with
``verdict`` set need a human/lead decision; ``DUPLICATE`` and ``ALIAS`` rows must
not be promoted as new sources.
"""

from __future__ import annotations

import csv
import glob
import json
import os
import sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
OUT = os.path.join(ROOT, "docs/mvp2/identity-conflicts.csv")
MATRIX = os.path.join(ROOT, "docs/site-integration/inventory/site-test-matrix.csv")

SUFFIXES = {"co.uk", "org.uk", "com.tr", "com.ua", "my.id", "org.es", "co.id",
            "co.jp", "com.br", "com.au", "com.cn", "com.tw", "com.ar", "com.mx"}


def registrable(host: str) -> str:
    host = (host or "").strip().lower().strip(".")
    for scheme in ("https://", "http://"):
        if host.startswith(scheme):
            host = host[len(scheme):]
    host = host.split("/")[0].split(":")[0]
    if host.startswith("www."):
        host = host[4:]
    parts = host.split(".")
    if len(parts) <= 2:
        return host
    if ".".join(parts[-2:]) in SUFFIXES and len(parts) >= 3:
        return ".".join(parts[-3:])
    return ".".join(parts[-2:])


def main() -> int:
    known_sha = {}
    with open(MATRIX, encoding="utf-8") as fh:
        for row in csv.DictReader(fh):
            sha = (row.get("cbz_sha256") or "").strip()
            if sha:
                known_sha.setdefault(sha, []).append(row["domain"])

    rows = []
    seen_domains = {}
    promoted = set()
    dl = os.path.join(ROOT, "docs/site-integration/raw/downloads-mvp2-20261203.jsonl")
    if os.path.exists(dl):
        with open(dl, encoding="utf-8") as fh:
            for line in fh:
                if line.strip():
                    promoted.add(json.loads(line).get("host", ""))
    for path in sorted(glob.glob(os.path.join(ROOT, "docs/mvp2/agents/*/results.jsonl"))):
        agent = os.path.basename(os.path.dirname(path))
        with open(path, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                rec = json.loads(line)
                if rec.get("status") != "LIVE":
                    continue
                dom = registrable(rec.get("domain", ""))
                host = registrable(rec.get("series_url", ""))
                sha = (rec.get("cbz_sha256") or "").strip()
                verdict = []
                if host and host != dom:
                    verdict.append("ALIAS")
                # A hash already recorded for *another* domain proves the same
                # bytes came from somewhere else; the same hash for this very
                # domain just means the site is already in the matrix.
                others = [d for d in known_sha.get(sha, []) if registrable(d) != dom]
                if sha and others:
                    verdict.append("DUPLICATE")
                if dom in seen_domains and seen_domains[dom] != agent:
                    verdict.append("MULTI_AGENT")
                seen_domains.setdefault(dom, agent)
                rows.append({
                    "domain": dom,
                    "agent": agent,
                    "pages": rec.get("pages", ""),
                    "l8": rec.get("l8", ""),
                    "series_host": host,
                    "series_url": rec.get("series_url", ""),
                    "cbz_sha256": sha,
                    "sha_known_in_matrix": ";".join(others),
                    "verdict": "|".join(verdict),
                })

    with open(OUT, "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0].keys()) if rows else
                           ["domain", "agent", "pages", "l8", "series_host",
                            "series_url", "cbz_sha256", "sha_known_in_matrix", "verdict"])
        w.writeheader()
        w.writerows(rows)

    print(f"wrote {OUT} rows={len(rows)}")
    for r in rows:
        if r["verdict"]:
            print(f"  {r['domain']:28} {r['verdict']:18} series_host={r['series_host']} "
                  f"sha_known={r['sha_known_in_matrix']}")
    clean = [r for r in rows if not r["verdict"]]
    print(f"clean new sources: {len(clean)}")
    for r in clean:
        print(f"  {r['domain']:28} {r['pages']:>4}p l8={r['l8']}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
