#!/usr/bin/env python3
"""Build docs/site-integration/inventory/site-test-matrix.csv from the raw probe JSONL files.

Inputs (all written by tools/site-probe and the download loop):
  raw/probe-native-home.jsonl  one record per native adapter homepage (identification)
  raw/probe-details-*.jsonl    per-series probes (title/chapters/pages)
  raw/downloads.jsonl          real download + verify-cbz results

Output: site-test-matrix.csv, one row per registrable domain (mirrors collapsed by hand
in MIRRORS below, because counting qimanga.com and qimanhwa.com separately would
inflate the result).
"""
import csv
import glob
import json
import os
import sys
from urllib.parse import urlparse

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
RAW = os.path.join(ROOT, "docs", "site-integration", "raw")
OUT = os.path.join(ROOT, "docs", "site-integration", "inventory", "site-test-matrix.csv")

# domains that serve the same content and must be counted once
MIRRORS = {
    "qimanhwa.com": "qimanga.com",
    "aurorascans.com": "qimanga.com",
    "mangafox.me": "fanfox.net",
    "mangaball.net": "mangaball.com",
}


def load(pattern):
    rows = []
    for path in sorted(glob.glob(os.path.join(RAW, pattern))):
        with open(path, encoding="utf-8") as f:
            for line in f:
                line = line.strip()
                if line:
                    rows.append(json.loads(line))
    return rows


def domain_of(url):
    return urlparse(url).netloc.lower().split(":")[0]


def main():
    home = load("probe-native-home.jsonl")
    details = load("probe-details-*.jsonl")
    downloads = load("downloads.jsonl")

    by_domain = {}

    def row(dom):
        # apex and www are the same site: one row per registrable host. Without
        # this the same site could appear twice (e.g. leercapitulo.co PARTIAL
        # from a probe plus www.leercapitulo.co LIVE from a download).
        dom = dom.lower()
        if dom.startswith("www."):
            dom = dom[4:]
        if dom in MIRRORS:
            dom = MIRRORS[dom]
        return by_domain.setdefault(dom, {
            "domain": dom,
            "adapter": "",
            "home_status": "",
            "series_url": "",
            "title": "",
            "chapters": "",
            "pages": "",
            "download_exit": "",
            "verify_exit": "",
            "cbz_bytes": "",
            "sha256": "",
            "status": "",
            "error_code": "",
            "notes": "",
        })

    for r in home:
        dom = domain_of(r["url"])
        x = row(dom)
        if r.get("error"):
            x["home_status"] = "FAIL"
            x["error_code"] = "E03"
            x["notes"] = r["error"][:160]
        else:
            x["home_status"] = "OK"
            if not x["adapter"]:
                x["adapter"] = r.get("adapter", "")

    for r in details:
        dom = domain_of(r["url"])
        if dom in MIRRORS:
            # keep the canonical domain's evidence only
            pass
        x = row(dom)
        if r.get("adapter") and not x["adapter"]:
            x["adapter"] = r["adapter"]
        if r.get("error"):
            if not x["status"]:
                x["status"] = "PARTIAL"
                x["error_code"] = guess_code(r)
                x["notes"] = (r["error"] or "")[:160]
            continue

        if not x["series_url"] or (r.get("pages") or 0) > int(x["pages"] or 0):
            x["series_url"] = r["url"]
            x["title"] = (r.get("title") or "")[:80]
            x["chapters"] = r.get("chapters", "")
            x["pages"] = r.get("pages", "")
            x["status"] = "PAGES_OK"

    for r in downloads:
        dom = domain_of(r["url"])
        x = row(dom)
        x["download_exit"] = r["exit"]
        x["verify_exit"] = r["verify_exit"]
        x["cbz_bytes"] = r["bytes"]
        x["sha256"] = r["sha256"]
        # A verified download proves the chapter list and page list were parsed,
        # even when the site was not part of the probe sweep (family sites).
        if r.get("chapters") and not x["chapters"]:
            x["chapters"] = r["chapters"]
        if r.get("pages") and not x["pages"]:
            x["pages"] = r["pages"]
        if r["exit"] == 0 and r["verify_exit"] == 0:
            x["status"] = "LIVE_DOWNLOAD_VERIFIED"
            x["error_code"] = ""
            x["note_dl"] = ""
        elif r["exit"] == 0 and r["verify_exit"] != 0:
            x["status"] = "PARTIAL"
            x["error_code"] = "E16"
            x["notes"] = (r.get("verify") or "")[:160]
        else:
            x["status"] = "PARTIAL"
            x["error_code"] = "E15"
            x["notes"] = (r.get("verify") or "")[:160]

    for x in by_domain.values():
        if x["status"] == "LIVE_DOWNLOAD_VERIFIED":
            # notes from an earlier failed series probe are noise on a row that
            # ultimately passed; keep only download-stage evidence
            x["notes"] = ""
        elif not x["status"]:
            if x["home_status"] == "OK":
                x["status"] = "IDENTIFIED"
            elif x["home_status"] == "FAIL":
                x["status"] = "UNREACHABLE"

    # enrich with the deduplicated inventory (site_id, category, upstream flags)
    inv = os.path.join(ROOT, "docs", "site-integration", "inventory", "site-inventory.csv")
    if os.path.exists(inv):
        def norm(d):
            return d.lower().removeprefix("www.")
        index = {}
        with open(inv, encoding="utf-8") as f:
            for r in csv.DictReader(f):
                index.setdefault(norm(r["primary_domain"]), r)
        for x in by_domain.values():
            r = index.get(norm(x["domain"]))
            if r:
                x["site_id"] = r["site_id"]
                x["category"] = r["category"]
                x["broken"] = r["broken"]
                x["nsfw"] = r["nsfw"]
                x["upstream_check"] = r["check_status"]
    order = {"LIVE_DOWNLOAD_VERIFIED": 5, "PAGES_OK": 4, "PARTIAL": 3, "IDENTIFIED": 2,
             "UNREACHABLE": 1, "": 0}
    rows = sorted(by_domain.values(), key=lambda x: (-order.get(x["status"], 0), x["domain"]))
    cols = ["site_id", "domain", "adapter", "category", "broken", "nsfw", "upstream_check",
            "home_status", "series_url", "title", "chapters", "pages",
            "download_exit", "verify_exit", "cbz_bytes", "sha256", "status", "error_code", "notes"]
    with open(OUT, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=cols, extrasaction="ignore")
        w.writeheader()
        w.writerows(rows)
    print(f"wrote {OUT}: {len(rows)} domains")
    from collections import Counter
    print(Counter(r["status"] for r in rows))


def guess_code(r):
    err = (r.get("error") or "").lower()
    step = r.get("failed_step") or ""
    if "no such host" in err or "dns" in err:
        return "E01"
    if "no adapter matched" in err:
        return "E04"
    if "no chapter list" in err or "empty chapter list" in err:
        return "E08"
    if "no chapter list" in err and "ajax" in err:
        return "E10"
    if "could not find series id" in err:
        return "E04"
    if "no __next_f" in err:
        return "E07"
    if "no pages found" in err:
        return "E11"
    if step == "chapters":
        return "E08"
    if step == "title":
        return "E07"
    if step == "chapter":
        return "E11"
    return "E18"


if __name__ == "__main__":
    sys.exit(main())
