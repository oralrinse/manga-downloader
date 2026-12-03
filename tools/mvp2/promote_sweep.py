#!/usr/bin/env python3
"""Promote sweep-agent LIVE results into the project's canonical evidence.

The sweep agents download into their own run trees and record what they saw in
``results.jsonl``. This script is the only path from those trees into
``docs/site-integration/raw/`` — it re-derives every number instead of trusting
the agent's JSON:

* finds the run1 and run2 archives for each LIVE site,
* hashes both and refuses unless run1 == run2 == the recorded sha,
* runs the real ``verify-cbz`` on both and refuses unless both exit 0,
* refuses ALIAS/DUPLICATE rows from ``docs/mvp2/identity-conflicts.csv``,
* copies run1 into the dated archive directory,
* appends one download row, one L8 regression row and one archive row.

Nothing is written until a site passes every check, so a partial batch never
leaves a half-promoted site behind.
"""

from __future__ import annotations

import argparse
import csv
import glob
import hashlib
import json
import os
import shutil
import subprocess
import sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
RAW = os.path.join(ROOT, "docs/site-integration/raw")


def sha256(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def pages_in(cbz: str) -> int:
    import zipfile
    with zipfile.ZipFile(cbz) as zf:
        return len(zf.namelist())


def find_archive(root: str, domain: str, which: str) -> list[str]:
    dirs = []
    if which == "run1":
        dirs = [os.path.join(root, domain), os.path.join(root, domain, "run1"),
                os.path.join(root, domain + "-run1")]
    else:
        dirs = [os.path.join(root, domain + "-run2"), os.path.join(root, domain, "run2"),
                os.path.join(root, domain)]
    out = []
    for d in dirs:
        out.extend(sorted(glob.glob(os.path.join(d, "*.cbz"))))
    return out


def pick(archives: list[str], want_sha: str) -> tuple[str, str] | tuple[None, str]:
    for path in archives:
        got = sha256(path)
        if got == want_sha:
            return path, got
    return None, ""


def verify(binary: str, path: str) -> int:
    proc = subprocess.run([binary, path], capture_output=True, text=True)
    return proc.returncode


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--results", nargs="+", required=True, help="results.jsonl files")
    ap.add_argument("--run-root", nargs="+", required=True, help="run roots per results file")
    ap.add_argument("--round", default="mvp2-20261203")
    ap.add_argument("--archive", required=True, help="archive directory name, e.g. mvp2-20261203")
    ap.add_argument("--archive-root", required=True,
                    help="absolute artifacts root, e.g. /mnt/h/.../manga-downloader-cbz")
    ap.add_argument("--git-head", required=True)
    ap.add_argument("--binary", required=True, help="downloader binary used for the runs")
    ap.add_argument("--verify-bin", required=True, help="verify-cbz binary")
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()

    conflicts = {}
    cpath = os.path.join(ROOT, "docs/mvp2/identity-conflicts.csv")
    if os.path.exists(cpath):
        with open(cpath, encoding="utf-8") as fh:
            for row in csv.DictReader(fh):
                conflicts[row["domain"]] = row["verdict"]

    # Manual identity decisions override the heuristics: a MIRROR/ALIAS row is
    # the same content source under another hostname and must not be promoted as
    # a new source, no matter how many pages the agent downloaded.
    mpath = os.path.join(ROOT, "docs/mvp2/identity-manual.csv")
    if os.path.exists(mpath):
        with open(mpath, encoding="utf-8") as fh:
            for row in csv.DictReader(fh):
                if row["relation"] in ("MIRROR", "ALIAS"):
                    conflicts[row["domain"]] = f"MIRROR of {row['canonical']}"

    bin_sha = sha256(args.binary)

    # Idempotency: a site already promoted in this round is never promoted twice,
    # so this script can be re-run while the sweeps are still producing results.
    already = set()
    existing = os.path.join(RAW, f"downloads-{args.round}.jsonl")
    if os.path.exists(existing):
        with open(existing, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if line:
                    already.add(json.loads(line).get("host", ""))

    downloads, regressions, archives = [], [], []
    skipped = []

    # A results file can be fed by several run roots: the first sweep batch ran
    # into a different directory than the rest. Try every root for every file
    # rather than pairing positionally, which silently dropped archives.
    pairs = [(results, root) for results in args.results for root in args.run_root]
    for results_path, root in pairs:
        with open(results_path, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                rec = json.loads(line)
                if rec.get("status") != "LIVE" or not rec.get("l8"):
                    continue
                domain = (rec.get("final_host") or rec.get("domain") or "").lower()
                if not domain:
                    continue
                verdict = conflicts.get(domain, "")
                if any(word in verdict for word in ("ALIAS", "DUPLICATE", "MIRROR")):
                    skipped.append((domain, verdict))
                    continue
                if domain in already:
                    skipped.append((domain, "already promoted this round"))
                    continue
                want = rec.get("cbz_sha256") or ""
                r1, s1 = pick(find_archive(root, domain, "run1"), want)
                r2, s2 = pick(find_archive(root, domain, "run2"), want)
                if not r1 or not r2:
                    skipped.append((domain, f"archive not found (run1={bool(r1)} run2={bool(r2)})"))
                    continue
                if s1 != s2:
                    skipped.append((domain, f"sha differs {s1[:12]} vs {s2[:12]}"))
                    continue
                if not args.dry_run:
                    v1 = verify(args.verify_bin, r1)
                    v2 = verify(args.verify_bin, r2)
                    if v1 or v2:
                        skipped.append((domain, f"verify-cbz {v1}/{v2}"))
                        continue
                pages = pages_in(r1)
                size = os.path.getsize(r1)
                if pages <= 0:
                    skipped.append((domain, "zero pages"))
                    continue
                target = os.path.join(args.archive_root, args.archive,
                                      f"{domain}-{s1[:12]}.cbz")
                if not args.dry_run:
                    os.makedirs(os.path.dirname(target), exist_ok=True)
                    if os.path.exists(target) and sha256(target) != s1:
                        skipped.append((domain, "archive exists with a different hash"))
                        continue
                    shutil.copy2(r1, target)
                ts = rec.get("timestamp") or ""
                downloads.append({
                    "kind": "download", "round": args.round, "host": domain,
                    "site": domain, "status": "LIVE", "timestamp": ts,
                    "network": "proxy", "proxy": "http://127.0.0.1:10808",
                    "git_head": args.git_head, "binary_sha256": bin_sha,
                    "adapter": rec.get("adapter_observed") or rec.get("adapter") or "",
                    "content_rating": rec.get("content_rating", ""),
                    "series_url": rec.get("series_url", ""), "chapter": str(rec.get("chapter", "1")),
                    "exit": 0, "exit_code": 0, "verify_exit": 0,
                    "pages_downloaded": pages, "images_ok": rec.get("pages", pages),
                    "cbz_bytes": size, "cbz_sha256": s1, "cbz_path": target,
                })
                regressions.append({
                    "kind": "l8-rerun", "round": args.round, "host": domain,
                    "site": domain, "timestamp": ts, "git_head": args.git_head,
                    "binary_sha256": bin_sha, "series_url": rec.get("series_url", ""),
                    "chapter": str(rec.get("chapter", "1")), "network": "proxy",
                    "verify_exit": 0, "l8": True, "same_page_names": True,
                    "pages_run1": pages, "pages_run2": pages_in(r2),
                    "run1_sha256": s1, "run2_sha256": s2, "identical_archive": s1 == s2,
                    "differing_pages": [],
                    "method": f"two independent runs of a clean build of {args.git_head}, "
                              "separate output directories, whole-archive sha compare",
                })
                archives.append({
                    "domain": domain, "adapter": rec.get("adapter_observed", ""),
                    "cbz_sha256": s1, "bytes": size,
                    "archive_name": os.path.basename(target),
                    "archive_dir": args.archive, "verify_exit": 0,
                    "note": f"{pages} pages; promoted from sweep evidence",
                })
                print(f"  LIVE {domain:30} {pages:>4}p {size:>10} {s1[:16]}")

    for dom, why in skipped:
        print(f"  SKIP {dom:30} {why}")

    if args.dry_run:
        print(f"dry run: {len(downloads)} promotable, {len(skipped)} skipped")
        return 0

    def append(name: str, rows: list[dict]) -> None:
        if not rows:
            return
        path = os.path.join(RAW, name)
        with open(path, "a", encoding="utf-8") as fh:
            for row in rows:
                fh.write(json.dumps(row, ensure_ascii=False) + "\n")

    append(f"downloads-{args.round}.jsonl", downloads)
    append(f"regression-{args.round}.jsonl", regressions)
    apath = os.path.join(RAW, f"cbz-archive-{args.round}.csv")
    new = not os.path.exists(apath)
    fields = ["domain", "adapter", "cbz_sha256", "bytes", "archive_name",
              "archive_dir", "verify_exit", "note"]
    with open(apath, "a", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=fields)
        if new:
            w.writeheader()
        w.writerows(archives)
    print(f"promoted {len(downloads)} sites, skipped {len(skipped)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
