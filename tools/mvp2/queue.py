#!/usr/bin/env python3
"""Build the deduplicated MVP-2 remaining-candidate queue.

Inputs (all read-only):
  docs/site-integration/inventory/site-inventory.csv   per-domain state
  docs/site-integration/inventory/site-test-matrix.csv current evidence
  docs/mvp/download-evidence.jsonl                     MVP round evidence
  docs/p24/frontier-pending.csv                        P24 pending frontier
  docs/p25/ledger/resource-ledger.csv                  rule provenance
  docs/p25/ledger/alias-groups.csv                     alias grouping

Output:
  docs/mvp2/queue.csv      one row per content site (registrable domain)
  docs/mvp2/queue-notes.md counts and rules

The queue does not decide what is *valuable*; it decides what is still
*unprocessed*. A site already carrying LIVE/L8 evidence in the matrix or in the
MVP evidence set is closed, never re-queued.
"""

import csv
import json
import os
import sys
from collections import Counter, defaultdict

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))

# Multi-label public suffixes seen in this catalogue. Anything else falls back
# to the last two labels, which is right for the overwhelming majority.
SUFFIXES = {
    "co.uk", "org.uk", "me.uk", "ac.uk",
    "com.tr", "net.tr", "org.tr", "gen.tr",
    "com.ua", "org.ua", "net.ua", "in.ua", "kiev.ua",
    "co.id", "my.id", "web.id", "or.id", "ac.id", "biz.id",
    "co.jp", "or.jp", "ne.jp", "com.br", "com.ar", "com.mx", "com.co",
    "com.au", "net.au", "org.au", "co.nz", "co.za", "com.cn", "com.tw",
    "com.hk", "com.sg", "com.my", "com.ph", "com.vn", "co.th", "co.kr",
    "org.es", "com.es", "gob.es", "com.pl", "com.ru", "com.pe", "com.ve",
    "com.ec", "com.uy", "com.py", "com.bo", "com.do", "com.gt", "com.sv",
    "com.hn", "com.ni", "com.pa", "com.cy", "com.mt", "com.gr", "com.pt",
    "com.it", "com.fr", "com.de", "com.nl", "com.se", "com.no", "com.dk",
    "com.fi", "com.ie", "com.is", "com.hu", "com.ro", "com.bg", "com.hr",
    "com.rs", "com.ba", "com.mk", "com.al", "com.ge", "com.az", "com.kz",
    "com.by", "com.uz", "co.il", "org.il", "ac.il", "com.sa", "com.eg",
    "com.ma", "com.dz", "com.tn", "co.ke", "com.ng", "co.tz", "co.ug",
    "com.gh", "co.zw", "com.pk", "com.bd", "com.np", "com.lk", "com.mm",
}


def registrable(host):
    host = (host or "").strip().lower().strip(".")
    if not host:
        return ""
    if host.startswith("www."):
        host = host[4:]
    parts = host.split(".")
    if len(parts) <= 2:
        return host
    last2 = ".".join(parts[-2:])
    if last2 in SUFFIXES and len(parts) >= 3:
        return ".".join(parts[-3:])
    return last2


def norm_host(value):
    """Extract a bare host from a URL or host field."""
    value = (value or "").strip()
    if not value:
        return ""
    if "://" in value:
        value = value.split("://", 1)[1]
    value = value.split("/", 1)[0]
    value = value.split("?", 1)[0].split("#", 1)[0]
    if "@" in value:
        value = value.rsplit("@", 1)[1]
    if ":" in value:
        value = value.split(":", 1)[0]
    return value.lower().strip(".")


def read_csv(path):
    if not os.path.exists(path):
        return []
    with open(path, newline="", encoding="utf-8-sig") as fh:
        return list(csv.DictReader(fh))


def read_jsonl(path):
    rows = []
    if not os.path.exists(path):
        return rows
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                rows.append(json.loads(line))
            except json.JSONDecodeError:
                continue
    return rows


