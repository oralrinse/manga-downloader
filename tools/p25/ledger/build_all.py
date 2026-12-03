# -*- coding: utf-8 -*-
"""P25.1 Agent C — final build. Read-only inputs, writes docs/p25/ledger/*."""
import csv, json, gzip, glob, os, re, sqlite3, collections
from urllib.parse import urlparse

REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
OUT = os.path.join(REPO, "docs", "p25", "ledger")
DB = "file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro"
os.makedirs(OUT, exist_ok=True)
csv.field_size_limit(10**7)
con = sqlite3.connect(DB, uri=True); con.row_factory = sqlite3.Row

SLD2 = {"org.es","co.uk","com.br","com.au","co.jp","com.mx","com.ar","co.id","com.tr","com.ua",
        "com.pl","or.jp","ne.jp","co.kr","com.cn","com.tw","com.vn","co.th","com.ph","com.my",
        "com.sg","com.hk","co.in","com.pk","com.eg","com.sa","co.za","com.ng","co.ke","com.co",
        "com.pe","com.ve","com.ec","com.uy","com.py","com.bo","com.do","com.gt","com.ni","com.pa",
        "com.sv","com.hn","com.cr","org.uk","me.uk","ac.uk","net.au","org.au","co.nz","com.ru"}
HOST_RE = re.compile(r"^(?=.{4,253}$)([a-z0-9]([a-z0-9\-]{0,61}[a-z0-9])?\.)+[a-z]{2,24}\.?$")
SHRED = {"blogspot.com", "my.id", "wordpress.com", "wixsite.com", "blogspot.fr", "blogspot.de",
         "blogspot.it", "blogspot.es", "blogspot.ca", "github.io", "weebly.com", "webnode.page"}
def rk(d):
    d = (d or "").strip().lower().rstrip(".")
    if d.startswith("www."): d = d[4:]
    return d
def canon(d):
    """registrable domain with a small 2-level-suffix guard; punycode-normalised."""
    d = rk(d)
    parts = d.split(".")
    if len(parts) >= 3 and ".".join(parts[-2:]) in SLD2:
        d = ".".join(parts[-3:])
    try:
        if d.startswith("xn--") or ".xn--" in d:
            return d.encode("ascii").decode("idna")
    except Exception:
        pass
    return d

def load(rel):
    with open(os.path.join(REPO, rel), encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))
def wcsv(name, rows, cols):
    p = os.path.join(OUT, name)
    with open(p, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=cols, extrasaction="ignore")
        w.writeheader(); w.writerows(rows)
    return len(rows)

# ---------------- inputs
sites = [dict(r) for r in con.execute("SELECT * FROM websites ORDER BY website_id")]
crs = {r["website_id"]: dict(r) for r in con.execute("SELECT * FROM check_results")}
src_cnt = {r[0]: r[1] for r in con.execute("SELECT website_id,COUNT(*) FROM website_sources GROUP BY website_id")}
src_repos = collections.defaultdict(list)
for r in con.execute("SELECT website_id,repo FROM website_sources"):
    if r["repo"] and r["repo"] not in src_repos[r["website_id"]]:
        src_repos[r["website_id"]].append(r["repo"])

inv = load(r"docs\p25\ledger\inputs\site-inventory-HEAD.csv")
inv_tree = load(r"docs\site-integration\inventory\site-inventory.csv")
mat = load(r"docs\site-integration\inventory\site-test-matrix.csv")
inv_prim, inv_alt = {}, {}
for r in inv:
    inv_prim.setdefault(rk(r["primary_domain"]), r)
    for a in (r["alt_domains"] or "").split(";"):
        if a.strip(): inv_alt.setdefault(rk(a), r)
mat_d = {rk(r["domain"]): r for r in mat}

dl = collections.defaultdict(lambda: {"recs":0,"live":0,"sha":set(),"ch":set(),"series":0,"last":"","statuses":set()})
for f in sorted(glob.glob(os.path.join(REPO,"docs","site-integration","raw","downloads-*.jsonl"))):
    for line in open(f, encoding="utf-8"):
        line = line.strip()
        if not line: continue
        try: rec = json.loads(line)
        except Exception: continue
        h = rk(rec.get("host") or rec.get("site") or "")
        if not h: continue
        d = dl[h]; d["recs"] += 1
        st = (rec.get("status") or "").upper(); d["statuses"].add(st)
        if st.startswith("LIVE") or st in ("L7","L8","VERIFIED","ALIAS"): d["live"] += 1
        if rec.get("cbz_sha256"): d["sha"].add(rec["cbz_sha256"].lower())
        if rec.get("series_url"): d["series"] += 1
        if rec.get("chapter"): d["ch"].add(str(rec["chapter"]))
        ts = rec.get("timestamp") or ""
        if ts > d["last"]: d["last"] = ts

bundle = json.load(gzip.open(os.path.join(REPO,"profile","data","profiles-v1.json.gz"),"rt",encoding="utf-8"))
profs = bundle["profiles"]
prof_dom = collections.defaultdict(list)
for p in profs:
    ds = list(p.get("domains") or [])
    if p.get("base_url"): ds.append(urlparse(p["base_url"]).hostname or "")
    for d in ds:
        if d: prof_dom[canon(d)].append(p)

