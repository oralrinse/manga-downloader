#!/usr/bin/env python3
"""Produce the P25.1 headline counts, in one place, from the two shipped files.

Every number the round report quotes comes from here:

  docs/site-integration/inventory/site-inventory.csv   (classification + pool)
  docs/site-integration/inventory/site-test-matrix.csv (verification + archives)

The join is deliberately conservative.  A matrix row is counted as ADULT only
when its own domain, one of its inventory aliases, or its registrable base
domain carries an ADULT rating; anything else falls back to the base domain and
then to UNKNOWN.  That order matters because the matrix is keyed by host
(``manhua.zaimanhua.com``, ``www.pornhwaz.com``) while the inventory is keyed by
registrable domain.

Usage: python tools/p25/final_stats.py [--json out.json]
"""
from __future__ import annotations

import argparse
import collections
import csv
import json
import os

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
INV = os.path.join(ROOT, "docs", "site-integration", "inventory")
DB = os.path.join(ROOT, "..", "..", "MangaResources", "database", "manga.db")

PUBLIC_SUFFIXES = {
    "co.uk", "org.uk", "ac.uk", "com.au", "com.br", "com.tr", "com.cn", "com.tw",
    "co.jp", "co.kr", "co.id", "co.th", "co.za", "com.mx", "com.ar", "com.es",
    "org.es", "com.pl", "com.ua", "com.ru", "co.il", "com.sg", "com.my", "com.ph",
    "com.vn", "com.np", "com.pk", "com.eg", "com.sa", "com.hk", "org.cn", "net.cn",
    "gov.cn", "edu.cn", "my.id", "web.id", "or.id", "ac.id", "sch.id", "ponpes.id",
    "blogspot.com", "wixsite.com", "github.io", "netlify.app", "vercel.app",
}


def base_domain(host: str) -> str:
    host = host.split(":")[0].lower().strip().strip(".")
    if not host:
        return ""
    parts = host.split(".")
    if len(parts) <= 2:
        return host
    if ".".join(parts[-2:]) in PUBLIC_SUFFIXES:
        return ".".join(parts[-3:])
    return ".".join(parts[-2:])


def load_inventory() -> list[dict]:
    with open(os.path.join(INV, "site-inventory.csv"), encoding="utf-8") as fh:
        return list(csv.DictReader(fh))


