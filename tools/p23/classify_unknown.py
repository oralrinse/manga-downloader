"""P23-A: classify the un-mined inventory rows by looking at their upstream rules.

For every inventory row whose family is unknown and which is not already covered
by the matrix / profile bundle / registry, join the MangaResources
``website_sources`` table to ``source_rules`` to learn which rule files describe
it, then statically read those files and record the strongest structural hint
(theme base class, Venera/Kotatsu/Aidoku/Legado signature).  No network, no
code execution.

Output: docs/p23/classified-unknown.csv with one row per distinct domain.
"""
import csv
import re
import sqlite3
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
RES = Path(r"H:\PersonalComputerSoftware\Code\MangaResources")
DB = RES / "database" / "manga.db"
INV = ROOT / "docs" / "site-integration" / "inventory" / "site-inventory.csv"
OUT = ROOT / "docs" / "p23" / "classified-unknown.csv"

# Kotlin declaration, both flavour: `class Foo : Madara(` (Mihon) and
# `internal class Foo(ctx: Ctx) : MadaraParser(ctx, …, "host")` (Kotatsu).
MIHON_BASE = re.compile(
    r"class\s+\w+\s*(?:<[^>]*>)?\s*(?:\([^)]*\))?\s*:\s*([A-Za-z0-9_]+)")
MIHON_KNOWN = {
    "Madara", "MadaraNoAjax", "MangaThemesia", "MangaReader", "FoolSlide",
    "ZeistManga", "GenKan", "Keyoapp", "MangaCatalog", "WPComics",
    "PizzaReader", "GigaViewer", "ComiciViewer", "Iken", "Yiimanga",
    "MangaHub", "GalleryAdults", "MangaStream", "MangaStreamTheme",
    "ScanlatorTheme", "Themesia", "MangaReaderTheme",
}

# Kotatsu base classes.
KOTATSU_BASE = MIHON_BASE
KOTATSU_KNOWN = {
    "ParsedMangaParser", "MadaraParser", "MangaThemesiaParser", "MangaReaderParser",
    "FoolSlideParser", "MangaParser", "SavedStateMangaParser", "PagedMangaParser",
    "ParsedHttpMangaParser", "MangaParserFactory",
}

VENERA_MARK = "extends ComicSource"
AIDOKU_MARK = "impl Source"
LEGADO_KEYS = ("ruleSearch", "ruleBookInfo", "ruleToc", "ruleContent", "bookSourceUrl")


def read_head(p: Path, limit=400_000):
    try:
        return p.read_text(encoding="utf-8", errors="replace")[:limit]
    except OSError:
        return ""


def classify_file(path: Path, ecosystem: str):
    """Return (family_hint, evidence) for one rule file."""
    txt = read_head(path)
    if not txt:
        return None, "unreadable"
    if path.suffix == ".kt":
        bases = KOTATSU_BASE.findall(txt) + MIHON_BASE.findall(txt)
        for b in bases:
            if b in KOTATSU_KNOWN or b in MIHON_KNOWN:
                return b, "class:" + b
        # fall back to the most common known token
        for b in MIHON_KNOWN | KOTATSU_KNOWN:
            if re.search(r"\b" + re.escape(b) + r"\b", txt):
                return b, "token:" + b
        return None, "kt-custom"
    if path.suffix == ".js":
        if VENERA_MARK in txt:
            return "venera", "venera-comicsource"
        if "MangaSource" in txt or "ComicSource" in txt:
            return "venera-like", "venera-like"
        return None, "js-custom"
    if path.suffix == ".rs":
        if AIDOKU_MARK in txt:
            return "aidoku", "aidoku-source"
        return None, "rs-custom"
    if path.suffix == ".json":
        for k in LEGADO_KEYS:
            if k in txt:
                return "legado", "legado-json"
        return None, "json-other"
    if path.suffix in (".kts", ".gradle"):
        return None, "gradle"
    return None, "other"


def main():
    with open(INV, encoding="utf-8-sig", newline="") as f:
        inv = list(csv.DictReader(f))
    known_dom = {(r["primary_domain"] or "").lower() for r in inv if r["family"]}
    # rows with no family are the frontier
    unknown = [r for r in inv if not r["family"]]
    print("inventory rows without family:", len(unknown))

    db = sqlite3.connect(DB)
    db.row_factory = sqlite3.Row
    repos = {r["full_name"]: dict(r)
             for r in db.execute("select full_name, local_path, license from repositories")}
    # website_id -> [(repo, path, ecosystem)]
    srcs = defaultdict(list)
    for r in db.execute("select website_id, repo, path, ecosystem from website_sources"):
        srcs[r["website_id"]].append((r["repo"], r["path"], r["ecosystem"]))
    # domain -> website_ids
    by_dom = defaultdict(list)
    for r in db.execute("select website_id, domain, base_domain from websites"):
        for d in (r["domain"], r["base_domain"]):
            if d:
                by_dom[d.lower()].append(r["website_id"])

    out = []
    fam_counter = Counter()
    no_src = 0
    for row in unknown:
        dom = (row["primary_domain"] or "").lower()
        wids = by_dom.get(dom, [])
        files = []
        for wid in wids:
            files.extend(srcs.get(wid, []))
        hints = []
        eco = set()
        for repo, path, ecosystem in files:
            eco.add(ecosystem)
            rp = repos.get(repo)
            if not rp:
                continue
            p = RES / rp["local_path"] / path
            fam, ev = classify_file(p, ecosystem)
            if fam:
                hints.append((fam, ev, path))
        fam = Counter(h[0] for h in hints).most_common(1)[0][0] if hints else ""
        if not hints and not files:
            no_src += 1
        fam_counter[fam or "(none)"] += 1
        out.append({
            "domain": dom,
            "name": row["name"],
            "category": row["category"],
            "check_status": row["check_status"],
            "http_status": row["http_status"],
            "final_url": row["final_url"],
            "nsfw": row["nsfw"],
            "broken": row["broken"],
            "ecosystems": ";".join(sorted(eco)),
            "n_files": len(files),
            "family_hint": fam,
            "evidence": hints[0][1] if hints else "",
            "rule_files": ";".join(sorted({h[2] for h in hints}))[:400],
            "source_repos": row["source_repos"][:200],
            "notes": row["notes"][:120],
        })

    OUT.parent.mkdir(parents=True, exist_ok=True)
    with open(OUT, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=list(out[0].keys()))
        w.writeheader()
        w.writerows(out)
    print("wrote", OUT, len(out), "rows;", no_src, "rows have no source rule at all")
    print("\nfamily hints:")
    for k, n in fam_counter.most_common(40):
        print(f"  {n:5d}  {k}")


if __name__ == "__main__":
    main()
