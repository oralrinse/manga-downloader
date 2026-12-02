#!/usr/bin/env python3
"""Turn the discover squad's output into download jobs, dropping anything already
attempted (by site) in this round so no page is fetched twice."""
from __future__ import annotations

import glob
import json
import sys

DISC = "/tmp/p24-disc/discovery.jsonl"
ATTEMPTED_GLOB = ["/tmp/p24/fq/dl-*.jsonl", "/tmp/p24/p24-l8-archive.jsonl"]


def attempted() -> set[str]:
    done: set[str] = set()
    for pattern in ATTEMPTED_GLOB:
        for path in glob.glob(pattern):
            for line in open(path, encoding="utf-8", errors="replace"):
                line = line.strip()
                if not line:
                    continue
                try:
                    rec = json.loads(line)
                except json.JSONDecodeError:
                    continue
                site = rec.get("site") or ""
                if site:
                    done.add(site.lower())
    return done


def main() -> int:
    out = sys.argv[1] if len(sys.argv) > 1 else "/tmp/p24/fq/jobs-disc2.json"
    done = attempted()
    jobs = []
    for line in open(DISC, encoding="utf-8", errors="replace"):
        line = line.strip()
        if not line:
            continue
        try:
            rec = json.loads(line)
        except json.JSONDecodeError:
            continue
        site = (rec.get("site") or "").lower()
        if not site or site in done:
            continue
        cands = rec.get("candidates") or []
        if not cands:
            continue
        best = max(cands, key=lambda c: c.get("distinct") or 0)
        jobs.append({"site": site, "series_url": best["url"], "via": rec.get("via", "")})

    jobs.sort(key=lambda j: j["site"])
    with open(out, "w", encoding="utf-8") as fh:
        json.dump(jobs, fh, indent=1)
    print(f"{out}: {len(jobs)} jobs ({len(done)} sites already attempted)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
