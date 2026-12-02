"""Classify why a site is unrecognised: which rendering stack does it use?

For each site-probe record with failed_step=identify and error "no adapter
matched", fetch the series page once and report cheap structural markers. The
point is to decide between "needs a Next.js/API adapter" (one shared primitive
may cover many), "needs a per-site HTML adapter" (expensive, per site), and
"dead/blocked" (drop).

Usage: classify_unrecognised.py jobs.json [--out csv]
"""
import argparse
import json
import re
import subprocess
import sys

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")

MARKERS = [
    ("nextjs_flight", re.compile(r"self\.__next_f")),
    ("nextjs_data", re.compile(r"__NEXT_DATA__")),
    ("next_static", re.compile(r"/_next/static")),
    ("wp_content", re.compile(r"/wp-content/")),
    ("wp_manga", re.compile(r"wp-manga-chapter")),
    ("tachiyomi_ts", re.compile(r"ts_reader")),
    ("nuxt", re.compile(r"__NUXT__")),
    ("vite_spa", re.compile(r'<div id="(app|root)">\s*</div>')),
    ("chapter_anchor", re.compile(r'href="[^"]*(?:chapter|/ch[-_]|chap)[^"]*"', re.I)),
    ("cloudflare", re.compile(r"cdn-cgi/challenge|__cf_chl|Just a moment")),
    ("api_json", re.compile(r"/api/v\d?/(?:chapter|series|comic|manga)", re.I)),
]


def fetch(url, proxy):
    cmd = ["curl", "-sS", "-L", "-m", "40", "-A", UA, url]
    if proxy:
        cmd[1:1] = ["-x", proxy]
    proc = subprocess.run(cmd, capture_output=True, text=True, timeout=90)
    return proc.stdout or ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("jobs")
    ap.add_argument("--proxy", default="http://127.0.0.1:10808")
    ap.add_argument("--out", default="")
    args = ap.parse_args()

    jobs = json.load(open(args.jobs, encoding="utf-8"))
    rows = []
    for job in jobs:
        html = fetch(job["series_url"], args.proxy)
        hits = [name for name, rx in MARKERS if rx.search(html)]
        rows.append({"site": job["site"], "bytes": len(html), "markers": ",".join(hits)})
        print(f"{job['site']:32} {len(html):7d} {','.join(hits)}", flush=True)

    if args.out:
        import csv
        with open(args.out, "w", newline="", encoding="utf-8") as fh:
            writer = csv.DictWriter(fh, fieldnames=["site", "bytes", "markers"])
            writer.writeheader()
            writer.writerows(rows)
    return 0


if __name__ == "__main__":
    sys.exit(main())
