"""Explain the 27 adult domains that already have a bundle profile, and the
32 token-only matches rated GENERAL."""
import csv
import sqlite3
from collections import defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
DB = Path(r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db")
rows = list(csv.DictReader((ROOT / "docs/p25/agents/b/adult-profile-census.csv").open(encoding="utf-8")))
db = sqlite3.connect(DB)
db.row_factory = sqlite3.Row

print("=== profile EXISTS (27): DB rows sharing the domain ===")
for r in rows:
    if r["profile_exists"] != "yes":
        continue
    hits = [dict(x) for x in db.execute(
        "SELECT website_id, name, nsfw FROM websites WHERE lower(base_domain)=? OR lower(domain)=?",
        (r["domain"], r["domain"]))]
    flags = ",".join(f"{h['website_id']}:nsfw={h['nsfw']}" for h in hits)
    print(f"{r['domain']:<32} {r['profile_id']:<44} rows={len(hits)} {flags}")

print("\n=== token-only GENERAL (excluded from the adult count) ===")
for r in rows:
    if r["content_rating"] != "GENERAL":
        continue
    print(f"{r['domain']:<34} name={r['name'][:40]:<40} adapter={r['adapter']}")
