# -*- coding: utf-8 -*-
"""Targeted lookups needed to finish the report."""
import csv, json, gzip, os, re, sqlite3, collections
from urllib.parse import urlparse
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
def load(rel):
    with open(os.path.join(REPO, rel), encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))
inv = load(r"docs\site-integration\inventory\site-inventory.csv")
mat = load(r"docs\site-integration\inventory\site-test-matrix.csv")
for r in inv:
    if "seinagi" in (r["primary_domain"] or ""):
        print("INV seinagi:", r["site_id"], r["primary_domain"], "alt=", r["alt_domains"], "nsfw=", r["nsfw"], "excl=", r["excluded_reason"], "adapter=", r["current_adapter"])
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
for r in con.execute("SELECT website_id,domain,base_domain,nsfw FROM websites WHERE domain LIKE '%seinagi%' OR base_domain LIKE '%seinagi%'"):
    print("DB seinagi:", tuple(r))
print()
b = json.load(gzip.open(os.path.join(REPO, "profile", "data", "profiles-v1.json.gz"), "rt", encoding="utf-8"))
SLD2 = {"org.es","co.uk","com.br","com.au","co.jp","com.mx","com.ar","co.id","com.tr","com.ua","com.pl","or.jp","ne.jp","co.kr","com.cn","com.tw","com.vn","co.th","com.ph","com.my","com.sg","com.hk","co.in","com.pk","com.eg","com.sa","co.za","com.ng","co.ke","com.co","com.pe","com.ve","com.ec","com.uy","com.py","com.bo","com.do","com.gt","com.ni","com.pa","com.sv","com.hn","com.cr","org.uk","me.uk","ac.uk","net.au","org.au","co.nz","com.ru"}
def canon(d):
    d = (d or "").strip().lower().rstrip(".")
    if d.startswith("www."): d = d[4:]
    p = d.split(".")
    if len(p) >= 3 and ".".join(p[-2:]) in SLD2: d = ".".join(p[-3:])
    return d
db = {r[0] for r in con.execute("SELECT lower(domain) FROM websites")} | {canon(r[0]) for r in con.execute("SELECT base_domain FROM websites")}
doms = collections.defaultdict(list)
for p in b["profiles"]:
    ds = list(p.get("domains") or [])
    if p.get("base_url"): ds.append(urlparse(p["base_url"]).hostname or "")
    for d in ds:
        if d: doms[canon(d)].append(p)
print("profile distinct domains", len(doms))
print("not in DB:", [d for d in doms if d not in db])
print("multi-profile domains:", [(d, len(v)) for d, v in doms.items() if len(v) > 1][:10])
print("domains with >1 domain entry in bundle:", sum(1 for p in b["profiles"] if len(set(p.get('domains') or [])) > 1))
print("profile families:", collections.Counter(p.get("family") for p in b["profiles"]).most_common())
print("verification_status:", collections.Counter(p.get("verification_status") for p in b["profiles"]).most_common())
print("enabled:", collections.Counter(bool(p.get("enabled")) for p in b["profiles"]))
print("authorization_status:", collections.Counter(p.get("authorization_status") for p in b["profiles"]).most_common())
print()
print("matrix hosts not in DB:", [r["domain"] for r in mat if r["domain"].lower() not in db and canon(r["domain"]) not in db])
print()
print("matrix rows with cbz_sha256:", sum(1 for r in mat if r["cbz_sha256"].strip()))
print("matrix adult-keyword GENERAL:", [(r["domain"], r["status"]) for r in mat if re.search(r"hentai|porn|nsfw|xxx|adult|18\+|yaoi|yuri|doujin", r["domain"], re.I)])