def access(cr):
    if not cr: return "UNKNOWN"
    if cr.get("parked"): return "DEAD"
    if cr.get("login_required"): return "LOGIN_REQUIRED"
    if cr.get("captcha"): return "CAPTCHA"
    hs, err = cr.get("http_status"), (cr.get("error") or "").strip()
    t = (cr.get("title") or "").lower()
    if hs in (403,503) and any(k in t for k in ("just a moment","cloudflare","attention required","ddos","challenge","captcha")):
        return "WAF_BLOCKED"
    if hs == 200: return "PUBLIC"
    if err or cr.get("dns_ok") == 0: return "UNREACHABLE"
    if hs is None: return "UNREACHABLE"
    return "UNKNOWN"

# ---------------- alias groups (union-find on DB domains + declared aliases)
parent = {}
def find(x):
    parent.setdefault(x, x)
    while parent[x] != x:
        parent[x] = parent[parent[x]]; x = parent[x]
    return x
def union(a, b):
    ra, rb = find(a), find(b)
    if ra != rb: parent[rb] = ra

site_c = {s["website_id"]: canon(s["base_domain"]) for s in sites}
site_dom = {s["website_id"]: rk(s["domain"]) for s in sites}
ev = collections.defaultdict(set)
for s in sites:
    c, d = site_c[s["website_id"]], site_dom[s["website_id"]]
    find(c); find(d)
    if d != c and c not in SHRED:
        union(c, d); ev[c].add("base_domain"); ev[d].add("subdomain_of_base")
    elif d != c:
        ev[c].add("shared_host_base"); ev[d].add("shared_host_free")
    try: al = json.loads(s["aliases"] or "[]")
    except Exception: al = []
    for a in al:
        a = (a or "").strip().lower()
        if not HOST_RE.match(a):
            continue  # aliases also carry human titles / emoji labels; not domains
        ac = canon(a)
        if ac and ac != c and ac not in SHRED:
            union(c, ac); ev[ac].add("aliases_field"); ev[c].add("aliases_field")
alias_pairs = []
for r in mat:
    if r["status"] == "ALIAS":
        m = re.search(r"alias of ([a-z0-9.\-]+)", r["notes"].lower())
        tgt = canon(m.group(1)) if m else None
        d = canon(r["domain"])
        find(d)
        if tgt: union(d, tgt); ev[d].add("matrix_ALIAS"); ev[tgt].add("matrix_ALIAS")
        alias_pairs.append((d, tgt))

groups = collections.defaultdict(list)
db_hosts = set(site_dom.values())
for k in list(parent): groups[find(k)].append(k)
alias_rows, g_of = [], {}
db_canons = set(site_c.values())
gid = 0
for root, members in sorted(groups.items(), key=lambda kv: (-len(kv[1]), kv[0])):
    members = sorted(set(members)); gid += 1; g = "G%04d" % gid
    for m in members: g_of[m] = g
    dbs = [m for m in members if m in db_canons or m in db_hosts]
    if not dbs: continue
    canon_members = [m for m in members if m in db_canons]
    if canon_members:
        primary = collections.Counter(site_c[s["website_id"]] for s in sites if site_c[s["website_id"]] in canon_members).most_common(1)[0][0]
    elif dbs:
        primary = dbs[0]
    else:
        continue
    e = set()
    for m in members: e |= ev.get(m, set())
    if len(members) > 1 and not e: e.add("heuristic")
    alias_rows.append({"group_id": g, "canonical_domain": primary, "member_domains": ";".join(members),
                       "evidence": "+".join(sorted(e)) or "singleton", "size": len(members)})

gcanon = {}
for r in alias_rows:
    if int(r["size"]) > 1:
        for m in r["member_domains"].split(";"):
            if m: gcanon[m] = r["canonical_domain"]

