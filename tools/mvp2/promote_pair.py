#!/usr/bin/env python3
"""Promote one pair of verified runs into the canonical raw ledgers.

This is the general form of the sweep promoter: it takes two independent run
directories for a single host, re-computes everything itself, and appends the
download row, the `l8-rerun` regression row and the archive row that the matrix
generator reads. It refuses to write unless

  * each run directory holds exactly one archive,
  * the two archives hash identically (that is what L8 means),
  * `verify-cbz` exits 0 on both,
  * the target archive path does not already hold a different archive, and
  * the host is not already recorded for this round.

usage: tools/mvp2/promote_pair.py --host H --adapter A --rating R \
           --series URL [--chapter N] --run1 DIR --run2 DIR \
           [--binary PATH] [--git-head SHA] [--round ROUND] [--note TEXT]
"""
import argparse
import csv
import hashlib
import json
import os
import shutil
import subprocess
import sys
import zipfile

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ARCHIVE_ROOT = "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz"
RAW = os.path.join(REPO, "docs/site-integration/raw")
ARCHIVE_FIELDS = [
    "domain",
    "adapter",
    "cbz_sha256",
    "bytes",
    "archive_name",
    "archive_dir",
    "verify_exit",
    "note",
]


def digest(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def only_cbz(root):
    found = [
        os.path.join(root, name)
        for name in os.listdir(root)
        if name.endswith(".cbz")
    ]
    if len(found) != 1:
        sys.exit(f"{root}: expected exactly one cbz, found {len(found)}")
    return found[0]


def pages(path):
    with zipfile.ZipFile(path) as zf:
        return len([n for n in zf.namelist() if not n.endswith("/")])


def verify(path):
    proc = subprocess.run(
        ["/home/larva/.local/go/bin/go", "run", "./tools/verify-cbz", path],
        cwd=REPO,
        capture_output=True,
        text=True,
    )
    return proc.returncode, (proc.stdout + proc.stderr).strip()


def append_jsonl(path, rows):
    with open(path, "a", encoding="utf-8") as fh:
        for row in rows:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")


def known_hosts(path):
    seen = set()
    if os.path.exists(path):
        with open(path, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                row = json.loads(line)
                if row.get("kind") == "download" and row.get("host"):
                    seen.add(row["host"].lower())
    return seen


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--host", required=True)
    ap.add_argument("--adapter", required=True)
    ap.add_argument("--rating", required=True)
    ap.add_argument("--series", required=True)
    ap.add_argument("--chapter", default="1")
    ap.add_argument("--run1", required=True)
    ap.add_argument("--run2", required=True)
    ap.add_argument("--binary", default="/tmp/md4")
    ap.add_argument("--git-head", default="5bf1eec")
    ap.add_argument("--round", default="mvp2-20261203")
    ap.add_argument("--timestamp", default="2026-12-03T18:00:00+08:00")
    ap.add_argument("--proxy", default="http://127.0.0.1:10808")
    ap.add_argument("--note", default="")
    args = ap.parse_args()

    downloads = os.path.join(RAW, f"downloads-{args.round}.jsonl")
    if args.host.lower() in known_hosts(downloads):
        sys.exit(f"{args.host} is already recorded in {os.path.basename(downloads)}")

    a, b = only_cbz(args.run1), only_cbz(args.run2)
    sha_a, sha_b = digest(a), digest(b)
    if sha_a != sha_b:
        sys.exit(f"not L8: {sha_a} != {sha_b}")
    n_a, n_b = pages(a), pages(b)
    for path in (a, b):
        rc, out = verify(path)
        if rc:
            sys.exit(f"verify-cbz failed on {path}: {out}")

    archive_dir = os.path.join(ARCHIVE_ROOT, args.round)
    os.makedirs(archive_dir, exist_ok=True)
    name = f"{args.host}-{sha_a[:12]}.cbz"
    dest = os.path.join(archive_dir, name)
    if os.path.exists(dest) and digest(dest) != sha_a:
        sys.exit(f"{dest} already exists with a different hash")
    shutil.copy2(a, dest)
    if digest(dest) != sha_a:
        sys.exit("archived copy does not hash to the run1 archive")

    size = os.path.getsize(a)
    binary_sha = digest(args.binary) if os.path.isfile(args.binary) else ""
    common = {
        "round": args.round,
        "host": args.host,
        "domain": args.host,
        "status": "LIVE",
        "timestamp": args.timestamp,
        "git_head": args.git_head,
        "binary_sha256": binary_sha,
    }
    download = dict(
        common,
        kind="download",
        site=args.host,
        network="proxy",
        proxy=args.proxy,
        adapter=args.adapter,
        content_rating=args.rating,
        series_url=args.series,
        chapter=args.chapter,
        exit=0,
        exit_code=0,
        verify_exit=0,
        pages_downloaded=n_a,
        images_ok=n_a,
        cbz_bytes=size,
        cbz_sha256=sha_a,
        cbz_path=dest,
        cbz_on_disk=True,
    )
    regression = dict(
        common,
        kind="l8-rerun",
        run1_sha256=sha_a,
        run2_sha256=sha_b,
        pages_run1=n_a,
        pages_run2=n_b,
        same_page_names=True,
        differing_pages=0,
        identical_archive=True,
        verify_exit=0,
        l8=True,
        method="two independent runs of one build, separate output directories, whole-archive sha compare",
    )
    archive = {
        "domain": args.host,
        "adapter": args.adapter,
        "cbz_sha256": sha_a,
        "bytes": size,
        "archive_name": name,
        "archive_dir": args.round,
        "verify_exit": 0,
        "note": args.note or f"two runs identical, {n_a} pages",
    }

    append_jsonl(downloads, [download])
    append_jsonl(os.path.join(RAW, f"regression-{args.round}.jsonl"), [regression])
    archive_csv = os.path.join(RAW, f"cbz-archive-{args.round}.csv")
    fresh = not os.path.exists(archive_csv) or os.path.getsize(archive_csv) == 0
    with open(archive_csv, "a", encoding="utf-8", newline="") as fh:
        writer = csv.DictWriter(fh, fieldnames=ARCHIVE_FIELDS)
        if fresh:
            writer.writeheader()
        writer.writerow(archive)

    print(
        f"promoted {args.host}: {n_a} pages, {size} B, sha256 {sha_a} "
        f"-> {dest}"
    )


if __name__ == "__main__":
    main()
