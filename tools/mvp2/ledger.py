#!/usr/bin/env python3
"""Fold every MVP-2 agent result into the remaining-sites ledger.

Reads the round queue plus every ``docs/mvp2/agents/*/results.jsonl`` produced by
the sweep agents, normalises the differing schemas onto one row per site, and
writes ``docs/mvp2/remaining-ledger.csv`` with an explicit closure per site.

A site without a result row is *unprocessed*; it is never silently reported as
failed. That distinction is the whole point of the file.
"""

from __future__ import annotations

import csv
import glob
import json
import os
import sys
from collections import Counter

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
QUEUE = os.path.join(ROOT, "docs/mvp2/queue.csv")
AGENTS = os.path.join(ROOT, "docs/mvp2/agents")
OUT = os.path.join(ROOT, "docs/mvp2/remaining-ledger.csv")

# Multi-label public suffixes we have actually met. Without "ne.jp" a host
# such as dbook.docomo.ne.jp collapses to "ne.jp", which both merges unrelated
# hosts and leaves its queue row unmatched (the site then shows UNPROCESSED).
SUFFIXES = {"co.uk", "org.uk", "com.tr", "com.ua", "my.id", "org.es", "co.id",
            "co.jp", "com.br", "com.au", "com.cn", "com.tw", "com.ar", "com.mx",
            "ne.jp", "or.jp", "ac.jp", "go.jp", "ed.jp", "gr.jp", "lg.jp"}


def registrable(host: str) -> str:
    host = (host or "").strip().lower().strip(".")
    if host.startswith("www."):
        host = host[4:]
    parts = host.split(".")
    if len(parts) <= 2:
        return host
    if ".".join(parts[-2:]) in SUFFIXES and len(parts) >= 3:
        return ".".join(parts[-3:])
    return ".".join(parts[-2:])


