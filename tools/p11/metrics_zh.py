import json
from collections import Counter

app = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
recs = json.load(open(app + r"\tools\p11\zh_records.json", encoding="utf-8"))
prim = [r for r in recs if str(r.get("language", "")).startswith("zh")]
print("primary zh", len(prim))
print("category", Counter(r["category"] for r in prim))
fam = Counter()
for r in prim:
    fams = r.get("families")
    if isinstance(fams, dict):
        for f in fams:
            fam[f] += 1
    elif isinstance(fams, list):
        for f in fams:
            fam[f] += 1
    elif fams:
        fam[fams] += 1
print("families", fam.most_common())
print("status", Counter(r.get("check_status") for r in prim))
print("native", [r["domain"] for r in prim if r["category"] == "NATIVE_OVERLAP"])
print("real format slots", Counter(f for r in prim for f in (r.get("real_formats") or [])).most_common(20))
print("samples real+index", [(r["domain"], r.get("real_sources", [])[:1]) for r in prim if r["category"] == "REAL+INDEX"][:5])
