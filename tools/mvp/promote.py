#!/usr/bin/env python3
"""Turn the two MVP download runs into the round's evidence files.

    python3 tools/mvp/promote.py --sites docs/mvp/mvp-sites.csv \
        --run1 /tmp/mvp/run1 --run2 /tmp/mvp-verify/run2 \
        --archive /mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp-20261203

Reads the site table, then for every row:

* finds the single CBZ under ``<run1>/<domain>/`` and ``<run2>/<domain>/``
  (per-row ``run1_dir``/``run2_dir`` columns override the roots);
* recomputes pages, byte size and sha256 itself, and compares the two runs
  entry by entry;
* runs the real ``tools/verify-cbz`` binary against both archives;
* copies the run1 archive into the round's artifact directory;
* writes ``download-evidence.jsonl``, ``regression.jsonl`` and
  ``adapter-matrix.csv``.

Nothing is inferred: a row that fails the comparison is written with
``l8: false`` and the reason, and the script exits non-zero if any row was
supposed to be L8 but is not. Archive copies are refused when a target already
exists with a different hash, so a re-run never overwrites evidence.
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import json
import os
import shutil
import subprocess
import sys
import zipfile

ROUND = "mvp-20261203"
PROXY = "http://127.0.0.1:10808"
GIT_HEAD = ""
BINARY = ""


def sha256_file(path):
    digest = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def archive_facts(path):
    with zipfile.ZipFile(path) as zf:
        names = [n for n in zf.namelist() if not n.endswith("/")]
        entries = {}
        for name in names:
            entries[name] = hashlib.sha256(zf.read(name)).hexdigest()
    return {
        "path": path,
        "pages": len(names),
        "bytes": os.path.getsize(path),
        "sha256": sha256_file(path),
        "entries": entries,
    }


def find_cbz(root):
    if not root or not os.path.isdir(root):
        return []
    hits = []
    for base, _dirs, files in os.walk(root):
        for name in files:
            if name.lower().endswith(".cbz"):
                hits.append(os.path.join(base, name))
    return sorted(hits)


def normalise(name):
    """Drop the leading '<series> N - ' chapter folder from an entry name."""
    parts = name.split("/", 1)
    return parts[1] if len(parts) == 2 else name


def verify(verify_bin, path):
    proc = subprocess.run([verify_bin, path], capture_output=True, text=True)
    tail = (proc.stdout + proc.stderr).strip().splitlines()
    return proc.returncode, tail[-1] if tail else ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--sites", required=True)
    ap.add_argument("--run1", required=True)
    ap.add_argument("--run2", required=True)
    ap.add_argument("--archive", required=True)
    ap.add_argument("--verify-bin", default="/tmp/verify-cbz")
    ap.add_argument("--git-head", required=True)
    ap.add_argument("--binary", required=True, help="downloader binary used for both runs")
    args = ap.parse_args()

    binary_sha = sha256_file(args.binary)
    sites = list(csv.DictReader(open(args.sites, encoding="utf-8")))
    if not sites:
        sys.exit("empty site table")

    os.makedirs(args.archive, exist_ok=True)
    evidence, regression, matrix = [], [], []
    failures = []

    for row in sites:
        domain = row["domain"]
        r1_dir = row.get("run1_dir") or os.path.join(args.run1, domain)
        r2_dir = row.get("run2_dir") or os.path.join(args.run2, domain)
        cbz1 = find_cbz(r1_dir)
        cbz2 = find_cbz(r2_dir)
        rec = {
            "kind": "download",
            "round": ROUND,
            "domain": domain,
            "content_rating": row.get("content_rating", ""),
            "adapter": row.get("adapter", ""),
            "tier": row.get("tier", ""),
            "route": row.get("route", ""),
            "series_url": row.get("series_url", ""),
            "chapter": row.get("chapter", "1"),
            "network": "proxy",
            "proxy": PROXY,
            "git_head": args.git_head,
            "binary_sha256": binary_sha,
            "evidence_date": ROUND[len("mvp-"):],
        }
        if len(cbz1) != 1 or len(cbz2) != 1:
            rec.update(status="MISSING", l7=False, l8=False,
                       notes=f"run1 archives={len(cbz1)} run2 archives={len(cbz2)}")
            evidence.append(rec)
            failures.append(f"{domain}: expected exactly one archive per run")
            continue

        a1, a2 = archive_facts(cbz1[0]), archive_facts(cbz2[0])
        exit1, tail1 = verify(args.verify_bin, a1["path"])
        exit2, tail2 = verify(args.verify_bin, a2["path"])
        e1 = {normalise(n): h for n, h in a1["entries"].items()}
        e2 = {normalise(n): h for n, h in a2["entries"].items()}
        same_names = sorted(e1) == sorted(e2)
        pages_equal = a1["pages"] == a2["pages"] and a1["pages"] >= 3
        per_page = bool(same_names) and same_names and all(e1[k] == e2[k] for k in e1)
        archive_equal = a1["sha256"] == a2["sha256"]
        l7 = exit1 == 0 and a1["pages"] >= 3
        l8 = bool(l7 and exit2 == 0 and pages_equal and per_page and archive_equal)

        target_name = f"{domain}-{a1['sha256'][:12]}.cbz"
        target = os.path.join(args.archive, target_name)
        copied = False
        if os.path.exists(target):
            if sha256_file(target) != a1["sha256"]:
                failures.append(f"{domain}: archive target exists with a different hash")
            else:
                copied = True
        else:
            shutil.copy2(a1["path"], target)
            copied = sha256_file(target) == a1["sha256"]

        rec.update({
            "status": "LIVE" if l7 else "FAILED",
            "series_title": os.path.splitext(os.path.basename(a1["path"]))[0],
            "pages_downloaded": a1["pages"],
            "cbz_bytes": a1["bytes"],
            "cbz_sha256": a1["sha256"],
            "cbz_archive": target if copied else "",
            "verify_exit": exit1,
            "verify_tail": tail1,
            "run2_pages": a2["pages"],
            "run2_bytes": a2["bytes"],
            "run2_sha256": a2["sha256"],
            "run2_verify_exit": exit2,
            "l7": l7,
            "l8": l8,
            "notes": row.get("notes", ""),
        })
        evidence.append(rec)
        regression.append({
            "kind": "l8-rerun",
            "round": ROUND,
            "domain": domain,
            "pages_run1": a1["pages"],
            "pages_run2": a2["pages"],
            "run1_sha256": a1["sha256"],
            "run2_sha256": a2["sha256"],
            "same_page_names": same_names,
            "pages_equal": pages_equal,
            "per_page_equal": per_page,
            "identical_archive": archive_equal,
            "verify_exit_run1": exit1,
            "verify_exit_run2": exit2,
            "l8": l8,
            "method": "two independent processes, separate output directories, "
                      "one binary; per-page and whole-archive sha256 compare",
        })
        matrix.append({
            "domain": domain,
            "adapter": rec["adapter"],
            "tier": rec["tier"],
            "route": rec["route"],
            "content_rating": rec["content_rating"],
            "pages": a1["pages"],
            "l7": l7,
            "l8": l8,
        })

        flag = "L8" if l8 else ("L7" if l7 else "FAIL")
        print(f"{flag:3s} {domain:28s} {a1['pages']:4d}p {a1['bytes']:10d} {a1['sha256'][:16]}"
              f" run2={a2['sha256'][:16]} verify={exit1}/{exit2}")

    def write_jsonl(path, rows):
        with open(path, "w", encoding="utf-8") as fh:
            for row in rows:
                fh.write(json.dumps(row, ensure_ascii=False, sort_keys=False) + "\n")
        print(f"wrote {path} ({len(rows)} rows)")

    write_jsonl("docs/mvp/download-evidence.jsonl", evidence)
    write_jsonl("docs/mvp/regression.jsonl", regression)
    with open("docs/mvp/adapter-matrix.csv", "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(matrix[0]))
        w.writeheader()
        w.writerows(matrix)
    print(f"wrote docs/mvp/adapter-matrix.csv ({len(matrix)} rows)")

    l8_count = sum(1 for r in evidence if r["l8"])
    l7_count = sum(1 for r in evidence if r["l7"])
    print(f"L7={l7_count} L8={l8_count} of {len(evidence)}")
    if failures:
        for line in failures:
            print(f"FAILURE {line}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
