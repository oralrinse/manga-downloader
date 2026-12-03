#!/usr/bin/env python3
"""Build one domain-identity table and the canonical source grouping.

The identity model answers four questions in one place:

  domain -> site_id (M + 8 hex) -> mirror group -> canonical domain -> rating

Rules (all deterministic, all documented in docs/mvp2/data/report.md):

1. Universe. Every domain that appears in any of these inputs is a member:
   docs/p25/ledger/alias-groups.csv (canonical + members), the Domains lists
   of *multi-domain* adapters in grabber/registry.go, site-inventory.csv
   primary + alt domains, site-test-matrix.csv domains, catalog site domains
   and base domains. Generic adapters (plain-html-browser) never merge.
2. Edges. Alias groups are edges. Each multi-domain adapter's Domains list is
   a clique of edges. Extra evidence: cnbzmg.com / bzmgcn.com are accepted by
   Baozimh.Test() and cnbzmg.com was measured to serve the same CBZ bytes as
   twmanga.com, so they join the baozimh family.
3. Group label (mirror_group). If all non-placeholder members share one
   registrable domain, use it. Otherwise use the adapter's first registry
   domain. Otherwise fall back to the alias-group canonical. This repairs the
   p25 alias group whose canonical is the bare suffix org.es.
4. canonical_domain is *display*: the member with the best matrix evidence
   (LIVE > HISTORICAL > BLOCKED > UNREACHABLE > ALIAS), preferring a catalog
   site and the adapter's registry order on ties. It never changes membership.
5. content_rating is ADULT-dominant over the whole group:
   override CSV > upstream nsfw=true > ADULT hostname token > upstream
   nsfw=false > UNKNOWN. The matrix content_rating is NOT used as evidence
   because it was copied from the inventory (circular).
6. Counting: one group is one source. Three placeholder groups (bare public
   suffixes blogspot.com / my.id / wixsite.com) are not sources; their blog
   members are separate groups. A different CBZ hash never splits a group.
"""
from __future__ import annotations

import hashlib
import json
import os
import sys
from collections import Counter, defaultdict

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import common  # noqa: E402

IDENTITY_COLUMNS = [
    "domain", "site_id", "mirror_group", "canonical_domain", "adapter",
    "aliases", "evidence", "inventory_site_ids", "website_ids",
    "in_catalog", "in_inventory", "in_matrix", "is_placeholder",
    "inventory_collapsed", "content_rating", "rating_source", "rating_reason",
    "access_status", "status_source", "matrix_status", "l8", "cbz_sha256",
]

EXTRA_MIRRORS = {
    # Baozimh.Test() also accepts these; cnbzmg.com measured byte-identical
    # CBZ with twmanga.com (matrix ccf7bd0c...), see report.md.
    "baozimh": ["cnbzmg.com", "bzmgcn.com"],
}


class UnionFind:
    def __init__(self):
        self.parent = {}

    def add(self, x):
        self.parent.setdefault(x, x)

    def find(self, x):
        self.add(x)
        root = x
        while self.parent[root] != root:
            root = self.parent[root]
        while self.parent[x] != root:
            self.parent[x], x = root, self.parent[x]
        return root

    def union(self, a, b):
        ra, rb = self.find(a), self.find(b)
        if ra != rb:
            # Deterministic: the lexicographically smaller root wins.
            if rb < ra:
                ra, rb = rb, ra
            self.parent[rb] = ra


def _load_inputs():
    catalog, cat_raw, cat_sha = common.load_catalog()
    inventory, inv_raw, inv_sha = common.load_inventory()
    matrix, mx_raw, mx_sha, mx_mtime = common.load_matrix()
    aliases, al_raw, al_sha = common.load_alias_groups()
    overrides, ov_raw, ov_sha = common.load_overrides()
    families, reg_raw, reg_sha = common.parse_registry_families()
    sites, checks, db_sha = common.load_db()
    return {
        "catalog": catalog, "catalog_raw": cat_raw, "catalog_sha": cat_sha,
        "inventory": inventory, "inventory_raw": inv_raw, "inventory_sha": inv_sha,
        "matrix": matrix, "matrix_raw": mx_raw, "matrix_sha": mx_sha,
        "matrix_mtime": mx_mtime,
        "aliases": aliases, "alias_raw": al_raw, "alias_sha": al_sha,
        "overrides": overrides, "override_raw": ov_raw, "override_sha": ov_sha,
        "families": families, "registry_raw": reg_raw, "registry_sha": reg_sha,
        "sites": sites, "checks": checks, "db_sha": db_sha,
    }