def load_matrix() -> list[dict]:
    with open(os.path.join(INV, "site-test-matrix.csv"), encoding="utf-8") as fh:
        return list(csv.DictReader(fh))


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--json", default=os.path.join(ROOT, "docs", "p25", "stats.json"))
    args = ap.parse_args()

    inv = load_inventory()
    matrix = load_matrix()

    rating_by_domain: dict[str, str] = {}
    rating_by_base: dict[str, str] = {}
    for row in inv:
        rating = row["content_rating"]
        rating_by_domain[row["primary_domain"].lower()] = rating
        for alt in (row["alt_domains"] or "").split(";"):
            alt = alt.strip().lower()
            if alt:
                rating_by_domain.setdefault(alt, rating)
        bd = base_domain(row["primary_domain"])
        # A base domain shared by several rows inherits ADULT if any row says so.
        if bd:
            if rating_by_base.get(bd) != "ADULT":
                rating_by_base[bd] = rating

    def rating_of(host: str) -> str:
        host = host.lower().strip()
        if host.startswith("www."):
            host = host[4:]
        if host in rating_by_domain:
            return rating_by_domain[host]
        return rating_by_base.get(base_domain(host), "UNKNOWN")

    pool = collections.Counter(r["content_rating"] for r in inv)
    pool_by_source = collections.Counter(r["rating_source"] for r in inv)

    status = collections.Counter()
    live_by_rating = collections.Counter()
    l8_rows, cbz, cbz_live = 0, set(), set()
    adult_live, general_live, unknown_live = [], [], []
    historical = collections.Counter()
    for row in matrix:
        dom = row["domain"]
        rating = rating_of(dom)
        status[row["status"]] += 1
        if row["l8"] == "yes":
            l8_rows += 1
        if row["cbz_sha256"]:
            cbz.add(row["cbz_sha256"])
        if row["status"] == "LIVE_DOWNLOAD_VERIFIED":
            live_by_rating[rating] += 1
            if row["cbz_sha256"]:
                cbz_live.add(row["cbz_sha256"])
            {"ADULT": adult_live, "GENERAL": general_live}.get(rating, unknown_live).append(dom)
        elif row["status"] == "LIVE_HISTORICAL_2026-11-29":
            historical[rating] += 1

    db_counts = {}
    if os.path.exists(DB):
        import sqlite3
        conn = sqlite3.connect(f"file:{DB}?mode=ro", uri=True)
        for table in ("websites", "source_rules", "website_sources", "repositories",
                      "domains", "check_results"):
            db_counts[table] = conn.execute(f"select count(*) from {table}").fetchone()[0]
        db_counts["nsfw_0"], db_counts["nsfw_1"] = conn.execute(
            "select sum(nsfw=0), sum(nsfw=1) from websites").fetchone()
        conn.close()

    live_total = sum(live_by_rating.values())
    stats = {
        "generated_by": "tools/p25/final_stats.py",
        "source_files": [
            "docs/site-integration/inventory/site-inventory.csv",
            "docs/site-integration/inventory/site-test-matrix.csv",
        ],
        "database": db_counts,
        "pool": {
            "inventory_rows": len(inv),
            "by_content_rating": {k: pool.get(k, 0) for k in ("GENERAL", "TEEN", "ADULT", "UNKNOWN")},
            "by_rating_source": dict(pool_by_source),
            "excluded_reason": dict(collections.Counter(
                (r["excluded_reason"] or "(eligible)") for r in inv)),
        },
        "matrix": {
            "rows": len(matrix),
            "status": dict(status),
            "live_total": live_total,
            "live_by_rating": dict(live_by_rating),
            "live_historical_by_rating": dict(historical),
            "l8_rows": l8_rows,
            "distinct_cbz_sha256": len(cbz),
            "distinct_cbz_sha256_live": len(cbz_live),
        },
        "headline": {
            "total_sites_db": db_counts.get("websites"),
            "general_sites": pool.get("GENERAL", 0),
            "adult_sites": pool.get("ADULT", 0),
            "unknown_sites": pool.get("UNKNOWN", 0),
            "live_total": live_total,
            "general_live": live_by_rating.get("GENERAL", 0),
            "adult_live": live_by_rating.get("ADULT", 0),
            "unknown_live": live_by_rating.get("UNKNOWN", 0),
            "adult_live_domains": sorted(adult_live),
            "general_live_sample": sorted(general_live)[:5],
            "unknown_live_domains": sorted(unknown_live),
            "alias": status.get("ALIAS", 0),
            "blocked": status.get("BLOCKED", 0),
            "unreachable": status.get("UNREACHABLE", 0),
            "historical_live": status.get("LIVE_HISTORICAL_2026-11-29", 0),
            "l8": l8_rows,
            "distinct_cbz_sha256": len(cbz),
            "distinct_cbz_sha256_live": len(cbz_live),
        },
    }

    with open(args.json, "w", encoding="utf-8") as fh:
        json.dump(stats, fh, indent=2, ensure_ascii=False)
        fh.write("\n")

    h = stats["headline"]
    print(f"wrote {args.json}")
    print(f"total sites (db)      {h['total_sites_db']}")
    print(f"pool rows (inventory) {len(inv)}")
    print(f"GENERAL / ADULT / UNKNOWN sites  {h['general_sites']} / {h['adult_sites']} / {h['unknown_sites']}")
    print(f"LIVE total            {h['live_total']}")
    print(f"  GENERAL LIVE        {h['general_live']}")
    print(f"  ADULT LIVE          {h['adult_live']}  {', '.join(h['adult_live_domains'])}")
    print(f"  UNKNOWN LIVE        {h['unknown_live']}")
    print(f"ALIAS {h['alias']}  BLOCKED {h['blocked']}  UNREACHABLE {h['unreachable']}  HISTORICAL {h['historical_live']}")
    print(f"L8 {h['l8']}  distinct CBZ sha256 {h['distinct_cbz_sha256']}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
