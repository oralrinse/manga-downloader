#!/usr/bin/env python3
"""P23 C1 driver: bundled declarative profile -> activate -> real chapter -> verified CBZ.

The bundle ships 682 declarative profiles, all disabled and unverified, and the
generic family adapters refuse a profile that is not enabled. This driver walks
the deliberate path for one profile at a time:

  1. ``profiles activate`` runs the real fetch chain (identify, title, chapter
     list, a few images) and, only when every step passes, enables that one
     profile in the *isolated* profile store.
  2. ``site-probe`` reports which adapter claimed the host and the first real
     chapter number (sites start at 0, 1 or something else entirely).
  3. a real download of that chapter, verified by tools/verify-cbz.

Every outcome is appended to a JSONL ledger, one record per site, never rewritten.

Usage:
  sweep_profiles.py --jobs jobs.json --ledger L --outdir D --round R
      [--store DIR] [--binary B] [--verifier V] [--probe P] [--proxy PX]
      [--git-head H] [--binary-sha256 S] [--max-seconds 420]
"""
from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import time
import zipfile
from datetime import datetime, timedelta, timezone
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from sweep import page_count, sha256  # noqa: E402

TZ = timezone(timedelta(hours=8))


def now_iso() -> str:
    return datetime.now(TZ).strftime("%Y-%m-%dT%H:%M:%S%z")


def run(cmd, timeout, env=None):
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout, env=env)
        return p.returncode, p.stdout, p.stderr
    except subprocess.TimeoutExpired:
        return 124, "", f"driver timeout after {timeout}s"


