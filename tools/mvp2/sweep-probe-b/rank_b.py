#!/usr/bin/env python3
"""Rank sweep-probe-b hompage probes into a test plan.

Reads probe.jsonl, folds redirect/mirror aliases, drops blocked/parked pages,
scores candidates by the agreed preference order, and writes candidates.csv
(one row per distinct site, ranked) for the CLI test stage.

Usage:
  python3 tools/mvp2/sweep-probe-b/rank_b.py \
      --probe docs/mvp2/agents/sweep-probe-b/probe.jsonl \
      --out docs/mvp2/agents/sweep-probe-b/candidates.csv
"""

import argparse
import csv
import json
import re
import urllib.parse

SKIP_TITLE = re.compile(
    r"(domain (for sale|is for sale)|buy this domain|parked|domain parking|"
    r"this domain|auction|marketplace|amazon\.|ebay\.|"
    r"\bblog\b|\bnews\b|\bshop\b|\bstore\b|casino|betting|"
    r"web hosting|hosting provider|coming soon|under construction)", re.I)

BLOCK_STATUS = {401, 403, 429, 503, 520, 521, 522, 523, 525, 526}


def clean_series_url(u, final_url=""):
    """Repair the inherited 'comic' pattern match, which has no capture group
    and therefore returns the whole `href="..."` fragment; urljoin then turns
    it into `<host>/href="..."`."""
    u = u.strip()
    m = re.search(r'href="([^"]*)"?', u)
    if m:
        u = m.group(1)
    if u.startswith("//"):
        u = "https:" + u
    elif u.startswith("/"):
        base = urllib.parse.urlsplit(final_url)
        if base.scheme and base.netloc:
            u = f"{base.scheme}://{base.netloc}{u}"
    u = re.sub(r"^(https?):/(?!/)", r"\1://", u)
    return u


def norm_host(url_or_host):
    s = url_or_host.strip()
    if "://" in s:
        s = urllib.parse.urlsplit(s).netloc
    s = s.split("@")[-1].split(":")[0].lower().strip(".")
    for p in ("www.", "m.", "ww3.", "ww1.", "ww2.", "s1.", "s2."):
        if s.startswith(p):
            s = s[len(p):]
    return s


def score(r):
    marks = set(r["markers"])
    n = r["series_count"] or 0
    cf = "cloudflare" in marks
    blocked = r["home_status"] in BLOCK_STATUS or cf
    if r["home_status"] != 200 or blocked:
        return -1, "blocked" if blocked else f"status {r['home_status']}"
    if not r["title"].strip() and r["bytes"] < 1000:
        return -1, "empty"
    if SKIP_TITLE.search(r["title"]):
        return -1, "parked/blog/marketplace"
    if marks & {"wp_manga", "madara_theme"} and n >= 1:
        return 1000 + min(n, 100), "A_wp+madara"
    if "mangastream" in marks and n >= 1:
        return 800 + min(n, 100), "B_mangastream"
    if n >= 2:
        return 600 + min(n, 100), "C_series>=2"
    if n == 1:
        return 400, "D_series=1"
    if marks & {"next", "astro", "svelte", "nuxt"} and r["bytes"] > 10000:
        return 200, "E_js-framework"
    if r["bytes"] > 5000:
        return 100, "F_plain"
    return 0, "G_thin"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--probe", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    rows = [json.loads(line) for line in open(args.probe, encoding="utf-8")]
    for r in rows:
        r["series_url"] = (clean_series_url(r["series_url"], r["final_url"])
                           if r["series_url"] else "")
        r["score"], r["rank_reason"] = score(r)

    rows.sort(key=lambda r: (-r["score"], r["domain"]))
    picked, seen_host, seen_title, folded = [], {}, {}, []
    for r in rows:
        if r["score"] <= 0:
            continue
        fh = norm_host(r["final_url"] or r["domain"])
        r["final_host"] = fh
        # Fold redirect aliases: one representative per final host.
        if fh in seen_host:
            folded.append((r["domain"], fh, "redirect alias of " + seen_host[fh]))
            continue
        # Fold exact-title mirrors (same title, same link count) such as the
        # copy5000/copy20/copy4000/copy3000 cluster.
        tkey = (r["title"].strip().lower(), r["series_count"])
        if r["title"].strip() and tkey in seen_title:
            folded.append((r["domain"], fh, "mirror of " + seen_title[tkey]))
            continue
        seen_host[fh] = r["domain"]
        if r["title"].strip():
            seen_title[tkey] = r["domain"]
        picked.append(r)

    with open(args.out, "w", encoding="utf-8", newline="") as fh:
        w = csv.writer(fh)
        w.writerow(["rank", "domain", "final_host", "home_status", "markers",
                    "series_pattern", "series_count", "series_url", "title",
                    "score", "reason"])
        for i, r in enumerate(picked, 1):
            w.writerow([i, r["domain"], r["final_host"], r["home_status"],
                        "|".join(r["markers"]), r["series_pattern"],
                        r["series_count"], r["series_url"], r["title"],
                        r["score"], r["rank_reason"]])

    print(f"probe rows={len(rows)} picked={len(picked)} folded={len(folded)}")
    for a, b, why in folded[:30]:
        print(f"  folded {a} -> {b} ({why})")
    for i, r in enumerate(picked[:40], 1):
        print(f"{i:3} {r['score']:5} {r['domain']:32} {r['rank_reason']:18} "
              f"{r['series_pattern']:7} {r['series_count']:3} {r['title'][:50]}")


if __name__ == "__main__":
    main()