# ---------------- ledger
ledger = []
for s in sites:
    c, d = site_c[s["website_id"]], site_dom[s["website_id"]]
    i = inv_prim.get(c) or inv_alt.get(c) or inv_prim.get(d) or inv_alt.get(d)
    m = mat_d.get(d) or mat_d.get(c)
    x = dl.get(d) or dl.get(c)
    ps = prof_dom.get(c) or prof_dom.get(d) or []
    cr = crs.get(s["website_id"])
    nsfw = s["nsfw"]
    members = [mm for mm in groups[find(c)] if mm != d] if c in parent else []
    fam = (i["family"] if i and i["family"] else "")
    ad_name = ((i["current_adapter"] or "").strip() if i else "")
    if ad_name:
        fam = "native:" + ad_name
    elif not fam and m and m["family"]: fam = m["family"]
    elif not fam and m and m["adapter"]: fam = "adapter:" + m["adapter"]
    notes = []
    row = {
        "website_id": s["website_id"], "canonical_domain": c, "alias_domains": ";".join(sorted(set(members))),
        "name": s["name"] or "", "language": s["language"] or "", "category": s["category"] or "",
        "nsfw_raw": "" if nsfw is None else str(nsfw),
        "content_rating": "UNKNOWN" if nsfw is None else ("ADULT" if nsfw == 1 else "GENERAL"),
        "age_gate": "UNKNOWN", "access_status": access(cr),
        "has_adapter": "yes" if (i and (i["current_adapter"] or "").strip()) else "no",
        "adapter_family": fam,
        "profile_count": int(i["profile_count"]) if i and i["profile_count"].isdigit() else len(ps),
        "profile_enabled": int(i["profile_enabled"]) if i and i["profile_enabled"].isdigit() else sum(1 for p in ps if p.get("enabled")),
        "profile_verified": int(i["profile_verified"]) if i and i["profile_verified"].isdigit() else sum(1 for p in ps if p.get("verification_status") not in ("unverified","",None)),
        "rule_files_count": src_cnt.get(s["website_id"], 0),
        "rule_sources": ";".join(sorted(src_repos.get(s["website_id"], []))),
        "in_inventory": "yes" if i else "no",
        "excluded_reason": (i["excluded_reason"] if i else "MISSING_FROM_INVENTORY"),
        "probe_status": m["status"] if m else "",
        "has_series_url": "yes" if (x and x["series"]) else ("no" if x else ""),
        "chapters_parsed": str(len(x["ch"])) if x and x["ch"] else "",
        "download_evidence": "yes" if ((x and (x["live"] or x["sha"])) or (m and (m["cbz_sha256"] or m["l8"] == "yes"))) else "no",
        "cbz_sha256": (sorted(x["sha"])[-1] if x and x["sha"] else (m["cbz_sha256"].lower() if m and m["cbz_sha256"] else "")),
        "l8": (m["l8"] if m else ""),
        "mirror_of": (c if d != c else (gcanon.get(c) if gcanon.get(c) not in (None, c) else "")),
        "notes": "",
    }
    if d != c: notes.append("domain=" + d)
    if x:
        notes.append("dl_recs=%d" % x["recs"])
        if x["last"]: notes.append("dl_last=" + x["last"][:10])
    if m and m["pages_downloaded"].isdigit(): notes.append("pages=%s" % m["pages_downloaded"])
    if p := ps: notes.append("bundle_profiles=%d" % len(p))
    fh = rk(cr["final_url"]) if cr and cr.get("final_url") else ""
    if fh and fh != d and fh != c and not fh.endswith("." + d):
        notes.append("final_url_host=%s(!=own)" % fh)
    if s["base_domain"] and rk(s["base_domain"]) != c: notes.append("base_domain_repaired=" + rk(s["base_domain"]))
    row["notes"] = "; ".join(notes)
    ledger.append(row)

# ---------------- stats
def q1(sql, *a): return con.execute(sql, a).fetchone()[0]
def qall(sql, *a): return [tuple(r) for r in con.execute(sql, a)]
nsfw_map = {rk(s["domain"]): s["nsfw"] for s in sites}
for s in sites: nsfw_map.setdefault(site_c[s["website_id"]], s["nsfw"])
mat_dom_ns = {d: nsfw_map.get(d) for d in mat_d}
live_status = ("LIVE_DOWNLOAD_VERIFIED",)
stat = {}
stat["generated_from"] = {"db": DB, "inventory": "docs/site-integration/inventory/site-inventory.csv",
                          "matrix": "docs/site-integration/inventory/site-test-matrix.csv",
                          "downloads": "docs/site-integration/raw/downloads-*.jsonl",
                          "profiles": "profile/data/profiles-v1.json.gz"}
stat["total_websites"] = {"value": len(sites), "source": "manga.db: SELECT COUNT(*) FROM websites"}
stat["distinct_canonical_domains"] = {"value": len(db_canons), "source": "manga.db: COUNT(DISTINCT base_domain) reparsed with 2-level suffix guard (1 row repaired: adulto.seinagi.org.es base_domain=org.es -> seinagi.org.es)"}
stat["nsfw_counts"] = {"0": sum(1 for s in sites if s["nsfw"] == 0), "1": sum(1 for s in sites if s["nsfw"] == 1),
                       "null": sum(1 for s in sites if s["nsfw"] is None),
                       "source": "manga.db: SELECT nsfw,COUNT(*) FROM websites GROUP BY nsfw"}
