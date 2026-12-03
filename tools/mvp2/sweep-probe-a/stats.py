#!/usr/bin/env python3
"""Build probe-summary.json and live-plan.csv for sweep-probe-a."""

import argparse
import csv
import json
from collections import Counter, defaultdict

OPTS = "-f cbz -c 5 -C 10 -r 1 --timeout 45s -x http://127.0.0.1:10808"


def jl(path):
    out = []
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            if line.strip():
                try:
                    out.append(json.loads(line))
                except json.JSONDecodeError:
                    pass
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--probe", required=True)
    ap.add_argument("--candidates", required=True)
    ap.add_argument("--results", required=True)
    ap.add_argument("--outdir", required=True)
    args = ap.parse_args()

    probe = jl(args.probe)
    cands = jl(args.candidates)
    results = jl(args.results)

    summary = {
        "slice_hosts": len(probe),
        "probed": len(probe),
        "home_status": dict(Counter(r.get("home_status") for r in probe).most_common()),
        "site_kind": dict(Counter(r.get("site_kind") for r in probe).most_common()),
        "markers": dict(Counter(m for r in probe for m in (r.get("markers") or [])).most_common()),
        "series_link_present": sum(1 for r in probe if r.get("series_count", 0) >= 1),
        "chapter_links_5plus": sum(1 for r in probe if r.get("chapter_links", 0) >= 5),
        "candidates": len(cands),
        "candidate_tiers": dict(Counter(c["tier"] for c in cands)),
        "candidates_by_marker": dict(Counter(
            m for c in cands for m in (c.get("markers") or [])).most_common()),
        "tested": len(results),
        "status": dict(Counter(r.get("status") for r in results).most_common()),
        "live": sum(1 for r in results if r.get("status") == "LIVE"),
        "l8": sum(1 for r in results if r.get("l8")),
        "l7": sum(1 for r in results if r.get("l7")),
        "blocked": sum(1 for r in results if r.get("status") == "BLOCKED"),
        "timeouts": sum(1 for r in results if r.get("status") == "TIMEOUT"),
        "unrecognised": sum(1 for r in results if r.get("status") == "UNRECOGNISED"),
        "no_chapters": sum(1 for r in results if r.get("status") == "NO_CHAPTERS"),
        "short_chapters": [{"domain": r["domain"], "pages": r.get("pages")}
                           for r in results if r.get("status") == "SHORT_CHAPTER"],
        "chapter_fail": sum(1 for r in results if r.get("status") == "CHAPTER_FAIL"),
        "archive_ok_on_fail": sum(1 for r in results if r.get("archive_ok")),
        "live_by_marker": {},
        "live_hosts": [{"domain": r["domain"], "series_url": r.get("series_url"),
                        "pages": r.get("pages"), "bytes": r.get("bytes"),
                        "cbz_sha256": r.get("cbz_sha256"),
                        "adult": bool(r.get("adult"))}
                       for r in results if r.get("status") == "LIVE"],
        "hosts_with_archive": sum(1 for r in results if r.get("cbz_sha256")),
    }
    lm = defaultdict(lambda: [0, 0])
    for r in results:
        for m in r.get("markers") or []:
            lm[m][0] += 1
            if r.get("status") == "LIVE":
                lm[m][1] += 1
    summary["live_by_marker"] = {k: {"tested": v[0], "live": v[1]}
                                 for k, v in sorted(lm.items(), key=lambda t: -t[1][0])}

    with open(f"{args.outdir}/probe-summary.json", "w", encoding="utf-8") as fh:
        json.dump(summary, fh, ensure_ascii=False, indent=2)

    with open(f"{args.outdir}/live-plan.csv", "w", newline="", encoding="utf-8") as fh:
        w = csv.writer(fh)
        w.writerow(["domain", "series_url", "chapter", "opts"])
        for r in results:
            if r.get("status") == "LIVE":
                w.writerow([r["domain"], r["series_url"], 1, OPTS])

    print(json.dumps(summary, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
