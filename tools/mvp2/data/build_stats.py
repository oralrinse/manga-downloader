#!/usr/bin/env python3
"""Produce docs/mvp2/data/stats.json from the authoritative inputs.

Every headline number is a dict: {value, derivation, source}. The derivation
string is the sentence the Lead can cite; it names the rule, not just the file.
All counts below are *identity groups*, not domains and not catalog rows, so
mirrors cannot inflate them.
"""
from __future__ import annotations

import gzip
import json
import os
import sys
from collections import Counter, defaultdict

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import build_identity  # noqa: E402
import common  # noqa: E402


def _metric(value, derivation, source):
    return {"value": value, "derivation": derivation, "source": source}


def _load_realign():
    summary_path = os.path.join(common.DATA_DIR, "realign-summary.json")
    csv_path = os.path.join(common.DATA_DIR, "realign.csv")
    if os.path.exists(summary_path):
        with open(summary_path, "r", encoding="utf-8") as f:
            return json.load(f)
    if os.path.exists(csv_path):
        rows = common.read_csv(csv_path, ["check_id", "status", "reason"])
        status = Counter(r["status"] for r in rows)
        reasons = Counter(r["reason"] for r in rows if r["status"] == "unknown")
        return {
            "total_checks": len(rows),
            "status": dict(sorted(status.items())),
            "unknown_reasons": dict(sorted(reasons.items())),
            "generated_by": "derived from realign.csv (summary missing)",
        }
    common.fail("neither realign-summary.json nor realign.csv exists; run "
                "tools/mvp2/data/realign_check_results.py first")


def _load_catalog_diff():
    path = os.path.join(common.DATA_DIR, "rating-diff.csv")
    if not os.path.exists(path):
        common.fail("rating-diff.csv missing; run build_catalog_mvp2.py first")
    rows = common.read_csv(path, ["website_id", "upstream_rating", "derived_rating", "change_kind"])
    return rows


