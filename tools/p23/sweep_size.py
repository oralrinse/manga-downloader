"""Join bundle profiles (612 untested) with inventory reachability + nsfw, to size the C1 sweep."""
import csv
import gzip
import json
from collections import Counter
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
INV = ROOT / "docs" / "site-integration" / "inventory" / "site-inventory.csv"


def main():
    with gzip.open(ROOT / "profile" / "data" / "profiles-v1.json.gz", "rt", encoding="utf-8") as f:
        bundle = json.load(f)["profiles"]
    inv = {}
    with open(INV, encoding="utf-8", newline="") as f:
        for r in csv.DictReader(f):
            inv[r["primary_domain"].lower()] = r
    print("inventory domains:", len(inv))
    print("inv columns:", list(next(iter(inv.values())).keys()))

    matrix = {}
    with open(ROOT / "docs" / "site-integration" / "inventory" / "site-test-matrix.csv",
              encoding="utf-8", newline="") as f:
        for r in csv.DictReader(f):
            matrix[r["domain"].lower()] = r

    st = Counter()
    fam_ok = Counter()
    rows = []
    for p in bundle:
        dom = p["domains"][0].lower()
        if dom in matrix:
            continue  # already tested
        i = inv.get(dom)
        status = i["check_status"] if i else "(not-in-inventory)"
        nsfw = i["nsfw"] if i else "?"
        st[(p["family"], status, nsfw)] += 1
        rows.append((p["profile_id"], p["family"], dom, status, nsfw,
                     (i or {}).get("notes", ""), (p.get("metadata") or {}).get("name", "")))
        if status == "ok" and nsfw == "no":
            fam_ok[p["family"]] += 1

    print("\nuntested profiles by (family, check_status, nsfw) — top 30:")
    for k, n in st.most_common(30):
        print(f"  {n:4d}  {k}")

    print("\nnon-nsfw + ok untested per family:", dict(fam_ok), "total", sum(fam_ok.values()))

    out = ROOT / "docs" / "p23" / "sweep-candidates.csv"
    with open(out, "w", encoding="utf-8", newline="") as f:
        w = csv.writer(f)
        w.writerow(["profile_id", "family", "domain", "check_status", "nsfw", "notes", "name"])
        for r in sorted(rows, key=lambda x: (x[3] != "ok", x[1], x[2])):
            w.writerow(r)
    print("wrote", out)


if __name__ == "__main__":
    main()
