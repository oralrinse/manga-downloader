# -*- coding: utf-8 -*-
import csv, os, sqlite3, collections, re
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
csv.field_size_limit(10**7)
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
con.row_factory = sqlite3.Row
def rk(d):
    d=(d or "").strip().lower().rstrip(".")
    if d.startswith("www."): d=d[4:]
    return d
inv=list(csv.DictReader(open(os.path.join(REPO,"docs/site-integration/inventory/site-inventory.csv"),encoding="utf-8-sig",newline="")))
prim={rk(r["primary_domain"]):r for r in inv}
nsfw=[dict(r) for r in con.execute("SELECT website_id,domain,base_domain,nsfw,check_status,http_status,name,title FROM websites WHERE nsfw=1")]
miss=[r for r in nsfw if rk(r["domain"]) not in prim and rk(r["base_domain"]) not in prim]
print("nsfw rows with NO inventory row by domain or base:", len(miss))
for r in miss[:20]: print("  ",r["website_id"],r["domain"],r["check_status"],r["http_status"])
# nsfw rows whose inventory row is NOT excluded as nsfw
other=[r for r in nsfw if (prim.get(rk(r["domain"])) or prim.get(rk(r["base_domain"]))) and (prim.get(rk(r["domain"])) or prim.get(rk(r["base_domain"])))["excluded_reason"]!="nsfw"]
print("\nnsfw rows matched to an inventory row NOT marked excluded_reason=nsfw:", len(other))
for r in other[:20]:
    i=prim.get(rk(r["domain"])) or prim.get(rk(r["base_domain"]))
    print("  ",r["website_id"],r["domain"],"-> inv",i["primary_domain"],"excl=",i["excluded_reason"],"nsfwcol=",i["nsfw"])
# reachability of nsfw rows
print("\nnsfw check_status:", collections.Counter(r["check_status"] for r in nsfw))
print("nsfw http:", collections.Counter(r["http_status"] for r in nsfw).most_common(6))