def build(model=None):
    model = model or build_identity.build()
    groups = model["groups"]
    real = [g for g in groups.values() if not g["is_placeholder"]]
    total_sites = len(real)

    ratings = Counter(g["content_rating"] for g in real)
    for k in ("GENERAL", "ADULT", "UNKNOWN"):
        ratings.setdefault(k, 0)

    mx_groups = [g for g in real if g["matrix_rows"]]
    group_status = Counter(g["matrix_status"] for g in mx_groups)
    for b in common.STATUS_BUCKETS:
        group_status.setdefault(b, 0)

    live = [g for g in real if g["matrix_status"] == "LIVE"]
    live_ratings = Counter(g["content_rating"] for g in live)
    for k in ("GENERAL", "ADULT", "UNKNOWN"):
        live_ratings.setdefault(k, 0)

    l8_groups = [g for g in real if g["l8"] == "yes"]
    live_hashes = {h for g in live for h in g["cbz_sha256"]}
    l8_hashes = {h for g in l8_groups for h in g["cbz_sha256"]}
    all_hashes = {h for g in real for h in g["cbz_sha256"]}

    # A hash that appears in more than one identity group is an identity gap:
    # the same bytes would be counted as two sources. Recorded, not hidden.
    hash_groups = defaultdict(set)
    for g in real:
        for h in g["cbz_sha256"]:
            hash_groups[h].add(g["site_id"])
    cross_group = []
    for h, ids in sorted(hash_groups.items()):
        if len(ids) > 1:
            cross_group.append({
                "cbz_sha256": h,
                "site_ids": sorted(ids),
                "domains": sorted({g["mirror_group"] for g in real if g["site_id"] in ids}),
            })

    matrix_rows = model["inputs_raw"]["matrix"]
    row_status = Counter(r.get("status", "") for r in matrix_rows)
    multi_row = []
    for g in sorted(real, key=lambda x: x["site_id"]):
        if g["matrix_rows"] > 1:
            multi_row.append({
                "site_id": g["site_id"], "mirror_group": g["mirror_group"],
                "rows": g["matrix_rows"], "domains": g["matrix_domains"],
                "statuses": g["matrix_statuses"],
            })

    alias_rows = [r for r in matrix_rows if common.matrix_bucket(r.get("status", "")) == "ALIAS"]
    alias_row_groups = []
    for r in alias_rows:
        d = common.strip_www(r["domain"])
        root = model["root_of_domain"].get(d)
        g = groups[model["site_of_root"][root]] if root else None
        alias_row_groups.append({
            "domain": d, "site_id": g["site_id"] if g else "",
            "mirror_group": g["mirror_group"] if g else "",
            "group_matrix_status": g["matrix_status"] if g else "",
        })

    # Matrix domains must all be in the identity table; otherwise the universe
    # lost a row and every downstream count is suspect.
    identity_domains = {r["domain"] for r in model["domain_rows"]}
    unmapped_matrix = sorted({common.strip_www(r["domain"]) for r in matrix_rows} - identity_domains)
    if unmapped_matrix:
        common.fail("matrix domains missing from identity table: %s" % unmapped_matrix[:10])

    catalog = model["inputs_raw"]["catalog"]
    diff_rows = _load_catalog_diff()
    derived_counts = Counter(r["derived_rating"] for r in diff_rows)
    upstream_counts = Counter(r["upstream_rating"] for r in diff_rows)
    change_kinds = Counter(r["change_kind"] for r in diff_rows if r["changed"] == "yes")

    realign = _load_realign()

    # Catalog snapshot facts (if the derived snapshot exists).
    snapshot = {}
    if os.path.exists(common.CATALOG_V2_PATH):
        raw = common.read_bytes(common.CATALOG_V2_PATH)
        try:
            payload = json.loads(gzip.decompress(raw).decode("utf-8"))
        except Exception as exc:  # noqa: BLE001
            common.fail("cannot read %s: %s" % (common.CATALOG_V2_PATH, exc))
        snapshot = {
            "path": os.path.relpath(common.CATALOG_V2_PATH, common.ROOT),
            "sha256_gzip": common.sha256_bytes(raw),
            "sha256_json": common.sha256_bytes(gzip.decompress(raw)),
            "sites": len(payload.get("sites", [])),
            "source_sites": payload.get("source", {}).get("sites"),
            "derived_ratings": dict(sorted(Counter(
                s.get("content_rating", "") for s in payload.get("sites", [])).items())),
        }

    headline = {
        "total_sites": _metric(
            total_sites,
            "distinct identity group (site_id M + 8 hex) with is_placeholder != yes: "
            "%d groups minus %d bare-public-suffix placeholders; one group is one "
            "content source even when it has many domains or different CBZ hashes"
            % (len(groups), len(groups) - total_sites),
            "docs/mvp2/data/site-identity.csv",
        ),
        "general_sites": _metric(
            ratings["GENERAL"],
            "total_sites groups whose content_rating is GENERAL under the precedence "
            "override > upstream ADULT member > ADULT hostname token > upstream "
            "nsfw=false > UNKNOWN",
            "docs/mvp2/data/site-identity.csv",
        ),
        "adult_sites": _metric(
            ratings["ADULT"],
            "total_sites groups whose content_rating is ADULT under the same "
            "ADULT-dominant mirror-group rule",
            "docs/mvp2/data/site-identity.csv",
        ),
        "unknown_sites": _metric(
            ratings["UNKNOWN"],
            "total_sites groups with no upstream nsfw label, no ADULT hostname "
            "token, no override",
            "docs/mvp2/data/site-identity.csv",
        ),
        "live_total": _metric(
            len(live),
            "identity groups whose aggregated matrix status bucket is LIVE "
            "(a LIVE_DOWNLOAD_VERIFIED or LIVE row); %d matrix rows fold into %d "
            "groups and the group takes the max rank LIVE > HISTORICAL > BLOCKED > "
            "UNREACHABLE > ALIAS" % (len(matrix_rows), len(mx_groups)),
            "docs/site-integration/inventory/site-test-matrix.csv "
            "+ docs/mvp2/data/site-identity.csv",
        ),
        "general_live": _metric(
            live_ratings["GENERAL"],
            "live_total groups whose content_rating is GENERAL",
            "docs/mvp2/data/site-identity.csv + site-test-matrix.csv",
        ),
        "adult_live": _metric(
            live_ratings["ADULT"],
            "live_total groups whose content_rating is ADULT",
            "docs/mvp2/data/site-identity.csv + site-test-matrix.csv",
        ),
        "unknown_live": _metric(
            live_ratings["UNKNOWN"],
            "live_total groups whose content_rating is UNKNOWN",
            "docs/mvp2/data/site-identity.csv + site-test-matrix.csv",
        ),
        "alias_sites": _metric(
            group_status["ALIAS"],
            "identity groups whose aggregated matrix bucket is ALIAS. The single "
            "ALIAS row (%s) belongs to group %s which also has a LIVE row, so the "
            "max-rank rule yields 0 standalone ALIAS sources"
            % (alias_row_groups[0]["domain"] if alias_row_groups else "none",
               alias_row_groups[0]["mirror_group"] if alias_row_groups else "none"),
            "site-test-matrix.csv + site-identity.csv",
        ),
        "blocked_sites": _metric(
            group_status["BLOCKED"],
            "identity groups whose aggregated matrix bucket is BLOCKED (max-rank; "
            "no higher LIVE/HISTORICAL row in the group)",
            "site-test-matrix.csv + site-identity.csv",
        ),
        "unreachable_sites": _metric(
            group_status["UNREACHABLE"],
            "identity groups whose aggregated matrix bucket is UNREACHABLE",
            "site-test-matrix.csv + site-identity.csv",
        ),
        "historical_sites": _metric(
            group_status["HISTORICAL"],
            "identity groups whose aggregated matrix bucket is HISTORICAL "
            "(LIVE_HISTORICAL_2026-11-29) and have no LIVE row",
            "site-test-matrix.csv + site-identity.csv",
        ),
        "distinct_cbz_hashes": _metric(
            len(all_hashes),
            "distinct non-empty cbz_sha256 across all %d matrix rows; a hash on "
            "several mirror domains counts once, and a different hash inside one "
            "identity group (twmanga vs twbzmg) does not create a new source"
            % len(matrix_rows),
            "site-test-matrix.csv",
        ),
        "distinct_live_cbz_hashes": _metric(
            len(live_hashes),
            "distinct non-empty cbz_sha256 attached to identity groups in live_total",
            "site-test-matrix.csv + site-identity.csv",
        ),
        "l8_sites": _metric(
            len(l8_groups),
            "identity groups with at least one matrix row whose l8 column is yes",
            "site-test-matrix.csv + site-identity.csv",
        ),
        "distinct_l8_cbz_hashes": _metric(
            len(l8_hashes),
            "distinct non-empty cbz_sha256 attached to the l8_sites groups",
            "site-test-matrix.csv + site-identity.csv",
        ),
    }

    # --- invariants ---------------------------------------------------------
    if sum(ratings[k] for k in ("GENERAL", "ADULT", "UNKNOWN")) != total_sites:
        common.fail("rating buckets do not sum to total_sites")
    if sum(group_status.values()) != len(mx_groups):
        common.fail("status buckets do not sum to matrix groups")
    if len(mx_groups) + sum(1 for g in real if not g["matrix_rows"]) != total_sites:
        common.fail("matrix groups + no-matrix groups != total_sites")
    if len(diff_rows) != 3627 or sum(upstream_counts.values()) != 3627:
        common.fail("rating-diff.csv is not 3627 rows")

    result = {
        "schema_version": 1,
        "generated_at": common.data_stamp(),
        "generated_by": "tools/mvp2/data/build_stats.py",
        "inputs": model["inputs"],
        "headline": headline,
        "breakdown": {
            "identity": {
                "universe_domains": model["universe_domains"],
                "identity_groups": len(groups),
                "placeholder_groups": len(groups) - total_sites,
                "total_sites": total_sites,
                "inventory_rows": len(model["inputs_raw"]["inventory"]),
                "inventory_rows_mapped": sum(1 for v in model["inventory_groups"].values() if v),
                "inventory_rows_unmapped": sum(1 for v in model["inventory_groups"].values() if not v),
                "inventory_collapsed_rows": len(model["inventory_collapsed"]),
                "inventory_collapsed_ids": model["inventory_collapsed"],
                "skipped_families": model["skipped_families"],
                "merged_roots": model["merged_roots"],
                "split_alias_groups": len(model["split_alias_groups"]),
                "split_alias_group_detail": model["split_alias_groups"],
            },
            "catalog": {
                "path": "catalog/data/catalog-v1.json.gz",
                "sites": len(catalog["sites"]),
                "upstream": dict(sorted(upstream_counts.items())),
                "derived": dict(sorted(derived_counts.items())),
                "changed": sum(1 for r in diff_rows if r["changed"] == "yes"),
                "change_kinds": dict(sorted(change_kinds.items())),
                "snapshot": snapshot,
                "rating_diff": "docs/mvp2/data/rating-diff.csv",
            },
            "matrix": {
                "path": "docs/site-integration/inventory/site-test-matrix.csv",
                "rows": len(matrix_rows),
                "groups": len(mx_groups),
                "row_status": dict(sorted(row_status.items())),
                "group_status": dict(sorted(group_status.items())),
                "multi_row_groups": multi_row,
                "alias_rows": alias_row_groups,
                "domains_unmapped": unmapped_matrix,
                "matrix_sha256": model["inputs"]["matrix"]["sha256"],
                "matrix_mtime_utc": model["inputs"]["matrix"]["mtime"],
            },
            "realign": {
                "artifact": "docs/mvp2/data/realign.csv",
                "total_checks": realign.get("total_checks"),
                "status": realign.get("status"),
                "unknown_reasons": realign.get("unknown_reasons"),
                "realign_evidence": realign.get("realign_evidence"),
                "misjoin_metrics": realign.get("misjoin_metrics"),
            },
            "cbz_hash_identity_gaps": {
                "count": len(cross_group),
                "hashes": cross_group,
            },
        },
    }
    return result


def main() -> int:
    result = build()
    path = os.path.join(common.DATA_DIR, "stats.json")
    common.write_json(path, result)
    print("wrote %s" % os.path.relpath(path, common.ROOT))
    for k, v in result["headline"].items():
        print("%-28s %s" % (k, v["value"]))
    print("matrix groups", result["breakdown"]["matrix"]["groups"],
          "rows", result["breakdown"]["matrix"]["rows"])
    print("cross-group hashes", result["breakdown"]["cbz_hash_identity_gaps"]["count"])
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
