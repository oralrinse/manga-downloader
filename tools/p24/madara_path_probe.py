#!/usr/bin/env python3
"""Probe the P23 `failed_download` sites for a Madara/TCB DOM that the URL regex
refuses.

Why this exists: `grabber/tcb.go` only claims URLs shaped `/manga/<slug>/`, and
the declarative madara profile adapter needs an enabled profile. A site can serve
a textbook Madara series page (`li.wp-manga-chapter` rows) under `/series/…`,
`/comics/…` or `/book/…` and then no adapter touches it. P23 sampled 12 such sites
from the *no series link* pool and found almost nothing; this probes the much
better pool — sites where a series URL was actually found and a download failed.

Output: docs/p24/madara-path-probe.csv  (one row per site)
"""
from __future__ import annotations

import argparse
import concurrent.futures
import csv
import glob
import json
import re
import subprocess
import sys
import urllib.parse

MARKERS = {
    "madara_rows": re.compile(r"li\b[^>]*class=\"[^\"]*wp-manga-chapter", re.I),
    "chapterlist": re.compile(r"id=\"chapterlist\"", re.I),
    "ts_reader": re.compile(r"ts_reader\s*\.\s*run", re.I),
    "readerarea": re.compile(r"id=\"readerarea\"", re.I),
    "mangareader_list": re.compile(r"#chapterlist\s*>\s*ul", re.I),
    "chapter_anchor": re.compile(r"href=\"[^\"]*(?:chapter|chap|capitulo|ch)[-/_]?\d+", re.I),
    "manga_action": re.compile(r"/ajax/chapters", re.I),
    "nextjs": re.compile(r"self\.__next_f|__NEXT_DATA__|_next/static", re.I),
}


def records() -> dict[str, dict]:
    """site -> best record (prefers one that carries a series_url)."""
    out: dict[str, dict] = {}
    for path in sorted(glob.glob("/tmp/p23/*ledger*.jsonl")) + sorted(glob.glob("/tmp/p23-native/*.jsonl")):
        try:
            fh = open(path, encoding="utf-8")
        except OSError:
            continue
        with fh:
            for line in fh:
                try:
                    rec = json.loads(line)
                except json.JSONDecodeError:
                    continue
                site = (rec.get("site") or rec.get("host") or "").strip().lower()
                if not site:
                    continue
                if (rec.get("status") or "").upper() not in ("FAILED", "VERIFY_FAILED", "NO_SERIES_LINK"):
                    continue
                if site not in out or (not out[site].get("series_url") and rec.get("series_url")):
                    out[site] = rec
    return out


def fetch(url: str, proxy: str, timeout: int = 40) -> tuple[int, str, str]:
    cmd = [
        "curl", "-sSL", "--compressed", "--max-time", str(timeout),
        "-A", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 "
              "(KHTML, like Gecko) Chrome/126.0 Safari/537.36",
        "-o", "-", "-w", "\n@@HTTP@@%{http_code}", url,
    ]
    if proxy:
        cmd = cmd[:-1] + ["-x", proxy, url]
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout + 15)
    except subprocess.TimeoutExpired:
        return 0, "", "timeout"
    body, _, code = p.stdout.rpartition("\n@@HTTP@@")
    return int(code or 0), body, p.stderr.strip()[:200]


def probe(site: str, rec: dict, proxy: str) -> dict:
    url = rec.get("series_url") or ""
    row = {"site": site, "series_url": url, "status": "", "code": 0, "bytes": 0, "rows": 0}
    if not url:
        row["status"] = "no-series-url"
        return row
    code, body, err = fetch(url, proxy)
    row["code"] = code
    row["bytes"] = len(body)
    if code == 0:
        row["status"] = "unreachable"
        row["note"] = err
        return row
    if code != 200:
        row["status"] = f"http-{code}"
        return row
    hits = {name: len(rx.findall(body)) for name, rx in MARKERS.items()}
    row.update(hits)
    para = urllib.parse.urlparse(url).path
    row["path_shape"] = "/".join(para.split("/")[:2])
    if hits["madara_rows"] > 0:
        row["status"] = "madara-dom"
    elif hits["chapterlist"] > 0:
        row["status"] = "has-chapterlist"
    elif hits["chapter_anchor"] > 0:
        row["status"] = "anchors-only"
    elif hits["nextjs"]:
        row["status"] = "nextjs"
    else:
        row["status"] = "no-markers"
    return row


def main(argv: list[str]) -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default="docs/p24/madara-path-probe.csv")
    ap.add_argument("--proxy", default="http://127.0.0.1:10808")
    ap.add_argument("--workers", type=int, default=8)
    ap.add_argument("--limit", type=int, default=0)
    args = ap.parse_args(argv)

    recs = records()
    items = sorted(recs.items())
    if args.limit:
        items = items[: args.limit]
    print(f"probing {len(items)} failed sites", flush=True)
    rows: list[dict] = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futs = {pool.submit(probe, s, r, args.proxy): s for s, r in items}
        for i, fut in enumerate(concurrent.futures.as_completed(futs), 1):
            try:
                rows.append(fut.result())
            except Exception as exc:  # keep the batch alive
                rows.append({"site": futs[fut], "status": "error", "note": str(exc)[:120]})
            if i % 25 == 0:
                print(f"  {i}/{len(items)}", flush=True)
    rows.sort(key=lambda r: r["site"])
    fields = ["site", "series_url", "path_shape", "status", "code", "bytes", "rows",
              "madara_rows", "chapterlist", "ts_reader", "readerarea", "mangareader_list",
              "manga_action", "chapter_anchor", "nextjs", "note"]
    for row in rows:
        for f in fields:
            row.setdefault(f, "")
    with open(args.out, "w", encoding="utf-8", newline="") as fh:
        w = csv.DictWriter(fh, fieldnames=fields)
        w.writeheader()
        w.writerows(rows)
    from collections import Counter
    print("status:", dict(Counter(r["status"] for r in rows)))
    print(f"wrote {args.out}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
