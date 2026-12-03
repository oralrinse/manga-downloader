#!/usr/bin/env python3
"""Verify the headline claims of the mvp2 data layer against its artifacts.

The numbers below are pinned to the inputs recorded in
docs/mvp2/data/run-manifest.json.  A different input may legitimately change
them; this script then fails loudly instead of letting the report drift.

Usage:
    python3 tools/mvp2/data/verify_claims.py
"""

from __future__ import annotations

import csv
import hashlib
import json
import sys
from collections import Counter
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import common  # noqa: E402

DATA = Path(common.DATA_DIR)
EXPECTED_CATALOG_SHA = "7e6292f661cddfff8d6bd0e4aa9104ff355dfbb3b2e74c767315ce72a184446b"


def read_csv(name):
    with (DATA / name).open(newline="", encoding="utf-8") as handle:
        return list(csv.DictReader(handle))


def main() -> int:
    failures: list[str] = []

    def check(label: str, condition: bool, detail: object) -> None:
        status = "PASS" if condition else "FAIL"
        print(f"{status:4} {label}: {detail}")
        if not condition:
            failures.append(label)

    catalog, _, _ = common.load_catalog()
    inventory, _, _ = common.load_inventory()
    matrix_csv, _, _, _ = common.load_matrix()
    identity = read_csv("site-identity.csv")
    rating_diff = read_csv("rating-diff.csv")
    inventory_diff = read_csv("rating-diff-inventory.csv")
    realign = read_csv("realign.csv")
    stats = json.loads((DATA / "stats.json").read_text(encoding="utf-8"))

    check("catalog sites", len(catalog["sites"]) == 3627, len(catalog["sites"]))
    check("inventory rows", len(inventory) == 3379, len(inventory))
    check(
        "protected catalog-v1 sha256",
        hashlib.sha256(Path(common.CATALOG_PATH).read_bytes()).hexdigest() == EXPECTED_CATALOG_SHA,
        EXPECTED_CATALOG_SHA[:16],
    )

    # Defect 1: direct exact-domain inventory-vs-catalog join.
    by_domain = {site["domain"]: site for site in catalog["sites"]}
    join = Counter()
    for row in inventory:
        site = by_domain.get(row["primary_domain"])
        if not site:
            join["no_exact_catalog_domain"] += 1
            continue
        shipped = row["content_rating"]
        upstream = "ADULT" if site["nsfw"] else "GENERAL"
        if shipped == "MIXED":
            join["mixed"] += 1
        elif shipped == upstream:
            join["same"] += 1
        else:
            join[f"{shipped}->{upstream}"] += 1
    check("direct join sums to inventory", sum(join.values()) == 3379, dict(join))
    check("direct join agree", join["same"] == 3017, join["same"])
    check("direct join no exact catalog domain", join["no_exact_catalog_domain"] == 337, join["no_exact_catalog_domain"])
    check("direct join disagree", join["ADULT->GENERAL"] == 25, join["ADULT->GENERAL"])
    check("no GENERAL->ADULT disagreement", join["GENERAL->ADULT"] == 0, join["GENERAL->ADULT"])

    changed = [row for row in rating_diff if row["changed"] == "yes"]
    check("catalog rating changes", len(changed) == 41, len(changed))
    check("catalog changed rows have reason", all(row["rating_reason"] for row in changed), True)
    check(
        "catalog change kind counts",
        Counter(row["change_kind"] for row in changed)
        == Counter({"group-adult": 20, "hostname": 16, "override": 5}),
        dict(Counter(row["change_kind"] for row in changed)),
    )
    inv_changed = [row for row in inventory_diff if row["changed"] == "yes"]
    check("inventory rating changes", len(inv_changed) == 16, len(inv_changed))
    check("inventory changed rows have reason", all(row["reason"] for row in inv_changed), True)

    # Defect 2: re-alignment totals and the prior claim.
    status = Counter(row["status"] for row in realign)
    check(
        "realign totals",
        len(realign) == 3627 and status == Counter({"realigned": 2129, "unknown": 1337, "aligned": 161}),
        dict(status),
    )
    check("realign summary matches csv", stats["breakdown"]["realign"]["status"] == dict(status), True)

    # Defect 3: identity table.
    domains = [row["domain"] for row in identity]
    site_ids = [row["site_id"] for row in identity]
    real_ids = {row["site_id"] for row in identity if row["is_placeholder"] != "yes"}
    check("identity rows", len(identity) == 4047, len(identity))
    check("identity domains unique", len(set(domains)) == len(domains), len(set(domains)))
    check("identity site groups", len(set(site_ids)) == 3428, len(set(site_ids)))
    check("identity real sources", len(real_ids) == 3425, len(real_ids))
    check("identity placeholder groups", len(set(site_ids) - real_ids) == 3, 3)

    # Defect 4: stats arithmetic.
    headline = stats["headline"]
    check("stats total_sites", headline["total_sites"]["value"] == 3425, headline["total_sites"]["value"])
    check(
        "stats ratings sum",
        headline["general_sites"]["value"]
        + headline["adult_sites"]["value"]
        + headline["unknown_sites"]["value"]
        == 3425,
        (
            headline["general_sites"]["value"],
            headline["adult_sites"]["value"],
            headline["unknown_sites"]["value"],
        ),
    )
    check(
        "stats live split sum",
        headline["general_live"]["value"]
        + headline["adult_live"]["value"]
        + headline["unknown_live"]["value"]
        == headline["live_total"]["value"]
        == 185,
        (headline["general_live"]["value"], headline["adult_live"]["value"], headline["unknown_live"]["value"]),
    )
    matrix = stats["breakdown"]["matrix"]
    check(
        "matrix rows sum",
        sum(matrix["row_status"].values()) == matrix["rows"] == len(matrix_csv),
        (matrix["rows"], sum(matrix["row_status"].values()), len(matrix_csv)),
    )
    check("matrix row count", matrix["rows"] == 259, matrix["rows"])
    check("matrix group sum", sum(matrix["group_status"].values()) == matrix["groups"] == 242, matrix["group_status"])
    check(
        "matrix status groups",
        matrix["group_status"]
        == {"LIVE": 185, "BLOCKED": 20, "HISTORICAL": 20, "UNREACHABLE": 17, "ALIAS": 0},
        matrix["group_status"],
    )
    check("stats live equals matrix live", headline["live_total"]["value"] == matrix["group_status"]["LIVE"], True)

    if failures:
        print(f"\n{len(failures)} check(s) failed: {', '.join(failures)}", file=sys.stderr)
        return 1
    print("\nall checks passed")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
