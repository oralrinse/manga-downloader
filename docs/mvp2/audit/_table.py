import csv, hashlib, json, os, subprocess, sys

REPO = "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"
LEDGER = os.path.join(REPO, "docs/site-integration/raw/downloads-mvp2-20261203.jsonl")
rows = [json.loads(l) for l in open(LEDGER, encoding="utf-8") if l.strip()]
print("rows", len(rows))
print("| # | domain | pages | bytes | sha256 (recomputed) | verify |")
print("|---|--------|-------|-------|---------------------|--------|")
ok = 0
for i, r in enumerate(sorted(rows, key=lambda r: r["host"]), 1):
    p = r["cbz_path"]
    if not os.path.isabs(p):
        p = os.path.join(REPO, p)
    if not os.path.exists(p):
        # try archives root layout
        p = "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp2-20261203/" + os.path.basename(r.get("cbz_path", ""))
    h = hashlib.sha256(open(p, "rb").read()).hexdigest()
    size = os.path.getsize(p)
    v = subprocess.run(["/tmp/verify-cbz", p], capture_output=True, text=True)
    page = r.get("pages_downloaded") or r.get("pages")
    ok += (v.returncode == 0 and h == r["cbz_sha256"] and size == int(r["cbz_bytes"]))
    print(f"| {i} | {r['host']} | {page} | {size} | `{h}` | {v.returncode} |")
print("all_three_ok", ok)
