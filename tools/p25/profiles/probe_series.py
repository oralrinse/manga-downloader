"""P25-B pass 2: decisive family evidence from a real series page.

The first pass matched loose tokens on the homepage (``.slide``, ``.bsx``) and
often followed a listing link instead of a series.  This pass requires a slug
URL (``/manga/<slug>/``, ``/series/<slug>/`` ...), fetches it, and decides the
family from the *chapter-list* markup that each generic adapter actually
selects (see grabber/generic.go genericSpecs):

  madara        li.wp-manga-chapter        + div.reading-content img
  mangareader   #chapterlist > ul > li     + div#readerarea img
  mangathemesia #chapterlist li            + #readerarea img / ts_reader.run
  foolslide     div.list div.element       + var pages =

No images are fetched; only series/chapter HTML.

Usage: python probe_series.py [--limit N]
"""
from __future__ import annotations

import argparse
import csv
import re
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.parse import urljoin

import requests
import urllib3

urllib3.disable_warnings()

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
OUT = ROOT / "docs" / "p25" / "agents" / "b"
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

SLUG = re.compile(
    r'href="((?:https?://[^/"]+)?/(?:manga|series|comic|comics|manhwa|webtoon|doujin|bruxonas)'
    r'/[a-z0-9][a-z0-9._-]{2,}/?)"', re.I)

# decisive markers, in adapter priority order
DECISIVE = [
    ("madara", [
        ("li.wp-manga-chapter", re.compile(r'class="[^"]*\bwp-manga-chapter\b')),
        ("div.reading-content", re.compile(r'class="[^"]*\breading-content\b')),
    ]),
    ("mangathemesia", [
        ("#chapterlist + .bsx listing", re.compile(r'class="[^"]*\bbsx\b')),
        ("#chapterlist", re.compile(r'id="chapterlist"')),
        ("ts_reader.run", re.compile(r"ts_reader\.run")),
        ("#readerarea", re.compile(r'id="readerarea"')),
    ]),
    ("mangareader", [
        ("#en-chapters", re.compile(r'id="en-chapters"')),
        ("#chapterlist > ul > li", re.compile(r'id="chapterlist"')),
        ("div#readerarea", re.compile(r'id="readerarea"')),
    ]),
    ("foolslide", [
        ("var pages =", re.compile(r"var pages\s*=")),
        ("div.list div.element", re.compile(r'class="[^"]*\belement\b')),
        ("div.list div.group", re.compile(r'class="[^"]*\bgroup\b')),
    ]),
]


def get(url: str):
    for proxy in (None, PROXY):
        try:
            r = requests.get(url, headers={"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"},
                             timeout=18, allow_redirects=True, verify=False,
                             proxies={"http": proxy, "https": proxy} if proxy else None)
            return r.status_code, r.url, r.headers.get("content-type", ""), r.text[:500_000]
        except Exception as exc:  # noqa: BLE001 - reported
            err = f"{type(exc).__name__}: {exc}"
    return 0, url, "ERROR", err


def probe(item: dict) -> dict:
    dom = item["domain"]
    row = {
        "domain": dom,
        "name": item.get("name", "")[:60],
        "rule_family": item.get("rule_family", ""),
        "profile_exists": item.get("profile_exists", ""),
        "home_status": "", "series_url": "", "series_status": "",
        "verified_family": "", "decisive_marker": "", "chapter_links": "",
        "reader_marker": "", "verdict": "",
    }
    hs, hurl, hct, htext = get("https://" + dom + "/")
    row["home_status"] = hs
    if hs != 200:
        row["verdict"] = "unreachable" if hs == 0 else f"http-{hs}"
        row["series_url"] = htext[:120] if hs == 0 else ""
        return row
    m = SLUG.search(htext)
    if not m:
        row["verdict"] = "no-series-link-on-homepage"
        return row
    surl = urljoin(hurl, m.group(1))
    row["series_url"] = surl[:180]
    ss, sfurl, sct, stext = get(surl)
    row["series_status"] = ss
    if ss != 200:
        row["verdict"] = f"series-http-{ss}" if ss else "series-unreachable"
        return row
    counts, order = {}, []
    for fam, pats in DECISIVE:
        for name, pat in pats:
            n = len(pat.findall(stext))
            if n:
                counts[name] = n
                if fam not in [o[0] for o in order]:
                    order.append((fam, name, n))
    row["chapter_links"] = ",".join(f"{k}x{v}" for k, v in list(counts.items())[:4])
    if order:
        fam, name, n = order[0]
        row["verified_family"] = fam
        row["decisive_marker"] = f"{name} x{n}"
        row["reader_marker"] = ",".join(k for k in counts if "readerarea" in k or "reading-content" in k or "pages" in k)
        row["verdict"] = ("family-confirmed" if fam == row["rule_family"]
                          else f"family-mismatch(rule={row['rule_family']})")
    else:
        row["verdict"] = "no-chapter-markup"
    return row


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--limit", type=int, default=24)
    args = ap.parse_args()
    probe_rows = list(csv.DictReader((OUT / "family-probe.csv").open(encoding="utf-8")))
    # carry the census name over
    census = {r["domain"]: r for r in csv.DictReader((OUT / "adult-profile-census.csv").open(encoding="utf-8"))}
    todo = [p for p in probe_rows if p["home_status"] == "200" and p["verdict"].startswith("family-marker")]
    # existing profiles first, then the madara/mangathemesia hypotheses
    todo.sort(key=lambda r: (r["profile_exists"] != "yes", r["rule_family"] != "madara", r["domain"]))
    todo = todo[: args.limit]
    print(f"pass2: {len(todo)} domains", file=sys.stderr)
    rows = []
    with ThreadPoolExecutor(max_workers=8) as pool:
        for row in pool.map(probe, todo):
            row["name"] = census.get(row["domain"], {}).get("name", "")
            rows.append(row)
            print(f"  {row['domain']:<28} {row['series_status']:<4} {row['verified_family']:<14} "
                  f"{row['decisive_marker']:<26} {row['verdict']}", file=sys.stderr)
    with (OUT / "family-series-probe.csv").open("w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)
    print("wrote", OUT / "family-series-probe.csv")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
