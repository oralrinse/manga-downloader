import csv
import json
import sqlite3
from collections import Counter, defaultdict

base = r"H:\PersonalComputerSoftware\Code\MangaResources"
app = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"

rows = list(csv.DictReader(open(base + r"\catalog\profiles-candidates.csv", encoding="utf-8")))
print("profiles", len(rows))
print("repos", Counter(r["repo"] for r in rows))
print("files", len({(r["repo"], r["file"]) for r in rows}))
print("licenses", Counter(r["license"] for r in rows))
print("nsfw", Counter(r["nsfw"] for r in rows))

zh = json.load(open(app + r"\tools\p11\zh_records.json", encoding="utf-8"))
print("zh type", type(zh), len(zh))
recs = zh if isinstance(zh, list) else zh.get("records", [])
print("zh records", len(recs))
print("zh keys", list(recs[0].keys()))
print("zh category", Counter(r.get("category") for r in recs))
print("zh family", Counter(r.get("family") for r in recs))

db = sqlite3.connect(base + r"\database\manga.db")
per_repo = list(db.execute(
    "select repo, count(*) from source_rules group by repo order by count(*) desc"))
print("rule repos", len(per_repo), "total rules", sum(n for _, n in per_repo))
used_repos = {r["repo"] for r in rows}
print("repos used by candidates", sorted(used_repos))
