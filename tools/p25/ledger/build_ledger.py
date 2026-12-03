# -*- coding: utf-8 -*-
"""P25.1 Agent C: dedup resource ledger + NSFW filter-chain audit.

Read-only over:
  H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db
  docs/site-integration/inventory/{site-inventory,site-test-matrix}.{csv}
  docs/site-integration/raw/downloads-*.jsonl
  profile/data/profiles-v1.json.gz
Writes only docs/p25/ledger/ and tools/p25/ledger/.
"""
import csv, json, gzip, glob, os, re, sys, sqlite3, collections
from urllib.parse import urlparse

REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
DB = "file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro"
OUT = os.path.join(REPO, "docs", "p25", "ledger")
os.makedirs(OUT, exist_ok=True)
csv.field_size_limit(10**7)

con = sqlite3.connect(DB, uri=True)
con.row_factory = sqlite3.Row
cur = con.cursor()

def load_csv(rel):
    p = os.path.join(REPO, rel)
    with open(p, encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f)), rel

def norm_host(u):
    if not u: return ""
    u = u.strip()
    if "://" not in u:
        h = u.split("/")[0]
    else:
        try: h = urlparse(u).hostname or ""
        except Exception: h = ""
    h = h.lower().rstrip(".")
    if h.startswith("www."): h = h[4:]
    return h

def ascii_dom(d):
    """punycode <-> unicode equivalence key."""
    d = d.lower().rstrip(".")
    if d.startswith("xn--"):
        try: return d.encode("ascii").decode("idna")
        except Exception: return d
    try:
        return d.encode("idna").decode("ascii")
    except Exception:
        return d

def reg_key(d):
    """canonical dedup key: ascii form, no www."""
    return ascii_dom(norm_host(d))

# ---------------------------------------------------------------- DB rows
sites = [dict(r) for r in cur.execute("SELECT * FROM websites ORDER BY website_id")]
crs = {r["website_id"]: dict(r) for r in cur.execute("SELECT * FROM check_results")}
src_cnt = {r[0]: r[1] for r in cur.execute("SELECT website_id, COUNT(*) FROM website_sources GROUP BY website_id")}
src_repos = collections.defaultdict(list)
for r in cur.execute("SELECT website_id, repo FROM website_sources"):
    if r["repo"] and r["repo"] not in src_repos[r["website_id"]]:
        src_repos[r["website_id"]].append(r["repo"])

# enrich inventory (not in DB) for the ledger? No: ledger is one row per website = DB only.

# ---------------------------------------------------------------- inventory
inv_rows, inv_path = load_csv(r"docs\site-integration\inventory\site-inventory.csv")
inv_by_dom = {}
inv_by_alt = {}
for r in inv_rows:
    inv_by_dom.setdefault(reg_key(r["primary_domain"]), r)
    for a in (r["alt_domains"] or "").split(";"):
        if a.strip():
            inv_by_alt.setdefault(reg_key(a), r)

# ---------------------------------------------------------------- matrix
mat_rows, mat_path = load_csv(r"docs\site-integration\inventory\site-test-matrix.csv")
mat_by_dom = {}
for r in mat_rows:
    mat_by_dom.setdefault(reg_key(r["domain"]), r)

# ---------------------------------------------------------------- downloads
dl = collections.defaultdict(lambda: {"recs": 0, "live": 0, "sha": set(), "chapters": set(),
                                       "series": 0, "last": "", "adapter": "", "statuses": set()})
download_files = sorted(glob.glob(os.path.join(REPO, "docs", "site-integration", "raw", "downloads-*.jsonl")))
dlerr = []
for f in download_files:
    for ln, line in enumerate(open(f, encoding="utf-8"), 1):
        line = line.strip()
        if not line: continue
        try: rec = json.loads(line)
        except Exception as e:
            dlerr.append((os.path.basename(f), ln, str(e))); continue
        h = norm_host(rec.get("host") or rec.get("site") or "")
        if not h: continue
        d = dl[h]; d["recs"] += 1
        st = (rec.get("status") or "").upper()
        d["statuses"].add(st)
        if st.startswith("LIVE") or st in ("L7", "L8", "VERIFIED", "ALIAS"):
            d["live"] += 1
        if rec.get("cbz_sha256"): d["sha"].add(rec["cbz_sha256"].lower())
        if rec.get("series_url"): d["series"] += 1
        if rec.get("chapter"): d["chapters"].add(str(rec["chapter"]))
        ts = rec.get("timestamp") or ""
        if ts > d["last"]: d["last"] = ts
        if rec.get("adapter"): d["adapter"] = rec["adapter"]

# ---------------------------------------------------------------- profiles
bundle = json.load(gzip.open(os.path.join(REPO, "profile", "data", "profiles-v1.json.gz"), "rt", encoding="utf-8"))
profiles = bundle["profiles"]
prof_by_dom = collections.defaultdict(list)
for p in profiles:
    for d in p.get("domains", []):
        prof_by_dom[reg_key(d)].append(p)
    prof_by_dom[reg_key(urlparse(p.get("base_url", "")).hostname or "")].append(p) if p.get("base_url") else None