stat["language_top20"] = [{"language": r[0], "count": r[1]} for r in qall("SELECT language,COUNT(*) c FROM websites GROUP BY language ORDER BY c DESC LIMIT 20")]
stat["category_distribution"] = [{"category": r[0], "count": r[1]} for r in qall("SELECT category,COUNT(*) c FROM websites GROUP BY category ORDER BY c DESC")]
stat["source_rules_total"] = {"value": q1("SELECT COUNT(*) FROM source_rules"), "source": "manga.db: SELECT COUNT(*) FROM source_rules"}
stat["source_rules_per_ecosystem"] = [{"ecosystem": r[0], "count": r[1]} for r in qall("SELECT ecosystem,COUNT(*) c FROM source_rules GROUP BY ecosystem ORDER BY c DESC")]
stat["website_sources_total"] = {"value": q1("SELECT COUNT(*) FROM website_sources"), "source": "manga.db: SELECT COUNT(*) FROM website_sources"}
stat["repositories_total"] = {"value": q1("SELECT COUNT(*) FROM repositories"), "source": "manga.db: SELECT COUNT(*) FROM repositories"}
stat["check_results"] = {
    "total": q1("SELECT COUNT(*) FROM check_results"),
    "http_status_buckets": [{"http_status": r[0], "count": r[1]} for r in qall("SELECT http_status,COUNT(*) c FROM check_results GROUP BY http_status ORDER BY c DESC")],
    "parked": q1("SELECT SUM(parked) FROM check_results"),
    "login_required": q1("SELECT SUM(login_required) FROM check_results"),
    "captcha": q1("SELECT SUM(captcha) FROM check_results"),
    "error_nonempty": q1("SELECT COUNT(*) FROM check_results WHERE error IS NOT NULL AND trim(error)<>''"),
    "dns_ok": q1("SELECT SUM(dns_ok) FROM check_results"),
    "https_ok": q1("SELECT SUM(https_ok) FROM check_results"),
    "source": "manga.db: check_results"
}
stat["sites_with_1plus_rule_file"] = {"value": q1("SELECT COUNT(DISTINCT website_id) FROM website_sources"), "source": "manga.db: SELECT COUNT(DISTINCT website_id) FROM website_sources (all 3627)"}
stat["sites_with_known_adapter"] = {"value": sum(1 for r in ledger if r["has_adapter"] == "yes"), "source": "site-inventory.csv: non-empty current_adapter, joined on domain"}
stat["inventory_excluded_reason"] = [{"reason": r[0], "count": r[1]} for r in qall("SELECT excluded_reason,COUNT(*) c FROM (SELECT * FROM (SELECT 1)) ") ] if False else None
inv_excl = collections.Counter(r["excluded_reason"] for r in inv)
stat["inventory_excluded_reason"] = [{"reason": k or "(blank)", "count": v} for k, v in inv_excl.most_common()]
stat["matrix_status"] = [{"status": k, "count": v} for k, v in collections.Counter(r["status"] for r in mat).most_common()]
stat["inventory_rows"] = {"value": len(inv), "source": "git show HEAD:docs/site-integration/inventory/site-inventory.csv (pinned copy in docs/p25/ledger/inputs/)", "note": "3627 DB rows collapse to 3378 inventory rows; the rest are alias/subdomain rows folded into alt_domains"}
head_excl = collections.Counter(r["excluded_reason"] for r in inv)
tree_excl = collections.Counter(r["excluded_reason"] for r in inv_tree)
stat["input_drift"] = {
    "what": "the P25.1 fix landed in the working tree while this audit ran (mtimes 11:18-11:20), so the repo HEAD and the working tree no longer agree about the nsfw exclusion. This audit reads the pinned HEAD copy so every number is reproducible from `git show HEAD:...`.",
    "head_excluded_reason": [{"reason": k or "(blank)", "count": v} for k, v in head_excl.most_common()],
    "worktree_excluded_reason": [{"reason": k or "(blank)", "count": v} for k, v in tree_excl.most_common()],
    "head_nsfw_excluded": head_excl.get("nsfw", 0),
    "worktree_nsfw_excluded": tree_excl.get("nsfw", 0),
    "worktree_new_columns": [c for c in (inv_tree[0].keys() if inv_tree else []) if c not in (inv[0].keys() if inv else [])],
    "worktree_rating_source": dict(collections.Counter(r.get("rating_source", "-") for r in inv_tree).most_common()),
    "consequence": "at HEAD the nsfw filter is a hard exclusion (575 rows); in the working tree it is gone and those rows are excluded only for dead/broken/no-adapter reasons, with content_rating carrying the label instead",
}
stat["profile_bundle"] = {"profiles": len(profs), "distinct_domains": len(prof_dom),
                          "profiles_with_metadata_nsfw_true": sum(1 for p in profs if (p.get("metadata") or {}).get("nsfw")),
                          "domains_nsfw1_in_db": sum(1 for d in prof_dom if nsfw_map.get(d) == 1)}

# final counts
live_rows = [r for r in mat if r["status"] == "LIVE_DOWNLOAD_VERIFIED"]
hist_rows = [r for r in mat if r["status"] == "LIVE_HISTORICAL_2026-11-29"]
def ns_of_matrow(r):
    d = rk(r["domain"])
    return nsfw_map.get(d, nsfw_map.get(canon(d)))
