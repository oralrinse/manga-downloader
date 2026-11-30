#!/usr/bin/env python3
"""Append S-MANGABALL and fanfox-alias evidence to the site-integration records.

Lead-owned bookkeeping only: touches docs/site-integration/raw/*.jsonl and
inventory/priority.csv, never production code.
"""
import csv
import json
from pathlib import Path

root = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/site-integration")
downloads = root / "raw" / "downloads.jsonl"
regression = root / "raw" / "regression.jsonl"
priority = root / "inventory" / "priority.csv"

mangaball_dl = {
    "domain": "mangaball.com",
    "url": "https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu",
    "adapter": "Mangaball",
    "chapter": "1",
    "chapters": 1,
    "pages": 34,
    "exit": 0,
    "verify_exit": 0,
    "bytes": 9156988,
    "sha256": "9447bb2522bdb1459a03e9cdbdaa25f070a0838d722977adc9b7f79021c70b7d",
    "squad": "S-MANGABALL",
    "note": "rewrite for .com JSON API (no CSRF); Baki = 1 en-deduped chapter of 34 pages; .net parity identical sha",
}
alias_dl = {
    "domain": "mangafox.me",
    "url": "https://mangafox.me/manga/boku_no_hero_academia/",
    "adapter": "Fanfox",
    "chapter": "1",
    "chapters": 466,
    "pages": 54,
    "exit": 0,
    "verify_exit": 0,
    "bytes": 12895266,
    "sha256": "c976d77f64dd004d9a75f1a44ebe1fa114f73bcfe731340aa204fe74a761ecd3",
    "squad": "S-FANFOX",
    "note": "alias parity after anchoring: mangafox.me yields the same bytes as fanfox.net; requires -x socks5h",
}

with downloads.open("a", encoding="utf-8") as fh:
    for row in (mangaball_dl, alias_dl):
        fh.write(json.dumps(row, ensure_ascii=False) + "\n")

with regression.open("a", encoding="utf-8") as fh:
    fh.write(json.dumps({
        "domain": "mangaball.com",
        "url": mangaball_dl["url"],
        "chapter": "1",
        "exit": 0,
        "verify_exit": 0,
        "sha256": mangaball_dl["sha256"],
        "bytes": mangaball_dl["bytes"],
        "entries": 34,
        "squad": "S-MANGABALL",
    }, ensure_ascii=False) + "\n")

rows = list(csv.DictReader(priority.open(encoding="utf-8", newline="")))
fields = list(rows[0].keys())
for row in rows:
    if row["site_id"] == "S-FANFOX":
        row["queue_reason"] = (
            "existing adapter parses 466 chapters; direct egress is parked, needs -x socks5h; "
            "lead hardening landed: host-anchored regex (fanfox.net|mangafox.me, m.* rejected), "
            "isAdult cookie for both hosts, empty title/chapter list now a clear error; "
            "mangafox.me alias verified byte-identical (sha c976d77f); review not required (small hardening)"
        )

if not any(r["site_id"] == "S-MANGABALL" for r in rows):
    rows.append({
        "site_id": "S-MANGABALL",
        "domain": "mangaball.com",
        "family": "native",
        "adapter": "Mangaball",
        "bucket": "A",
        "priority": "P1",
        "status": "DONE_LIVE",
        "queue_reason": (
            "E02+E07: .net -> .com, Next.js JSON API, no CSRF; rewrite landed (JSON POST, "
            "en dedupe by number, pages from chapter-detail); Baki 1 ch/34 pages sha 9447bb25; "
            "Tears 140 en-deduped; akemi 0 chapters exits 1; QA LIVE, review pending"
        ),
    })

with priority.open("w", encoding="utf-8", newline="") as fh:
    writer = csv.DictWriter(fh, fieldnames=fields)
    writer.writeheader()
    writer.writerows(rows)

print(f"downloads rows: {sum(1 for _ in downloads.open())}, regression rows: {sum(1 for _ in regression.open())}")
print(f"priority rows: {len(rows)}")