# ---------------------------------------------------------------- helpers: access status
def access_from_cr(cr):
    if not cr: return "UNKNOWN"
    if cr.get("parked"): return "DEAD"
    if cr.get("login_required"): return "LOGIN_REQUIRED"
    if cr.get("captcha"): return "CAPTCHA"
    hs = cr.get("http_status")
    err = (cr.get("error") or "").strip()
    title = (cr.get("title") or "").lower()
    if hs in (403, 503) and any(k in title for k in ("just a moment", "cloudflare", "attention required", "ddos", "challenge", "captcha")):
        return "WAF_BLOCKED"
    if hs == 200: return "PUBLIC"
    if err or cr.get("dns_ok") == 0: return "UNREACHABLE"
    if hs is None: return "UNREACHABLE"
    return "UNKNOWN"

# ---------------------------------------------------------------- alias groups (union-find)
parent = {}
def find(x):
    parent.setdefault(x, x)
    while parent[x] != x:
        parent[x] = parent[parent[x]]; x = parent[x]
    return x
def union(a, b):
    ra, rb = find(a), find(b)
    if ra != rb: parent[rb] = ra

site_keys = {}
for s in sites:
    k = reg_key(s["base_domain"])
    site_keys[s["website_id"]] = k
allkeys = set(site_keys.values())
for k in allkeys: find(k)

alias_ev = collections.defaultdict(set)   # key -> evidence kinds
alias_links = []
# 1) same base_domain
for s in sites:
    k = reg_key(s["base_domain"])
    dk = reg_key(s["domain"])
    if dk != k:
        union(k, dk); allkeys.add(dk)
        alias_ev[dk].add("base_domain")
        alias_links.append((dk, k, "base_domain"))
# 2) aliases field
alias_parse_err = 0
for s in sites:
    try:
        al = json.loads(s["aliases"] or "[]")
    except Exception:
        alias_parse_err += 1; al = []
    for a in al:
        ak = reg_key(a)
        if not ak: continue
        union(site_keys[s["website_id"]], ak); allkeys.add(ak)
        alias_ev[ak].add("aliases_field")
        alias_links.append((ak, site_keys[s["website_id"]], "aliases_field"))
# 3) matrix ALIAS rows
matrix_alias = []
for r in mat_rows:
    if r["status"] == "ALIAS":
        matrix_alias.append(r["domain"])
        # alias row -> union with every matrix row sharing adapter family? we only have the row itself.
        # evidence in notes may name the target; parse 'alias of X'
        m = re.search(r"alias of ([a-z0-9.\-]+)", r["notes"].lower())
        if m: union(reg_key(r["domain"]), reg_key(m.group(1))); matrix_alias.append(m.group(1))

groups = collections.defaultdict(list)
for k in allkeys: groups[find(k)].append(k)
# also union keys that only appear in aliases and equal an existing group root
gid = 0
group_of = {}
alias_group_rows = []
for root, members in sorted(groups.items(), key=lambda kv: (-len(kv[1]), kv[0])):
    members = sorted(set(members))
    gid += 1
    g = "G%04d" % gid
    for m in members: group_of[m] = g
    primary = None
    # canonical: prefer a DB base_domain that exists, else the shortest member
    cand = [m for m in members if m in allkeys]
    dbs = [s for s in sites if reg_key(s["base_domain"]) in members]
    if dbs:
        primary = collections.Counter(reg_key(s["base_domain"]) for s in dbs).most_common(1)[0][0]
    else:
        primary = sorted(members, key=len)[0]
    ev = set()
    for m in members: ev |= alias_ev.get(m, set())
    if len(members) > 1 and not ev: ev.add("heuristic")
    alias_group_rows.append({"group_id": g, "canonical_domain": primary,
                             "member_domains": ";".join(members), "evidence": "+".join(sorted(ev)) or "heuristic",
                             "size": len(members)})

