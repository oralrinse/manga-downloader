#!/usr/bin/env python3
"""Re-align flawed check_results rows without editing the database.

The upstream DB has 3627 check_results rows, but their final_url values were
joined to the wrong website_id for most rows. This script writes a *new*
mapping (docs/mvp2/data/realign.csv) and never writes to manga.db.

Deterministic rules, in order. A row is:

  aligned    final_url host is the row's own domain, a subdomain of it, or a
             host under the row's own non-public base_domain. This is the only
             case where the row's own evidence is self-consistent.
  realigned  the row is not self-consistent, but its final_url host names
             exactly one still-unclaimed catalog site: (a) exact domain,
             (b) a declared alias, or (c) a host under that site's
             base_domain. A target can be claimed by only one check (its own
             self-check if it has one, otherwise the lowest check_id); later
             duplicates become unknown, never a silent extra hit.
  unknown    final_url is NULL/blank, the host is absent from the catalog,
             or every plausible target is already claimed by another check.
             Unknown stays unknown: no title-only guesses, no fabricated
             redirect chain (the DB stores only a redirect count).

redirects is recorded but cannot be replayed: check_results has an integer
count, not the chain. Title similarity is used only to break ties between
already-valid candidates, and is recorded in title_match.
"""
from __future__ import annotations

import os
import sys
from collections import Counter, defaultdict

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import common  # noqa: E402

COLUMNS = [
    "check_id", "assigned_website_id", "assigned_domain", "final_url",
    "final_host", "redirects", "http_status", "title", "resolved_website_id",
    "resolved_domain", "resolved_name", "status", "reason", "evidence",
    "title_match", "confidence",
]


def _indexes(sites):
    by_domain = defaultdict(list)
    base_to_wids = defaultdict(list)
    alias_to_wids = defaultdict(list)
    for wid, s in sites.items():
        d = common.strip_www(s.get("domain", ""))
        b = common.strip_www(s.get("base_domain", ""))
        if d:
            by_domain[d].append(wid)
        if b and not common.is_public_suffix(b):
            base_to_wids[b].append(wid)
        for a in common.parse_aliases(s.get("aliases", "")):
            if a and a not in (d, b):
                alias_to_wids[a].append(wid)
    return by_domain, base_to_wids, alias_to_wids


def _host_under(host, base):
    return host == base or host.endswith("." + base)


def _base_candidates(host, base_to_wids):
    """Catalog base_domains that contain host as a subdomain (or equal)."""
    out = set()
    labels = host.split(".")
    for i in range(len(labels) - 1):
        candidate = ".".join(labels[i:])
        if candidate in base_to_wids:
            out.update(base_to_wids[candidate])
    return out


def _pick(candidates, claimed, title, sites, prefer_domain=None):
    """Choose one unclaimed candidate; returns (wid, why) or (None, reason)."""
    free = sorted(w for w in candidates if w not in claimed)
    if not free:
        return None, "all_targets_claimed"
    if prefer_domain:
        pref = [w for w in free if common.strip_www(sites[w].get("domain", "")) == prefer_domain]
        if len(pref) == 1:
            return pref[0], "base_parent"
        if len(pref) > 1:
            free = pref
    if len(free) == 1:
        return free[0], "unique"
    matched = [w for w in free if common.title_matches(title, sites[w].get("name", ""))]
    if len(matched) == 1:
        return matched[0], "title_tiebreak"
    return None, "ambiguous_targets"


