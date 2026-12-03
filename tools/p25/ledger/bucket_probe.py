# -*- coding: utf-8 -*-
import csv, json, gzip, glob, os, sqlite3, collections, re
from urllib.parse import urlparse
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
OUT = os.path.join(REPO, "docs", "p25", "ledger")
csv.field_size_limit(10**7)
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
con.row_factory = sqlite3.Row
def rk(d):
    d=(d or "").strip().lower().rstrip(".")
    if d.startswith("www."): d=d[4:]
    return d
def load(rel):
    return list(csv.DictReader(open(os.path.join(REPO,rel),encoding="utf-8-sig",newline="")))

mat = load(r"docs\site-integration\inventory\site-test-matrix.csv")
inv = load(r"docs\site-integration\inventory\site-inventory.csv")
matd = {rk(r["domain"]): r for r in mat}
invd = {}
for r in inv:
    invd.setdefault(rk(r["primary_domain"]), r)
    for a in (r["alt_domains"] or "").split(";"):
        if a.strip(): invd.setdefault(rk(a), r)

# download evidence per host
live_hosts = collections.Counter(); sha_hosts = collections.defaultdict(set)
for f in glob.glob(os.path.join(REPO,"docs","site-integration","raw","downloads-*.jsonl")):
    for line in open(f,encoding="utf-8"):
        line=line.strip()
        if not line: continue
        try: rec=json.loads(line)
        except Exception: continue
        h=rk(rec.get("host") or rec.get("site") or "")
        if not h: continue
        if (rec.get("status") or "").upper().startswith("LIVE") or (rec.get("status") or "").upper() in ("L7","L8","VERIFIED"):
            live_hosts[h]+=1
        if rec.get("cbz_sha256"): sha_hosts[h].add(rec["cbz_sha256"])

b = json.load(gzip.open(os.path.join(REPO,"profile/data/profiles-v1.json.gz"),"rt",encoding="utf-8"))
profs=b["profiles"]
prof_dom = collections.defaultdict(list)
for p in profs:
    for d in p.get("domains",[]): prof_dom[rk(d)].append(p)

rows = [dict(r) for r in con.execute("SELECT website_id,name,domain,base_domain,nsfw,check_status,http_status,title,notes FROM websites")]
nsfw_rows=[r for r in rows if r["nsfw"]==1]
print("nsfw=1", len(nsfw_rows))
cnt=collections.Counter(); ex=collections.defaultdict(list)
for r in nsfw_rows:
    d=rk(r["domain"]); k=rk(r["base_domain"])
    m = matd.get(d) or matd.get(k)
    i = invd.get(d) or invd.get(k)
    p = prof_dom.get(d) or prof_dom.get(k)
    dl_live = live_hosts.get(d,0) or live_hosts.get(k,0)
    sha = sha_hosts.get(d) or sha_hosts.get(k)
    st = m["status"] if m else ""
    if st in ("LIVE_DOWNLOAD_VERIFIED","LIVE_HISTORICAL_2026-11-29"):
        bucket="E"
    elif dl_live or sha:
        bucket="D"
    elif p:
        bucket="C"
    else:
        bucket="B"
    cnt[bucket]+=1
    ex[bucket].append((d, st, i["excluded_reason"] if i else "MISSING", bool(p), dl_live, len(sha or [])))
print("buckets", dict(cnt))
for bkt in "ECD":
    print("\n### bucket",bkt)
    for e in ex[bkt][:12]: print("   ",e)
print("\n### rows with a profile:", sum(1 for r in nsfw_rows if prof_dom.get(rk(r["domain"])) or prof_dom.get(rk(r["base_domain"]))))
print("### rows in matrix:", sum(1 for r in nsfw_rows if matd.get(rk(r["domain"])) or matd.get(rk(r["base_domain"]))))
print("### rows in inventory:", sum(1 for r in nsfw_rows if invd.get(rk(r["domain"])) or invd.get(rk(r["base_domain"]))))
print("### excluded_reason distribution for nsfw=1:",
      collections.Counter((invd.get(rk(r["domain"])) or invd.get(rk(r["base_domain"])) or {}).get("excluded_reason","MISSING") for r in nsfw_rows))
# profile covered nsfw
pd = set(prof_dom)
nsfw_by_dom={rk(r["domain"]):r["nsfw"] for r in rows}
print("\nprofile domains", len(pd), "nsfw=1 among them", sum(1 for d in pd if nsfw_by_dom.get(d)==1))
print("distinct profile base domains", len({rk(urlparse('http://'+d).hostname or d) for d in pd}))
