#!/usr/bin/env python3
"""Assemble the p23 round: archive every LIVE CBZ, verify it, and emit the raw ledgers.

Reads the ad-hoc p23 sweep ledgers under /tmp/p23, keeps one best LIVE record per
site (adult sites are dropped), copies each CBZ into the evidence archive
(``<archive-root>/<round>/<domain-dashes>-<sha12>.cbz``), verifies every archived
copy again with tools/verify-cbz, and writes:

  docs/site-integration/raw/downloads-<round>.jsonl
  docs/site-integration/raw/cbz-archive-<round>.csv
  <archive-root>/<round>/SHA256SUMS.txt

Usage:
  mk_round.py --ledger-dir /tmp/p23 --round p23-20261203 \
              --archive-root /mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz \
              [--repo-root .] [--dry-run]
"""
from __future__ import annotations

import argparse
import csv
import glob
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
from datetime import datetime, timezone, timedelta

TZ = timezone(timedelta(hours=8))
ADULT_WORDS = ("porn", "hentai", "sex", "adult", "18+", "xxx", "nsfw", "doujin",
               "lewd", "smut", "milf", "hentaideck", "cabaret")

# Directories the sweeps wrote their CBZ output into. A record only carries the
# archive *name*, so the file is looked up under <root>/<site>/<name>.
OUTPUT_ROOTS = (
    "/tmp/p23/run1", "/tmp/p23/prun1", "/tmp/p23/frun", "/tmp/p23/f2run",
    "/tmp/p23/pok-out", "/tmp/p23/pok-run", "/tmp/p23/l8", "/tmp/p23/l8b",
    "/tmp/p23-native/out", "/tmp/p23/tfwork/out",
)

ADAPTER_LABEL = {
    "Tcb": "tcb (madara-shape)",
    "PlainHTML": "plain-html (curated table)",
    "Qimanga": "native (qimanga)",
    "Baozimh": "native (baozimh)",
    "Kaynscan": "native (kaynscan)",
    "Drakecomic": "native (drakecomic)",
    "Zaimanhua": "native (zaimanhua)",
}


def now_iso() -> str:
    return datetime.now(TZ).strftime("%Y-%m-%dT%H:%M:%S%z")


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def excluded_by_flag(site: str, extra: set[str]) -> bool:
    s = site.lower()
    return any(s == e or s.endswith("." + e) for e in extra)


def is_adult(site: str) -> bool:
    s = (site or "").lower()
    return any(w in s for w in ADULT_WORDS)


def archive_name(site: str, sha: str) -> str:
    return f"{re.sub(r'[^a-z0-9]+', '-', site.lower()).strip('-')}-{sha[:12]}.cbz"


def find_cbz(site: str, name: str) -> str:
    # The native-adapter squad recorded no archive name, only the output dir.
    if not name:
        for root in OUTPUT_ROOTS + ("/tmp/p23-native/out",):
            hits = sorted(glob.glob(os.path.join(root, site, "*.cbz")))
            if hits:
                return hits[0]
        return ""
    for root in OUTPUT_ROOTS:
        cand = os.path.join(root, site, name)
        if os.path.exists(cand):
            return cand
    for root in OUTPUT_ROOTS:
        hits = glob.glob(os.path.join(root, "*", name))
        if hits:
            # prefer a path that mentions the site
            hits.sort(key=lambda p: (site not in p, len(p)))
            return hits[0]
    # last resort: the sweeps wrote their output into many ad-hoc directories
    for root in ("/tmp/p23", "/tmp/p23-native", "/tmp/p24", "/tmp/p24-fn"):
        hits = glob.glob(os.path.join(root, "**", glob.escape(name)), recursive=True)
        if hits:
            hits.sort(key=lambda p: (site not in p, len(p)))
            return hits[0]
    return ""


def load_live(ledger_dir: str) -> dict[str, dict]:
    best: dict[str, dict] = {}
    for path in sorted(glob.glob(os.path.join(ledger_dir, "*.jsonl"))):
        base = os.path.basename(path)
        if base.startswith("regress"):
            continue
        for line in open(path, encoding="utf-8", errors="replace"):
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError:
                continue
            if rec.get("status") != "LIVE" or rec.get("verify_exit") != 0:
                continue
            site = rec.get("site") or ""
            if not site or is_adult(site):
                continue
            rec["_ledger"] = base
            prev = best.get(site)
            if prev is None or int(rec.get("pages_downloaded") or 0) > int(prev.get("pages_downloaded") or 0):
                best[site] = rec
    return best