def _index_inputs(inp):
    catalog = inp["catalog"]
    cat_by_domain = {}
    cat_by_base = defaultdict(list)
    for s in catalog["sites"]:
        d = common.strip_www(s.get("domain", ""))
        if d:
            cat_by_domain[d] = s
        b = common.strip_www(s.get("base_domain", ""))
        if b:
            cat_by_base[b].append(s)

    inv_by_domain = defaultdict(list)
    for r in inp["inventory"]:
        for d in [common.strip_www(r["primary_domain"])] + common.split_domains(r.get("alt_domains", "")):
            if d:
                inv_by_domain[d].append(r)

    matrix_by_domain = defaultdict(list)
    for r in inp["matrix"]:
        d = common.strip_www(r["domain"])
        matrix_by_domain[d].append(r)

    alias_by_domain = defaultdict(list)
    for g in inp["aliases"]:
        members = [common.strip_www(g["canonical_domain"])] + common.split_domains(g["member_domains"])
        for d in members:
            if d:
                alias_by_domain[d].append(g)

    def_domains = defaultdict(list)
    for f in inp["families"]:
        for d in f["domains"]:
            def_domains[d].append(f)
    for fam_id, extra in EXTRA_MIRRORS.items():
        fam = next((f for f in inp["families"] if f["id"] == fam_id), None)
        if not fam:
            common.fail("registry no longer has adapter %s" % fam_id)
        for d in extra:
            def_domains[d].append(fam)
            if d not in fam["domains"]:
                fam["domains"].append(d)

    return cat_by_domain, cat_by_base, inv_by_domain, matrix_by_domain, alias_by_domain, def_domains


def _eligible_families(families, inventory):
    """Multi-domain, non-generic adapters whose inventory rows share a name."""
    eligible, skipped = [], []
    for f in families:
        if len(f["domains"]) <= 1:
            continue
        if f["id"] == "plain-html-browser":
            skipped.append((f["id"], "generic matcher; merging would be wrong"))
            continue
        rows = [
            r for r in inventory
            if set([common.strip_www(r["primary_domain"])]
                   + common.split_domains(r.get("alt_domains", ""))) & set(f["domains"])
        ]
        names = {common.norm_name(r["name"]) for r in rows}
        if len(names) > 1:
            skipped.append((f["id"], "inventory names differ: %s" % sorted(names)))
            continue
        eligible.append(f)
    return eligible, skipped


def _pick_root(members, adapter_domains, alias_canonical):
    real = [d for d in members if not common.is_public_suffix(d)]
    if not real:
        return sorted(members)[0]
    registrables = {common.registrable_domain(d) for d in real}
    if len(registrables) == 1:
        root = next(iter(registrables))
    elif adapter_domains:
        root = common.registrable_domain(adapter_domains[0])
    elif alias_canonical and not common.is_public_suffix(alias_canonical):
        root = common.registrable_domain(alias_canonical)
    else:
        root = sorted(registrables)[0]
    if common.is_public_suffix(root) or not root:
        root = common.registrable_domain(sorted(real)[0])
    return root