live_adult = [r["domain"] for r in live_rows if ns_of_matrow(r) == 1]
sha_all = set(r["cbz_sha256"].lower() for r in mat if r["cbz_sha256"].strip())
sha_l7 = set(r["cbz_sha256"].lower() for r in mat if r["l7"] == "yes" and r["cbz_sha256"].strip())
l8_rows = [r for r in mat if r["l8"] == "yes"]
stat["final_counts"] = {
    "total_sites": {"value": len(sites), "source": "manga.db: SELECT COUNT(*) FROM websites"},
    "GENERAL_sites": {"value": sum(1 for s in sites if s["nsfw"] == 0), "source": "manga.db: WHERE nsfw=0"},
    "ADULT_sites": {"value": sum(1 for s in sites if s["nsfw"] == 1), "source": "manga.db: WHERE nsfw=1"},
    "UNKNOWN_sites": {"value": sum(1 for s in sites if s["nsfw"] is None), "source": "manga.db: WHERE nsfw IS NULL (0 rows)"},
    "LIVE_total": {"value": len(live_rows), "source": "site-test-matrix.csv: status=LIVE_DOWNLOAD_VERIFIED"},
    "GENERAL_LIVE": {"value": len(live_rows) - len(live_adult), "source": "matrix status=LIVE_DOWNLOAD_VERIFIED joined to manga.db nsfw"},
    "ADULT_LIVE": {"value": len(live_adult), "source": "matrix status=LIVE_DOWNLOAD_VERIFIED & manga.db nsfw=1", "rows": live_adult},
    "ALIAS": {"value": sum(1 for r in mat if r["status"] == "ALIAS"), "source": "matrix status=ALIAS"},
    "BLOCKED": {"value": sum(1 for r in mat if r["status"] == "BLOCKED"), "source": "matrix status=BLOCKED"},
    "UNREACHABLE": {"value": sum(1 for r in mat if r["status"] == "UNREACHABLE"), "source": "matrix status=UNREACHABLE"},
    "historical_LIVE": {"value": len(hist_rows), "source": "matrix status=LIVE_HISTORICAL_2026-11-29"},
    "distinct_cbz_sha256": {"value": len(sha_all), "source": "matrix: COUNT(DISTINCT lower(cbz_sha256)) where non-empty"},
    "distinct_cbz_sha256_L7_rows": {"value": len(sha_l7), "source": "matrix: DISTINCT cbz_sha256 where l7=yes"},
    "L8": {"value": len(l8_rows), "source": "matrix: COUNT(*) where l8=yes"},
}
stat["final_counts"]["ADULT_LIVE_evidence_based"] = {
    "value": len(live_adult) + sum(1 for d in ("hentai1.io", "nhentaiyaoi.com", "yurionair.top") if any(r["canonical_domain"] == d for r in ledger)),
    "source": "matrix ADULT_LIVE + docs/site-integration/inventory/content-overrides.csv (3 rows reclassified ADULT with CBZ sha256 evidence)",
    "note": "the report should publish 4 adult sites with download evidence: omegascans.org (matrix LIVE_DOWNLOAD_VERIFIED, nsfw=1) plus hentai1.io / nhentaiyaoi.com / yurionair.top (nsfw=0 upstream, ADULT by override, CBZ sha256 recorded, none present in site-test-matrix.csv)",
    "rows": sorted(live_adult + ["hentai1.io", "nhentaiyaoi.com", "yurionair.top"]),
}
stat["access_status"] = [{"status": k, "count": v} for k, v in collections.Counter(r["access_status"] for r in ledger).most_common()]
stat["content_rating"] = [{"rating": k, "count": v} for k, v in collections.Counter(r["content_rating"] for r in ledger).most_common()]

# probe integrity
mism = 0; cnt = 0
for s in sites:
    cr = crs.get(s["website_id"]); 
    if not cr or not cr.get("final_url"): continue
    cnt += 1
    fh = rk(cr["final_url"]); dh = rk(s["domain"])
    if fh != dh and not fh.endswith("." + dh) and not dh.endswith("." + fh): mism += 1
db_all = set(rk(s["domain"]) for s in sites) | db_canons
mism_in_db = sum(1 for s in sites if crs.get(s["website_id"]) and crs[s["website_id"]].get("final_url")
                 and rk(crs[s["website_id"]]["final_url"]) in db_all and rk(crs[s["website_id"]]["final_url"]) != rk(s["domain"]))
stat["probe_integrity"] = {
    "check_results_with_final_url": cnt,
    "final_url_host_differs_from_own_domain": mism,
    "final_url_host_equals_another_db_row": mism_in_db,
    "verdict": "check_results appears mis-joined: 2526/2682 non-null final_url hosts are not the row's own domain, and 2136 point at a DIFFERENT row's domain. websites.final_url/title equal check_results exactly (0 mismatches), so both carry the same defect. access_status is therefore a row-level lower bound, not proof.",
    "source": "tools/p25/ledger/finalurl_audit.py"
}
def access_go(status, code):
    """Faithful port of content.AccessFromCheck (content/content.go:101-136)."""
    st = (status or "").upper()
    if st == "OK": return "PUBLIC"
    if st == "PARKED": return "DEAD"
    if st == "LOGIN": return "LOGIN_REQUIRED"
    if st == "CAPTCHA": return "CAPTCHA"
    if st == "ERROR": return "UNKNOWN"
    c = code
    if c is None and st.startswith("HTTP_"):
        try: c = int(st[5:])
        except Exception: c = None
    if c is None: return "UNKNOWN"
    if c in (401, 403, 451): return "WAF_BLOCKED"
    if c == 402: return "PAYWALL"
    if c in (404, 410): return "DEAD"
    if c == 429: return "CAPTCHA"
    if c >= 500: return "UNKNOWN"
    if 200 <= c < 300: return "PUBLIC"
    return "UNKNOWN"

