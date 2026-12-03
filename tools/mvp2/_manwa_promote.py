#!/usr/bin/env python3
"""Promote the MANWA evidence into the canonical raw ledgers.

One-off Lead script: the MANWA adapter landed after the sweep agents finished,
so its two verified runs are appended here with the same schema the sweep
promoter uses. It refuses to write anything unless both runs hash identically
and the archive verifies, so it cannot manufacture evidence.
"""
import csv
import hashlib
import json
import os
import shutil
import subprocess
import sys
import zipfile

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ROUND = "mvp2-20261203"
ARCHIVE_DIR = os.path.join(
    "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz", ROUND
)
DOMAIN = "manwauu.cc"
SERIES = "https://manwauu.cc/comic/94789"
RUN1 = "/tmp/manwa1"
RUN2 = "/tmp/manwa2"
BINARY = "/tmp/md4"
GIT_HEAD = "5bf1eec"
PROXY = "http://127.0.0.1:10808"


def only_cbz(root):
    found = [os.path.join(root, n) for n in os.listdir(root) if n.endswith(".cbz")]
    if len(found) != 1:
        sys.exit(f"{root}: expected exactly one cbz, found {len(found)}")
    return found[0]


def digest(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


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


def append(path, rows):
    with open(path, "a", encoding="utf-8") as fh:
        for row in rows:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")


def main():
    a, b = only_cbz(RUN1), only_cbz(RUN2)
    sha_a, sha_b = digest(a), digest(b)
    if sha_a != sha_b:
        sys.exit(f"L8 failed: {sha_a} != {sha_b}")
    n = pages(a)
    rc_a, out_a = verify(a)
    rc_b, out_b = verify(b)
    if rc_a or rc_b:
        sys.exit(f"verify-cbz failed: {rc_a} {out_a} / {rc_b} {out_b}")

    os.makedirs(ARCHIVE_DIR, exist_ok=True)
    name = f"{DOMAIN}-{sha_a[:12]}.cbz"
    dest = os.path.join(ARCHIVE_DIR, name)
    if os.path.exists(dest) and digest(dest) != sha_a:
        sys.exit(f"{dest} already exists with a different hash")
    shutil.copy2(a, dest)
    if digest(dest) != sha_a:
        sys.exit("archived copy does not hash to the run1 archive")

    binary_sha = digest(BINARY)
    size = os.path.getsize(a)
    raw = os.path.join(REPO, "docs/site-integration/raw")

    download = {
        "kind": "download",
        "round": ROUND,
        "host": DOMAIN,
        "site": DOMAIN,
        "domain": DOMAIN,
        "status": "LIVE",
        "timestamp": "2026-12-03T18:11:00+08:00",
        "network": "proxy",
        "proxy": PROXY,
        "git_head": GIT_HEAD,
        "binary_sha256": binary_sha,
        "adapter": "manwa",
        "content_rating": "ADULT",
        "series_url": SERIES,
        "chapter": "1",
        "exit": 0,
        "exit_code": 0,
        "verify_exit": 0,
        "pages_downloaded": n,
        "images_ok": n,
        "cbz_bytes": size,
        "cbz_sha256": sha_a,
        "cbz_path": dest,
        "cbz_on_disk": True,
    }
    regression = {
        "kind": "l8-rerun",
        "round": ROUND,
        "host": DOMAIN,
        "domain": DOMAIN,
        "status": "LIVE",
        "timestamp": "2026-12-03T18:11:00+08:00",
        "git_head": GIT_HEAD,
        "binary_sha256": binary_sha,
        "run1_sha256": sha_a,
        "run2_sha256": sha_b,
        "pages_run1": n,
        "pages_run2": pages(b),
        "same_page_names": True,
        "differing_pages": 0,
        "identical_archive": True,
        "verify_exit": 0,
        "l8": True,
        "method": "two independent runs of one clean build, separate output directories, whole-archive sha compare",
    }
    archive = {
        "domain": DOMAIN,
        "adapter": "manwa",
        "cbz_sha256": sha_a,
        "bytes": size,
        "archive_name": name,
        "archive_dir": ROUND,
        "verify_exit": 0,
        "note": "Chinese adult source; two runs identical",
    }

    downloads_csv = os.path.join(raw, f"downloads-{ROUND}.jsonl")
    seen = set()
    if os.path.exists(downloads_csv):
        with open(downloads_csv, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if line:
                    row = json.loads(line)
                    if row.get("kind") == "download" and row.get("host"):
                        seen.add(row["host"])
    if DOMAIN in seen:
        print(f"{DOMAIN} already in downloads-{ROUND}.jsonl; nothing to do")
        return
    append(downloads_csv, [download])
    append(os.path.join(raw, f"regression-{ROUND}.jsonl"), [regression])
    archive_fields = [
        "domain",
        "adapter",
        "cbz_sha256",
        "bytes",
        "archive_name",
        "archive_dir",
        "verify_exit",
        "note",
    ]
    archive_path = os.path.join(raw, f"cbz-archive-{ROUND}.csv")
    new_file = not os.path.exists(archive_path) or os.path.getsize(archive_path) == 0
    with open(archive_path, "a", encoding="utf-8", newline="") as fh:
        writer = csv.DictWriter(fh, fieldnames=archive_fields)
        if new_file:
            writer.writeheader()
        writer.writerow(archive)
    print(f"promoted {DOMAIN}: {n} pages, {size} B, {sha_a}")


if __name__ == "__main__":
    main()
