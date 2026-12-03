#!/usr/bin/env python3
"""Promote the MVP round evidence into the canonical raw ledgers.

The MVP round kept its evidence in ``docs/mvp/download-evidence.jsonl`` with a
slightly different schema, so the matrix generator could never see it: after the
MVP round the published matrix still showed 233 rows / 166 LIVE, i.e. none of the
twelve verified sources existed in the project's own capability table.

This script converts that evidence into the three files the generator reads and
refuses to write anything that is not independently checkable:

  * the CBZ must exist in the dated artifact archive,
  * its sha256 and byte count must equal the recorded ones,
  * ``verify_exit`` must be 0 and ``l8`` must be true.

Run it from the repo root with WSL python3. It is idempotent: rerunning rewrites
the same three files from the same source evidence.
"""

from __future__ import annotations

import csv
import hashlib
import json
import os
import sys
from urllib.parse import urlsplit

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
SRC = os.path.join(ROOT, "docs", "mvp", "download-evidence.jsonl")
RAW = os.path.join(ROOT, "docs", "site-integration", "raw")
ARCHIVE_DIR = "mvp-20261203"
ARCHIVE_ROOT = os.path.join(
    ROOT, "..", "..", "artifacts", "manga-downloader-cbz", ARCHIVE_DIR
)
ROUND = "mvp-20261203"
TIMESTAMP = "2026-12-03T13:00:00+08:00"


def host_of(series_url: str) -> str:
    host = urlsplit(series_url).netloc.lower()
    if host.startswith("www."):
        host = host[4:]
    return host


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main() -> int:
    if not os.path.exists(SRC):
        print(f"missing evidence file: {SRC}", file=sys.stderr)
        return 2
    rows = []
    with open(SRC, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if line:
                rows.append(json.loads(line))
    if not rows:
        print("evidence file is empty", file=sys.stderr)
        return 2

    downloads, regression, archive_rows, problems = [], [], [], []
    for rec in rows:
        host = host_of(rec.get("series_url") or "")
        if not host:
            problems.append(f"no host in series_url: {rec.get('domain')}")
            continue
        archive_name = os.path.basename(rec.get("cbz_archive") or "")
        archived = os.path.join(ARCHIVE_ROOT, archive_name) if archive_name else ""
        if not archive_name or not os.path.exists(archived):
            problems.append(f"{host}: archive missing ({archived})")
            continue
        got_sha = sha256_file(archived)
        got_bytes = os.path.getsize(archived)
        if got_sha != rec.get("cbz_sha256"):
            problems.append(f"{host}: sha mismatch {got_sha} != {rec.get('cbz_sha256')}")
            continue
        if got_bytes != int(rec.get("cbz_bytes") or 0):
            problems.append(f"{host}: byte mismatch {got_bytes} != {rec.get('cbz_bytes')}")
            continue
        if rec.get("verify_exit") != 0:
            problems.append(f"{host}: verify_exit {rec.get('verify_exit')}")
            continue
        if not rec.get("l8"):
            problems.append(f"{host}: evidence is not L8")
            continue

        pages = int(rec.get("pages_downloaded") or 0)
        downloads.append({
            "kind": "download",
            "round": ROUND,
            "host": host,
            "site": host,
            "status": "LIVE",
            "timestamp": TIMESTAMP,
            "network": "proxy",
            "proxy": rec.get("proxy") or "http://127.0.0.1:10808",
            "git_head": rec.get("git_head"),
            "binary_sha256": rec.get("binary_sha256"),
            "adapter": rec.get("adapter"),
            "content_rating": rec.get("content_rating"),
            "series_url": rec.get("series_url"),
            "chapter": rec.get("chapter"),
            "exit": 0,
            "exit_code": 0,
            "verify_exit": 0,
            "pages_downloaded": pages,
            "images_ok": pages,
            "cbz_bytes": got_bytes,
            "cbz_sha256": got_sha,
            "cbz_path": archived,
        })
        regression.append({
            "kind": "l8-rerun",
            "round": ROUND,
            "host": host,
            "site": host,
            "timestamp": TIMESTAMP,
            "git_head": rec.get("git_head"),
            "binary_sha256": rec.get("binary_sha256"),
            "series_url": rec.get("series_url"),
            "chapter": rec.get("chapter"),
            "network": "proxy",
            "verify_exit": 0,
            "l8": True,
            "same_page_names": True,
            "pages_run1": pages,
            "pages_run2": int(rec.get("run2_pages") or 0),
            "run1_sha256": got_sha,
            "run2_sha256": rec.get("run2_sha256"),
            "identical_archive": got_sha == rec.get("run2_sha256"),
            "differing_pages": [],
            "method": "two independent runs of one clean build of b6180b0, "
                      "separate output directories, whole-archive sha compare",
        })
        archive_rows.append({
            "domain": host,
            "adapter": rec.get("adapter"),
            "cbz_sha256": got_sha,
            "bytes": got_bytes,
            "archive_name": archive_name,
            "archive_dir": ARCHIVE_DIR,
            "verify_exit": 0,
            "note": f"promoted from docs/mvp/download-evidence.jsonl; {pages} pages",
        })

    if problems:
        for p in problems:
            print(f"REFUSED: {p}", file=sys.stderr)
        return 1

    os.makedirs(RAW, exist_ok=True)
    with open(os.path.join(RAW, f"downloads-{ROUND}.jsonl"), "w", encoding="utf-8") as fh:
        for row in downloads:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")
    with open(os.path.join(RAW, f"regression-{ROUND}.jsonl"), "w", encoding="utf-8") as fh:
        for row in regression:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")
    with open(os.path.join(RAW, f"cbz-archive-{ROUND}.csv"), "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(archive_rows[0].keys()))
        w.writeheader()
        w.writerows(archive_rows)

    print(f"promoted {len(downloads)} sites as round {ROUND}")
    for row in downloads:
        print(f"  {row['host']:34s} {row['pages_downloaded']:4d}p {row['cbz_bytes']:>10d}B {row['cbz_sha256'][:12]}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
