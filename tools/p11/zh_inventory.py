"""P11B: inventory of the 313 Chinese-language website records."""
import sqlite3, json, collections

DB = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"
c = sqlite3.connect(f"file:{DB}?mode=ro", uri=True)
c.row_factory = sqlite3.Row

print("== language distribution ==")
for r in c.execute("select language, count(*) n from websites group by language order by n desc"):
    print(f"{r['language']!r:20} {r['n']}")

print("\n== languages field distribution (zh only) ==")
for r in c.execute("select languages, count(*) n from websites where language like 'zh%' group by languages order by n desc limit 15"):
    print(f"{r['languages']!r:40} {r['n']}")

zs = list(c.execute("select * from websites where language like 'zh%' or languages like '%zh%' order by language, website_id"))
print(f"\nzh records: {len(zs)}")

def links(wid):
    return list(c.execute("""select ws.rule_id, ws.repo, ws.path, ws.ecosystem, sr.format, sr.name, sr.license, sr.rule_count
        from website_sources ws left join source_rules sr on sr.rule_id=ws.rule_id where ws.website_id=?""", (wid,)))

print("\n== ecosystem counts ==")
eco = collections.Counter()
repo = collections.Counter()
fmt = collections.Counter()
nosrc = 0
for w in zs:
    ls = links(w["website_id"])
    if not ls:
        nosrc += 1
    for l in ls:
        eco[l["ecosystem"] or "(null)"] += 1
        repo[l["repo"] or "(null)"] += 1
        fmt[l["format"] or "(null)"] += 1
print("no website_sources:", nosrc)
print("ecosystems:", dict(eco.most_common()))
print("formats:", dict(fmt.most_common()))
print("\nrepos:")
for k, v in repo.most_common():
    print(f"  {v:5} {k}")

print("\n== per-record detail ==")
for w in zs:
    ls = links(w["website_id"])
    desc = "; ".join(f"{l['ecosystem']}:{l['repo']}:{l['path']}({l['format']})" for l in ls) or "NO-SOURCE"
    print(f"{w['website_id']}\t{w['language']}\t{w['base_domain']}\t{w['url']}\t{w['name']}\t{w['nsfw']}\t{desc}")

print("\n== nsfw / license_status ==")
for r in c.execute("select nsfw, license_status, count(*) n from websites where language like 'zh%' or languages like '%zh%' group by nsfw, license_status"):
    print(dict(r))
