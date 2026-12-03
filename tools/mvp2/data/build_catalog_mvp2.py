#!/usr/bin/env python3
"""Derive a reconciled catalog snapshot and the rating diff.

This never touches catalog/data/catalog-v1.json.gz. It reads that snapshot plus
the identity model (build_identity.py) and writes:

  docs/mvp2/data/catalog-mvp2.json.gz   same 3627 sites, same rules/repos,
                                        plus derived content_rating / age_gate /
                                        access_status / site_identity_id and a
                                        per-row rating_reason
  docs/mvp2/data/rating-diff.csv        one row per catalog site, changed flagged
  docs/mvp2/data/rating-diff-inventory.csv
                                        shipped inventory row vs derived identity

Runtime rule (documented, also in report.md):

  1. content-overrides.csv wins when the domain is named in it.
  2. Otherwise an ADULT label on ANY member of the domain's mirror group wins
     (upstream nsfw=true), because one content source cannot be half-adult.
  3. Otherwise an ADULT hostname token (porn/hentai/...) wins.
  4. Otherwise an upstream nsfw=false is GENERAL.
  5. Otherwise UNKNOWN. The snapshot never invents a rating.

The upstream `nsfw` boolean is preserved byte-for-byte. Every changed row
carries rating_reason, and the diff CSV records both values.
"""
from __future__ import annotations

import os
import sys
from collections import Counter

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import build_identity  # noqa: E402
import common  # noqa: E402

SNAPSHOT_CACHE = os.path.join(common.DATA_DIR, "catalog-mvp2.json.gz")


def _site_reason(site, group, upstream_rating, derived):
    """One-sentence reason for this site's derived rating."""
    if derived == upstream_rating:
        if upstream_rating == "ADULT":
            return "upstream nsfw=true; no override changed it"
        return ("upstream nsfw=false and no ADULT override, ADULT hostname token "
                "or ADULT mirror member in group %s" % group["mirror_group"])
    return group["rating_reason"]


