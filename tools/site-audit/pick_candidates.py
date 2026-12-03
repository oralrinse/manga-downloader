import gzip
import json
import sqlite3
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
RES = Path("/mnt/h/PersonalComputerSoftware/Code/MangaResources")
db = sqlite3.connect(f"file:{RES}/database/manga.db?mode=ro", uri=True)
db.row_factory = sqlite3.Row

raw = gzip.open(ROOT / "profile/data/profiles-v1.json.gz", "rt", encoding="utf-8").read()
data = json.loads(raw)
profiles = data["profiles"] if isinstance(data, dict) and "profiles" in data else data

by_family = {}
for p in profiles:
    fam = p.get("family") or p.get("Family")
    doms = p.get("domains") or p.get("Domains") or []
    for d in doms:
        by_family.setdefault(fam, set()).add(d.lower().removeprefix("www."))

print("families:", {k: len(v) for k, v in by_family.items()})

rows = {r["base_domain"]: r for r in db.execute(
    "select website_id, name, domain, base_domain, check_status, http_status, nsfw, language, primary_ecosystem "
    "from websites")}

for fam in ("madara", "mangareader", "mangathemesia"):
    doms = by_family.get(fam, set())
    # P25.1: content classification is not a candidate filter. An adult site with
    # a working page is as probe-worthy as any other; authorization is decided
    # when content is actually downloaded, not when a candidate is listed.
    ok = [d for d in doms if d in rows and rows[d]["check_status"] == "ok"]
    # skip domains we already verified in this session
    verified = {"mangaread.org", "rokaricomics.com"}
    ok = [d for d in ok if d not in verified]
    print(f"\n{fam}: profile domains={len(doms)} db-ok={len(ok)}")
    for d in sorted(ok)[:25]:
        r = rows[d]
        print(f"  {d:32s} lang={r['language']!r:12s} eco={r['primary_ecosystem']!r:10s} name={r['name'][:40]!r}")