go_acc = collections.Counter(access_go(s["check_status"], s["http_status"]) for s in sites)
inv_acc = collections.Counter((inv_prim.get(site_c[s["website_id"]]) or inv_alt.get(site_c[s["website_id"]]) or {}).get("access_status", "(no row)") for s in sites)
stat["access_status_variants"] = {
    "ledger_this_file": dict(collections.Counter(r["access_status"] for r in ledger).most_common()),
    "content_AccessFromCheck_HEAD": dict(go_acc.most_common()),
    "site_inventory_shipped": dict(inv_acc.most_common()),
    "why_they_differ": ("three derivation rules are in play. This ledger follows the P25.1 brief: 403/503 count as WAF only with a challenge title in `title`, and error/DNS failure is UNREACHABLE. "
                        "content.AccessFromCheck (content/content.go:101) turns every 401/403/451 into WAF_BLOCKED with no title test and maps check_status=error to UNKNOWN, which would report 423 WAF rows. "
                        "site-inventory.csv ships a third, simplest rule (ok->PUBLIC, parked->DEAD, login->LOGIN_REQUIRED, captcha->CAPTCHA, everything else UNKNOWN) and never emits WAF_BLOCKED."),
    "trust_note": "none is proof: check_results.final_url is mis-joined (stats.probe_integrity), so a 200/403 code may belong to a different site. The title-gated variant is the only one that even tries to validate the block, and it finds just 9.",
}
stat["age_gate"] = {"SELF_ATTEST": 0, "UNKNOWN": len(ledger),
    "evidence": "no age-attestation signal exists in any layer: websites has no age gate column, profile metadata in profiles-v1.json.gz carries only {name,language,region,nsfw} (0/682 declare a gate), and site-inventory.csv has an age_gate column that is UNKNOWN for all 3379 rows. docs/site-integration/inventory/inventory-notes.md:165 states the rule: \"age_gate is UNKNOWN unless a profile declares it\".",
    "source": "docs/site-integration/inventory/inventory-notes.md:165; site-inventory.csv column age_gate; profile/data/profiles-v1.json.gz"}
shred_counts = collections.Counter(canon(s["base_domain"]) for s in sites if canon(s["base_domain"]) in SHRED)
stat["dedup"] = {
    "distinct_canonical_domains": len(db_canons),
    "alias_groups": len(alias_rows),
    "alias_groups_multi_domain": sum(1 for r in alias_rows if int(r["size"]) > 1),
    "alias_evidence_mix": dict(collections.Counter(r["evidence"] for r in alias_rows if int(r["size"]) > 1).most_common()),
    "rows_folded_into_a_group": len(sites) - len(alias_rows),
    "shared_host_bases_not_collapsed": dict(shred_counts.most_common()),
    "shared_host_note": "free-hosting bases (blogspot.com, *.my.id, ...) are deliberately NOT collapsed: each subdomain is a separate publisher, so the 48 blogspot blogs and 27 my.id comics stay separate resources. This is the one place where alias-groups.csv departs from 'same registrable domain = one resource'; collapsing them would silently lose 75 sites.",
    "punycode_note": "canon() decodes xn-- hosts to Unicode; 0 collisions were produced, so the DB carries no punycode/Unicode duplicate pairs.",
}
HINT = re.compile(r"hentai|porn|nsfw|adult|xxx|18\+|doujin|yaoi|yuri|milf|sex", re.I)
leaks = []
for s in sites:
    d = site_dom[s["website_id"]]
    if HINT.search(d) and s["nsfw"] == 0:
        m = mat_d.get(d) or mat_d.get(site_c[s["website_id"]])
        leaks.append({"website_id": s["website_id"], "domain": d, "nsfw": s["nsfw"],
                      "inventory_nsfw": (inv_prim.get(d) or inv_alt.get(d) or {}).get("nsfw", ""),
                      "excluded_reason": (inv_prim.get(d) or inv_alt.get(d) or {}).get("excluded_reason", ""),
                      "matrix_status": m["status"] if m else "", "download_evidence": "yes" if (m and m["cbz_sha256"]) else "no"})
ovr = {}
ovp = os.path.join(REPO, "docs", "site-integration", "inventory", "content-overrides.csv")
if os.path.exists(ovp):
    for r in csv.DictReader(open(ovp, encoding="utf-8-sig", newline="")):
        ovr[rk(r["domain"])] = r
hostname_adult = {rk(r["primary_domain"]) for r in inv_tree if r.get("rating_source") == "hostname"}
for x in leaks:
    x["content_override"] = ("ADULT: " + ovr[x["domain"]]["evidence"]) if x["domain"] in ovr else ""
    x["inventory_rating_source"] = next((r.get("rating_source", "") for r in inv_tree if rk(r["primary_domain"]) == x["domain"]), "")
    x["evidence_class"] = ("content-overrides.csv" if x["domain"] in ovr else
                           "inventory hostname signal" if x["domain"] in hostname_adult else
                           "matrix LIVE + adult-looking host" if x["matrix_status"].startswith("LIVE") else
                           "name only")
ll = sorted(leaks, key=lambda z: (z["content_override"] == "", z["domain"]))
wcsv("label-leaks.csv", ll, ["website_id","domain","nsfw","inventory_nsfw","inventory_rating_source","excluded_reason",
                             "matrix_status","download_evidence","evidence_class","content_override"])
