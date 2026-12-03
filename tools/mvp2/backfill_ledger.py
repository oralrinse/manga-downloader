#!/usr/bin/env python3
"""Backfill the adapter and timestamp of promoted round ledgers.

`tools/mvp2/promote_sweep.py` copies a sweep result into the canonical raw
ledgers, but sweeps only keep the archive: they do not record which adapter
matched or when the download ran. The matrix then shows a verified site with no
adapter and no evidence date, which is misleading in `sites` and in the reports.

This tool fills those two fields from evidence rather than from a guess:

* adapter: re-identifies the series URL with `tools/mvp2/identify`, the same
  registry the downloader used, and writes the id that matched.
* timestamp: the archive's modification time (the moment the CBZ was written by
  the run that produced the evidence), in RFC3339 with the local offset.

Rows that already carry a value are left untouched. A row whose re-identification
fails keeps an empty adapter and gets the reason in `adapter_error`, so a genuine
gap stays visible instead of being filled with a plausible-looking id.
"""

import argparse
import datetime
import json
import os
import subprocess
import sys

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
IDENTIFY = os.path.join(REPO_ROOT, "tools", "mvp2", "identify")


def build_identify_binary():
    out = "/tmp/mvp2-identify"
    cmd = ["go", "build", "-o", out, "./tools/mvp2/identify"]
    subprocess.run(cmd, cwd=REPO_ROOT, check=True)
    return out


def identify_all(pairs, proxy, timeout):
    """Return {domain: (adapter, error)} for the given (domain, url) pairs."""
    path = "/tmp/mvp2-identify-input.csv"
    with open(path, "w", encoding="utf-8") as fh:
        for domain, url in pairs:
            fh.write(f"{domain},{url}\n")
    binary = build_identify_binary()
    cmd = [binary, "-list", path, "-timeout", timeout]
    if proxy:
        cmd += ["-proxy", proxy]
    proc = subprocess.run(cmd, cwd=REPO_ROOT, capture_output=True, text=True)
    found = {}
    for line in proc.stdout.splitlines():
        line = line.strip()
        if not line.startswith("{"):
            continue
        row = json.loads(line)
        found[row["domain"]] = (row.get("adapter", ""), row.get("error", ""))
    if proc.returncode not in (0, 1):
        sys.stderr.write(proc.stderr)
    return found


def archive_time(path):
    st = os.stat(path)
    stamp = datetime.datetime.fromtimestamp(st.st_mtime).astimezone()
    return stamp.isoformat(timespec="seconds")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--round", default="mvp2-20261203")
    ap.add_argument("--proxy", default="http://127.0.0.1:10808")
    ap.add_argument("--timeout", default="45s")
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()

    raw = os.path.join(REPO_ROOT, "docs", "site-integration", "raw")
    downloads_path = os.path.join(raw, f"downloads-{args.round}.jsonl")
    archive_csv = os.path.join(raw, f"cbz-archive-{args.round}.csv")
    rows = [json.loads(line) for line in open(downloads_path, encoding="utf-8") if line.strip()]

    need = [(r["host"], r["series_url"]) for r in rows if not r.get("adapter") and r.get("series_url")]
    adapters = identify_all(need, args.proxy, args.timeout) if need else {}

    archive_bytes = {}
    if os.path.exists(archive_csv):
        import csv
        for row in csv.DictReader(open(archive_csv, encoding="utf-8")):
            archive_bytes[row["domain"]] = (row["archive_dir"], row["archive_name"])

    changed = 0
    for row in rows:
        touched = False
        if not row.get("adapter"):
            adapter, err = adapters.get(row["host"], ("", "not re-identified"))
            if adapter:
                row["adapter"] = adapter
            if err:
                row["adapter_error"] = err
            touched = touched or bool(adapter or err)
        if not row.get("timestamp") and row.get("cbz_path"):
            path = row["cbz_path"]
            if os.path.exists(path):
                row["timestamp"] = archive_time(path)
                touched = True
        changed += touched

    print(f"rows={len(rows)} need_adapter={len(need)} changed={changed}", file=sys.stderr)
    for row in rows:
        print(row["host"], "->", row.get("adapter") or "(none)", row.get("timestamp", ""), file=sys.stderr)

    if args.dry_run:
        return
    with open(downloads_path, "w", encoding="utf-8") as fh:
        for row in rows:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")
    print(f"wrote {downloads_path}", file=sys.stderr)


if __name__ == "__main__":
    main()
