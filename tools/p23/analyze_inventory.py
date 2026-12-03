"""P23-A: analyse the existing unified site inventory and produce candidate queues.

Reads docs/site-integration/inventory/site-inventory.csv (3,378 rows, built from
the MangaResources catalog) plus the frozen matrix, the profile bundle and the
curated sites, and prints the real distribution so the next work lines can be
prioritised on evidence instead of assumption.
"""
import csv
import gzip
import json
import re
import sys
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
INV = ROOT / "docs" / "site-integration" / "inventory" / "site-inventory.csv"
MATRIX = ROOT / "docs" / "site-integration" / "inventory" / "site-test-matrix.csv"
BUNDLE = ROOT / "profile" / "data" / "profiles-v1.json.gz"
CURATED = ROOT / "profile" / "data" / "sites-v1.json"
OVERRODES = ROOT / "profile" / "data" / "overrides-v1.json"
REGISTRY = ROOT / "grabber" / "registry.go"


def load_rows(path):
    with open(path, encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def registry_domains():
    txt = REGISTRY.read_text(encoding="utf-8")
    # crude but adequate: every quoted domain-looking token in registry.go
    doms = set(re.findall(r'"([a-z0-9][a-z0-9\-]*\.[a-z0-9.\-]+)"', txt))
    # vars like kencomicsDomains / keyoappDomains are defined in their own files
    for extra in ("grabber/kencomics.go", "grabber/keyoapp.go"):
        p = ROOT / extra
        if p.exists():
            doms |= set(re.findall(r'"([a-z0-9][a-z0-9\-]*\.[a-z0-9.\-]+)"', p.read_text(encoding="utf-8")))
    return {d.lower() for d in doms if "." in d and not d.endswith(".go")}


def main():
    inv = load_rows(INV)
    print("inventory rows:", len(inv))
    print("\n== excluded_reason")
    for k, n in Counter(r["excluded_reason"] or "(none)" for r in inv).most_common():
        print(f"  {n:5d}  {k}")
    print("\n== family")
    for k, n in Counter(r["family"] or "(none)" for r in inv).most_common():
        print(f"  {n:5d}  {k}")
    print("\n== current_adapter (top)")
    for k, n in Counter(r["current_adapter"] or "(none)" for r in inv).most_common(30):
        print(f"  {n:5d}  {k}")
    print("\n== check_status")
    for k, n in Counter(r["check_status"] or "(none)" for r in inv).most_common():
        print(f"  {n:5d}  {k}")
    print("\n== nsfw")
    print(" ", Counter(r["nsfw"] for r in inv))
    print("\n== broken")
    print(" ", Counter(r["broken"] for r in inv))

    # cross: family known, no adapter, not nsfw, no profile
    def has_adapter(r):
        return bool(r["current_adapter"].strip())

    fam_no_adapter = [r for r in inv if r["family"] and not has_adapter(r)]
    print("\nfamily-known rows without adapter:", len(fam_no_adapter))
    print("  by family:", Counter(r["family"] for r in fam_no_adapter).most_common())
    print("  by profile_count:", Counter(r["profile_count"] for r in fam_no_adapter).most_common())
    print("  nsfw:", Counter(r["nsfw"] for r in fam_no_adapter))

    # matrix domains
    mat = load_rows(MATRIX)
    mat_dom = {(r["domain"] or "").lower() for r in mat}
    print("\nmatrix domains:", len(mat_dom))

    with gzip.open(BUNDLE, "rt", encoding="utf-8") as fh:
        bundle = json.load(fh)
    bdom = set()
    for p in bundle["profiles"]:
        for d in p["domains"]:
            bdom.add(d.lower())
    curated = json.load(open(CURATED, encoding="utf-8"))
    for p in curated["profiles"]:
        for d in p["domains"]:
            bdom.add(d.lower())
    reg = registry_domains()
    print("bundle+curated domains:", len(bdom), "registry domains:", len(reg))

    def dom(r):
        return (r["primary_domain"] or "").lower()

    print("\n== overlap: inventory domains in matrix / bundle / registry")
    inv_doms = {dom(r) for r in inv if dom(r)}
    print("  inventory distinct primary domains:", len(inv_doms))
    print("  in matrix:", len(inv_doms & mat_dom))
    print("  in bundle+curated:", len(inv_doms & bdom))
    print("  in registry:", len(inv_doms & reg))
    print("  in none:", len(inv_doms - mat_dom - bdom - reg))

    # candidate set: family known OR adapter family-ish, not in registry/bundle
    # (P25.1: no content-class condition -- an adult site is a candidate too)
    cand = [r for r in inv
            if (r["family"] or "").lower() in {"madara", "mangareader", "mangathemesia", "foolslide",
                                               "keyoapp", "kencomics", "genkan", "zeistmanga",
                                               "mangacatalog", "wpcomics", "pizzareader", "mangahub",
                                               "gigaviewer", "comiciviewer", "iken", "yiimanga",
                                               "mangastream", "mangabox", "scanagroup", "themesia"}
            and dom(r) not in mat_dom
            and dom(r) not in reg
            and dom(r) not in bdom]
    print("\ncandidate rows (family known, not covered):", len(cand),
          "distinct domains:", len({dom(r) for r in cand}))
    print("  by family:", Counter(r["family"] for r in cand).most_common())
    print("  by check_status:", Counter(r["check_status"] for r in cand).most_common())
    print("  by language:", Counter(r["notes"][:0] or "" for r in cand).most_common())

    out = ROOT / "docs" / "p23" / "candidates-family.csv"
    out.parent.mkdir(parents=True, exist_ok=True)
    with open(out, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=list(inv[0].keys()))
        w.writeheader()
        for r in sorted(cand, key=lambda r: (r["family"], dom(r))):
            w.writerow(r)
    print("wrote", out)


if __name__ == "__main__":
    sys.exit(main())
