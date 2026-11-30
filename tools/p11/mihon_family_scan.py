"""P11C: scan every Mihon-format (gradle-kts) source module and classify its base class.

Answers: which Mihon sources use Madara / MangaThemesia / MangaReader / FoolSlide
(declarative-capable) versus hand-written KeiSource/custom, and which of those are
missing from the P10 candidate set.
"""
import json
import os
import re
import sqlite3
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\MangaResources")
DB = ROOT / "database" / "manga.db"
OUT = Path(__file__).with_name("mihon_families.json")

CLASS_RE = re.compile(r"class\s+\w+\s*:\s*([A-Za-z0-9_]+)\s*[(\n]")
HELPER_RE = re.compile(r"(Filter|Dto|Entry|Condition|Helper|Interceptor)$")
GENERIC = {"Madara", "MadaraNoAjax", "MangaThemesia", "MangaReader", "FoolSlide",
           "ZeistManga", "GenKan", "Keyoapp", "MangaCatalog", "WPComics", "PizzaReader",
           "GigaViewer", "ComiciViewer", "Iken", "Yiimanga", "MangaHub", "GalleryAdults"}


def main():
    c = sqlite3.connect(DB)
    c.row_factory = sqlite3.Row
    repos = {r["full_name"]: dict(r) for r in c.execute("select full_name, license, local_path from repositories")}
    rows = [dict(r) for r in c.execute(
        "select ws.website_id, ws.repo, ws.path, w.domain, w.base_domain, w.language, w.name "
        "from website_sources ws join websites w on w.website_id=ws.website_id "
        "where ws.ecosystem='mihon' and ws.path like '%build.gradle.kts'")]
    print("mihon gradle rows:", len(rows), "distinct modules:",
          len({(r["repo"], r["path"]) for r in rows}))

    cache = {}
    out = []
    for r in rows:
        key = (r["repo"], os.path.dirname(r["path"]))
        if key not in cache:
            base, kt = None, None
            repo = repos.get(r["repo"])
            mod = ROOT / repo["local_path"] / key[1] if repo else None
            if mod and mod.is_dir():
                for p in sorted(mod.rglob("*.kt")):
                    try:
                        txt = p.read_text(encoding="utf-8", errors="replace")
                    except OSError:
                        continue
                    for b in CLASS_RE.findall(txt):
                        if b in GENERIC or b in ("KeiSource", "ParsedHttpSource", "HttpSource"):
                            base, kt = b, str(p.relative_to(ROOT))
                            break
                    if base in GENERIC:
                        break
            cache[key] = (base, kt)
        base, kt = cache[key]
        out.append({**r, "family": base, "kt": kt})

    print("family counts (rows):", Counter(o["family"] for o in out))
    print("family counts (distinct domains):", Counter(
        o["family"] for o in out for _ in [0]).most_common())
    by_fam = defaultdict(set)
    for o in out:
        by_fam[o["family"] or "unclassified"].add((o["base_domain"] or "").lower())
    for k, v in sorted(by_fam.items(), key=lambda kv: -len(kv[1])):
        print("  %-20s %d domains" % (k, len(v)))

    cands = json.load(open(ROOT / "catalog" / "profiles-v1.json", encoding="utf-8"))
    if isinstance(cands, dict):
        cands = cands.get("profiles") or cands.get("candidates") or []
    cand_domains = {(p.get("domain") or "").lower() for p in cands}
    native = json.load(open(Path(__file__).with_name("native_adapters.json"), encoding="utf-8"))
    native_domains = {d.lower() for a in native["adapters"] for d in (a.get("domains") or [])}

    generic_rows = [o for o in out if o["family"] in GENERIC]
    new = []
    for o in generic_rows:
        dom = (o["base_domain"] or o["domain"] or "").lower()
        if dom and dom not in cand_domains and dom not in native_domains:
            new.append(o)
    print("generic-family rows:", len(generic_rows), "unique domains:",
          len({(o['base_domain'] or '').lower() for o in generic_rows}))
    print("generic rows not in candidates/native:", len(new),
          "unique domains:", len({(o['base_domain'] or '').lower() for o in new}))
    print("zh generic rows:", [o for o in generic_rows if str(o["language"]).startswith("zh")])
    OUT.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    print("wrote", OUT)


if __name__ == "__main__":
    main()
