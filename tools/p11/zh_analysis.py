"""P11B: classify the 313 Chinese catalog records (and the 46 zh-in-languages outliers).

Read-only over MangaResources/manga.db + repos on disk. Emits JSON to
tools/p11/zh_records.json for report generation.
"""
import json
import os
import re
import sqlite3
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\MangaResources")
DB = ROOT / "database" / "manga.db"
OUT = Path(__file__).with_name("zh_records.json")

REAL_FORMATS = {
    "gradle-kts", "kotatsu-kt", "aidoku-rust", "venera-js", "paperback-ts",
    "paperback-source", "legado-json", "legado-txt", "cimoc-js", "cimoc-java",
    "mangayomi-js", "js", "xbs",
}
INDEX_FORMATS = {"index-json", "mihon-index-json", "mangayomi-index-json", "aidoku-manifest"}

CLASS_RE = re.compile(r"class\s+\w+\s*:\s*([A-Za-z0-9_]+)\s*[(\n]")
# Source-like bases we care about; anything ending in Filter/Dto/Entry is a helper, not a parser.
SOURCE_BASES = {
    "KeiSource", "Madara", "MadaraNoAjax", "MangaThemesia", "MangaReader", "FoolSlide",
    "GenKan", "MangaCatalog", "GigaViewer", "ComiciViewer", "ZeistManga", "Keyoapp",
    "MangaHub", "PizzaReader", "WPComics", "Iken", "Yiimanga", "GalleryAdults",
    "MadaraParser", "MangaReaderParser", "MangaThemesiaParser", "FoolSlideParser",
    "ZeistMangaParser", "PagedMangaParser", "OneMangaParser", "WpComicsParser",
    "SinglePageMangaParser", "KeyoappParser", "MmrcmsParser", "MadthemeParser",
    "PizzaReaderParser", "MangaPlusParser", "AbstractMangaParser", "ParsedHttpSource",
    "HttpSource", "SinMH", "MCCMS", "MCCMSWeb", "Dm5", "GoDa", "Manga18", "MMLook",
    "MangabzTheme", "HentaiHand", "Copymanga", "Baozimh", "Colamanga",
}
HELPER_RE = re.compile(r"(Filter|Dto|Entry|Condition|Helper|Interceptor)$")


def con():
    c = sqlite3.connect(DB)
    c.row_factory = sqlite3.Row
    return c


def base_class_of_file(p: Path):
    try:
        txt = p.read_text(encoding="utf-8", errors="replace")
    except OSError:
        return None
    bases = CLASS_RE.findall(txt)
    for b in bases:
        if b in SOURCE_BASES:
            return b
    for b in bases:
        if not HELPER_RE.search(b):
            return b
    return None


def mihon_module_base(mod_dir: Path):
    best = (None, None)
    for kt in sorted(mod_dir.rglob("*.kt")):
        try:
            txt = kt.read_text(encoding="utf-8", errors="replace")
        except OSError:
            continue
        for b in CLASS_RE.findall(txt):
            if b in SOURCE_BASES:
                return b, kt
            if best[0] is None and not HELPER_RE.search(b):
                best = (b, kt)
    return best


def main():
    c = con()
    sites = [dict(r) for r in c.execute(
        "select * from websites where language like 'zh%' or languages like '%zh%' order by website_id")]
    website_sources = defaultdict(list)
    for r in c.execute(
            "select ws.website_id, ws.repo, ws.path, ws.ecosystem, sr.format, sr.license, sr.ecosystem as sr_eco "
            "from website_sources ws left join source_rules sr on sr.repo=ws.repo and sr.path=ws.path"):
        website_sources[r["website_id"]].append(dict(r))
    repos = {r["full_name"]: dict(r) for r in c.execute("select full_name, license, local_path from repositories")}

    native = json.load(open(Path(__file__).with_name("native_adapters.json"), encoding="utf-8"))
    native_domains = set()
    for a in native["adapters"]:
        for d in a.get("domains") or []:
            native_domains.add(d.lower())

    out = []
    for s in sites:
        srcs = website_sources.get(s["website_id"], [])
        fmts = Counter((x["format"] or "none") for x in srcs)
        real = [x for x in srcs if (x["format"] or "") in REAL_FORMATS]
        real_fmts = Counter((x["format"] or "") for x in real)
        families = Counter()
        detail = []
        for x in real:
            fam = None
            p = x["path"] or ""
            if x["format"] == "gradle-kts":
                repo = repos.get(x["repo"])
                if repo:
                    mod = ROOT / repo["local_path"] / os.path.dirname(p)
                    fam, _kt = mihon_module_base(mod)
            elif x["format"] == "kotatsu-kt":
                repo = repos.get(x["repo"])
                if repo:
                    fam = base_class_of_file(ROOT / repo["local_path"] / p)
            elif x["format"] == "venera-js":
                fam = "venera-js"
            elif x["format"] == "aidoku-rust":
                fam = "aidoku-rust"
            elif x["format"] in ("legado-json", "legado-txt"):
                fam = x["format"]
            elif x["format"] in ("paperback-ts", "paperback-source"):
                fam = x["format"]
            elif x["format"] in ("cimoc-js", "cimoc-java"):
                fam = x["format"]
            families[fam or "unknown"] += 1
            detail.append({"repo": x["repo"], "path": p, "format": x["format"],
                           "license": x["license"], "family": fam})
        doms = {s["domain"].lower()} | {s["base_domain"].lower()}
        aliases = set()
        if s["aliases"]:
            try:
                aliases = {str(a).lower() for a in json.loads(s["aliases"])}
            except Exception:
                pass
        overlap = sorted(doms & native_domains) + sorted(a for a in aliases if a in native_domains)
        cat = "INDEX_ONLY" if not real else ("REAL+INDEX" if any((x["format"] or "") in INDEX_FORMATS for x in srcs) else "REAL_ONLY")
        if overlap:
            cat = "NATIVE_OVERLAP"
        out.append({
            "id": s["website_id"], "name": s["name"], "domain": s["domain"], "base": s["base_domain"],
            "url": s["url"], "language": s["language"], "languages": s["languages"],
            "nsfw": s["nsfw"], "primary_eco": s["primary_ecosystem"],
            "zh_in_languages": bool(s["languages"] and "zh" in s["languages"]),
            "formats": dict(fmts), "real_formats": dict(real_fmts),
            "n_real": len(real), "families": dict(families),
            "category": cat, "native_overlap": overlap,
            "check_status": s["check_status"], "http_status": s["http_status"],
            "repos": sorted({x["repo"] for x in srcs}),
            "real_sources": detail,
        })

    zh_primary = [r for r in out if r["zh_in_languages"] and str(r["language"]).startswith("zh")]
    print("records:", len(out), "language zh*:", len([r for r in out if str(r["language"]).startswith("zh")]))
    print("category:", Counter(r["category"] for r in out))
    print("no real source:", len([r for r in out if r["n_real"] == 0]))
    print("families (records with real source):", Counter(
        f for r in out for f in r["families"]))
    print("native overlap:", [(r["id"], r["domain"], r["native_overlap"]) for r in out if r["native_overlap"]])
    print("zh-in-languages but primary non-zh:", [(r["id"], r["domain"], r["language"]) for r in out if not str(r["language"]).startswith("zh")][:50])
    OUT.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    print("wrote", OUT)


if __name__ == "__main__":
    main()