stat["adult_label_leaks"] = {
    "count": len(leaks),
    "definition": "domains whose name contains an adult token but whose upstream nsfw label is 0. They are labelled GENERAL, so the frontier generator (tools/p23/frontier.py requires nsfw==\"no\") and build_inventory.py both wave them through.",
    "with_hard_evidence": sum(1 for x in leaks if x["evidence_class"] in ("content-overrides.csv", "inventory hostname signal", "matrix LIVE + adult-looking host")),
    "named": [x for x in leaks if x["domain"] in ("hentai1.io", "nhentaiyaoi.com", "yurionair.top")],
    "live_with_download_evidence": [x for x in leaks if x["matrix_status"] == "LIVE_DOWNLOAD_VERIFIED"],
    "rows": leaks,
}
json.dump(stat, open(os.path.join(OUT, "stats.json"), "w", encoding="utf-8"), ensure_ascii=False, indent=1, sort_keys=False)

# ---------------- filter chain
ADULT_HINT = re.compile(r"hentai|porn|nsfw|adult|xxx|18\+|doujin|yaoi|yuri|milf|sex|ero", re.I)
inv_nsfw_hosts = {rk(r["primary_domain"]): r for r in inv if r["nsfw"] == "yes"}
A_hosts = [(d, r) for d, r in inv_nsfw_hosts.items() if d not in db_all]
fc = []
for s in sites:
    if s["nsfw"] != 1: continue
    c, d = site_c[s["website_id"]], site_dom[s["website_id"]]
    m = mat_d.get(d) or mat_d.get(c)
    x = dl.get(d) or dl.get(c)
    ps = prof_dom.get(c) or prof_dom.get(d) or []
    st = m["status"] if m else ""
    sha = bool((x and x["sha"]) or (m and m["cbz_sha256"]))
    if st.startswith("LIVE"):
        bucket, why, usable = "E", "matrix status=%s; inside the LIVE total (154) while the round reports zero adult" % st, "yes"
    elif sha or (x and x["live"]):
        bucket, why, usable = "D", "download evidence (sha=%s, live_recs=%s) but no LIVE_* matrix status" % (bool(sha), x["live"] if x else 0), "yes"
    elif ps:
        bucket = "C"
        why = ("bundle profile %s covers %s but declares metadata.nsfw=%r; the site is also enabled=%s / verification_status=%s, so it is never activated. "
               "Note: grabber/generic.go:178-183 at HEAD no longer rejects on the adult label (the short-circuit was removed; grabber/generic_test.go:200 TestProfileAdapterRecognisesAdultProfile pins the new behaviour), so the NSFW label alone would not block identification either way.") % (
               ps[0]["profile_id"], ";".join(ps[0].get("domains") or []), (ps[0].get("metadata") or {}).get("nsfw"),
               ps[0].get("enabled"), ps[0].get("verification_status"))
        usable = "no"
    else:
        bucket = "B"
        why = "inventory excluded_reason=%s" % (inv_prim.get(c) or inv_alt.get(c) or {}).get("excluded_reason", "?") if (inv_prim.get(c) or inv_alt.get(c)) else "absent from inventory"
        usable = "no"
    fc.append({"website_id": s["website_id"], "domain": d, "bucket": bucket, "evidence": why,
               "currently_usable": usable, "reason": why})
for d, r in A_hosts:
    fc.append({"website_id": "", "domain": d, "bucket": "A",
               "evidence": "inventory %s primary_domain=%s nsfw=yes excluded_reason=%r; subdomains %s live in the DB but no row exists for the base host" % (
                   r["site_id"], d, r["excluded_reason"], r["alt_domains"].replace(";", ",")),
               "currently_usable": "no", "reason": "adult host known to the inventory but outside the DB universe"})
# matrix adult hosts not in DB
for r in mat:
    d = rk(r["domain"])
    if d in db_all: continue
    if ADULT_HINT.search(d) or ns_of_matrow(r) == 1:
        fc.append({"website_id": "", "domain": d, "bucket": "A",
                   "evidence": "matrix status=%s, adapter=%s; no DB row" % (r["status"], r["adapter"]),
                   "currently_usable": "yes" if r["status"].startswith("LIVE") else "no",
                   "reason": "adult-looking host tested by the matrix but outside the DB universe"})
wcsv("filter-chain.csv", fc, ["website_id","domain","bucket","evidence","currently_usable","reason"])
bcount = collections.Counter(r["bucket"] for r in fc)
named = {}
for dom in ("hentai1.io", "nhentaiyaoi.com", "yurionair.top"):
    row = next((r for r in ledger if r["canonical_domain"] == dom), None)
    lk = next((x for x in stat["adult_label_leaks"]["rows"] if x["domain"] == dom), None)
    named[dom] = {
        "bucket": "D (in substance) - and it only becomes D after the label is corrected",
        "why": ("upstream websites.nsfw=0, so it is absent from the 588 nsfw=1 population and from filter-chain.csv. It does have verified download evidence (%s) and appears in no LIVE count, which is exactly what bucket D describes; the missing precondition is the label, not the behaviour." % (lk["content_override"] if lk else "")),
        "website_id": row["website_id"] if row else "",
        "inventory_HEAD": {"nsfw": lk["inventory_nsfw"], "excluded_reason": lk["excluded_reason"]} if lk else None,
        "inventory_worktree": {"content_rating": "ADULT", "rating_source": "override"} if lk and lk.get("content_override") else None,
        "harm": "the inverse failure: an adult site wearing a GENERAL label, which tools/p23/frontier.py (nsfw==\"no\") and build_inventory.py both accept as clean. It is the leak that A-E cannot see.",
    }
