# -*- coding: utf-8 -*-
import sqlite3, collections
from urllib.parse import urlparse
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
con.row_factory = sqlite3.Row
cur = con.cursor()
ws = list(cur.execute("SELECT website_id,url,domain FROM websites ORDER BY website_id"))
cr = list(cur.execute("SELECT id,website_id,http_status,final_url,error,dns_ok FROM check_results ORDER BY id"))
def host(u):
    try: return (urlparse(u).hostname or "").lower()
    except Exception: return ""

# candidate orderings of websites
doms = [w["domain"].lower() for w in ws]
urls_sorted = [w["domain"].lower() for w in sorted(ws, key=lambda x: x["url"])]
base_sorted = [w["domain"].lower() for w in sorted(ws, key=lambda x: x["domain"])]
final_hosts = [host(c["final_url"]) for c in cr]

def score(order):
    hit = 0; tot = 0
    for k, h in enumerate(final_hosts):
        if not h: continue
        tot += 1
        if k < len(order) and order[k] == h: hit += 1
    return hit, tot
print("identity order:", score(doms))
print("url-sorted:", score(urls_sorted))
print("domain-sorted:", score(base_sorted))

# try offsets
for off in (-3,-2,-1,0,1,2,3):
    hit=0;tot=0
    for k,h in enumerate(final_hosts):
        if not h: continue
        tot+=1
        j=k+off
        if 0<=j<len(doms) and doms[j]==h: hit+=1
    print("  id order + %d vs website order: %d/%d" % (off, hit, tot))

# how many final_hosts match any db domain at all
allh = set(w["domain"].lower() for w in ws)
m = sum(1 for h in final_hosts if h and h in allh)
print("final_url hosts that are exactly a DB domain:", m, "of", sum(1 for h in final_hosts if h))
print("cr with null final_url:", sum(1 for h in final_hosts if not h))

# nsfw of the matched target
ns = {w["website_id"]: sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro",uri=True).execute("SELECT nsfw FROM websites WHERE website_id=?",(w["website_id"],)).fetchone()[0] for w in ws}
dom2ns = {w["domain"].lower(): ns[w["website_id"]] for w in ws}
print("matched-target nsfw:", collections.Counter(dom2ns[h] for h in final_hosts if h in dom2ns))
print("self-domain nsfw:", collections.Counter(w["website_id"] for w in ws if False))
