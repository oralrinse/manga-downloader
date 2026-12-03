#!/usr/bin/env python3
"""Run one chapter of a candidate series through the real CLI and classify the
outcome. This is the empirical ranking step: a site is only a candidate if the
binary can identify it and fetch a chapter, so the score is measured, not
guessed.

Usage:
  python3 tools/mvp/sweep.py --candidates docs/mvp/candidates.csv \
      --binary /tmp/md --root /tmp/mvp-sweep --proxy http://127.0.0.1:10808 \
      --workers 5 --out docs/mvp/sweep.jsonl
"""

import argparse
import concurrent.futures
import json
import os
import re
import subprocess
import sys
import time


def classify(exit_code, log):
    low = log.lower()
    if exit_code == 0:
        return "LIVE"
    if "site not recognised" in low:
        return "UNRECOGNISED"
    if "no chapter could be downloaded" in low and "404" in low:
        return "CHAPTER_404"
    if "no chapters found" in low:
        return "NO_CHAPTERS"
    if "no chapter could be downloaded" in low:
        return "CHAPTER_FAIL"
    if "timeout" in low or "deadline exceeded" in low:
        return "TIMEOUT"
    if "403" in low or "cloudflare" in low:
        return "BLOCKED"
    return "FAILED"


def run_one(binary, root, proxy, row):
    host, series = row["domain"], row["series_url"]
    out = os.path.join(root, host)
    os.makedirs(out, exist_ok=True)
    log_path = os.path.join(root, host + ".log")
    cmd = [binary, series, "1", "-f", "cbz", "-o", out, "-r", "1",
           "--timeout", "45s"]
    if proxy:
        cmd += ["-x", proxy]
    started = time.time()
    with open(log_path, "w", encoding="utf-8", errors="replace") as log:
        try:
            proc = subprocess.run(cmd, stdout=log, stderr=subprocess.STDOUT,
                                  timeout=row.get("timeout", 600))
            code = proc.returncode
        except subprocess.TimeoutExpired:
            code = 124
    elapsed = round(time.time() - started, 1)
    text = open(log_path, encoding="utf-8", errors="replace").read()
    cbzs = []
    for dirpath, _dirnames, filenames in os.walk(out):
        for name in filenames:
            if name.endswith(".cbz"):
                p = os.path.join(dirpath, name)
                cbzs.append({"path": p, "bytes": os.path.getsize(p)})
    rec = dict(row)
    rec.update(exit_code=code, elapsed_s=elapsed, outcome=classify(code, text),
               cbz=cbzs, log=log_path,
               tail=" | ".join(text.strip().splitlines()[-3:])[:400])
    return rec


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--candidates", required=True)
    ap.add_argument("--binary", required=True)
    ap.add_argument("--root", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default="")
    ap.add_argument("--workers", type=int, default=5)
    ap.add_argument("--limit", type=int, default=0)
    args = ap.parse_args()

    import csv
    rows = list(csv.DictReader(open(args.candidates, encoding="utf-8")))
    rows = [r for r in rows if r.get("series_url")]
    if args.limit:
        rows = rows[:args.limit]
    os.makedirs(args.root, exist_ok=True)
    print(f"sweeping {len(rows)} candidates", file=sys.stderr)

    with open(args.out, "w", encoding="utf-8") as out, \
            concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = [pool.submit(run_one, args.binary, args.root, args.proxy, r) for r in rows]
        for fut in concurrent.futures.as_completed(futures):
            rec = fut.result()
            out.write(json.dumps(rec, ensure_ascii=False) + "\n")
            out.flush()
            print(f"  {rec['domain']}: {rec['outcome']} exit={rec['exit_code']} "
                  f"{rec['elapsed_s']}s", file=sys.stderr)


if __name__ == "__main__":
    main()