def build():
    inp = _load_inputs()
    (cat_by_domain, cat_by_base, inv_by_domain, matrix_by_domain,
     alias_by_domain, def_domains) = _index_inputs(inp)

    eligible, skipped_families = _eligible_families(inp["families"], inp["inventory"])
    eligible_by_id = {f["id"]: f for f in eligible}

    universe = set()
    universe |= set(cat_by_domain)
    for b, rows in cat_by_base.items():
        if not common.is_public_suffix(b):
            universe.add(b)
    universe |= set(inv_by_domain)
    universe |= set(matrix_by_domain)
    universe |= set(alias_by_domain)
    for f in eligible:
        universe |= set(f["domains"])
    for d in EXTRA_MIRRORS.get("baozimh", []):
        universe.add(d)
    # A bare public suffix is a group label from p25, not a site. Keep the
    # free-host placeholders because the inventory itself uses them as rows;
    # drop the rest (com.tr, com.ua, org.es, ...) so they do not become sites.
    FREE_HOST_PLACEHOLDERS = {"blogspot.com", "my.id", "wixsite.com"}
    universe = {
        d for d in universe
        if d and (not common.is_public_suffix(d) or d in FREE_HOST_PLACEHOLDERS)
    }

    uf = UnionFind()
    for d in universe:
        uf.add(d)

    split_alias_groups = []
    # Alias groups: connect canonical to every member, except when the
    # canonical is a bare public suffix and the members span several
    # registrable domains. Those p25 groups are artefacts of a bad
    # base_domain (com.tr / com.ua); unioning through them would fold many
    # unrelated sites into one source.
    for g in inp["aliases"]:
        canonical = common.strip_www(g["canonical_domain"])
        members = [canonical] + common.split_domains(g["member_domains"])
        members = [m for m in members if m]
        real_regs = {
            common.registrable_domain(m) for m in members
            if not common.is_public_suffix(m)
        }
        if common.is_public_suffix(canonical) and len(real_regs) > 1:
            split_alias_groups.append({
                "group_id": g["group_id"],
                "canonical": canonical,
                "members": len(members),
                "registrable": len(real_regs),
            })
            continue
        for m in members[1:]:
            uf.union(members[0], m)

    # Adapter families: clique over registry domains (already includes extras).
    for f in eligible:
        ds = [d for d in f["domains"] if d]
        for d in ds[1:]:
            uf.union(ds[0], d)

    # Components, then repair roots and merge components that resolve to the
    # same root (e.g. the org.es alias group and a seinagi member elsewhere).
    comps = defaultdict(list)
    for d in sorted(universe):
        comps[uf.find(d)].append(d)

    def component_adapter(comp):
        ids = set()
        for d in comp:
            for f in def_domains.get(d, []):
                if f["id"] in eligible_by_id:
                    ids.add(f["id"])
        return sorted(ids)

    def component_canonical_alias(comp):
        cans = []
        for d in comp:
            for g in alias_by_domain.get(d, []):
                cans.append(common.strip_www(g["canonical_domain"]))
        return sorted(set(cans))[0] if cans else ""

    root_members = defaultdict(list)
    comp_adapter = {}
    root_comp_count = defaultdict(int)
    for comp in comps.values():
        adapter_ids = component_adapter(comp)
        adapter = eligible_by_id[adapter_ids[0]] if len(adapter_ids) == 1 else None
        if len(adapter_ids) > 1:
            # Should not happen for the current registry; keep both labels and
            # let the report surface it rather than silently merging evidence.
            adapter = None
        adapter_domains = adapter["domains"] if adapter else []
        root = _pick_root(comp, adapter_domains, component_canonical_alias(comp))
        root_members[root].extend(comp)
        root_comp_count[root] += 1
        comp_adapter.setdefault(root, set()).update(adapter_ids)
    merged_roots = {r: c for r, c in root_comp_count.items() if c > 1}

    # Site ids are content-derived from the mirror root (M + 8 hex), so adding
    # a domain elsewhere never renumbers unrelated sites. They are stable for
    # a given root string, not merely for a given input snapshot.
    roots = sorted(root_members)
    site_of_root = {
        r: "M" + hashlib.sha256(r.encode("utf-8")).hexdigest()[:8].upper()
        for r in roots
    }
    if len(set(site_of_root.values())) != len(site_of_root):
        common.fail("site_id hash collision in identity table")
    root_of_domain = {}
    for r, members in root_members.items():
        for d in members:
            root_of_domain[d] = r

    # Aggregates.
    def cat_sites_for(members):
        return [cat_by_domain[d] for d in members if d in cat_by_domain]

    def matrix_rows_for(members):
        rows = []
        for d in members:
            rows.extend(matrix_by_domain.get(d, []))
        return rows

    def inv_rows_for(members):
        rows = []
        for d in members:
            rows.extend(inv_by_domain.get(d, []))
        return rows

    def rating_for(members, override_domains):
        cat = cat_sites_for(members)
        adult = [s for s in cat if s.get("nsfw")]
        general = [s for s in cat if not s.get("nsfw")]
        override = None
        for d in sorted(override_domains):
            if d in inp["overrides"]:
                override = (d, inp["overrides"][d])
                break
        if override:
            d, rule = override
            return (
                rule["content_rating"],
                "override",
                "content-overrides.csv overrides %s to %s (%s)"
                % (d, rule["content_rating"], rule.get("note") or rule.get("evidence") or ""),
            )
        if adult:
            names = ", ".join(s["domain"] for s in adult[:4])
            if len(adult) > 4:
                names += ", ... (%d total)" % len(adult)
            return (
                "ADULT", "upstream-nsfw",
                "upstream nsfw=true on member site(s): " + names,
            )
        host_tokens = []
        for d in members:
            tok, first = common.adult_hostname_token(d)
            if tok:
                host_tokens.append("%s (%s)" % (d, tok))
        if host_tokens:
            return (
                "ADULT", "hostname",
                "ADULT hostname token on " + ", ".join(host_tokens[:4]),
            )
        if general:
            return (
                "GENERAL", "upstream-nsfw",
                "upstream nsfw=false on %d catalog site(s)" % len(general),
            )
        return (
            "UNKNOWN", "none",
            "no upstream nsfw label, no ADULT hostname token, no override",
        )

    def access_for(members, mx_rows):
        buckets = {common.matrix_bucket(r.get("status", "")) for r in mx_rows}
        if "LIVE" in buckets or "HISTORICAL" in buckets:
            return "PUBLIC", "site-test-matrix.csv"
        if "BLOCKED" in buckets:
            return "WAF_BLOCKED", "site-test-matrix.csv"
        if "UNREACHABLE" in buckets:
            return "UNKNOWN", "site-test-matrix.csv"
        inv = inv_rows_for(members)
        priority = ["PUBLIC", "LOGIN_REQUIRED", "CAPTCHA", "WAF_BLOCKED", "DEAD", "UNKNOWN"]
        seen = {r.get("access_status", "") for r in inv}
        for p in priority:
            if p in seen:
                return p, "site-inventory.csv"
        # Last resort: the archived check status of any catalog member.
        best = "UNKNOWN"
        for s in cat_sites_for(members):
            a = common.ACCESS_BY_CHECK.get((s.get("status") or "").lower(), "UNKNOWN")
            if priority.index(a) < priority.index(best):
                best = a
        return best, "manga.db check_results"

    def canonical_for(members, adapter):
        def key(d):
            rows = matrix_by_domain.get(d, [])
            rank = max([common.matrix_rank(r.get("status", "")) for r in rows] or [0])
            cat = 1 if d in cat_by_domain else 0
            inv_public = 0
            for r in inv_by_domain.get(d, []):
                if r.get("access_status") == "PUBLIC":
                    inv_public = 1
            try:
                reg_order = adapter["domains"].index(d) if adapter else 999
            except ValueError:
                reg_order = 998
            return (-rank, -cat, -inv_public, reg_order, len(d.split(".")), d)

        candidates = [d for d in members if not common.is_public_suffix(d)]
        if not candidates:
            return sorted(members)[0]
        return sorted(candidates, key=key)[0]

    groups = {}
    domain_rows = []
    inventory_groups = defaultdict(set)
    inventory_collapsed = set()

    for root in roots:
        members = sorted(set(root_members[root]))
        sid = site_of_root[root]
        placeholder = len(members) == 1 and common.is_public_suffix(members[0])
        adapter_ids = sorted(comp_adapter.get(root, set()))
        adapter = eligible_by_id[adapter_ids[0]] if len(adapter_ids) == 1 else None
        canonical = canonical_for(members, adapter)
        override_domains = [d for d in members if d in inp["overrides"]]
        rating, source, reason = rating_for(members, override_domains)
        mx_rows = matrix_rows_for(members)
        access, status_source = access_for(members, mx_rows)
        buckets = Counter(common.matrix_bucket(r.get("status", "")) for r in mx_rows)
        buckets.pop("", None)
        mx_bucket = ""
        for b in ("LIVE", "HISTORICAL", "BLOCKED", "UNREACHABLE", "ALIAS"):
            if buckets.get(b):
                mx_bucket = b
                break
        l8 = "yes" if any((r.get("l8", "").strip().lower() == "yes") for r in mx_rows) else ""
        hashes = sorted({r.get("cbz_sha256", "").strip() for r in mx_rows if r.get("cbz_sha256", "").strip()})
        cat_sites = cat_sites_for(members)
        cat_ids = sorted({s["id"] for s in cat_sites})

        # Inventory rows -> groups (exact domain first, then registrable).
        groups[sid] = {
            "site_id": sid,
            "mirror_group": root,
            "canonical_domain": canonical,
            "members": members,
            "adapter": adapter["id"] if adapter else "",
            "adapter_name": adapter["name"] if adapter else "",
            "adapter_ids": adapter_ids,
            "is_placeholder": placeholder,
            "content_rating": rating,
            "rating_source": source,
            "rating_reason": reason,
            "override_domains": override_domains,
            "access_status": access,
            "status_source": status_source,
            "matrix_status": mx_bucket,
            "matrix_rows": len(mx_rows),
            "matrix_statuses": dict(Counter(r.get("status", "") for r in mx_rows)),
            "matrix_domains": [r["domain"] for r in mx_rows],
            "l8": l8,
            "cbz_sha256": hashes,
            "website_ids": cat_ids,
            "inventory_site_ids": set(),
            "inventory_collapsed": False,
            "in_catalog": bool(cat_ids),
            "in_matrix": bool(mx_rows),
        }

    # Map inventory rows to identity groups. A row whose primary is a free-host
    # base legitimately maps to many groups; that is recorded, not hidden.
    for r in inp["inventory"]:
        cand = [common.strip_www(r["primary_domain"])] + common.split_domains(r.get("alt_domains", ""))
        hits = set()
        for d in cand:
            if not d:
                continue
            if d in root_of_domain:
                hits.add(root_of_domain[d])
                continue
            reg = common.registrable_domain(d)
            if reg in root_of_domain:
                hits.add(root_of_domain[reg])
        if not hits:
            # Keep the row visible as unmapped rather than dropping it.
            inventory_groups[r["site_id"]] = set()
            continue
        inventory_groups[r["site_id"]] = {site_of_root[x] for x in hits}
        for x in hits:
            groups[site_of_root[x]]["inventory_site_ids"].add(r["site_id"])
        if len(hits) > 1:
            inventory_collapsed.add(r["site_id"])
            for x in hits:
                groups[site_of_root[x]]["inventory_collapsed"] = True

    # Per-domain rows (the CSV). Each row repeats its group's derived facts so
    # downstream consumers need only the CSV.
    for root in roots:
        sid = site_of_root[root]
        g = groups[sid]
        for d in g["members"]:
            alias_ids = sorted({x["group_id"] for x in alias_by_domain.get(d, [])})
            fam_ids = sorted({x["id"] for x in def_domains.get(d, []) if x["id"] in eligible_by_id})
            cat = cat_by_domain.get(d)
            inv_ids = sorted({r["site_id"] for r in inv_by_domain.get(d, [])})
            mx = matrix_by_domain.get(d, [])
            ev = []
            if alias_ids:
                ev.append("p25/alias-groups.csv:" + "+".join(alias_ids))
            if fam_ids:
                ev.append("grabber/registry.go:" + "+".join(fam_ids))
            if cat:
                ev.append("catalog-v1.json.gz:" + cat["id"])
            if inv_ids:
                ev.append("site-inventory.csv:" + "+".join(inv_ids))
            if mx:
                ev.append("site-test-matrix.csv:" + d)
            if d in EXTRA_MIRRORS.get("baozimh", []):
                ev.append("measured:cnbzmg-byte-identical")
            domain_rows.append({
                "domain": d,
                "site_id": sid,
                "mirror_group": g["mirror_group"],
                "canonical_domain": g["canonical_domain"],
                "adapter": g["adapter"],
                "aliases": ";".join(x for x in g["members"] if x != d),
                "evidence": ";".join(ev),
                "inventory_site_ids": ";".join(inv_ids),
                "website_ids": cat["id"] if cat else "",
                "in_catalog": "yes" if cat else "",
                "in_inventory": "yes" if inv_ids else "",
                "in_matrix": "yes" if mx else "",
                "is_placeholder": "yes" if g["is_placeholder"] else "",
                "inventory_collapsed": "yes" if g["inventory_collapsed"] else "",
                "content_rating": g["content_rating"],
                "rating_source": g["rating_source"],
                "rating_reason": g["rating_reason"],
                "access_status": g["access_status"],
                "status_source": g["status_source"],
                "matrix_status": g["matrix_status"],
                "l8": g["l8"],
                "cbz_sha256": ";".join(g["cbz_sha256"]),
            })

    domain_rows.sort(key=lambda r: (r["mirror_group"], r["domain"]))

    model = {
        "inputs": {
            "catalog": {"path": os.path.relpath(common.CATALOG_PATH, common.ROOT),
                        "sha256": inp["catalog_sha"]},
            "inventory": {"path": os.path.relpath(common.INVENTORY_PATH, common.ROOT),
                          "sha256": inp["inventory_sha"]},
            "matrix": {"path": os.path.relpath(common.MATRIX_PATH, common.ROOT),
                       "sha256": inp["matrix_sha"],
                       "mtime": common.datetime.fromtimestamp(
                           inp["matrix_mtime"], common.timezone.utc).isoformat()},
            "alias_groups": {"path": os.path.relpath(common.ALIAS_PATH, common.ROOT),
                             "sha256": inp["alias_sha"]},
            "registry": {"path": os.path.relpath(common.REGISTRY_PATH, common.ROOT),
                         "sha256": inp["registry_sha"]},
            "overrides": {"path": os.path.relpath(common.OVERRIDES_PATH, common.ROOT),
                          "sha256": inp["override_sha"]},
            "db": {"path": common.DB_PATH, "sha256": inp["db_sha"]},
        },
        "universe_domains": len(universe),
        "groups": groups,
        "domain_rows": domain_rows,
        "inventory_groups": {k: sorted(v) for k, v in inventory_groups.items()},
        "inventory_collapsed": sorted(inventory_collapsed),
        "skipped_families": skipped_families,
        "merged_roots": merged_roots,
        "split_alias_groups": split_alias_groups,
        "roots": roots,
        "site_of_root": site_of_root,
        "root_of_domain": root_of_domain,
        "catalog_by_domain": cat_by_domain,
        "matrix_by_domain": matrix_by_domain,
        "inv_by_domain": inv_by_domain,
        "inputs_raw": inp,
    }

    # Invariants that must hold or the run is broken.
    if len(domain_rows) != len(universe):
        common.fail("identity has %d rows for %d universe domains"
                    % (len(domain_rows), len(universe)))
    if sum(1 for g in groups.values() if g["is_placeholder"]) != 3:
        common.fail("expected exactly 3 placeholder groups")
    for g in groups.values():
        if g["content_rating"] not in ("GENERAL", "ADULT", "UNKNOWN"):
            common.fail("bad rating %r on %s" % (g["content_rating"], g["site_id"]))
        if not g["is_placeholder"] and not g["mirror_group"]:
            common.fail("empty mirror group on %s" % g["site_id"])
    if not any(g["content_rating"] == "ADULT" for g in groups.values() if not g["is_placeholder"]):
        common.fail("identity produced no ADULT group")
    return model


def write_csv(model, path=None):
    path = path or os.path.join(common.DATA_DIR, "site-identity.csv")
    common.write_csv(path, IDENTITY_COLUMNS, model["domain_rows"])
    return path


def summary(model):
    groups = [g for g in model["groups"].values() if not g["is_placeholder"]]
    return {
        "universe_domains": model["universe_domains"],
        "identity_groups": len(model["groups"]),
        "placeholder_groups": len(model["groups"]) - len(groups),
        "total_sites": len(groups),
        "ratings": dict(sorted(Counter(g["content_rating"] for g in groups).items())),
        "with_matrix": sum(1 for g in groups if g["in_matrix"]),
        "inventory_rows_mapped": sum(1 for v in model["inventory_groups"].values() if v),
        "inventory_rows_unmapped": sum(1 for v in model["inventory_groups"].values() if not v),
        "inventory_collapsed_rows": len(model["inventory_collapsed"]),
        "skipped_families": model["skipped_families"],
    }


def main() -> int:
    model = build()
    path = write_csv(model)
    print(json.dumps(summary(model), ensure_ascii=False, indent=2))
    print("wrote %s (%d rows)" % (os.path.relpath(path, common.ROOT), len(model["domain_rows"])))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