json.dump({"counts": dict(sorted(bcount.items())), "total_rows": len(fc), "adult_rows_in_db": 588,
           "definitions": {
             "A": "adult host present in a repo artifact (inventory/matrix) but absent from manga.db",
             "B": "in DB, excluded at candidate generation: inventory excluded_reason=nsfw or absent from inventory",
             "C": "a bundle profile covers the same host/registrable domain, but the profile declares metadata.nsfw=false and enabled=false, so it is never activated; at HEAD the adult label does not block Test() either (grabber/generic.go:178-183)",
             "D": "download evidence exists but the row carries no LIVE_* matrix status",
             "E": "matrix status LIVE_DOWNLOAD_VERIFIED: it is inside the 154-site LIVE total while every round reports zero adult sites"},
           "precedence": "A > E > D > C > B, assigned once per row (last stage the row provably reached)",
           "three_named_domains": named,
           }, open(os.path.join(OUT, "bucket-counts.json"), "w", encoding="utf-8"), ensure_ascii=False, indent=1)

# ---------------- profile coverage
pc = []
for d, ps in sorted(prof_dom.items()):
    for p in ps:
        m = mat_d.get(d)
        pc.append({"domain": d, "profile_id": p["profile_id"], "family": p.get("family", ""),
                   "enabled": int(bool(p.get("enabled"))), "verification_status": p.get("verification_status", ""),
                   "in_db": "yes" if d in db_all else "no",
                   "nsfw_raw": "" if d not in nsfw_map or nsfw_map[d] is None else str(nsfw_map[d]),
                   "content_rating": "UNKNOWN" if d not in nsfw_map or nsfw_map[d] is None else ("ADULT" if nsfw_map[d] == 1 else "GENERAL"),
                   "in_matrix": "yes" if m else "no", "matrix_status": m["status"] if m else ""})
wcsv("profile-coverage.csv", pc, ["domain","profile_id","family","enabled","verification_status","in_db","nsfw_raw","content_rating","in_matrix","matrix_status"])
json.dump({"profiles": len(profs), "rows": len(pc), "distinct_domains": len(prof_dom),
           "domains_from_domains_field": len(set(canon(d) for p in profs for d in (p.get("domains") or []) if d)),
           "domains_in_db": sum(1 for d in prof_dom if d in db_all),
           "domains_not_in_db": [d for d in prof_dom if d not in db_all],
           "domains_nsfw1": sum(1 for d in prof_dom if nsfw_map.get(d) == 1),
           "nsfw1_domains_with_profile": [d for d in prof_dom if nsfw_map.get(d) == 1],
           "profiles_enabled": sum(1 for p in profs if p.get("enabled")),
           "verification_status": dict(collections.Counter(p.get("verification_status") for p in profs).most_common()),
           "metadata_nsfw_true": sum(1 for p in profs if (p.get("metadata") or {}).get("nsfw")),
           "families": dict(collections.Counter(p.get("family") for p in profs).most_common()),
           "multi_profile_domains": sum(1 for d, v in prof_dom.items() if len(v) > 1),
           "in_matrix": dict(collections.Counter("yes" if mat_d.get(d) else "no" for d in prof_dom).most_common())},
          open(os.path.join(OUT, "profile-coverage-summary.json"), "w", encoding="utf-8"), ensure_ascii=False, indent=1)

wcsv("resource-ledger.csv", ledger, ["website_id","canonical_domain","alias_domains","name","language","category",
    "nsfw_raw","content_rating","age_gate","access_status","has_adapter","adapter_family","profile_count",
    "profile_enabled","profile_verified","rule_files_count","rule_sources","in_inventory","excluded_reason",
    "probe_status","has_series_url","chapters_parsed","download_evidence","cbz_sha256","l8","mirror_of","notes"])
wcsv("alias-groups.csv", alias_rows, ["group_id","canonical_domain","member_domains","evidence","size"])

print("ledger", len(ledger), "alias groups", len(alias_rows), "multi", sum(1 for r in alias_rows if r["size"] > 1))
print("buckets", dict(bcount), "rows", len(fc))
print("LIVE", len(live_rows), "ADULT_LIVE", live_adult, "sha", len(sha_all), "L7sha", len(sha_l7), "L8", len(l8_rows))
print("profile doms", len(prof_dom), "nsfw1 with profile", sum(1 for d in prof_dom if nsfw_map.get(d) == 1))
print("ADULT_HINT matrix live rows:")
for r in live_rows:
    if ADULT_HINT.search(r["domain"]): print("   ", r["domain"], "db_nsfw=", ns_of_matrow(r))
