"""Merge the two probe passes into the deliverable family-coverage.csv."""
import csv
from pathlib import Path

OUT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\p25\agents\b")
p1 = {r["domain"]: r for r in csv.DictReader((OUT / "family-probe.csv").open(encoding="utf-8"))}
p2 = list(csv.DictReader((OUT / "family-series-probe.csv").open(encoding="utf-8")))
rows = []
for r in p2:
    first = p1.get(r["domain"], {})
    conf = "high" if r["verified_family"] in ("madara", "mangathemesia") else (
        "weak" if r["verified_family"] else "")
    rows.append({
        "domain": r["domain"],
        "name": r["name"],
        "rule_family": r["rule_family"],
        "profile_exists": r["profile_exists"],
        "home_status": first.get("home_status", r["home_status"]),
        "homepage_markers": first.get("family_hits", ""),
        "series_url": r["series_url"],
        "series_status": r["series_status"],
        "verified_family": r["verified_family"],
        "decisive_marker": r["decisive_marker"],
        "reader_marker": r["reader_marker"],
        "confidence": conf,
        "verdict": r["verdict"],
    })
rows.sort(key=lambda r: (r["confidence"] != "high", r["verified_family"], r["domain"]))
with (OUT / "family-coverage.csv").open("w", newline="", encoding="utf-8") as fh:
    w = csv.DictWriter(fh, fieldnames=list(rows[0]))
    w.writeheader()
    w.writerows(rows)
print("rows", len(rows), "high", sum(1 for r in rows if r["confidence"] == "high"))
for r in rows:
    print(f"{r['domain']:<28} {r['verified_family']:<14} {r['confidence']:<5} {r['decisive_marker']:<28} {r['verdict']}")