def build(model=None):
    model = model or build_identity.build()
    catalog = model["inputs_raw"]["catalog"]
    groups = model["groups"]
    root_of_domain = model["root_of_domain"]
    cat_by_domain = model["catalog_by_domain"]

    sites_out = []
    diff_rows = []
    change_kinds = Counter()
    rating_counts = Counter()
    unmapped = []

    for site in catalog["sites"]:
        d = common.strip_www(site.get("domain", ""))
        root = root_of_domain.get(d)
        if not root or root not in model["site_of_root"]:
            unmapped.append(site["id"])
            continue
        group = groups[model["site_of_root"][root]]
        upstream = "ADULT" if site.get("nsfw") else "GENERAL"
        derived = group["content_rating"]
        rating_counts[derived] += 1

        if derived == upstream:
            kind = "none"
            reason = _site_reason(site, group, upstream, derived)
        elif group["rating_source"] == "override":
            kind = "override"
            reason = group["rating_reason"]
        elif group["rating_source"] == "hostname":
            kind = "hostname"
            reason = group["rating_reason"]
        elif group["rating_source"] == "upstream-nsfw" and derived == "ADULT":
            kind = "group-adult"
            reason = group["rating_reason"]
        else:  # GENERAL/UNKNOWN changes are not expected from the rule order
            kind = "other"
            reason = group["rating_reason"]
        if derived != upstream:
            change_kinds[kind] += 1

        # Override age_gate is the only age evidence in the corpus. Everything
        # else stays UNKNOWN, matching catalog_test.go's "never invented" rule.
        age_gate = "UNKNOWN"
        override = next((model["inputs_raw"]["overrides"][x] for x in group["members"]
                         if x in model["inputs_raw"]["overrides"]), None)
        if override:
            age_gate = override.get("age_gate") or "UNKNOWN"

        out = dict(site)
        out["content_rating"] = derived
        out["rating_source"] = group["rating_source"]
        out["rating_reason"] = reason
        out["age_gate"] = age_gate
        out["access_status"] = group["access_status"]
        out["site_identity_id"] = group["site_id"]
        out["mirror_group"] = group["mirror_group"]
        out["canonical_domain"] = group["canonical_domain"]
        sites_out.append(out)

        diff_rows.append({
            "website_id": site["id"],
            "domain": d,
            "name": site.get("name", ""),
            "upstream_nsfw": "true" if site.get("nsfw") else "false",
            "upstream_rating": upstream,
            "derived_rating": derived,
            "changed": "yes" if derived != upstream else "",
            "change_kind": kind,
            "rating_source": group["rating_source"],
            "rating_reason": reason,
            "site_identity_id": group["site_id"],
            "mirror_group": group["mirror_group"],
            "canonical_domain": group["canonical_domain"],
            "adapter": group["adapter"],
            "group_members": len(group["members"]),
        })

    if unmapped:
        common.fail("catalog sites without an identity group: %s" % unmapped[:10])
    if len(sites_out) != 3627:
        common.fail("derived snapshot has %d sites, expected 3627" % len(sites_out))

    snapshot = {
        "schema_version": catalog["schema_version"],
        "generated_at": common.data_stamp(),
        "generator": "tools/mvp2/data/build_catalog_mvp2.py",
        "source": dict(catalog["source"]),
        "sites": sites_out,
        "rules": catalog["rules"],
        "repos": catalog["repos"],
    }
    snapshot["source"]["inputs"] = {
        "catalog-v1.json.gz": model["inputs"]["catalog"]["sha256"],
        "site-inventory.csv": model["inputs"]["inventory"]["sha256"],
        "site-test-matrix.csv": model["inputs"]["matrix"]["sha256"],
        "alias-groups.csv": model["inputs"]["alias_groups"]["sha256"],
        "grabber/registry.go": model["inputs"]["registry"]["sha256"],
        "content-overrides.csv": model["inputs"]["overrides"]["sha256"],
        "manga.db": model["inputs"]["db"]["sha256"],
    }
    snapshot["source"]["identity_groups"] = sum(
        1 for g in groups.values() if not g["is_placeholder"])
    snapshot["source"]["derived_rating_counts"] = dict(sorted(rating_counts.items()))
    raw_sha = common.write_json_gz(SNAPSHOT_CACHE, snapshot)
    # Keep the upstream source.sites/rules/repos untouched so the Go loader's
    # validate() checks still see 3627/4802/65.

    # Inventory-level diff: shipped row rating vs the identity group(s) it maps
    # to. A free-host row (blogspot.com, my.id, wixsite.com) legitimately maps
    # to many groups; that is the defect, not a rounding difference.
    inv_rows = []
    changed_inv = 0
    for row in model["inputs_raw"]["inventory"]:
        sid = row["site_id"]
        mapped = model["inventory_groups"].get(sid, [])
        ratings = Counter(groups[x]["content_rating"] for x in mapped)
        shipped = row.get("content_rating", "")
        if len(ratings) == 1:
            derived = next(iter(ratings))
            counts = "%s:%d" % (derived, len(mapped))
            changed = derived != shipped
        elif len(ratings) > 1:
            derived = "MIXED"
            counts = ";".join("%s:%d" % (k, v) for k, v in sorted(ratings.items()))
            changed = True
        else:
            derived = "UNMAPPED"
            counts = ""
            changed = True
        if changed:
            changed_inv += 1
        if len(mapped) > 1:
            kind = "free-host-collapse"
            reason = ("inventory row collapses %d identity groups; shipped rating is "
                      "the OR of its members; cite per-group rating" % len(mapped))
        elif derived == "UNMAPPED":
            kind = "unmapped"
            reason = "no identity group matched this inventory row"
        elif changed:
            kind = "group-rating"
            reason = "identity group %s rates %s (%s)" % (
                mapped[0], derived, groups[mapped[0]]["rating_reason"])
        else:
            kind = "none"
            reason = "matches identity group %s" % (mapped[0] if mapped else "")
        inv_rows.append({
            "site_id": sid,
            "primary_domain": row["primary_domain"],
            "name": row.get("name", ""),
            "shipped_rating": shipped,
            "shipped_source": row.get("rating_source", ""),
            "derived_rating": derived,
            "derived_rating_counts": counts,
            "changed": "yes" if changed else "",
            "change_kind": kind,
            "reason": reason,
            "identity_site_ids": ";".join(mapped),
        })

    common.write_csv(
        os.path.join(common.DATA_DIR, "rating-diff.csv"),
        ["website_id", "domain", "name", "upstream_nsfw", "upstream_rating",
         "derived_rating", "changed", "change_kind", "rating_source",
         "rating_reason", "site_identity_id", "mirror_group", "canonical_domain",
         "adapter", "group_members"],
        diff_rows,
    )
    common.write_csv(
        os.path.join(common.DATA_DIR, "rating-diff-inventory.csv"),
        ["site_id", "primary_domain", "name", "shipped_rating", "shipped_source",
         "derived_rating", "derived_rating_counts", "changed", "change_kind",
         "reason", "identity_site_ids"],
        inv_rows,
    )

    changed = sum(1 for r in diff_rows if r["changed"])
    result = {
        "snapshot": os.path.relpath(SNAPSHOT_CACHE, common.ROOT),
        "snapshot_json_sha256": raw_sha,
        "catalog_sites": len(sites_out),
        "upstream_ratings": dict(sorted(Counter(
            "ADULT" if s["nsfw"] else "GENERAL" for s in sites_out).items())),
        "derived_ratings": dict(sorted(rating_counts.items())),
        "rating_changes": changed,
        "change_kinds": dict(sorted(change_kinds.items())),
        "inventory_rows": len(inv_rows),
        "inventory_rating_changes": changed_inv,
        "changed_rows": [r for r in diff_rows if r["changed"]],
    }
    return result


def main() -> int:
    result = build()
    print("snapshot %s (json sha256 %s)" % (result["snapshot"], result["snapshot_json_sha256"]))
    print("catalog ratings:", result["derived_ratings"])
    print("rating changes:", result["rating_changes"], result["change_kinds"])
    print("inventory rows changed:", result["inventory_rating_changes"])
    for r in result["changed_rows"]:
        print("  %s %-30s %s -> %s [%s] %s" % (
            r["website_id"], r["domain"], r["upstream_rating"],
            r["derived_rating"], r["change_kind"], r["rating_reason"][:110]))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
