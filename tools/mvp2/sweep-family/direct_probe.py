#!/usr/bin/env python3
"""Probe one series URL directly with the pinned binary (no homepage heuristic).

Used when the series lives under a slug base the MVP heuristic does not know
(/doujin/, /truyen/, /seri/, /catalogue/). Runs the same evidence protocol as
sweep.py: chapter 1, verify, and an independent second run compared by entry
names + whole-archive sha256.

Usage: python3 direct_probe.py <domain> <series_url> [--chapter 1] [--out FILE]
"""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import sweep  # noqa: E402  (script dir on sys.path)

CH = "1"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("domain")
    ap.add_argument("series_url")
    ap.add_argument("--chapter", default="1")
    ap.add_argument("--out", default=str(sweep.OUT / "results-direct.jsonl"))
    ap.add_argument("--source", default="direct probe: custom slug base")
    args = ap.parse_args()

    sweep.RESULTS = Path(args.out)
    dom = args.domain
    out1 = sweep.WORK / f"{dom}-direct"
    rc, txt, secs = sweep.run_download(args.series_url, out1)
    cbz = sweep.pick_cbz(out1)
    rec = {
        "domain": dom, "final_host": dom, "home_status": None, "series_url": args.series_url,
        "series_source": args.source, "series_status": 200, "probe_chapters": [args.chapter],
        "exit_code": rc, "pages": 0, "bytes": 0, "cbz_sha256": "", "verify_exit": None,
        "l7": False, "l8": False, "status": "", "notes": "",
        "run1": str(cbz) if cbz else "", "run2": "", "run1_seconds": secs,
        "run2_seconds": None, "alias_of": "", "family_label": "", "ts": sweep.now(),
    }
    if rc != 0 and not cbz:
        low = txt.lower()
        if "site not recognised" in low:
            rec["status"] = "UNRECOGNISED"
        elif "403" in low or "429" in low:
            rec["status"] = "BLOCKED"
        else:
            rec["status"] = "CHAPTER_FAIL"
        rec["notes"] = f"exit {rc}: {sweep.tail(txt, 220)}"
        sweep.append_result(rec)
        print(json.dumps({k: rec[k] for k in ("domain", "status", "notes")}, ensure_ascii=False))
        return 0

    names, count, size = sweep.zip_info(cbz)
    rec["pages"], rec["bytes"] = count, size
    rec["cbz_sha256"] = sweep.sha256_file(cbz)
    vrc, vtxt = sweep.verify_cbz(cbz)
    rec["verify_exit"] = vrc
    if vrc == 0:
        pass
    else:
        # verify-cbz needs a compiling worktree; fall back to the structural check
        import subprocess
        p = subprocess.run([sys.executable, str(Path(__file__).with_name("cbz_check.py")), str(cbz)],
                           capture_output=True, text=True)
        struct = (p.stdout or p.stderr).strip()
        rec["notes"] = f"verify-cbz exit {vrc} ({sweep.tail(vtxt, 90)}); structural: {struct}"
        if p.returncode != 0:
            rec["status"] = "CHAPTER_FAIL"
            sweep.append_result(rec)
            print(json.dumps({k: rec[k] for k in ("domain", "status", "notes")}, ensure_ascii=False))
            return 0

    out2 = sweep.WORK / f"{dom}-direct-run2"
    rc2, txt2, secs2 = sweep.run_download(args.series_url, out2, cpages=10)
    cbz2 = sweep.pick_cbz(out2)
    rec["run2"], rec["run2_seconds"] = (str(cbz2) if cbz2 else ""), secs2
    if not cbz2:
        rec["status"] = "LIVE_PARTIAL"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"run2 failed: {sweep.tail(txt2, 160)}"
        rec["l7"] = True
    else:
        names2, count2, _ = sweep.zip_info(cbz2)
        sha2 = sweep.sha256_file(cbz2)
        diff = []
        if sorted(names) != sorted(names2):
            diff.append(f"entries {len(names)} vs {len(names2)}")
        if count != count2:
            diff.append(f"count {count} vs {count2}")
        if sha2 != rec["cbz_sha256"]:
            diff.append(f"sha256 {rec['cbz_sha256'][:12]} vs {sha2[:12]}")
        rec["status"] = "LIVE" if rc == 0 else "LIVE_PARTIAL"
        if diff:
            rec["l7"] = True
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + "L7: " + ", ".join(diff)
        else:
            rec["l8"] = True
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                "L8: two independent runs, identical entry names/count and archive sha256"
    sweep.append_result(rec)
    print(json.dumps({k: rec[k] for k in ("domain", "status", "pages", "bytes", "cbz_sha256",
                                         "verify_exit", "l7", "l8", "notes")}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
