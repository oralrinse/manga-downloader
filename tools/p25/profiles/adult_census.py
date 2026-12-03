#!/usr/bin/env python3
"""P25-B adult profile census.

Universe of adult sites:
  1. every MangaResources ``websites`` row with ``nsfw=1`` (the DB label);
  2. every embedded bundle profile whose domain or display name carries an
     adult token (the bundle itself marks none as NSFW, so this is a second
     net for mislabelled rows);
  3. every resource-ledger row with ``content_rating=ADULT``.

For each adult domain it records whether a profile exists (bundle), whether it
is enabled/verified, whether the domain is in the DB at all, which family the
source rules imply, and which adapter could serve it.

Outputs (docs/p25/agents/b/):
  adult-profile-census.csv        one row per adult domain
  family-candidates.csv           adult domains whose rule provenance names a
                                  generic family (probe shortlist, ranked)
"""
from __future__ import annotations

import csv
import gzip
import json
import re
import sqlite3
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader")
DB = Path(r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db")
OUT = ROOT / "docs" / "p25" / "agents" / "b"
BUNDLE = ROOT / "profile" / "data" / "profiles-v1.json.gz"
LEDGER = ROOT / "docs" / "p25" / "ledger" / "resource-ledger.csv"
MIHON_FAM = ROOT / "tools" / "p11" / "mihon_families.json"
NATIVE = ROOT / "tools" / "p11" / "native_adapters.json"

ADULT_WORDS = (
    "hentai", "porn", "sex", "adult", "xxx", "nsfw", "doujin", "lewd", "smut",
    "milf", "erotic", "ecchi", "18", "toonily", "manhwa18", "hiperdex", "adulto",
    "ahegao", "oppai", "yaoi", "yuri", "futanari", "incest", "netorare", "ntr",
)
ADULT_RE = re.compile("|".join(re.escape(w) for w in ADULT_WORDS), re.I)

FAMILY_LABEL = {
    "madara": "profile-madara",
    "Madara": "madara",
    "MadaraNoAjax": "madara",
    "mangareader": "profile-mangareader",
    "MangaReader": "mangareader",
    "mangathemesia": "profile-mangathemesia",
    "MangaThemesia": "mangathemesia",
    "foolslide": "profile-foolslide",
    "FoolSlide": "foolslide",
}


def load_bundle() -> list[dict]:
    return json.load(gzip.open(BUNDLE, "rt", encoding="utf-8"))["profiles"]


def rule_families(db: sqlite3.Connection) -> dict[str, str]:
    """base_domain -> generic family implied by its source rules.

    Two provenances count:
      * Kotatsu parser path contains /site/madara|mangareader|foolslide/;
      * a Mihon module whose base class is one of the four generics (from the
        P11 scan, keyed by base_domain).
    Priority mirrors the generator: madara > mangathemesia > mangareader >
    foolslide, but any signal is recorded in family_sources.
    """
    fams: dict[str, set[str]] = defaultdict(set)
    kot = re.compile(r"/site/(madara|mangareader|foolslide)/", re.I)
    for dom, path in db.execute(
        "SELECT w.base_domain, r.path FROM website_sources ws "
        "JOIN websites w ON w.website_id = ws.website_id "
        "JOIN source_rules r ON r.rule_id = ws.rule_id "
        "WHERE lower(r.ecosystem) LIKE '%kotatsu%'"
    ):
        if not dom:
            continue
        m = kot.search(path or "")
        if m:
            fams[dom.lower()].add(m.group(1).lower())
    if MIHON_FAM.exists():
        for row in json.load(MIHON_FAM.open(encoding="utf-8")):
            fam = FAMILY_LABEL.get(row.get("family") or "")
            dom = (row.get("base_domain") or "").lower()
            if fam and dom:
                fams[dom].add(fam)
    return {d: pick_family(f) for d, f in fams.items()}


def pick_family(fams: set[str]) -> str:
    for f in ("madara", "mangathemesia", "mangareader", "foolslide"):
        if f in fams:
            return f
    return ""


def led_basis(signals: set[str], labelled: bool) -> str:
    if "db_nsfw=1" in signals and "ledger_ADULT" in signals:
        return "db_nsfw+ledger"
    if "db_nsfw=1" in signals:
        return "db_nsfw"
    if "ledger_ADULT" in signals:
        return "ledger"
    return "name-token-only"


def main() -> int:
    db = sqlite3.connect(DB)
    db.row_factory = sqlite3.Row
    sites = {r["website_id"]: dict(r) for r in db.execute("SELECT * FROM websites")}
    by_domain: dict[str, dict] = {}
    rows_by_domain: dict[str, list[dict]] = defaultdict(list)
    for s in sites.values():
        for d in {s.get("domain") or "", s.get("base_domain") or ""}:
            d = d.lower().strip(".")
            if d:
                rows_by_domain[d].append(s)
            if d and d not in by_domain:
                by_domain[d] = s
    fam_by_domain = rule_families(db)

    profiles = load_bundle()
    prof_by_dom: dict[str, dict] = {}
    for p in profiles:
        for d in p["domains"]:
            prof_by_dom[d.lower()] = p

    natives = {}
    if NATIVE.exists():
        for a in json.load(NATIVE.open(encoding="utf-8"))["adapters"]:
            for d in a.get("domains") or []:
                natives[d.lower()] = a["id"]

    ledger = {}
    if LEDGER.exists():
        for row in csv.DictReader(LEDGER.open(encoding="utf-8")):
            ledger[row["canonical_domain"].lower()] = row

    # ---------- universe ----------
    adult: dict[str, dict] = {}

    def add(domain: str, signal: str, website=None):
        domain = (domain or "").lower().strip(".")
        if not domain:
            return
        rec = adult.setdefault(domain, {
            "domain": domain,
            "website_id": "",
            "name": "",
            "db_nsfw": "",
            "content_rating": "",
            "signals": set(),
        })
        rec["signals"].add(signal)
        if website:
            rec["website_id"] = rec["website_id"] or website["website_id"]
            rec["name"] = rec["name"] or (website.get("name") or "")
            rec["db_nsfw"] = str(website.get("nsfw") or 0)
            rec["content_rating"] = "ADULT"

    for s in sites.values():
        if s.get("nsfw"):
            add(s.get("base_domain") or s.get("domain") or "", "db_nsfw=1", s)
    for p in profiles:
        name = p.get("metadata", {}).get("name", "") or ""
        dom = p["domains"][0]
        if ADULT_RE.search(dom) or ADULT_RE.search(name):
            add(dom, "bundle_name/domain_token", by_domain.get(dom))
            adult[dom]["content_rating"] = adult[dom]["content_rating"] or "ADULT?"
    for dom, row in ledger.items():
        if row.get("content_rating") == "ADULT":
            add(dom, "ledger_ADULT", by_domain.get(dom))

    # resolve DB fields for domains only seen in the bundle/ledger
    for dom, rec in adult.items():
        s = by_domain.get(dom)
        if s:
            rec["website_id"] = rec["website_id"] or s["website_id"]
            rec["name"] = rec["name"] or (s.get("name") or "")
            rec["db_nsfw"] = rec["db_nsfw"] or str(s.get("nsfw") or 0)
        row = ledger.get(dom, {})
        # A domain is ADULT on the strength of the DB flag or the ledger rating.
        # A bundle name/domain token alone is only a *lead*: several GENERAL
        # catalog rows carry adult-sounding names (e.g. "Luvyaa").
        labelled = "db_nsfw=1" in rec["signals"] or "ledger_ADULT" in rec["signals"]
        rec["content_rating"] = "ADULT" if labelled else "ADULT?"
        rec["adult_basis"] = led_basis(rec["signals"], labelled)

    # ---------- per-domain detail ----------
    rows = []
    for dom, rec in adult.items():
        p = prof_by_dom.get(dom)
        led = ledger.get(dom, {})
        fam = (p or {}).get("family", "")
        rule_fam = fam_by_domain.get(dom, "")
        if not rule_fam:
            rule_fam = FAMILY_LABEL.get(led.get("adapter_family", ""), "")
        adapter = ""
        if p:
            adapter = f"profile-{fam}"
        elif dom in natives:
            adapter = f"native:{natives[dom]}"
        elif led.get("has_adapter") == "yes":
            adapter = led.get("adapter_family", "")
        elif rule_fam:
            adapter = f"NO-ADAPTER (family known: {rule_fam})"
        sib = rows_by_domain.get(dom, [])
        rows.append({
            "domain": dom,
            "website_id": rec["website_id"],
            "name": rec["name"][:80],
            "in_db": "yes" if rec["website_id"] else "no",
            "db_nsfw": rec["db_nsfw"],
            "db_rows": len(sib),
            "db_nsfw_rows": sum(1 for x in sib if x.get("nsfw")),
            "content_rating": rec["content_rating"],
            "adult_basis": rec["adult_basis"],
            "profile_id": (p or {}).get("profile_id", ""),
            "family": fam,
            "profile_exists": "yes" if p else "no",
            "profile_nsfw_flag": str(bool((p or {}).get("metadata", {}).get("nsfw"))).lower() if p else "",
            "profile_enabled": str((p or {}).get("enabled", "")).lower() if p else "",
            "profile_verified": (p or {}).get("verification_status", "") if p else "",
            "rule_family": rule_fam,
            "adapter": adapter,
            "access_status": led.get("access_status", ""),
            "rule_sources": (led.get("rule_sources") or "")[:120],
            "signals": ";".join(sorted(rec["signals"])),
        })

    rows.sort(key=lambda r: (r["profile_exists"] != "yes", r["rule_family"] == "",
                             r["access_status"] != "PUBLIC", r["domain"]))
    OUT.mkdir(parents=True, exist_ok=True)
    with (OUT / "adult-profile-census.csv").open("w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)

    # ---------- family shortlist ----------
    short = [r for r in rows if r["rule_family"]]
    short.sort(key=lambda r: (
        r["access_status"] != "PUBLIC", r["profile_exists"] == "yes",
        {"madara": 0, "mangathemesia": 1, "mangareader": 2, "foolslide": 3}.get(r["rule_family"], 9),
        r["domain"]))
    cand = [{
        "domain": r["domain"],
        "rule_family": r["rule_family"],
        "name": r["name"],
        "access_status": r["access_status"],
        "profile_exists": r["profile_exists"],
        "profile_id": r["profile_id"],
        "adapter": r["adapter"],
    } for r in short]
    with (OUT / "family-candidates.csv").open("w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(cand[0]))
        w.writeheader()
        w.writerows(cand)

    print("adult domains:", len(rows))
    print("profile exists:", sum(1 for r in rows if r["profile_exists"] == "yes"))
    print("profile enabled:", sum(1 for r in rows if r["profile_enabled"] == "true"))
    print("in db:", sum(1 for r in rows if r["in_db"] == "yes"))
    print("rule-family known:", len(short), Counter(r["rule_family"] for r in short))
    print("adapter present:", sum(1 for r in rows if r["adapter"] and "NO-ADAPTER" not in r["adapter"]))
    print("signals:", Counter(r["signals"] for r in rows).most_common())
    print("access:", Counter(r["access_status"] for r in rows).most_common())
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