def split_list(value):
    out = []
    for chunk in (value or "").replace(";", ",").split(","):
        chunk = norm_host(chunk)
        if chunk:
            out.append(chunk)
    return out


def main():
    inv = read_csv(os.path.join(ROOT, "docs/site-integration/inventory/site-inventory.csv"))
    matrix = read_csv(os.path.join(ROOT, "docs/site-integration/inventory/site-test-matrix.csv"))
    mvp = read_jsonl(os.path.join(ROOT, "docs/mvp/download-evidence.jsonl"))
    p24 = read_csv(os.path.join(ROOT, "docs/p24/frontier-pending.csv"))
    ledger = read_csv(os.path.join(ROOT, "docs/p25/ledger/resource-ledger.csv"))

    # matrix keyed by registrable domain (matrix rows can be subdomains)
    mtx = {}
    mtx_rows = defaultdict(list)
    for row in matrix:
        key = registrable(norm_host(row.get("domain", "")))
        if not key:
            continue
        mtx_rows[key].append(row)
        # prefer the strongest status when a site has several matrix rows
        prev = mtx.get(key)
        rank = {"LIVE_DOWNLOAD_VERIFIED": 5, "LIVE_HISTORICAL_2026-11-29": 3,
                "BLOCKED": 2, "UNREACHABLE": 1, "ALIAS": 0, "PARTIAL": 4}
        if prev is None or rank.get(row.get("status", ""), 0) > rank.get(prev.get("status", ""), 0):
            mtx[key] = row

    mvp_ev = {}
    for row in mvp:
        key = registrable(norm_host(row.get("domain", "")))
        if key:
            mvp_ev[key] = row

    p24_keys = {}
    for row in p24:
        key = registrable(norm_host(row.get("primary_domain", "")))
        if key:
            p24_keys[key] = row

    led = {}
    for row in ledger:
        key = registrable(norm_host(row.get("canonical_domain", "")))
        if key and key not in led:
            led[key] = row

    # group inventory by registrable domain, resolving alt_domains
    groups = defaultdict(list)
    alias_owner = {}
    for row in inv:
        primary = norm_host(row.get("primary_domain", ""))
        key = registrable(primary)
        if not key:
            continue
        groups[key].append(row)
        for alt in split_list(row.get("alt_domains", "")):
            alias_owner.setdefault(registrable(alt), key)

    out = []
    for key, rows in sorted(groups.items()):
        # pick the row that is most usable: ok status first, then most profiles
        def score(r):
            return (1 if r.get("check_status") == "ok" else 0,
                    1 if r.get("excluded_reason") == "" else 0,
                    len(split_list(r.get("profile_ids", ""))))
        row = max(rows, key=score)
        primary = norm_host(row.get("primary_domain", ""))
        alts = sorted({a for r in rows for a in split_list(r.get("alt_domains", ""))})
        m = mtx.get(key)
        mv = mvp_ev.get(key)
        lg = led.get(key, {})

        if m and m.get("status") == "LIVE_DOWNLOAD_VERIFIED":
            state = "CLOSED_LIVE"
        elif mv:
            state = "CLOSED_MVP_PENDING_MERGE"
        elif m and m.get("status") == "LIVE_HISTORICAL_2026-11-29":
            state = "HISTORICAL"
        elif m and m.get("status") == "ALIAS":
            state = "CLOSED_ALIAS"
        elif m and m.get("status") == "BLOCKED":
            state = "CLOSED_BLOCKED"
        elif m and m.get("status") == "UNREACHABLE":
            state = "CLOSED_UNREACHABLE"
        elif row.get("excluded_reason") == "broken":
            state = "BROKEN"
        elif row.get("excluded_reason") == "dead":
            state = "DEAD"
        elif row.get("check_status") == "ok":
            state = "QUEUED_ELIGIBLE"
        else:
            state = "NOT_REACHABLE"

        family = row.get("family", "")
        profiles = split_list(row.get("profile_ids", ""))
        # priority tier: cheap routes first, but a known profile family beats a
        # blind probe only when the profile is actually installed in the bundle.
        if state != "QUEUED_ELIGIBLE":
            tier = "-"
        elif family.startswith("profile-") and profiles:
            tier = "C1_FAMILY_PROFILE"
        elif family.startswith("profile-"):
            tier = "C1_FAMILY_NO_PROFILE"
        elif row.get("current_adapter"):
            tier = "C0_ADAPTER"
        elif profiles:
            tier = "C1_PROFILE_DISABLED"
        elif lg.get("rule_files_count", "0") not in ("", "0"):
            tier = "C2_RULES"
        else:
            tier = "C3_PROBE"

        out.append({
            "domain": key,
            "primary_host": primary,
            "alt_domains": ";".join(alts),
            "state": state,
            "tier": tier,
            "inventory_rows": len(rows),
            "category": row.get("category", ""),
            "family": family,
            "current_adapter": row.get("current_adapter", ""),
            "profile_ids": ";".join(profiles),
            "profile_count": len(profiles),
            "rule_files": row.get("rule_files", ""),
            "check_status": row.get("check_status", ""),
            "http_status": row.get("http_status", ""),
            "final_url": row.get("final_url", ""),
            "content_rating": row.get("content_rating", ""),
            "rating_source": row.get("rating_source", ""),
            "nsfw": row.get("nsfw", ""),
            "source_repos": row.get("source_repos", ""),
            "matrix_status": (m or {}).get("status", ""),
            "matrix_adapter": (m or {}).get("adapter", ""),
            "mvp_status": (mv or {}).get("status", ""),
            "p24_pending": "yes" if key in p24_keys else "",
            "ledger_adapter": lg.get("adapter_family", ""),
            "ledger_probe": lg.get("probe_status", ""),
            "excluded_reason": row.get("excluded_reason", ""),
            "notes": row.get("notes", ""),
        })

    os.makedirs(os.path.join(ROOT, "docs/mvp2"), exist_ok=True)
    fields = list(out[0].keys())
    path = os.path.join(ROOT, "docs/mvp2/queue.csv")
    with open(path, "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=fields)
        w.writeheader()
        for row in out:
            w.writerow(row)

    states = Counter(r["state"] for r in out)
    tiers = Counter(r["tier"] for r in out if r["state"] == "QUEUED_ELIGIBLE")
    ratings = Counter(r["content_rating"] for r in out if r["state"] == "QUEUED_ELIGIBLE")
    cats = Counter(r["category"] for r in out if r["state"] == "QUEUED_ELIGIBLE")
    langs_free = sum(1 for r in out if r["state"] == "QUEUED_ELIGIBLE")

    lines = ["# MVP-2 candidate queue", "",
             f"rows: {len(out)} content sites (registrable domain, alias-folded)", ""]
    lines.append("## state")
    for k, v in states.most_common():
        lines.append(f"- {k}: {v}")
    lines.append("")
    lines.append("## queued-eligible tiers")
    for k, v in tiers.most_common():
        lines.append(f"- {k}: {v}")
    lines.append("")
    lines.append(f"## queued-eligible content rating: {dict(ratings)}")
    lines.append(f"## queued-eligible category: {dict(cats)}")
    lines.append("")
    lines.append("## rules")
    lines.append("- A site with matrix LIVE_DOWNLOAD_VERIFIED or MVP evidence is CLOSED and never re-queued here.")
    lines.append("- Alias domains fold onto the registrable domain of the row that owns them; one content source counts once.")
    lines.append("- `dead`/`broken` in the inventory are technical states, not content states; a `dead` site is only re-opened by new evidence, not by this queue.")
    lines.append("- UNKNOWN content rating is never converted to GENERAL or ADULT.")
    with open(os.path.join(ROOT, "docs/mvp2/queue-notes.md"), "w", encoding="utf-8") as fh:
        fh.write("\n".join(lines) + "\n")

    print(f"wrote {path} rows={len(out)}")
    print("states:", dict(states))
    print("tiers:", dict(tiers))
    print("rating:", dict(ratings))
    print("category:", dict(cats))


if __name__ == "__main__":
    sys.exit(main())
