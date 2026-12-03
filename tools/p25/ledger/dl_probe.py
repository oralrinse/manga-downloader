# -*- coding: utf-8 -*-
import json, glob, os, sqlite3, collections
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
con = sqlite3.connect("file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
con.row_factory = sqlite3.Row
nsfw = {}
for r in con.execute("SELECT website_id,domain,base_domain,nsfw,name FROM websites"):
    nsfw[r["domain"].lower()] = (r["nsfw"], r["website_id"], r["name"])
    nsfw.setdefault(r["base_domain"].lower(), (r["nsfw"], r["website_id"], r["name"]))

files = sorted(glob.glob(os.path.join(REPO, "docs", "site-integration", "raw", "downloads-*.jsonl")))
print("download files:", len(files))
recs = []
for f in files:
    for line in open(f, encoding="utf-8"):
        line = line.strip()
        if not line: continue
        try: recs.append(json.loads(line))
        except Exception as e: print("parse err", f, e)
print("records:", len(recs), "kinds:", collections.Counter(r.get("kind") for r in recs))
hosts = collections.defaultdict(lambda: {"n":0,"live":0,"sha":set(),"ch":set(),"series":0,"status":set()})
for r in recs:
    h = (r.get("host") or r.get("site") or "").lower().strip()
    if h.startswith("www."): h = h[4:]
    if not h: continue
    d = hosts[h]
    d["n"] += 1
    st = r.get("status") or ""
    d["status"].add(st)
    if st.upper().startswith("LIVE"): d["live"] += 1
    if r.get("cbz_sha256"): d["sha"].add(r["cbz_sha256"])
    if r.get("series_url"): d["series"] += 1
    if r.get("chapter"): d["ch"].add(str(r["chapter"]))
print("distinct hosts in downloads:", len(hosts))
print("\n### hosts with LIVE records that are NSFW=1 in DB")
for h, d in sorted(hosts.items()):
    if d["live"] and h in nsfw and nsfw[h][0] == 1:
        print("  NSFW-LIVE %-34s recs=%d live=%d sha=%s nsfw=%s" % (h, d["n"], d["live"], len(d["sha"]), nsfw[h]))
print("\n### hosts with LIVE records NOT in DB")
for h, d in sorted(hosts.items()):
    if d["live"] and h not in nsfw:
        print("  NOTDB-LIVE %-34s recs=%d live=%d sha=%d statuses=%s" % (h, d["n"], d["live"], len(d["sha"]), sorted(d["status"])))
print("\n### hosts in DB nsfw=1 with ANY record")
c=0
for h, d in hosts.items():
    if h in nsfw and nsfw[h][0] == 1: c+=1
print("  count:", c)
print("\n### status vocabulary")
print(collections.Counter(r.get("status") for r in recs))
