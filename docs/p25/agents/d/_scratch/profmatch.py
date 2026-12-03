import gzip, json, csv, collections, re

B = json.load(gzip.open(r"profile\data\profiles-v1.json.gz", "rt", encoding="utf-8"))
profs = B["profiles"]
byhost = {}
for p in profs:
    for h in p.get("domains") or p.get("hosts") or []:
        byhost.setdefault(h.lower().lstrip("*."), []).append(p)

rows = list(csv.DictReader(open(r"docs\p25\agents\d\_scratch\universe.csv", encoding="utf-8-sig")))
zh = [r for r in rows if r["zh_by_lang"] == "True"]

print("profiles total", len(profs))
print("enabled", sum(1 for p in profs if p.get("enabled")))
print(collections.Counter(p.get("verification_status") for p in profs))
print(collections.Counter(p.get("authorization_status") for p in profs))

hits = []
for r in zh:
    d = r["domain"].lower().lstrip("www.")
    if d in byhost:
        for p in byhost[d]:
            hits.append((r, p))
print("\nzh candidates with existing profile:", len({h[0]['domain'] for h in hits}))
for r, p in hits:
    print(f'{r["domain"]:34s} {r["name"][:14]:16s} -> {p.get("profile_id"):42s} {p.get("family"):14s} en={p.get("enabled")} ver={p.get("verification_status")} auth={p.get("authorization_status")}')