def probe(probe_bin: str, url: str, proxy: str, timeout: int) -> dict:
    cmd = [probe_bin, "-url", url, "-timeout", f"{timeout}s"]
    if proxy:
        cmd += ["-proxy", proxy]
    rc, out, err = run(cmd, timeout + 30)
    for line in out.splitlines():
        line = line.strip()
        if line.startswith("{") and '"url"' in line:
            try:
                return json.loads(line)
            except json.JSONDecodeError:
                continue
    return {"error": (err or out).strip()[-300:], "failed_step": "probe"}


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--jobs", required=True)
    ap.add_argument("--ledger", required=True)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--round", required=True)
    ap.add_argument("--store", default="/tmp/p23/store")
    ap.add_argument("--binary", default="/tmp/p20-scripts/bin/7149d71/manga-downloader")
    ap.add_argument("--verifier", default="/tmp/p20-scripts/bin/7149d71/verify-cbz")
    ap.add_argument("--probe", default="/tmp/p20-scripts/bin/7149d71/site-probe")
    ap.add_argument("--proxy", default="")
    ap.add_argument("--git-head", default="")
    ap.add_argument("--binary-sha256", default="")
    ap.add_argument("--max-seconds", type=int, default=420)
    args = ap.parse_args()

    env = dict(os.environ)
    env["XDG_CONFIG_HOME"] = args.store
    jobs = json.loads(Path(args.jobs).read_text(encoding="utf-8"))
    ledger = Path(args.ledger)
    ledger.parent.mkdir(parents=True, exist_ok=True)
    if not args.binary_sha256:
        args.binary_sha256 = sha256(Path(args.binary))

    for job in jobs:
        site = job["site"]
        rec = {
            "kind": "download",
            "site": site,
            "host": site,
            "round": args.round,
            "profile_id": job.get("profile_id", ""),
            "family": job.get("family", ""),
            "series_url": job["series_url"],
            "timestamp": now_iso(),
            "git_head": args.git_head,
            "binary_sha256": args.binary_sha256,
            "network": "proxy" if args.proxy else "direct",
        }
        if args.proxy:
            rec["proxy"] = args.proxy
            rec["proxy_source"] = "--proxy-url"

        started = time.time()
        cmd = [
            args.binary, "profiles", "activate",
            "--id", job["profile_id"],
            "--url", job["series_url"],
            "--authorization", "not-required",
            "--chapters", "1", "--images", "3",
        ]
        if args.proxy:
            # Sites that refuse this machine's egress IP answer 403 to the very
            # first request; activation has no other way in. The proxy is a
            # transport only: the anonymous fetch chain still has to pass.
            cmd += ["--proxy", args.proxy]
        rc, out, err = run(cmd, args.max_seconds, env)
        act_text = (out + err).strip()
        rec["activate_exit"] = rc
        rec["activate_tail"] = act_text.splitlines()[-4:]
        if rc != 0:
            rec["status"] = "ACTIVATE_FAILED"
            # The failure line is printed *before* cobra dumps the flag usage,
            # so taking the last line records cobra's help text instead of the
            # reason. Prefer the first line that actually states the problem.
            reason = ""
            for line in act_text.splitlines():
                stripped = line.strip()
                if stripped.startswith("Error:") or "verification failed" in stripped:
                    reason = stripped
                    break
            if reason.startswith("Error:"):
                reason = reason[len("Error:"):].strip()
            rec["notes"] = reason or (act_text.splitlines()[-1] if act_text else "activate failed")
            rec["elapsed_s"] = round(time.time() - started, 1)
            _append(ledger, rec)
            print(f"{rec['status']:16s} {site:32s} {rec['notes'][:80]}", flush=True)
            continue
        m = re.search(r"chapters\s+(\d+), pages\s+(\d+)", act_text)
        if m:
            rec["chapters_total"] = int(m.group(1))
            rec["pages_expected"] = int(m.group(2))

        info = probe(args.probe, job["series_url"], args.proxy, min(args.max_seconds, 120))
        rec["adapter"] = info.get("adapter", "")
        rec["probe_chapters"] = info.get("chapters", 0)
        chapter = "1"
        if info.get("first_num") is not None:
            first = info.get("first_num")
            chapter = str(int(first)) if float(first).is_integer() else str(first)
        rec["chapter"] = chapter

        outdir = Path(args.outdir) / site
        if outdir.exists():
            shutil.rmtree(outdir, ignore_errors=True)
        outdir.mkdir(parents=True, exist_ok=True)
        cmd = [args.binary, job["series_url"], chapter, "-o", str(outdir), "-f", "cbz",
               "-r", "1", "-c", "1", "-C", "6", "--timeout", f"{args.max_seconds}s"]
        if args.proxy:
            cmd += ["-x", args.proxy]
        drc, dout, derr = run(cmd, args.max_seconds + 120, env)
        rec["exit_code"] = drc
        rec["cli_tail"] = (dout + derr).strip().splitlines()[-5:]
        cbzs = sorted(outdir.glob("*.cbz"), key=lambda f: f.stat().st_mtime, reverse=True)
        if not cbzs:
            rec["status"] = "FAILED"
            rec["notes"] = "no cbz produced"
            rec["elapsed_s"] = round(time.time() - started, 1)
            _append(ledger, rec)
            print(f"{rec['status']:16s} {site:32s} {rec['notes']}", flush=True)
            continue
        cbz = cbzs[0]
        vrc, vout, verr = run([args.verifier, str(cbz)], 120)
        pages = page_count(cbz)
        rec.update({
            "cbz": cbz.name,
            "cbz_bytes": cbz.stat().st_size,
            "cbz_sha256": sha256(cbz),
            "verify_exit": vrc,
            "pages_downloaded": pages,
            "images_ok": pages,
        })
        rec["status"] = "LIVE" if (vrc == 0 and drc == 0 and pages > 0) else (
            "VERIFY_FAILED" if drc == 0 else "FAILED")
        rec["elapsed_s"] = round(time.time() - started, 1)
        _append(ledger, rec)
        print(f"{rec['status']:16s} {site:32s} pages={pages} adapter={rec.get('adapter','')}", flush=True)
    return 0


def _append(ledger: Path, rec: dict) -> None:
    with ledger.open("a", encoding="utf-8") as f:
        f.write(json.dumps(rec, ensure_ascii=False) + "\n")


if __name__ == "__main__":
    sys.exit(main())
