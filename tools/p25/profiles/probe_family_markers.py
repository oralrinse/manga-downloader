"""P25-B: HTTP marker probe for adult sites that look like a known family.

For each candidate domain it fetches the homepage (and, when the homepage is a
listing, the first series link it can see), records status/final URL/length and
the concrete family marker it found.  Only public listing pages are fetched:
no chapter images, no downloads.

Usage:
  python probe_family_markers.py [--limit N] [--only existing|candidates|all]
"""
from __future__ import annotations

import argparse
import csv
import json
import re
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.parse import urljoin, urlparse

import requests
import urllib3

urllib3.disable_warnings()

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
OUT = ROOT / "docs" / "p25" / "agents" / "b"
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

# family -> list of (marker name, regex).  A hit must be a *structural* marker,
# not the word "manga" appearing in prose.
MARKERS = {
    "madara": [
        ("wp-manga", re.compile(r'class="[^"]*\bwp-manga\b')),
        ("wp-manga-chapter", re.compile(r"wp-manga-chapter")),
        ("manga-title", re.compile(r'class="[^"]*\bmanga-title\b')),
        ("page-item-detail", re.compile(r'class="[^"]*\bpage-item-detail\b')),
        ("wp-manga-nav", re.compile(r"wp-manga-nav")),
        ("reading-content", re.compile(r"reading-content")),
    ],
    "mangathemesia": [
        ("mangathemesia", re.compile(r"mangathemesia", re.I)),
        ("ts_reader", re.compile(r"ts_reader")),
        ("list-chapter", re.compile(r'class="[^"]*\blist-chapter\b')),
        ("bsx", re.compile(r'class="[^"]*\bbsx\b')),
        ("chapter-list", re.compile(r'class="[^"]*\bchapter-list\b')),
    ],
    "mangareader": [
        ("mangareader", re.compile(r"mangareader", re.I)),
        ("book-item", re.compile(r'class="[^"]*\bbook-item\b')),
        ("chapter-list", re.compile(r'class="[^"]*\bchapter-list\b')),
        ("manga-reader", re.compile(r"manga-reader", re.I)),
        ("single-chapter", re.compile(r"single-chapter", re.I)),
    ],
    "foolslide": [
        ("foolslide", re.compile(r"foolslide", re.I)),
        ("/read/", re.compile(r'href="[^"]*/read/[^"]*"')),
        ("slide", re.compile(r'class="[^"]*\bslide\b')),
        ("series-list", re.compile(r'class="[^"]*\bseries-list\b')),
    ],
}
GEN_WP = re.compile(r'name="generator"\s+content="WordPress')
SERIES_HREF = re.compile(r'href="([^"]*(?:/manga/|/series/|/comic/|/manhwa/|/webtoon/)[^"]*)"', re.I)


def fetch(url: str) -> tuple[int, str, str, bytes]:
    for proxy in (None, PROXY):
        try:
            r = requests.get(url, headers={"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"},
                             timeout=18, allow_redirects=True, verify=False,
                             proxies={"http": proxy, "https": proxy} if proxy else None)
            return r.status_code, r.url, r.headers.get("content-type", ""), r.content[:400_000]
        except Exception as exc:  # noqa: BLE001 - reported, not swallowed
            err = f"{type(exc).__name__}: {exc}"
    return 0, url, "ERROR", err.encode()


def probe(item: dict) -> dict:
    domain = item["domain"]
    url = "https://" + domain + "/"
    status, final, ctype, body = fetch(url)
    text = body.decode("utf-8", "replace") if isinstance(body, bytes) else ""
    row = {
        "domain": domain,
        "rule_family": item.get("rule_family", ""),
        "profile_exists": item.get("profile_exists", ""),
        "profile_id": item.get("profile_id", ""),
        "home_status": status,
        "final_url": final,
        "bytes": len(body),
        "page_title": "",
        "wordpress": "yes" if GEN_WP.search(text) else "",
        "family_hits": "",
        "verdict": "",
        "series_url": "",
        "series_status": "",
        "series_hits": "",
    }
    if status != 200 or "html" not in ctype.lower():
        row["verdict"] = "unreachable" if status == 0 else f"http-{status}"
        if status == 0:
            row["final_url"] = text[:160]
        return row
    m = re.search(r"<title[^>]*>(.*?)</title>", text, re.I | re.S)
    row["page_title"] = re.sub(r"\s+", " ", m.group(1)).strip()[:120] if m else ""
    hits = []
    for fam, pats in MARKERS.items():
        for name, pat in pats:
            if pat.search(text):
                hits.append(f"{fam}:{name}")
    row["family_hits"] = ",".join(hits)
    top = {h.split(":")[0] for h in hits}
    row["verdict"] = "family-marker:" + ",".join(sorted(top)) if top else "no-family-marker"

    # follow one series link to confirm chapter-list markup exists
    sm = SERIES_HREF.search(text)
    if sm:
        surl = urljoin(final, sm.group(1))
        if urlparse(surl).netloc and urlparse(surl).netloc != urlparse(final).netloc:
            surl = urljoin(final, sm.group(1))
        row["series_url"] = surl[:200]
        st, sf, sct, sbody = fetch(surl)
        stext = sbody.decode("utf-8", "replace") if isinstance(sbody, bytes) else ""
        row["series_status"] = st
        shits = []
        for fam, pats in MARKERS.items():
            for name, pat in pats:
                if name in ("reading-content", "wp-manga-chapter", "list-chapter",
                            "chapter-list", "ts_reader", "single-chapter") and pat.search(stext):
                    shits.append(f"{fam}:{name}")
        row["series_hits"] = ",".join(shits)
        if shits and not row["family_hits"]:
            row["verdict"] = "family-marker(series):" + ",".join(sorted({h.split(":")[0] for h in shits}))
    return row


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--limit", type=int, default=70)
    ap.add_argument("--only", default="all", choices=["all", "existing", "candidates"])
    args = ap.parse_args()

    cand = list(csv.DictReader((OUT / "family-candidates.csv").open(encoding="utf-8")))
    census = list(csv.DictReader((OUT / "adult-profile-census.csv").open(encoding="utf-8")))
    existing = [c for c in census if c["profile_exists"] == "yes"]
    # probe every existing adult profile plus the ranked shortlist
    seen, items = set(), []
    for c in existing + [x for x in cand if x["profile_exists"] == "no"]:
        if c["domain"] in seen:
            continue
        seen.add(c["domain"])
        items.append(c)
    if args.only == "existing":
        items = [i for i in items if i.get("profile_exists") == "yes"]
    elif args.only == "candidates":
        items = [i for i in items if i.get("profile_exists") != "yes"]
    items = items[: args.limit]
    print(f"probing {len(items)} domains", file=sys.stderr)

    rows = []
    with ThreadPoolExecutor(max_workers=10) as pool:
        for row in pool.map(probe, items):
            rows.append(row)
            print(f"  {row['domain']:<34} {row['home_status']:<4} {row['verdict']} {row['family_hits']}", file=sys.stderr)
    rows.sort(key=lambda r: (not r["family_hits"].startswith(r["rule_family"]),
                             r["verdict"].startswith("unreachable"), r["domain"]))
    with (OUT / "family-probe.csv").open("w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)
    print("wrote", OUT / "family-probe.csv")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
