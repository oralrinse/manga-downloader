"""Build try_family.py jobs from the activation ledgers.

Only failures that *could* be a wrong-family label are worth re-testing: a
profile whose series page is reachable but whose parser reports no chapters, or
whose chapter page yields no images, is a candidate for a different declared
family. Host migrations ("url host X is not covered by profile domains") are
aliases, not wrong families, and a site already proven LIVE through another
adapter needs no profile at all.

Usage: mk_family_jobs.py LEDGER... --out jobs.json
"""
import argparse
import json
import sys

SKIP_REASONS = (
    "is not covered by profile domains",   # site moved; alias, not family
    "received 401", "received 403 response code from https",  # hard block
    "no such host", "tls",
)
ADULT = ("porn", "hentai", "sex", "adult", "18+", "xxx", "nsfw", "doujin", "lewd", "smut", "milf")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("ledgers", nargs="+")
    ap.add_argument("--out", required=True)
    ap.add_argument("--skip-sites", default="")
    ap.add_argument("--only-reason", default="no chapters found,no page image,verification failed")
    args = ap.parse_args()

    skip = {s.strip() for s in args.skip_sites.split(",") if s.strip()}
    only = [r.strip() for r in args.only_reason.split(",") if r.strip()]

    seen, jobs = set(), []
    for path in args.ledgers:
        for line in open(path, encoding="utf-8"):
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError:
                continue
            if rec.get("status") != "ACTIVATE_FAILED":
                continue
            site = rec.get("site") or ""
            reason = rec.get("notes") or ""
            if not site or site in seen or site in skip:
                continue
            if any(frag in reason for frag in SKIP_REASONS):
                continue
            if not any(frag in reason for frag in only):
                continue
            if any(w in site.lower() for w in ADULT):
                continue
            seen.add(site)
            jobs.append({
                "site": site,
                "profile_id": rec.get("profile_id", ""),
                "series_url": rec.get("series_url", ""),
                "original_family": rec.get("family", ""),
                "original_reason": reason[:200],
            })

    with open(args.out, "w", encoding="utf-8") as fh:
        json.dump(jobs, fh, indent=1)
    print(f"jobs={len(jobs)}")
    for job in jobs:
        print(f"  {job['site']:32} {job['profile_id']:42} {job['original_reason'][:70]}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
