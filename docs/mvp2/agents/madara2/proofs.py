#!/usr/bin/env python3
"""Rebuild proofs.jsonl from the proof runs already on disk.

For every run-*/ directory holding a .cbz:
  - find the archive, its size, page count (image entries) and sha256;
  - run `go run ./tools/verify-cbz` from the repo root and record exit + last line;
  - record which series and which domain the run belongs to.

It also re-runs the *stock* release-candidate binary on two of the proven
series URLs, so the "stock refuses, patched build downloads" pair is captured
in the same file as the proof. Nothing is downloaded by the stock binary: it
stops at identification.

Run from docs/mvp2/agents/madara2/:  python3 proofs.py
"""
import hashlib
import json
import os
import re
import subprocess
import zipfile

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
GO = "/home/larva/.local/go/bin/go"
STOCK = "/tmp/mvp2-rc5/linux-amd64/manga-downloader"
PROXY = "http://127.0.0.1:10808"

cand = {c["domain"]: c for c in json.load(open(os.path.join(HERE, "candidates.json")))}

RUNS = {
    "run-zaza-p1": ("zazamanga.com", "bin/md-patch-a"),
    "run-zaza-p2": ("zazamanga.com", "bin/md-patch-a"),
    "run-clan-p1": ("clanmanhwa.com", "bin/md-patch-b"),
    "run-clan-p2": ("clanmanhwa.com", "bin/md-patch-b"),
    "run-zin-p1": ("zinmanga.net", "bin/md-patch-b"),
}

IMG_EXT = (".jpg", ".jpeg", ".png", ".webp", ".gif")


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def pages(path):
    with zipfile.ZipFile(path) as z:
        return sum(1 for n in z.namelist() if n.lower().endswith(IMG_EXT))


def verify(paths):
    p = subprocess.run(
        [GO, "run", "./tools/verify-cbz", *paths],
        cwd=REPO, capture_output=True, text=True, timeout=600,
    )
    out = (p.stdout + p.stderr).strip().splitlines()
    return p.returncode, (out[-1] if out else "")


def stock(url):
    p = subprocess.run(
        [STOCK, url, "1", "-f", "cbz", "-o", os.path.join(HERE, "run-stock"),
         "-x", PROXY, "-r", "1", "--timeout", "5m"],
        cwd=REPO, capture_output=True, text=True, timeout=900,
    )
    err = [l for l in (p.stderr + p.stdout).strip().splitlines() if l.strip()]
    return {"url": url, "exit": p.returncode, "stderr_tail": err[-2:] if err else []}


rows = []
per_run = {}
for run, (domain, binary) in RUNS.items():
    d = os.path.join(HERE, run)
    cbz = sorted(os.path.join(d, f) for f in os.listdir(d) if f.endswith(".cbz"))
    per_run[run] = cbz

for run, cbz in per_run.items():
    domain, binary = RUNS[run]
    code, last = verify(cbz)
    for path in cbz:
        rows.append({
            "kind": "download-proof",
            "domain": domain,
            "series_url": cand[domain]["series_url"],
            "run_dir": os.path.relpath(os.path.dirname(path), HERE),
            "binary": binary,
            "file": os.path.basename(path),
            "bytes": os.path.getsize(path),
            "pages": pages(path),
            "sha256": sha256(path),
            "verify_cbz_exit": code,
            "verify_cbz_last": last,
        })

stock_runs = [stock(cand["zazamanga.com"]["series_url"]), stock(cand["clanmanhwa.com"]["series_url"])]

with open(os.path.join(HERE, "proofs.jsonl"), "w", encoding="utf-8") as f:
    for r in rows:
        f.write(json.dumps(r, ensure_ascii=False) + "\n")
    for r in stock_runs:
        f.write(json.dumps({"kind": "stock-rc-refusal", **r}, ensure_ascii=False) + "\n")

for r in rows:
    print(f"{r['domain']:16} {r['file'][:60]:62} {r['pages']:4}p {r['bytes']:9} {r['sha256']}")
print("verify-cbz:", code, last)
for r in stock_runs:
    print("stock:", r["url"], r["exit"], r["stderr_tail"])
