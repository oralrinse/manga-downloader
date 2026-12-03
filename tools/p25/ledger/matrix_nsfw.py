# -*- coding: utf-8 -*-
import csv, json, gzip, os, collections
csv.field_size_limit(10**7)
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
DB = "file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro"
import sqlite3
con = sqlite3.connect(DB, uri=True); con.row_factory = sqlite3.Row

def load(p):
    with open(os.path.join(REPO, p), encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))

inv = load(r"docs\site-integration\inventory\site-inventory.csv")
mat = load(r"docs\site-integration\inventory\site-test-matrix.csv")

# DB nsfw map
db = {r["website_id"]: dict(r) for r in con.execute("SELECT website_id,base_domain,domain,nsfw,name FROM websites")}
dom2ids = collections.defaultdict(list)
for r in db.values():
    dom2ids[r["base_domain"].lower()].append(r["website_id"])

matdom = {r["domain"].lower().strip().lstrip("www.") if r["domain"].lower().startswith("www.") else r["domain"].lower().strip(): r for r in mat}
# careful
matdom = {}
for r in mat:
    d = r["domain"].lower().strip()
    if d.startswith("www."): d = d[4:]
    matdom[d] = r

print("### matrix domains that are nsfw=1 in DB")
for d, r in sorted(matdom.items()):
    ids = dom2ids.get(d)
    if not ids:
        # try base domain match
        cand = [x for x in db.values() if x["domain"].lower() == d or x["base_domain"].lower() == d]
        if cand:
            ids = [c["website_id"] for c in cand]
    if ids:
        ns = [db[i]["nsfw"] for i in ids]
        if any(n == 1 for n in ns):
            print("  NSFW-IN-MATRIX %-32s status=%-26s l8=%s sha=%s ids=%s" % (d, r["status"], r["l8"], r["cbz_sha256"][:10], ids))
print("\n### matrix domains not in DB")
for d, r in sorted(matdom.items()):
    hit = any(x["domain"].lower() == d or x["base_domain"].lower() == d for x in db.values())
    if not hit:
        print("  %-32s %-26s notes=%s" % (d, r["status"], r["notes"][:80]))

print("\n### inventory rows not in DB by site_id")
inv_ids = set(r["site_id"] for r in inv)
db_ids = set(db.keys())
print("  inv not in db:", len(inv_ids - db_ids), list(inv_ids - db_ids)[:5])
print("  db not in inv:", len(db_ids - inv_ids), sorted(db_ids - inv_ids)[:5])

print("\n### matrix status counts by nsfw")
cnt = collections.Counter()
for d, r in matdom.items():
    ids = dom2ids.get(d, [])
    ns = "nsfw" if any(db[i]["nsfw"] == 1 for i in ids) else ("clean" if ids else "notdb")
    cnt[(r["status"], ns)] += 1
for k, v in sorted(cnt.items()):
    print("  %-28s %-7s %d" % (k[0], k[1], v))