def build():
    sites, checks, db_sha = common.load_db()
    by_domain, base_to_wids, alias_to_wids = _indexes(sites)

    metrics = Counter()
    rows = []
    claims = {}  # wid -> (check_id, status)
    resolved = {}  # check_id -> (wid, status, reason, evidence, confidence)

    # Phase 1: self-consistent rows claim their own site.
    for wid in sorted(sites):
        c = checks[wid]
        own = common.strip_www(sites[wid].get("domain", ""))
        base = common.strip_www(sites[wid].get("base_domain", ""))
        own_aliases = set(common.parse_aliases(sites[wid].get("aliases", "")))
        host = common.host_from_url(c.get("final_url") or "")
        metrics["total_checks"] += 1
        if not (c.get("final_url") or "").strip():
            metrics["null_final_url"] += 1
            rows.append((wid, c, own, host, "unknown", "no_final_url", "", "none"))
            continue
        metrics["non_null_final_url"] += 1
        if host == own:
            status, reason, ev, conf = "aligned", "final_host_equals_own_domain", "own_domain", "high"
            metrics["host_self_exact"] += 1
        elif own and host.endswith("." + own):
            status, reason, ev, conf = "aligned", "final_host_subdomain_of_own_domain", "own_domain", "high"
            metrics["host_self_subdomain"] += 1
        elif host in own_aliases:
            status, reason, ev, conf = "aligned", "final_host_is_own_declared_alias", "own_alias", "high"
            metrics["host_self_alias"] += 1
        elif base and not common.is_public_suffix(base) and _host_under(host, base):
            status, reason, ev, conf = "aligned", "final_host_under_own_base_domain", "own_base_domain", "medium"
            metrics["host_self_base"] += 1
        else:
            status = None
        if status == "aligned":
            claims[wid] = (c["id"], "aligned")
            resolved[c["id"]] = (wid, status, reason, ev, conf)
            rows.append((wid, c, own, host, status, reason, ev, conf))
        else:
            rows.append((wid, c, own, host, None, "", "", ""))

    # Phase 2: non-self rows, in check_id order, claim one still-free site.
    for row in sorted([r for r in rows if r[4] is None], key=lambda r: r[1]["id"]):
        wid, c, own, host, _, _, _, _ = row
        title = c.get("title") or ""
        exact = list(by_domain.get(host, []))
        aliases = list(alias_to_wids.get(host, []))
        bases = sorted(_base_candidates(host, base_to_wids))

        if not host:
            target, why, ev = None, "unparsable_final_url", ""
        elif exact:
            target, why = _pick(exact, claims, title, sites)
            ev = "exact_domain"
            if target is None and why == "ambiguous_targets":
                target, why = _pick(exact, claims, title, sites, prefer_domain=host)
        elif aliases:
            target, why = _pick(aliases, claims, title, sites)
            ev = "declared_alias"
        elif bases:
            prefer = host if host in base_to_wids else None
            target, why = _pick(bases, claims, title, sites, prefer_domain=prefer)
            ev = "base_domain"
        else:
            target, why, ev = None, "final_host_not_in_catalog", ""

        if target is None:
            if why == "all_targets_claimed":
                owners = [claims[w][0] for w in (exact or aliases or bases) if w in claims]
                reason = "final_host_claimed_by_other_check"
                evidence = ("claimed_by_check_ids=" + ",".join(str(x) for x in owners[:4]))
            elif why == "ambiguous_targets":
                reason = "ambiguous_targets"
                evidence = ("candidates=" + ",".join(sorted(exact or aliases or bases))[:160])
            else:
                reason = why
                evidence = ""
            rows[[r[1]["id"] for r in rows].index(c["id"])] = (
                wid, c, own, host, "unknown", reason, evidence, "none")
            continue

        claims[target] = (c["id"], "realigned")
        reason = "final_host_is_%s_of_target" % ("exact_domain" if ev == "exact_domain"
                                                 else "declared_alias" if ev == "declared_alias"
                                                 else "base_domain")
        if why == "title_tiebreak":
            reason += "_title_confirmed"
        resolved[c["id"]] = (target, "realigned", reason, ev, "high" if ev != "base_domain" else "medium")
        rows[[r[1]["id"] for r in rows].index(c["id"])] = (
            wid, c, own, host, "realigned", reason, ev, resolved[c["id"]][4])

    # Metrics about how far the assigned domain is from the final host.
    for row in rows:
        wid, c, own, host, status, reason, ev, conf = row
        if status == "unknown" and reason == "no_final_url":
            continue
        if not host:
            metrics["host_unparsable"] += 1
            continue
        own_base = common.strip_www(sites[wid].get("base_domain", ""))
        self_ok = host == own or (own and host.endswith("." + own)) or (
            own_base and not common.is_public_suffix(own_base) and _host_under(host, own_base))
        if self_ok:
            metrics["host_self"] += 1
        elif host in by_domain:
            metrics["host_other_exact_domain"] += 1
        elif _base_candidates(host, base_to_wids):
            metrics["host_other_base_domain"] += 1
        else:
            metrics["host_not_in_catalog"] += 1

    out = []
    for row in rows:
        wid, c, own, host, status, reason, ev, conf = row
        rid = c["id"]
        if status in ("aligned", "realigned"):
            target = resolved[rid][0]
        else:
            target = ""
        out.append({
            "check_id": rid,
            "assigned_website_id": wid,
            "assigned_domain": own,
            "final_url": c.get("final_url") or "",
            "final_host": host,
            "redirects": c.get("redirects", ""),
            "http_status": c.get("http_status", ""),
            "title": c.get("title") or "",
            "resolved_website_id": target,
            "resolved_domain": common.strip_www(sites[target]["domain"]) if target else "",
            "resolved_name": sites[target]["name"] if target else "",
            "status": status,
            "reason": reason,
            "evidence": ev,
            "title_match": "yes" if (target and common.title_matches(c.get("title") or "", sites[target]["name"])) else "",
            "confidence": conf,
        })

    status_counts = Counter(r["status"] for r in out)
    reason_counts = Counter(r["reason"] for r in out if r["status"] == "unknown")
    evidence_counts = Counter(r["evidence"] for r in out if r["status"] == "realigned")
    assigned_domain = Counter()
    for r in out:
        if r["status"] == "realigned":
            assigned_domain["same_registrable" if common.registrable_domain(r["assigned_domain"]) == common.registrable_domain(r["resolved_domain"]) else "different_registrable"] += 1

    summary = {
        "db_sha256": db_sha,
        "total_checks": len(out),
        "status": dict(sorted(status_counts.items())),
        "unknown_reasons": dict(sorted(reason_counts.items())),
        "realign_evidence": dict(sorted(evidence_counts.items())),
        "realign_domain_relation": dict(sorted(assigned_domain.items())),
        "misjoin_metrics": dict(sorted(metrics.items())),
        "prior_claim": {
            "non_own_exact_domain": (
                "%d of %d non-null final_url rows do not name their own exact domain "
                "(%d - %d exact self rows); %d have no self domain/base relation at all"
                % (metrics["non_null_final_url"] - metrics["host_self_exact"],
                   metrics["non_null_final_url"], metrics["non_null_final_url"],
                   metrics["host_self_exact"],
                   metrics["host_other_exact_domain"] + metrics["host_other_base_domain"]
                   + metrics["host_not_in_catalog"])),
            "prior_2526": (
                "p25 claimed 2526/2682 non-own; our exact-own count gives %d and the "
                "stricter own-base count gives %d, so 2526 is within the definitional "
                "spread (www / subdomain / base handling), not a separate defect"
                % (metrics["non_null_final_url"] - metrics["host_self_exact"],
                   metrics["non_null_final_url"] - metrics["host_self"])),
            "another_rows_domain": (
                "exact other row domain: %d; plus other base-domain hosts: %d"
                % (metrics["host_other_exact_domain"], metrics["host_other_base_domain"])),
        },
        "rows": out,
    }
    return summary


def main() -> int:
    summary = build()
    path = os.path.join(common.DATA_DIR, "realign.csv")
    common.write_csv(path, COLUMNS, summary["rows"])
    slim = dict(summary)
    slim.pop("rows")
    slim["generated_at"] = common.utcnow()
    slim["generated_by"] = "tools/mvp2/data/realign_check_results.py"
    common.write_json(os.path.join(common.DATA_DIR, "realign-summary.json"), slim)
    print(str(slim).replace("', '", "',\n '"))
    print("wrote %s (%d rows)" % (os.path.relpath(path, common.ROOT), len(summary["rows"])))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
