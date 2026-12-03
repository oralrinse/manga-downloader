import sqlite3, re, json, csv, collections, os

DB = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"
INV = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\site-integration\inventory\site-inventory.csv"
OUT = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\p25\agents\d\_scratch"

c = sqlite3.connect("file:" + DB + "?mode=ro", uri=True)
c.row_factory = sqlite3.Row
rows = [dict(r) for r in c.execute("select * from websites")]

zhre = re.compile(r'(^|[\s,;"\[])(zh(-hans|-hant|-cn|-tw|-hk)?|cn|tw|hk)($|[\s,;"\]])', re.I)
cjk = re.compile(r'[\u3400-\u9fff]')

def langtags(r):
    out = []
    try:
        v = json.loads(r.get("languages") or "[]")
        if isinstance(v, list):
            out = [str(x) for x in v]
    except Exception:
        out = [str(r.get("languages") or "")]
    if r.get("language"):
        out.append(str(r["language"]))
    return out

def is_zh(r):
    tags = [t.lower() for t in langtags(r)]
    for t in tags:
        if t == "zh" or t.startswith("zh-") or t in ("cn", "tw", "hk", "zh_cn", "zh_tw"):
            return True
    if str(r.get("region") or "").upper() in ("CN", "TW", "HK"):
        return True
    return False

def name_zh_hint(r):
    return bool(cjk.search(str(r.get("name") or "")))

universe = [r for r in rows if is_zh(r) or name_zh_hint(r)]

# inventory
inv = {}
with open(INV, encoding="utf-8-sig", newline="") as f:
    for r in csv.DictReader(f):
        d = (r.get("primary_domain") or "").strip().lower()
        alts = [a.strip().lower() for a in (r.get("alt_domains") or "").split(",") if a.strip()]
        for dd in [d] + alts:
            if dd:
                inv.setdefault(dd, r)

def inv_lookup(r):
    for k in ("domain", "base_domain"):
        d = (r.get(k) or "").strip().lower()
        if d in inv:
            return inv[d]
    return None

outrows = []
for r in universe:
    i = inv_lookup(r)
    outrows.append(dict(
        domain=(r.get("domain") or "").lower(),
        base_domain=(r.get("base_domain") or "").lower(),
        db_website_id=r.get("website_id"),
        name=r.get("name"),
        language=r.get("language"),
        languages=r.get("languages"),
        region=r.get("region"),
        nsfw_raw=r.get("nsfw"),
        check_status=r.get("check_status"),
        http_status=r.get("http_status"),
        final_url=r.get("final_url"),
        url=r.get("url"),
        title=r.get("title"),
        zh_by_lang=is_zh(r),
        zh_by_name=name_zh_hint(r),
        in_inventory="yes" if i else "no",
        inventory_site_id=(i or {}).get("site_id", ""),
        excluded_reason=(i or {}).get("excluded_reason", ""),
        inventory_adapter=(i or {}).get("current_adapter", ""),
        inventory_family=(i or {}).get("family", ""),
        inventory_broken=(i or {}).get("broken", ""),
        inventory_nsfw=(i or {}).get("nsfw", ""),
    ))

os.makedirs(OUT, exist_ok=True)
cols = list(outrows[0].keys())
with open(os.path.join(OUT, "universe.csv"), "w", encoding="utf-8-sig", newline="") as f:
    w = csv.DictWriter(f, fieldnames=cols)
    w.writeheader()
    w.writerows(outrows)

print("universe", len(outrows))
print("lang-zh", sum(1 for r in outrows if r["zh_by_lang"]), "nsfw1", sum(1 for r in outrows if r["zh_by_lang"] and r["nsfw_raw"] == 1))
print("name-zh-extra", sum(1 for r in outrows if r["zh_by_name"] and not r["zh_by_lang"]))
print("in inventory", sum(1 for r in outrows if r["in_inventory"] == "yes"))
print("excluded reasons:", collections.Counter(r["excluded_reason"] for r in outrows))
print("nsfw1 total", sum(1 for r in outrows if r["nsfw_raw"] == 1))
print("\n--- nsfw=1 rows ---")
for r in outrows:
    if r["nsfw_raw"] == 1:
        print(f'{r["db_website_id"]} {r["domain"]} | {r["name"]} | {r["check_status"]} | inv={r["in_inventory"]} {r["excluded_reason"]}')
