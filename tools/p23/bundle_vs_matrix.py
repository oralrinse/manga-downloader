"""How much of the 682-profile bundle is actually verified? Bundle vs matrix vs curated."""
import csv
import gzip
import json
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")


def load_bundle():
    with gzip.open(ROOT / "profile" / "data" / "profiles-v1.json.gz", "rt", encoding="utf-8") as f:
        doc = json.load(f)
    return doc


def bundle_profiles(doc):
    """Return list of (id, family, domains, enabled, verification)."""
    out = []
    for p in doc.get("profiles", []):
        domains = p.get("domains") or []
        out.append({
            "id": p.get("id", ""),
            "family": p.get("family", ""),
            "domains": domains,
            "enabled": p.get("enabled", False),
            "verification": p.get("verification", ""),
        })
    return out


def main():
    doc = load_bundle()
    print("bundle top keys:", list(doc.keys()))
    ps = bundle_profiles(doc)
    print("profiles:", len(ps))
    from collections import Counter
    print("families:", Counter(p["family"] for p in ps))
    print("enabled:", Counter(bool(p["enabled"]) for p in ps))
    print("verification:", Counter(str(p["verification"]) for p in ps))
    print("sample:", json.dumps(ps[0], ensure_ascii=False)[:400])

    matrix = ROOT / "docs" / "site-integration" / "inventory" / "site-test-matrix.csv"
    rows = list(csv.DictReader(open(matrix, encoding="utf-8", newline="")))
    mdom = {}
    for r in rows:
        mdom[r["domain"].lower()] = r
        for d in (r.get("notes") or "").split(";"):
            pass
    print("\nmatrix rows:", len(rows))
    covered = 0
    for p in ps:
        hit = [d for d in p["domains"] if d.lower() in mdom]
        if hit:
            covered += 1
    print("bundle profiles whose domain appears in matrix:", covered, "=> untested:", len(ps) - covered)


if __name__ == "__main__":
    main()
