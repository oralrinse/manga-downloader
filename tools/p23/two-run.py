#!/usr/bin/env python3
"""P23 L8 proof: two independent runs of the same clean-clone build -> whole-archive compare.

Both runs download the *same* chapter from the same series into two different,
freshly created output directories, each CBZ is verified by tools/verify-cbz, and
the whole-archive SHA256 plus the per-page hashes are compared. A site only gets
``l8: true`` when both verifies pass, the archives are byte-identical and no page
differs. Nothing is ever copied from run 1 into run 2.

Input is a JSON list of jobs on stdin or a file:
  [{"site": "example.com", "series_url": "https://example.com/manga/x/", "chapter": "1"}]

Usage: two-run.py --jobs jobs.json --ledger regression-p23.jsonl --workdir /tmp/p23/l8
                  --round p23-20261203 --git-head H --binary-sha256 S [--proxy P]
"""
from __future__ import annotations

import argparse
import hashlib
import json
import re
import shutil
import subprocess
import sys
import time
import zipfile
from datetime import datetime, timezone, timedelta
from pathlib import Path

TZ = timezone(timedelta(hours=8))


def now_iso() -> str:
    return datetime.now(TZ).strftime("%Y-%m-%dT%H:%M:%S%z")


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def page_hashes(cbz: Path) -> dict[str, str]:
    out = {}
    with zipfile.ZipFile(cbz) as z:
        for name in z.namelist():
            if name.endswith("/"):
                continue
            out[name] = hashlib.sha256(z.read(name)).hexdigest()
    return out


def cbz_page_count(cbz: Path) -> int:
    """Count archive entries that are files, i.e. the real page count.

    tools/verify-cbz only prints ``OK <path>`` on success, so its output
    carries no page number; the archive itself is the only honest source.
    """
    try:
        with zipfile.ZipFile(cbz) as z:
            return sum(1 for n in z.namelist() if not n.endswith("/"))
    except (OSError, zipfile.BadZipFile):
        return 0


def verify(cbz: Path, verifier: str) -> tuple[int, int]:
    p = subprocess.run([verifier, str(cbz)], capture_output=True, text=True)
    text = (p.stdout or "") + (p.stderr or "")
    m = re.search(r"pages[=:] ?(\d+)", text)
    if m:
        return p.returncode, int(m.group(1))
    return p.returncode, cbz_page_count(cbz)


def run_once(binary: str, job: dict, outdir: Path, args) -> tuple[Path | None, int, str]:
    if outdir.exists():
        shutil.rmtree(outdir, ignore_errors=True)
    outdir.mkdir(parents=True, exist_ok=True)
    cmd = [binary, job["series_url"], str(job.get("chapter", "1")), "-o", str(outdir),
           "-f", "cbz", "-r", "1", "-c", "1", "-C", "6", "--timeout", f"{args.max_seconds}s"]
    if args.proxy:
        cmd += ["-x", args.proxy]
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=args.max_seconds + 120)
    cbzs = sorted(outdir.glob("*.cbz"), key=lambda f: f.stat().st_mtime, reverse=True)
    return (cbzs[0] if cbzs else None), p.returncode, (p.stdout + p.stderr)[-400:]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--jobs", required=True)
    ap.add_argument("--ledger", required=True)
    ap.add_argument("--workdir", required=True)
    ap.add_argument("--round", required=True)
    ap.add_argument("--chromium", default="")  # unused, kept for symmetry
    ap.add_argument("--binary", default="/tmp/p20-scripts/bin/7149d71/manga-downloader")
    ap.add_argument("--verifier", default="/tmp/p20-scripts/bin/7149d71/verify-cbz")
    ap.add_argument("--proxy", default="")
    ap.add_argument("--git-head", default="")
    ap.add_argument("--binary-sha256", default="")
    ap.add_argument("--max-seconds", type=int, default=600)
    args = ap.parse_args()

    jobs = json.loads(Path(args.jobs).read_text(encoding="utf-8"))
    ledger = Path(args.ledger)
    ledger.parent.mkdir(parents=True, exist_ok=True)
    work = Path(args.workdir)

    for job in jobs:
        site = job["site"]
        base = work / site
        rec = {
            "kind": "l8-rerun",
            "site": site,
            "round": args.round,
            "git_head": args.git_head,
            "binary_sha256": args.binary_sha256,
            "chapter": str(job.get("chapter", "1")),
            "series_url": job["series_url"],
            "network": "proxy" if args.proxy else "direct",
            "timestamp": now_iso(),
            "method": "two independent runs of one clean-clone build of HEAD, separate output directories, whole-archive sha compare",
        }
        if args.proxy:
            rec["proxy"] = args.proxy
            rec["proxy_source"] = "--proxy-url"
        started = time.time()
        cbz1, rc1, tail1 = run_once(args.binary, job, base / "run1", args)
        cbz2, rc2, tail2 = run_once(args.binary, job, base / "run2", args)
        rec["elapsed_s"] = round(time.time() - started, 1)
        if not cbz1 or not cbz2:
            rec.update({"l8": False, "error": "one or both runs produced no cbz",
                        "rc1": rc1, "rc2": rc2, "tail1": tail1, "tail2": tail2})
        else:
            v1, p1 = verify(cbz1, args.verifier)
            v2, p2 = verify(cbz2, args.verifier)
            h1, h2 = sha256_file(cbz1), sha256_file(cbz2)
            ph1, ph2 = page_hashes(cbz1), page_hashes(cbz2)
            differing = [n for n in sorted(set(ph1) | set(ph2)) if ph1.get(n) != ph2.get(n)]
            rec.update({
                "run1_cbz": str(cbz1),
                "run2_cbz": str(cbz2),
                "run1_sha256": h1,
                "run2_sha256": h2,
                "pages_run1": p1,
                "pages_run2": p2,
                "same_page_names": sorted(ph1) == sorted(ph2),
                "differing_pages": len(differing),
                "differing_page_names": differing[:10],
                "identical_archive": h1 == h2,
                "verify_exit": max(v1, v2),
                "cbz_bytes": cbz1.stat().st_size,
                "l8": bool(v1 == 0 and v2 == 0 and h1 == h2 and not differing and rc1 == 0 and rc2 == 0),
                "rc1": rc1,
                "rc2": rc2,
            })
            if rec["l8"]:
                target = Path(job["archive_dir"]) if job.get("archive_dir") else None
                if target:
                    target.mkdir(parents=True, exist_ok=True)
                    dest = target / f"{site.replace('.', '-')}-{h1[:12]}.cbz"
                    if not dest.exists():
                        shutil.copy2(cbz1, dest)
                    rec["archive_path"] = str(dest)
        with ledger.open("a", encoding="utf-8") as f:
            f.write(json.dumps(rec, ensure_ascii=False) + "\n")
        print(f"L8={rec['l8']} {site:34s} diff={rec.get('differing_pages')} sha_equal={rec.get('identical_archive')}",
              flush=True)
    return 0


if __name__ == "__main__":
    sys.exit(main())
