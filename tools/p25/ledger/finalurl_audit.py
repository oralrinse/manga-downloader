# -*- coding: utf-8 -*-
import sqlite3, collections, json
from urllib.parse import urlparse
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
con.row_factory = sqlite3.Row
cur = con.cursor()
rows = list(cur.execute("SELECT website_id,name,domain,base_domain,url,nsfw,final_url,title,http_status FROM websites ORDER BY website_id"))
by_id = {r["website_id"]: r for r in rows}
idx = {r["website_id"]: i for i, r in enumerate(rows)}

def host(u):
    try:
        h = urlparse(u).hostname or ""
        return h.lower().lstrip(".")
    except Exception:
        return ""

# where does final_url point? host -> ids
hostmap = collections.defaultdict(list)
for r in rows:
    for h in {host(r["url"]), r["domain"].lower(), (r["base_domain"] or "").lower()}:
        if h: hostmap[h].append(r["website_id"])

same = diff = 0
offsets = collections.Counter()
examples = []
for i, r in enumerate(rows):
    fh = host(r["final_url"] or "")
    if not fh:
        continue
    dh = r["domain"].lower()
    if fh == dh or fh.endswith("."+dh) or dh.endswith("."+fh):
        same += 1
        continue
    diff += 1
    tgt = [x for x in hostmap.get(fh, []) if x != r["website_id"]]
    if tgt:
        off = idx[tgt[0]] - i
        offsets[off] += 1
        if len(examples) < 12:
            examples.append((r["website_id"], dh, fh, tgt[0], off))
print("final_url same-host:", same, "different-host:", diff, "total", len(rows))
print("offset counter (target index - own index):", offsets.most_common(10))
print("examples:", json.dumps(examples, ensure_ascii=False, indent=1))
print("\ntotal rows whose final_url host belongs to another DB row:", sum(offsets.values()))

# check_results consistency vs websites columns
q = """SELECT COUNT(*) FROM websites w JOIN check_results c ON c.website_id=w.website_id
       WHERE COALESCE(w.final_url,'')<>COALESCE(c.final_url,'') OR COALESCE(w.http_status,-1)<>COALESCE(c.http_status,-1)
       OR COALESCE(w.title,'')<>COALESCE(c.title,'')"""
print("websites vs check_results mismatch rows:", cur.execute(q).fetchone()[0])
print("\nnsfw stats for diff-host rows")
c = collections.Counter()
seen=set()
for i, r in enumerate(rows):
    fh = host(r["final_url"] or "")
    dh = r["domain"].lower()
    if not fh or fh == dh or fh.endswith("."+dh) or dh.endswith("."+fh): continue
    c[(r["nsfw"], bool([x for x in hostmap.get(fh,[]) if x != r["website_id"]]))] += 1
print(dict(c))