# ---------------------------------------------------------------- build ledger
ledger = []
unresolved = []
for s in sites:
    k = reg_key(s["base_domain"])
    dk = reg_key(s["domain"])
    g = group_of.get(k)
    members = [m for m in groups[find(k)] if m != dk] if k in group_of else []
    # only genuine alias members (not every base-domain sibling subdomain)
    alias_domains = ";".join(sorted(set(members)))
    inv = inv_by_dom.get(k) or inv_by_alt.get(k) or inv_by_dom.get(dk) or inv_by_alt.get(dk)
    mat = mat_by_dom.get(dk) or mat_by_dom.get(k)
    d = dl.get(dk) or dl.get(k)
    profs = prof_by_dom.get(k, []) or prof_by_dom.get(dk, [])
    cr = crs.get(s["website_id"])
    nsfw = s["nsfw"]
    content_rating = "ADULT" if nsfw == 1 else ("GENERAL" if nsfw == 0 else "UNKNOWN")
    has_adapter = "yes" if (inv and (inv["current_adapter"] or "").strip()) else "no"
    fam = (inv["family"] if inv and inv["family"] else "")
    if not fam and mat and mat["family"]: fam = mat["family"]
    if not fam and mat and mat["adapter"]:
        fam = "adapter:" + mat["adapter"]
    prof_count = int(inv["profile_count"]) if inv and inv["profile_count"].isdigit() else len(profs)
    prof_enabled = int(inv["profile_enabled"]) if inv and inv["profile_enabled"].isdigit() else sum(1 for p in profs if p.get("enabled"))
    prof_verified = int(inv["profile_verified"]) if inv and inv["profile_verified"].isdigit() else sum(1 for p in profs if p.get("verification_status") not in ("unverified", "", None))
    row = {
        "website_id": s["website_id"],
        "canonical_domain": k,
        "alias_domains": alias_domains,
        "name": s["name"] or "",
        "language": s["language"] or "",
        "category": s["category"] or "",
        "nsfw_raw": "" if nsfw is None else str(nsfw),
        "content_rating": content_rating,
        "age_gate": "UNKNOWN",
        "access_status": access_from_cr(cr),
        "has_adapter": has_adapter,
        "adapter_family": fam,
        "profile_count": prof_count,
        "profile_enabled": prof_enabled,
        "profile_verified": prof_verified,
        "rule_files_count": src_cnt.get(s["website_id"], 0),
        "rule_sources": ";".join(sorted(src_repos.get(s["website_id"], []))),
        "in_inventory": "yes" if inv else "no",
        "excluded_reason": inv["excluded_reason"] if inv else "MISSING_FROM_INVENTORY",
        "probe_status": mat["status"] if mat else "",
        "has_series_url": "",
        "chapters_parsed": "",
        "download_evidence": "",
        "cbz_sha256": "",
        "l8": mat["l8"] if mat else "",
        "mirror_of": k if dk != k else "",
        "notes": "",
    }
    notes = []
    if d:
        row["has_series_url"] = "yes" if d["series"] else "no"
        row["chapters_parsed"] = str(len(d["chapters"]))
        row["download_evidence"] = "yes" if (d["live"] or d["sha"]) else "no"
        row["cbz_sha256"] = sorted(d["sha"])[-1] if d["sha"] else ""
        notes.append("dl_recs=%d" % d["recs"])
        if d["last"]: notes.append("dl_last=" + d["last"][:10])
    if mat:
        if not row["cbz_sha256"] and mat["cbz_sha256"]: row["cbz_sha256"] = mat["cbz_sha256"].lower()
        if not row["download_evidence"]:
            row["download_evidence"] = "yes" if (mat["cbz_sha256"] or mat["l8"] == "yes") else "no"
        if not row["chapters_parsed"] and mat["pages_downloaded"].isdigit():
            notes.append("pages=%s" % mat["pages_downloaded"])
    # final_url integrity marker
    fh = norm_host(cr["final_url"]) if cr else ""
    if fh and fh != dk and not fh.endswith("." + dk):
        notes.append("final_url_host=%s(!=own)" % fh)
    if s["nsfw"] is None: notes.append("nsfw_blank")
    if not inv: notes.append("not_in_inventory")
    if alias_parse_err: pass
    row["notes"] = "; ".join(notes)
    ledger.append(row)

# diagnostics
print("ledger rows", len(ledger), "distinct canonical", len(set(r["canonical_domain"] for r in ledger)))
print("alias groups", len(alias_group_rows), "groups>1", sum(1 for g in alias_group_rows if g["size"] > 1))
print("alias_parse_err", alias_parse_err, "dl parse errs", dlerr[:3])
print("inventory matched", sum(1 for r in ledger if r["in_inventory"] == "yes"))
print("matrix matched", sum(1 for r in ledger if r["probe_status"]))
print("access", collections.Counter(r["access_status"] for r in ledger))
print("content_rating", collections.Counter(r["content_rating"] for r in ledger))
print("has_adapter", collections.Counter(r["has_adapter"] for r in ledger))
print("dl evidence", collections.Counter(r["download_evidence"] for r in ledger))

def write_csv(name, rows, cols):
    p = os.path.join(OUT, name)
    with open(p, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=cols, extrasaction="ignore")
        w.writeheader(); w.writerows(rows)
    print("wrote", p, len(rows))

LEDGER_COLS = ["website_id","canonical_domain","alias_domains","name","language","category","nsfw_raw",
               "content_rating","age_gate","access_status","has_adapter","adapter_family","profile_count",
               "profile_enabled","profile_verified","rule_files_count","rule_sources","in_inventory",
               "excluded_reason","probe_status","has_series_url","chapters_parsed","download_evidence",
               "cbz_sha256","l8","mirror_of","notes"]
write_csv("resource-ledger.csv", ledger, LEDGER_COLS)
write_csv("alias-groups.csv", alias_group_rows, ["group_id","canonical_domain","member_domains","evidence","size"])

json.dump({"dl_parse_errors": dlerr, "alias_parse_errors": alias_parse_err},
          open(os.path.join(OUT, "_build-warnings.json"), "w", encoding="utf-8"), ensure_ascii=False, indent=1)
print("done")
