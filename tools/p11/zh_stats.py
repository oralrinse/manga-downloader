"""P11B/P11D evidence: aggregate stats over zh records, the FoolSlide-linked set,
Kotatsu zh parsers, and language-field sanity checks for well-known Chinese sites.
"""
import json
import re
import sqlite3
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\MangaResources")
DB = ROOT / "database" / "manga.db"
HERE = Path(__file__).with_name("zh_records.json")

KNOWN_ZH = [
    "manhuagui.com", "dmzj.com", "copymanga.com", "18comic.vip", "baozimh.com",
    "twmanga.com", "zaimanhua.com", "mycomic.com", "qimanga.com", "manhuashe.com",
    "komiic.com", "colamanga.com", "godamh.com", "mangabz.com", "cn.baozimh.com",
    "copymanga.site", "copymanga.tv", "mangacopy.com", "2026copy.com", "ykmh.net",
    "gufengmh.com", "hanman18.com", "bakamh.com", "xiutaku.com", "boylove.cc",
]


def main():
    zh = json.loads(HERE.read_text(encoding="utf-8"))
    prim = [r for r in zh if str(r["language"]).startswith("zh")]
    print("== zh primary", len(prim))
    print("no real source:", sum(1 for r in prim if r["n_real"] == 0))
    print("with real source:", sum(1 for r in prim if r["n_real"] > 0))
    print("category:", Counter(r["category"] for r in prim))
    print("check_status:", Counter(r["check_status"] for r in prim))
    print("http_status:", Counter(r["http_status"] for r in prim))
    fam = Counter()
    for r in prim:
        fam.update(r["families"].keys())
    print("family slot counts:", fam.most_common())
    print("records by single family:",
          Counter(list(r["families"])[0] if len(r["families"]) == 1 else "MULTI"
                  for r in prim if r["families"]).most_common(20))

    c = sqlite3.connect(DB)
    c.row_factory = sqlite3.Row
    print("\n== known Chinese domains and their catalog language")
    for d in KNOWN_ZH:
        rows = [dict(r) for r in c.execute(
            "select website_id,name,domain,language,languages,primary_ecosystem from websites where domain=? or base_domain=?", (d, d))]
        for r in rows:
            print("  %-16s %-9s %-8s %s" % (r["domain"], r["language"], r["website_id"], r["languages"]))

    print("\n== FoolSlide signal scan (mihon files whose text mentions foolslide)")
    rules = [dict(r) for r in c.execute(
        "select rule_id, repo, path, license from source_rules where ecosystem in ('Mihon','mihon')")]
    repos = {r["full_name"]: dict(r) for r in c.execute("select full_name, local_path from repositories")}
    sig_files = []
    for r in rules:
        repo = repos.get(r["repo"])
        if not repo:
            continue
        p = ROOT / repo["local_path"] / r["path"]
        if not p.is_file():
            continue
        try:
            txt = p.read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        if re.search(r"foolslide", txt, re.I) or re.search(r"/read/", txt):
            sig_files.append(r)
    print("files with foolslide signal:", len(sig_files),
          "distinct", len({(f['repo'], f['path']) for f in sig_files}))
    # sites linked to those files
    by_path = defaultdict(set)
    for r in c.execute("select ws.website_id, ws.repo, ws.path, w.domain from website_sources ws "
                       "join websites w on w.website_id=ws.website_id"):
        by_path[(r["repo"], r["path"])].add((r["website_id"], r["domain"]))
    sites = set()
    for f in sig_files:
        sites |= by_path.get((f["repo"], f["path"]), set())
    print("sites linked to signal files:", len(sites))
    print("sample:", sorted(sites)[:20])
    print("zh among them:", [s for s in sites if any(x["id"] == s[0] and str(x["language"]).startswith("zh") for x in zh)])

    print("\n== sources that actually extend FoolSlide")
    fool = []
    for r in rules:
        if "foolslide" not in r["path"].lower():
            continue
        repo = repos.get(r["repo"])
        if not repo:
            continue
        p = ROOT / repo["local_path"] / r["path"]
        if p.is_file() and re.search(r":\s*FoolSlide\s*\(", p.read_text(encoding="utf-8", errors="replace")):
            fool.append(r)
    print("FoolSlide subclasses:", len(fool), [f["path"] for f in fool])
    fsites = set()
    for f in fool:
        fsites |= by_path.get((f["repo"], f["path"]), set())
    print("sites linked to real FoolSlide subclasses:", sorted(fsites))

    print("\n== Kotatsu zh parsers")
    kt = [dict(r) for r in c.execute(
        "select ws.website_id, ws.repo, ws.path, w.domain, w.language from website_sources ws "
        "join websites w on w.website_id=ws.website_id where ws.path like '%.kt'")]
    seen = set()
    for r in kt:
        if r["path"] in seen:
            continue
        seen.add(r["path"])
        if re.search(r"/(zh|cn|tw|hk)/", r["path"]) or str(r["language"]).startswith("zh"):
            print(" ", r["domain"], r["language"], r["path"].split("/site/")[-1])


if __name__ == "__main__":
    main()
