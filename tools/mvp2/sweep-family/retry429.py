#!/usr/bin/env python3
"""Polite retry for hosts that answered 429 during the main sweep.

Rule from the assignment: on 429, wait and lower page concurrency to 2 for that
host instead of hammering. This script waits COOLDOWN seconds, refetches the
homepage once, and - only if it is now served - runs chapter 1 with -C 2, then a
second independent -C 2 run for the L8 comparison. Rows go to results-429.jsonl.

Usage: python3 retry429.py kakuseiproject.com lumos01.com sleepytranslations.com
"""
from __future__ import annotations

import argparse
import json
import re
import sys
import time
from pathlib import Path
from urllib.parse import urlsplit

sys.path.insert(0, str(Path(__file__).resolve().parent))
import sweep  # noqa: E402

COOLDOWN = 45


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("domains", nargs="+")
    ap.add_argument("--cooldown", type=int, default=COOLDOWN)
    ap.add_argument("--out", default=str(sweep.OUT / "results-429.jsonl"))
    args = ap.parse_args()

    out = Path(args.out)
    for i, dom in enumerate(args.domains):
        if i:
            print(f"[{sweep.now()}] cooling down {args.cooldown}s", flush=True)
            time.sleep(args.cooldown)
        rec = {"domain": dom, "final_host": dom, "home_status": None, "series_url": "",
               "series_source": "", "probe_chapters": ["1"], "exit_code": None, "pages": 0,
               "bytes": 0, "cbz_sha256": "", "verify_exit": None, "l7": False, "l8": False,
               "status": "", "notes": "retry429: -C 2 after cooldown", "run1": "", "run2": "",
               "ts": sweep.now()}

        url = ""
        status, final_url, text, err = 0, "", "", ""
        for scheme in ("https", "http"):
            status, final_url, text, err = sweep.fetch(f"{scheme}://{dom}/")
            if status:
                break
            rec["notes"] += f" | home {scheme} error: {err}"
        rec["home_status"] = status
        if status:
            rec["final_host"] = sweep.norm_host(urlsplit(final_url).netloc) or dom
            url = final_url
        if not status:
            rec["status"] = "UNREACHABLE"
            sweep.RESULTS = out
            sweep.append_result(rec)
            print(f"{dom} UNREACHABLE", flush=True)
            continue
        if status == 429:
            rec["status"] = "BLOCKED"
            rec["notes"] += f" | still HTTP 429 after cooldown of {args.cooldown}s"
            sweep.RESULTS = out
            sweep.append_result(rec)
            print(f"{dom} BLOCKED (429 again)", flush=True)
            continue
        if sweep.looks_blocked(status, text):
            rec["status"] = "BLOCKED"
            rec["notes"] += f" | home status {status} matched block markers"
            sweep.RESULTS = out
            sweep.append_result(rec)
            print(f"{dom} BLOCKED (markers)", flush=True)
            continue

        cands = sweep.series_links(text, url, rec["final_host"])
        if not cands:
            rec["status"] = "NO_SERIES_LINK"
            rec["notes"] += f" | home {status} ({len(text)} bytes), no series link"
            sweep.RESULTS = out
            sweep.append_result(rec)
            print(f"{dom} NO_SERIES_LINK", flush=True)
            continue

        surl = None
        for cand in cands[:3]:
            st2, _u2, _t2, _e2 = sweep.fetch(cand)
            if st2 == 200:
                surl = cand
                break
        rec["series_url"] = surl or cands[0]
        rec["series_source"] = f"retry429: first of {len(cands)} homepage series links"
        rec["probe_chapters"] = [sweep.chapter_link_count(text)]

        rc, txt, _secs = sweep.run_download(rec["series_url"], sweep.WORK / f"{dom}-429", cpages=2)
        rec["exit_code"] = rc
        cbz = sweep.pick_cbz(sweep.WORK / f"{dom}-429")
        if cbz is None:
            low = txt.lower()
            if "not recognised" in low:
                rec["status"] = "UNRECOGNISED"
            elif "no chapters" in low or "chapter not found" in low:
                rec["status"] = "NO_CHAPTERS"
            elif "403" in low or "429" in low:
                rec["status"] = "BLOCKED"
            else:
                rec["status"] = "CHAPTER_FAIL"
            rec["notes"] += f" | exit {rc}: {sweep.tail(txt, 200)}"
        else:
            names, pages, size = sweep.zip_info(cbz)
            rec.update(pages=pages, bytes=size, cbz_sha256=sweep.sha256_file(cbz),
                       run1=str(cbz))
            vrc, vtxt = sweep.verify_cbz(cbz)
            rec["verify_exit"] = vrc
            if vrc != 0:
                m = re.search(r"only (\d+) image entries", vtxt)
                rec["status"] = "SHORT_CHAPTER" if m else "LIVE_PARTIAL"
                rec["notes"] += f" | verify-cbz exit {vrc}: {vtxt[:160]}"
            else:
                rec["status"] = "LIVE"
                rec["l7"] = True
            # independent second run, same -C 2
            rc2, txt2, _s2 = sweep.run_download(rec["series_url"], sweep.WORK / f"{dom}-429-run2", cpages=2)
            cbz2 = sweep.pick_cbz(sweep.WORK / f"{dom}-429-run2")
            if cbz2 is not None:
                names2, pages2, _size2 = sweep.zip_info(cbz2)
                sha2 = sweep.sha256_file(cbz2)
                rec["run2"] = str(cbz2)
                if pages2 == pages and names2 == names and sha2 == rec["cbz_sha256"]:
                    rec["l8"] = True
                    rec["notes"] += f" | two independent -C 2 runs identical: {pages2} pages, sha256 {sha2}"
                else:
                    rec["notes"] += (f" | L7: second run differs (pages {pages} vs {pages2}, "
                                     f"sha {rec['cbz_sha256'][:12]} vs {sha2[:12]}, run2 exit {rc2})")
            else:
                rec["notes"] += f" | run2 exit {rc2}, no archive"

        sweep.RESULTS = out
        sweep.append_result(rec)
        print(f"{dom} {rec['status']} pages={rec['pages']} l8={rec['l8']}", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