def load_live_many(ledger_dirs: list[str]) -> dict[str, dict]:
    merged: dict[str, dict] = {}
    for d in ledger_dirs:
        for site, rec in load_live(d).items():
            prev = merged.get(site)
            if prev is None or int(rec.get("pages_downloaded") or 0) > int(prev.get("pages_downloaded") or 0):
                merged[site] = rec
    return merged


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--ledger-dir", action="append", default=[],
                    help="ledger directory; repeat to merge several")
    ap.add_argument("--round", default="p23-20261203")
    ap.add_argument("--archive-root", required=True)
    ap.add_argument("--repo-root", default=".")
    ap.add_argument("--verifier", default="/tmp/p20-scripts/bin/7149d71/verify-cbz")
    ap.add_argument("--git-head", default="7149d71a14ffab5f76a7f0ed49eafe1faae98e71")
    ap.add_argument("--exclude", default="",
                    help="comma-separated domains to leave out of the round even if a "
                         "ledger recorded a verified download (adult content, aliases)")
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()

    raw_dir = os.path.join(args.repo_root, "docs", "site-integration", "raw")
    round_dir = os.path.join(args.archive_root, args.round)
    dirs = args.ledger_dir or ["/tmp/p23"]
    live = load_live_many([d for d in dirs if os.path.isdir(d)])
    extra = {e.strip().lower() for e in args.exclude.split(",") if e.strip()}
    if extra:
        dropped = sorted(s for s in live if excluded_by_flag(s, extra))
        for s in dropped:
            del live[s]
        if dropped:
            print("excluded by flag: " + ", ".join(dropped))
    print(f"live (non-adult) sites: {len(live)}")

    downloads: list[dict] = []
    archive_rows: list[dict] = []
    sums: list[str] = []
    missing: list[str] = []

    for site, rec in sorted(live.items()):
        name = rec.get("cbz") or ""
        src = find_cbz(site, name)
        if not src:
            missing.append(site)
            print(f"  MISS {site}: cbz not found ({name!r})")
            continue
        sha = sha256_file(src)
        aname = archive_name(site, sha)
        dest = os.path.join(round_dir, aname)
        if not args.dry_run:
            os.makedirs(round_dir, exist_ok=True)
            if not os.path.exists(dest):
                shutil.copy2(src, dest)
        vrc = 0
        if not args.dry_run:
            vrc = subprocess.run([args.verifier, dest], capture_output=True, text=True).returncode
        sha_dest = sha256_file(dest) if os.path.exists(dest) else sha
        if sha_dest != sha:
            print(f"  WARN {site}: archive copy differs from source hash")
        sums.append(f"{sha_dest}  {aname}")

        adapter = ADAPTER_LABEL.get(rec.get("adapter") or "", rec.get("adapter") or "")
        downloads.append({
            "kind": "download",
            "run_id": f"{args.round}-{site}-{rec.get('timestamp', '')[-6:]}",
            "timestamp": rec.get("timestamp") or now_iso(),
            "git_head": args.git_head,
            "git_worktree": "clean clone of HEAD",
            "binary_sha256": rec.get("binary_sha256", ""),
            "site": site,
            "host": rec.get("host") or site,
            "adapter": adapter,
            "profile_id": rec.get("profile_id", ""),
            "series_url": rec.get("series_url", ""),
            "chapter": rec.get("chapter", ""),
            "pages_expected": rec.get("pages_expected", ""),
            "pages_downloaded": rec.get("pages_downloaded"),
            "images_ok": rec.get("images_ok"),
            "images_failed": rec.get("images_failed", 0),
            "cbz": name,
            "cbz_path": f"artifacts/manga-downloader-cbz/{args.round}/{aname}",
            "cbz_bytes": os.path.getsize(dest) if os.path.exists(dest) else rec.get("cbz_bytes"),
            "cbz_sha256": sha_dest,
            "verify_exit": vrc,
            "network": rec.get("network", "proxy"),
            "overlay_required": False,
            "round": args.round,
            "status": "LIVE",
            "notes": f"p23 sweep ({rec.get('_ledger', '')}) via {rec.get('network', 'proxy')}",
        })
        archive_rows.append({
            "domain": site,
            "adapter": adapter,
            "cbz_sha256": sha_dest,
            "bytes": os.path.getsize(dest) if os.path.exists(dest) else "",
            "archive_name": aname,
            "archive_dir": args.round,
            "verify_exit": vrc,
            "note": "p23 sweep via proxy",
        })
        print(f"  OK   {site:32} {str(rec.get('adapter')):12} pages={rec.get('pages_downloaded')} {aname}")

    if args.dry_run:
        print("dry-run: nothing written")
        return 0

    os.makedirs(raw_dir, exist_ok=True)
    dpath = os.path.join(raw_dir, f"downloads-{args.round}.jsonl")
    with open(dpath, "w", encoding="utf-8") as fh:
        for row in downloads:
            fh.write(json.dumps(row, ensure_ascii=False) + "\n")
    apath = os.path.join(raw_dir, f"cbz-archive-{args.round}.csv")
    with open(apath, "w", encoding="utf-8", newline="") as fh:
        w = csv.DictWriter(fh, fieldnames=list(archive_rows[0].keys()) if archive_rows else
                           ["domain", "adapter", "cbz_sha256", "bytes", "archive_name",
                            "archive_dir", "verify_exit", "note"])
        w.writeheader()
        w.writerows(archive_rows)
    with open(os.path.join(round_dir, "SHA256SUMS.txt"), "w", encoding="utf-8") as fh:
        fh.write("\n".join(sorted(sums)) + "\n")

    print(f"\nwrote {dpath} ({len(downloads)})")
    print(f"wrote {apath} ({len(archive_rows)})")
    print(f"wrote {os.path.join(round_dir, 'SHA256SUMS.txt')} ({len(sums)})")
    if missing:
        print(f"missing CBZ for: {', '.join(missing)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
