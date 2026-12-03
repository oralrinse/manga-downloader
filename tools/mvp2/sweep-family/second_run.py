#!/usr/bin/env python3
"""Run the independent second download for one row and patch its l7/l8 evidence.

Usage: python3 second_run.py <domain> [--chapter 1] [--cpages 10]
Reads the row's series_url + run1 archive from results.jsonl, runs the pinned
binary again into <domain>-run2, compares sorted entry names, page count and
whole-archive sha256, and writes run2/l7/l8/notes back into the row.
"""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import sweep  # noqa: E402

RESULTS = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/mvp2/agents/sweep-family/results.jsonl")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("domain")
    ap.add_argument("--chapter", default="1")
    ap.add_argument("--cpages", type=int, default=10)
    args = ap.parse_args()

    rows = [json.loads(l) for l in RESULTS.read_text(encoding="utf-8").splitlines() if l.strip()]
    rec = next(r for r in rows if r["domain"] == args.domain)
    p1 = Path(rec["run1"]) if rec.get("run1") else None
    run1 = sweep.pick_cbz(p1) if (p1 and p1.is_dir()) else p1
    if not run1 or not run1.exists():
        print("no run1 archive on disk; cannot compare")
        return 1
    names1, pages1, _size1 = sweep.zip_info(run1)

    out2 = sweep.WORK / f"{rec['domain']}-run2"
    rc, txt, secs = sweep.run_download(rec["series_url"], out2, cpages=args.cpages)
    cbz2 = sweep.pick_cbz(out2)
    rec["run2"] = str(out2)
    rec["run2_seconds"] = secs
    if cbz2 is None:
        rec["l7"] = True
        rec["notes"] += f" | run2 exit {rc}, no archive"
        print(f"run2 exit {rc}, no archive")
    else:
        names2, pages2, _size2 = sweep.zip_info(cbz2)
        sha1 = rec.get("cbz_sha256") or sweep.sha256_file(run1)
        sha2 = sweep.sha256_file(cbz2)
        if pages2 == pages1 and names2 == names1 and sha2 == sha1:
            rec["l7"] = True
            rec["l8"] = True
            rec["notes"] += f" | L8: two independent runs identical: {pages2} pages, sha256 {sha2}"
            print(f"L8 identical {pages2} pages sha={sha2[:12]}")
        else:
            rec["l8"] = False
            rec["notes"] += (f" | L7: run2 differs (pages {pages1} vs {pages2}, "
                             f"sha {sha1[:12]} vs {sha2[:12]}, run2 exit {rc})")
            print(f"L7 differs pages {pages1} vs {pages2} sha {sha1[:12]} vs {sha2[:12]}")

    tmp = RESULTS.with_suffix(".jsonl.tmp")
    with tmp.open("w", encoding="utf-8") as fh:
        for r in rows:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")
    tmp.replace(RESULTS)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
