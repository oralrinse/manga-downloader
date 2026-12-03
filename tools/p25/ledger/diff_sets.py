# -*- coding: utf-8 -*-
import csv, json, gzip, sqlite3, collections, os
from urllib.parse import urlparse
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
csv.field_size_limit(10**7)
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
con.row_factory = sqlite3.Row
def rk(d):
    d=(d or "").strip().lower().rstrip(".")
    if d.startswith("www."): d=d[4:]
    return d
db = {rk(r["base_domain"]): r["nsfw"] for r in con.execute("SELECT base_domain,nsfw FROM websites")}
db_dom = {rk(r["domain"]): r["nsfw"] for r in con.execute("SELECT domain,nsfw FROM websites")}
print("db canonical", len(db), "db domains", len(db_dom))

inv = list(csv.DictReader(open(os.path.join(REPO,"docs/site-integration/inventory/site-inventory.csv"),encoding="utf-8-sig",newline="")))
invprim = {rk(r["primary_domain"]): r for r in inv}
print("inv rows", len(inv), "distinct primary", len(invprim))
print("inv primary not in db canonical:", sum(1 for k in invprim if k not in db))
print("  of those nsfw=yes:", sum(1 for k,r in invprim.items() if k not in db and r["nsfw"]=="yes"))
for k,r in sorted(invprim.items()):
    if k not in db: print("   A? %-32s nsfw=%-3s excl=%-22s status=%s" % (k, r["nsfw"], r["excluded_reason"], r["check_status"]))
print("db canonical not in inv primary:", sum(1 for k in db if k not in invprim))
print("  of those nsfw=1:", sum(1 for k in db if k not in invprim and db[k]==1))
for k in sorted(db):
    if k not in invprim and db[k]==1: print("   B-missing-from-inv", k)

# matrix
mat = list(csv.DictReader(open(os.path.join(REPO,"docs/site-integration/inventory/site-test-matrix.csv"),encoding="utf-8-sig",newline="")))
print("\nmatrix rows", len(mat), "not in db:", sum(1 for r in mat if rk(r["domain"]) not in db_dom and rk(r["domain"]) not in db))
print("  adult-looking matrix not-in-db:")
AD = ("hentai","porn","nsfw","adult","xxx","18","doujin","yuri","yaoi","milf","sex")
for r in mat:
    k=rk(r["domain"])
    if k in db_dom or k in db: continue
    if any(a in k for a in AD): print("   ", k, r["status"])

# profiles
b = json.load(gzip.open(os.path.join(REPO,"profile/data/profiles-v1.json.gz"),"rt",encoding="utf-8"))
profs=b["profiles"]
ns=[p for p in profs if (p.get("metadata") or {}).get("nsfw")]
print("\nprofiles", len(profs), "nsfw=true profiles", len(ns))
doms=set()
for p in ns:
    for d in p.get("domains",[]): doms.add(rk(d))
print("  distinct nsfw profile domains", len(doms))
notdb=[d for d in doms if d not in db_dom and d not in db]
print("  of those not in db:", len(notdb))
print("  ", sorted(notdb)[:40])
indb=[d for d in doms if d in db_dom or d in db]
print("  in db:", len(indb))
# what nsfw label do those carry?
print("  db label of in-db nsfw-profile domains:", collections.Counter((db_dom.get(d) if d in db_dom else db.get(d)) for d in indb))

# all profile domains coverage
alld=set()
for p in profs:
    for d in p.get("domains",[]): alld.add(rk(d))
print("\nall profile domains", len(alld), "in db", sum(1 for d in alld if d in db_dom or d in db))
