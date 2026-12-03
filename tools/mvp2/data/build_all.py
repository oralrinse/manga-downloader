#!/usr/bin/env python3
"""Rebuild every docs/mvp2/data artifact in one coherent pass.

The matrix, inventory and registry are live files that other agents edit. This
driver takes an input hash snapshot, builds, then checks the hashes again. If
any input changed during the run it retries once or twice so the written
artifacts and the recorded hashes belong to the same input state; after three
failed attempts it exits non-zero rather than leaving incoherent output.
"""
from __future__ import annotations

import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import build_catalog_mvp2  # noqa: E402
import build_identity  # noqa: E402
import build_stats  # noqa: E402
import common  # noqa: E402
import realign_check_results  # noqa: E402

INPUTS = [
    ("catalog-v1.json.gz", common.CATALOG_PATH),
    ("site-inventory.csv", common.INVENTORY_PATH),
    ("site-test-matrix.csv", common.MATRIX_PATH),
    ("alias-groups.csv", common.ALIAS_PATH),
    ("content-overrides.csv", common.OVERRIDES_PATH),
    ("grabber/registry.go", common.REGISTRY_PATH),
    ("manga.db", common.DB_PATH),
]


def _hashes():
    return {name: common.sha256_file(path) for name, path in INPUTS}


def _write_realign(summary):
    path = os.path.join(common.DATA_DIR, "realign.csv")
    common.write_csv(path, realign_check_results.COLUMNS, summary["rows"])
    slim = dict(summary)
    slim.pop("rows")
    slim["generated_at"] = common.data_stamp()
    slim["generated_by"] = "tools/mvp2/data/realign_check_results.py"
    common.write_json(os.path.join(common.DATA_DIR, "realign-summary.json"), slim)
    return path, slim


def _artifact(path):
    info = common.file_info(path)
    info["path"] = os.path.relpath(path, common.ROOT)
    return info


def main() -> int:
    last = None
    for attempt in range(1, 4):
        before = _hashes()
        model = build_identity.build()
        identity_path = build_identity.write_csv(model)
        catalog = build_catalog_mvp2.build(model)
        realign = realign_check_results.build()
        realign_path, realign_slim = _write_realign(realign)
        stats = build_stats.build(model)
        stats_path = os.path.join(common.DATA_DIR, "stats.json")
        common.write_json(stats_path, stats)
        after = _hashes()
        changed = sorted(k for k in before if before[k] != after[k])
        if not changed:
            break
        last = changed
        print("inputs changed during attempt %d: %s; retrying" % (attempt, changed))
    else:
        common.fail("inputs kept changing during the run (%s); rerun when the "
                    "matrix/registry edits settle" % last)

    artifacts = [
        identity_path,
        common.CATALOG_V2_PATH,
        os.path.join(common.DATA_DIR, "rating-diff.csv"),
        os.path.join(common.DATA_DIR, "rating-diff-inventory.csv"),
        realign_path,
        os.path.join(common.DATA_DIR, "realign-summary.json"),
        stats_path,
    ]
    manifest = {
        "schema_version": 1,
        "generated_at": common.data_stamp(),
        "generated_by": "tools/mvp2/data/build_all.py",
        "attempts": attempt,
        "inputs": {name: {"sha256": before[name]} for name, _ in INPUTS},
        "matrix_mtime_utc": model["inputs"]["matrix"].get("mtime"),
        "artifacts": {os.path.basename(p): _artifact(p) for p in artifacts},
        "identity": build_identity.summary(model),
        "catalog": {
            "sites": catalog.get("catalog_sites"),
            "upstream_ratings": catalog.get("upstream_ratings"),
            "derived_ratings": catalog.get("derived_ratings"),
            "changed": catalog.get("rating_changes"),
            "change_kinds": catalog.get("change_kinds"),
            "inventory_rating_changes": catalog.get("inventory_rating_changes"),
        },
        "realign": {
            "total_checks": realign_slim.get("total_checks"),
            "status": realign_slim.get("status"),
            "unknown_reasons": realign_slim.get("unknown_reasons"),
            "misjoin_metrics": realign_slim.get("misjoin_metrics"),
        },
        "stats_headline": {k: v["value"] for k, v in stats["headline"].items()},
    }
    manifest_path = os.path.join(common.DATA_DIR, "run-manifest.json")
    common.write_json(manifest_path, manifest)
    artifacts.append(manifest_path)

    print("built in %d attempt(s)" % attempt)
    print("identity: %d groups, %d real sources, ratings %s"
          % (manifest["identity"]["identity_groups"],
             manifest["identity"]["total_sites"],
             manifest["identity"]["ratings"]))
    print("catalog: %s -> %s, %d changed"
          % (catalog.get("upstream_ratings"), catalog.get("derived_ratings"),
             catalog.get("rating_changes", 0)))
    print("realign: %s" % realign_slim.get("status"))
    print("stats: %s" % manifest["stats_headline"])
    for p in artifacts:
        print("  %-48s %8d bytes" % (os.path.relpath(p, common.ROOT),
                                     os.path.getsize(p)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
