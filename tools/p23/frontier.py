"""P23 frontier extraction: alive sites with no known adapter family.

P25.1 removed the content-class condition (``nsfw == "no"``): a site's rating is
metadata, not a reason to keep it out of the frontier.  Anything the caller wants
to scope by content can filter the resulting CSV itself.

These are the rows the P22 profile bundle never touched: no family was derived
from any upstream rule, so nothing here can be tested through a declarative
profile yet. Their only usable signal is the live page structure, so the
output is a plain domain list for the structural prober.

Writes docs/p23/frontier-ok.csv with the columns the prober needs, and prints a
distribution summary so the pool size is auditable.
"""
import csv
import sys
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
INV = ROOT / "docs" / "site-integration" / "inventory" / "site-inventory.csv"
OUT = ROOT / "docs" / "p23" / "frontier-ok.csv"


def main() -> int:
    rows = list(csv.DictReader(INV.open(encoding="utf-8")))
    pool = [
        r for r in rows
        if not r["family"]
        and r["check_status"] == "ok"
        and r["excluded_reason"] in ("no-adapter-no-profile", "", "broken")
        and not r["current_adapter"]
    ]
    OUT.parent.mkdir(parents=True, exist_ok=True)
    cols = ["site_id", "name", "primary_domain", "alt_domains", "category",
            "check_status", "final_url", "source_repos", "rule_files", "notes"]
    with OUT.open("w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=cols)
        w.writeheader()
        for r in sorted(pool, key=lambda x: x["primary_domain"]):
            w.writerow({c: r.get(c, "") for c in cols})
    print(f"frontier ok, no family, no adapter = {len(pool)} -> {OUT}")
    print("categories:", Counter(r["category"] for r in pool).most_common(10))
    print("rule_files present:", sum(1 for r in pool if r["rule_files"]))
    print("source_repos:", Counter(r["source_repos"].split(",")[0] for r in pool).most_common(10))
    return 0


if __name__ == "__main__":
    sys.exit(main())