def load_results() -> dict:
    out = {}
    for path in sorted(glob.glob(os.path.join(AGENTS, "*", "results.jsonl"))):
        agent = os.path.basename(os.path.dirname(path))
        with open(path, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                try:
                    rec = json.loads(line)
                except json.JSONDecodeError:
                    continue
                dom = registrable(rec.get("domain") or rec.get("host") or "")
                if not dom:
                    continue
                rec["_agent"] = agent
                prev = out.get(dom)
                # a later LIVE result supersedes an earlier failure
                if prev is None or (rec.get("l8") and not prev.get("l8")) or \
                        (rec.get("status") == "LIVE" and prev.get("status") != "LIVE"):
                    out[dom] = rec
    return out


def load_canonical() -> dict:
    """Read the canonical round ledgers: they outrank any agent scratch row.

    ``docs/site-integration/raw/downloads-*.jsonl`` is what the matrix generator
    reads, so a host recorded there is verified by definition even if a sweep
    agent had earlier filed it as a failure (the sweep and the adapter path do
    not always agree, and the archived bytes are the stronger claim).
    """
    raw = os.path.join(ROOT, "docs/site-integration/raw")
    l8_hosts = set()
    for path in sorted(glob.glob(os.path.join(raw, "regression-*.jsonl"))):
        with open(path, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                try:
                    rec = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if rec.get("l8") or rec.get("identical_archive"):
                    host = registrable(rec.get("host") or rec.get("domain") or "")
                    if host:
                        l8_hosts.add(host)

    out = {}
    for path in sorted(glob.glob(os.path.join(raw, "downloads-*.jsonl"))):
        with open(path, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                try:
                    rec = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if rec.get("kind") != "download" or not rec.get("cbz_sha256"):
                    continue
                dom = registrable(rec.get("host") or rec.get("domain") or "")
                if not dom:
                    continue
                out[dom] = {
                    "sha": rec["cbz_sha256"],
                    "pages": rec.get("pages_downloaded") or "",
                    "round": rec.get("round", ""),
                    "adapter": rec.get("adapter", ""),
                    "series_url": rec.get("series_url", ""),
                    "l8": dom in l8_hosts,
                }
    return out


def classify(status: str, l7, l8, pages) -> str:
    status = (status or "").upper()
    if l8:
        return "CLOSED_LIVE_L8"
    if l7 or status == "LIVE":
        return "CLOSED_LIVE_L7"
    if status in ("ALIAS", "MIRROR"):
        return "CLOSED_ALIAS"
    if status == "BLOCKED":
        return "CLOSED_BLOCKED"
    if status == "UNREACHABLE":
        return "CLOSED_UNREACHABLE"
    if status in ("NO_SERIES_LINK", "NO_SERIES"):
        return "CLOSED_NO_SERIES"
    if status == "NO_CHAPTERS":
        return "CLOSED_NO_CHAPTERS"
    if status in ("SHORT_CHAPTER",):
        return "CLOSED_SHORT_CHAPTER"
    if status in ("UNRECOGNISED", "SITE_NOT_RECOGNISED"):
        return "CLOSED_UNRECOGNISED"
    if status in ("CHAPTER_FAIL", "FAILED", "TIMEOUT"):
        return "CLOSED_FAILED"
    return "CLOSED_OTHER"


def main() -> int:
    queue = list(csv.DictReader(open(QUEUE, encoding="utf-8")))
    results = load_results()
    canonical = load_canonical()
    rows = []
    for q in queue:
        dom = q["domain"]
        rec = results.get(dom, {})
        canon = canonical.get(dom)
        if canon:
            rows.append({
                "domain": dom,
                "closure": "CLOSED_LIVE_L8" if canon["l8"] else "CLOSED_LIVE_L7",
                "agent": "canonical",
                "status": "LIVE",
                "l7": True,
                "l8": bool(canon["l8"]),
                "pages": canon["pages"],
                "cbz_sha256": canon["sha"],
                "final_host": dom,
                "notes": f"archived round {canon['round']}; raw ledger outranks sweep rows",
                "queue_state": q["state"],
                "tier": q["tier"],
                "content_rating": q["content_rating"],
                "adapter_observed": canon["adapter"],
                "series_url": canon["series_url"],
            })
            continue
        if not rec:
            closure = "UNPROCESSED" if q["state"] == "QUEUED_ELIGIBLE" else q["state"]
            rows.append({
                "domain": dom, "closure": closure, "agent": "", "status": "",
                "l7": "", "l8": "", "pages": "", "cbz_sha256": "",
                "final_host": "", "notes": "",
                "queue_state": q["state"], "tier": q["tier"],
                "content_rating": q["content_rating"],
                "adapter_observed": q.get("ledger_adapter") or "",
                "series_url": "",
            })
            continue
        rows.append({
            "domain": dom,
            "closure": classify(rec.get("status"), rec.get("l7"), rec.get("l8"), rec.get("pages")),
            "agent": rec.get("_agent", ""),
            "status": rec.get("status", ""),
            "l7": rec.get("l7", ""),
            "l8": rec.get("l8", ""),
            "pages": rec.get("pages", ""),
            "cbz_sha256": rec.get("cbz_sha256", ""),
            "final_host": rec.get("final_host", ""),
            "notes": (rec.get("notes") or "")[:200],
            "queue_state": q["state"],
            "tier": q["tier"],
            "content_rating": q["content_rating"],
            "adapter_observed": rec.get("adapter_observed") or rec.get("adapter") or "",
            "series_url": rec.get("series_url", ""),
        })

    with open(OUT, "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0].keys()))
        w.writeheader()
        w.writerows(rows)

    counts = Counter(r["closure"] for r in rows)
    print(f"wrote {OUT} rows={len(rows)}")
    for k, v in counts.most_common():
        print(f"  {k}: {v}")
    live = [r for r in rows if r["closure"].startswith("CLOSED_LIVE")]
    print(f"live total: {len(live)}  l8: {sum(1 for r in live if r['l8'])}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
