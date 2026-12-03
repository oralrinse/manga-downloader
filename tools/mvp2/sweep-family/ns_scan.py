#!/usr/bin/env python3
"""Scan every NO_SERIES_LINK homepage for the signal that explains the class.

For each row: refetch the final homepage (https -> http, through the proxy),
then record byte size, detected theme, chapter-ish link count, JS-app markers and
any series-ish path base outside the MVP heuristic (/truyen/, /seri/, /komik/,
/doujin/, root slug). Writes ns-scan.jsonl plus a bucketed summary, so report.md
can say *why* a site is NO_SERIES_LINK instead of only that it is.

Usage: python3 ns_scan.py [--workers 4]
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from collections import Counter, defaultdict
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.parse import urljoin, urlsplit

import requests

OUT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/mvp2/agents/sweep-family")
RESULTS = OUT / "results.jsonl"
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

CHAPTERISH = re.compile(
    r"/(?:chapter|chapitre|capitulo|capítulo|bolum|bölüm|chap|ch)[-_ ]?\d+|/\d{1,4}/?$", re.I)
KINDS = ("manga", "webtoon", "manhwa", "comic", "series", "book")
ALT_BASES = ("truyen", "seri", "komik", "doujin", "catalogue", "manhwas", "mangas", "read", "title")
JS_MARKERS = ("__NEXT_DATA__", "window.__NUXT__", "id=\"app\"", "data-reactroot",
              "window.__INITIAL_STATE__", "ng-version", "/_next/static", "/assets/index-")


def fetch(url: str):
    try:
        r = requests.get(url, headers={"User-Agent": UA},
                         proxies={"http": PROXY, "https": PROXY},
                         timeout=25, verify=False, allow_redirects=True)
        return r.status_code, r.url, r.text[:800_000], ""
    except Exception as exc:  # noqa: BLE001
        return 0, url, "", f"{type(exc).__name__}: {exc}"[:160]


def scan(rec: dict) -> dict:
    dom = rec["domain"]
    host = rec.get("final_host") or dom
    out = {"domain": dom, "final_host": host, "status": rec.get("status"), "home_status": 0,
           "bytes": 0, "theme": [], "chapterish": 0, "series_link": "", "alt_base": "",
           "js_markers": [], "note": ""}
    url = f"https://{host}/"
    st, final, html, err = fetch(url)
    if not st:
        st, final, html, err = fetch(f"http://{host}/")
    out["home_status"] = st
    if not st:
        out["note"] = f"refetch failed: {err}"
        return out
    out["bytes"] = len(html)
    out["theme"] = [t for t in Counter(re.findall(r"/wp-content/themes/([A-Za-z0-9._-]+)/", html)).most_common(3)]
    hrefs = re.findall(r"""href=["']([^"']+)["']""", html, re.I)
    chap = [h for h in hrefs if CHAPTERISH.search(h)]
    out["chapterish"] = len(chap)
    out["js_markers"] = [m for m in JS_MARKERS if m in html]
    # a series-ish link whose base the heuristic does not know
    for h in hrefs:
        p = urlsplit(urljoin(final, h)).path.strip("/").split("/")
        if len(p) >= 2 and p[0] and p[0].lower() in ALT_BASES:
            out["alt_base"] = f"/{p[0]}/{p[1][:60]}"
            break
    for h in hrefs:
        p = urlsplit(urljoin(final, h)).path.strip("/").split("/")
        if len(p) >= 2 and p[0].lower() in KINDS:
            out["series_link"] = f"/{p[0]}/{p[1][:60]}"
            break
    return out


def bucket(rec: dict) -> str:
    if not rec["home_status"]:
        return "refetch failed"
    if "/wp-content/themes/madara" in str(rec["theme"]) or "madara" in str(rec["theme"]):
        return "Madara theme but no recognised series link"
    if rec["alt_base"]:
        return "series under unknown path base"
    if rec["js_markers"]:
        return "JS-rendered app shell"
    if rec["chapterish"]:
        return "chapter links but no series link"
    if rec["bytes"] < 3000:
        return "near-empty page"
    return "content site without manga series links"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--workers", type=int, default=4)
    args = ap.parse_args()

    rows = [json.loads(l) for l in RESULTS.read_text(encoding="utf-8").splitlines() if l.strip()]
    todo = [r for r in rows if r["status"] == "NO_SERIES_LINK"]
    print(f"scanning {len(todo)} NO_SERIES_LINK homepages", flush=True)
    with ThreadPoolExecutor(max_workers=args.workers) as ex:
        scanned = list(ex.map(scan, todo))

    with (OUT / "ns-scan.jsonl").open("w", encoding="utf-8") as fh:
        for rec in scanned:
            fh.write(json.dumps(rec, ensure_ascii=False) + "\n")

    buckets = defaultdict(list)
    for rec in scanned:
        buckets[bucket(rec)].append(rec)
    print(f"\n{'bucket':48s} count  examples")
    for name, recs in sorted(buckets.items(), key=lambda kv: -len(kv[1])):
        print(f"{name:48s} {len(recs):5d}  {', '.join(r['domain'] for r in recs[:4])}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
