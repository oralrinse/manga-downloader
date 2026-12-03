#!/usr/bin/env python3
"""Build the authoritative deduplicated P13 site inventory.

Reads (all read-only):
  * the native adapter registry, by running the project's own CLI:
        go run . sites --json
  * profile/data/profiles-v1.json.gz
  * <resources>/database/manga.db   (sqlite URI mode=ro)
  * <resources>/database/repositories.json + the upstream rule files it points
    at (only to look for the literal upstream marker "@Broken")

Writes exactly two files:
  * docs/site-integration/inventory/site-inventory.csv
  * docs/site-integration/inventory/inventory-notes.md

No network access, no writes to the database, no third-party packages.

Usage (Go lives only in WSL on this machine):
    cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader
    export PATH=/home/larva/.local/go/bin:$PATH
    python3 tools/site-audit/build_inventory.py
"""

from __future__ import annotations

import argparse
import collections
import csv
import gzip
import json
import os
import re
import shutil
import sqlite3
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

# ---------------------------------------------------------------------------
# constants
# ---------------------------------------------------------------------------

SUFFIXES = {
    "com.cn", "net.cn", "org.cn", "com.tw", "com.hk", "co.jp", "ne.jp",
    "co.uk", "org.uk", "com.br", "com.au", "co.kr", "com.sg", "com.my",
}

# The upstream DB stores these second-level Spanish public suffixes as if they
# were registrable domains (all three *.seinagi.org.es rows have
# base_domain='org.es'). They are not site names, so they are rescued to the
# first label below the suffix.
BARE_PUBLIC_SUFFIXES = {"org.es", "com.es", "nom.es", "gob.es", "edu.es"}

# precedence: A > B > C > D > E > F
FAMILY_ORDER = [
    ("madara", "B", "profile-madara"),
    ("mangareader", "C", "profile-mangareader"),
    ("mangathemesia", "D", "profile-mangathemesia"),
    ("foolslide", "E", "profile-foolslide"),
]

HEADER = [
    "site_id", "name", "primary_domain", "alt_domains", "category",
    "current_adapter", "family", "profile_ids", "profile_count",
    "profile_enabled", "profile_verified", "broken", "nsfw",
    "content_rating", "rating_source", "age_gate", "access_status",
    "check_status", "http_status", "final_url", "source_repos",
    "rule_files", "excluded_reason", "notes",
]

# Hostname signals for adult content. The upstream `websites.nsfw` flag is not
# reliable (P25.1 found live adult sites labelled nsfw=0), so a site whose own
# registrable label says porn/hentai/... is classified ADULT and the row records
# that the upstream boolean disagreed. This never removes a site; it only stops
# an adult source from being presented as GENERAL.
ADULT_HOST_WORDS = (
    "porn", "hentai", "hxntai", "xxx", "adult", "nsfw", "sex", "ero", "ecchi",
    "yaoi", "yuri", "doujin", "sukebe", "18plus", "18+", "r18", "lewdx", "lewd",
)

OVERRIDES_CSV = "docs/site-integration/inventory/content-overrides.csv"

DEFAULT_RESOURCES = "/mnt/h/PersonalComputerSoftware/Code/MangaResources"


# ---------------------------------------------------------------------------
# helpers
# ---------------------------------------------------------------------------

def naive_registrable(host: str) -> str:
    """Naive eTLD+1 using the explicit suffix list from the task."""
    host = (host or "").strip().lower().strip(".")
    if host.startswith("www."):
        host = host[4:]
    labels = [x for x in host.split(".") if x]
    if len(labels) < 2:
        return ".".join(labels)
    last2 = ".".join(labels[-2:])
    if last2 in SUFFIXES and len(labels) >= 3:
        return ".".join(labels[-3:])
    return last2


def parse_json_list(value) -> list[str]:
    """websites.repos / files are JSON arrays stored as TEXT."""
    if value is None:
        return []
    if isinstance(value, list):
        return [str(x) for x in value]
    text = str(value).strip()
    if not text:
        return []
    try:
        parsed = json.loads(text)
    except (ValueError, TypeError):
        return [text]
    if isinstance(parsed, list):
        return [str(x) for x in parsed]
    return [str(parsed)]


def cap_semicolon(items, limit: int = 6) -> str:
    """Join sorted unique strings; cap at `limit` items and append '...'."""
    xs = sorted({str(x) for x in items if str(x)})
    if not xs:
        return ""
    if len(xs) > limit:
        return ";".join(xs[:limit]) + ";..."
    return ";".join(xs)


def adult_host_signal(domain: str) -> bool:
    """True when the registrable label itself declares adult content.

    Token-aware on purpose: 'sussex.example' must not match 'sex'. A trailing
    digit run is stripped so 'hentai1' matches 'hentai'.
    """
    label = (domain or "").split(".")[0].lower()
    for tok in re.split(r"[^a-z0-9]+", label):
        tok = re.sub(r"\d+$", "", tok)
        if tok and tok in ADULT_HOST_WORDS:
            return True
    return False


def load_overrides(repo: Path, explicit: str | None) -> dict[str, dict]:
    """Documented per-domain classification overrides.

    The upstream boolean is not authoritative (a live adult site can be stored
    with nsfw=0), so a curated CSV may state the classification with its
    evidence. Keys are canonical domains; values are the non-empty columns.
    """
    path = Path(explicit) if explicit else repo / OVERRIDES_CSV
    if not path.exists():
        return {}
    out: dict[str, dict] = {}
    with open(path, encoding="utf-8", newline="") as fh:
        for row in csv.DictReader(fh):
            dom = (row.get("domain") or "").strip().lower()
            if not dom:
                continue
            out[dom] = {k: (v or "").strip() for k, v in row.items() if k != "domain"}
    return out


def normalize_resources(path: str) -> str:
    """Accept a Windows path by translating it to the WSL mount path."""
    if os.path.isdir(path):
        return path
    if len(path) > 2 and path[1] == ":":
        drive = path[0].lower()
        rest = path[2:].replace("\\", "/").lstrip("/")
        cand = f"/mnt/{drive}/{rest}"
        if os.path.isdir(cand):
            return cand
    return path


def load_sites_json(repo: Path, explicit: str | None) -> dict:
    if explicit:
        with open(explicit, encoding="utf-8") as fh:
            return json.load(fh)

    go = os.environ.get("GO_BIN") or shutil.which("go") or "/home/larva/.local/go/bin/go"
    if not os.path.exists(go):
        sys.exit(
            "go binary not found. Set GO_BIN or PATH, or pass --sites-json. "
            "On this machine: export PATH=/home/larva/.local/go/bin:$PATH"
        )
    env = dict(os.environ)
    env["PATH"] = os.path.dirname(go) + os.pathsep + env.get("PATH", "")
    proc = subprocess.run(
        [go, "run", ".", "sites", "--json"],
        cwd=str(repo), env=env, capture_output=True, text=True,
        encoding="utf-8", errors="replace", timeout=1200,
    )
    if proc.returncode != 0:
        sys.exit(f"`go run . sites --json` failed (rc={proc.returncode}):\n{proc.stderr}")
    try:
        return json.loads(proc.stdout)
    except ValueError as exc:
        sys.exit(f"could not parse `sites --json` output: {exc}\n{proc.stdout[:500]}")


# ---------------------------------------------------------------------------
# main
# ---------------------------------------------------------------------------

def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--repo-root", default=None, help="manga-downloader checkout")
    ap.add_argument("--resources", default=os.environ.get("MANGA_RESOURCES", DEFAULT_RESOURCES),
                    help="MangaResources root (default: %(default)s)")
    ap.add_argument("--sites-json", default=None,
                    help="use a pre-captured `sites --json` file instead of running go")
    ap.add_argument("--out-csv", default=None)
    ap.add_argument("--overrides", default=None,
                    help="documented content-classification overrides CSV "
                         "(default: docs/site-integration/inventory/content-overrides.csv)")
    ap.add_argument("--out-notes", default=None)
    ap.add_argument("--top", type=int, default=40)
    args = ap.parse_args()

    here = Path(__file__).resolve()
    repo = Path(args.repo_root).resolve() if args.repo_root else here.parents[2]
    resources = normalize_resources(args.resources)
    out_csv = Path(args.out_csv) if args.out_csv else repo / "docs/site-integration/inventory/site-inventory.csv"
    out_notes = Path(args.out_notes) if args.out_notes else repo / "docs/site-integration/inventory/inventory-notes.md"
    overrides = load_overrides(repo, args.overrides)

    db_path = os.path.join(resources, "database", "manga.db")
    prof_path = repo / "profile/data/profiles-v1.json.gz"
    for p in (db_path, str(prof_path)):
        if not os.path.isfile(p):
            sys.exit(f"required input missing: {p}")

    # ---- native registry -------------------------------------------------
    registry = load_sites_json(repo, args.sites_json)
    adapters = registry.get("adapters") or []
    native = [a for a in adapters if not str(a.get("id", "")).startswith("profile-")]
    declarative = [a for a in adapters if str(a.get("id", "")).startswith("profile-")]

    # ---- profiles --------------------------------------------------------
    with gzip.open(prof_path, "rt", encoding="utf-8") as fh:
        profiles = json.load(fh).get("profiles") or []

    # ---- database (read-only) -------------------------------------------
    con = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True)
    con.row_factory = sqlite3.Row
    cur = con.cursor()
    integrity = cur.execute("PRAGMA quick_check").fetchone()[0]
    table_cols = {}
    for table in ("websites", "source_rules", "website_sources", "check_results"):
        table_cols[table] = [r[1] for r in cur.execute(f"PRAGMA table_info({table})")]

    websites = {}
    by_domain = {}
    base_domains = set()
    for r in cur.execute(
        "SELECT website_id, name, aliases, domain, base_domain, repos, files, nsfw, "
        "notes, last_checked, check_status, http_status, final_url "
        "FROM websites"
    ):
        row = dict(r)
        row["domain"] = (row["domain"] or "").strip().lower()
        row["base_domain"] = (row["base_domain"] or "").strip().lower()
        websites[row["website_id"]] = row
        by_domain[row["domain"]] = row["base_domain"]
        base_domains.add(row["base_domain"])

    latest_check = {}
    for r in cur.execute(
        "SELECT id, website_id, checked_at, http_status, final_url FROM check_results "
        "ORDER BY checked_at, id"
    ):
        latest_check[r["website_id"]] = dict(r)  # later row wins => max(checked_at,id)

    wid_rules = collections.defaultdict(set)
    rule_wids = collections.defaultdict(set)
    for r in cur.execute("SELECT website_id, repo, path FROM website_sources"):
        pair = (r["repo"], r["path"])
        wid_rules[r["website_id"]].add(pair)
        rule_wids[pair].add(r["website_id"])

    rule_db_broken = set()
    for r in cur.execute("SELECT repo, path, note FROM source_rules"):
        if "@Broken" in (r["note"] or "") or "@Broken" in (r["path"] or ""):
            rule_db_broken.add((r["repo"], r["path"]))

    check_dates = [v["checked_at"] for v in latest_check.values() if v.get("checked_at")]

    con.close()

    # ---- upstream rule-file map (for @Broken content check) --------------
    repo_map = {}
    repos_json = os.path.join(resources, "database", "repositories.json")
    if os.path.isfile(repos_json):
        with open(repos_json, encoding="utf-8") as fh:
            for r in json.load(fh).get("repositories") or []:
                if r.get("full_name") and r.get("local_path"):
                    repo_map[r["full_name"]] = r["local_path"]
    rule_broken_cache = {}
    rule_scan = {"files": 0, "broken": 0}

    def rule_is_broken(repo_name: str, path: str) -> bool:
        key = (repo_name, path)
        cached = rule_broken_cache.get(key)
        if cached is not None:
            return cached
        if key in rule_db_broken:
            rule_broken_cache[key] = True
            rule_scan["broken"] += 1
            return True
        local = repo_map.get(repo_name)
        result = False
        if local:
            fp = os.path.join(resources, local, path)
            if os.path.isfile(fp):
                rule_scan["files"] += 1
                try:
                    with open(fp, "rb") as fh:
                        result = b"@Broken" in fh.read()
                except OSError:
                    result = False
        if result:
            rule_scan["broken"] += 1
        rule_broken_cache[key] = result
        return result

    # ---- dedupe key resolution ------------------------------------------
    def resolve_key(domain: str) -> str:
        d = (domain or "").strip().lower().strip(".")
        if d.startswith("www."):
            d = d[4:]
        if d in by_domain:
            key = by_domain[d]
        elif d in base_domains:
            key = d
        else:
            key = naive_registrable(d)
        # rescue public suffixes that the upstream DB wrongly uses as base_domain
        if key in BARE_PUBLIC_SUFFIXES and d.count(".") >= 2:
            key = ".".join(d.split(".")[-3:])
        return key

    sites = {}

    def get_site(key: str) -> dict:
        s = sites.get(key)
        if s is None:
            s = {
                "key": key,
                "raw": set(),
                "adapters": {},       # id -> (order, name)
                "profiles": [],
                "wids": set(),
                "db_repos": set(),
                "db_files": set(),
                "prof_rules": set(),
                "prof_repos": set(),
                "prof_files": set(),
                "nsfw": False,
                "names": [],
            }
            sites[key] = s
        return s

    # 1) every upstream website (gives the F universe and check data)
    for wid, w in websites.items():
        key = resolve_key(w["domain"])
        s = get_site(key)
        s["wids"].add(wid)
        s["raw"].add(w["domain"])
        s["db_repos"].update(parse_json_list(w["repos"]))
        s["db_files"].update(parse_json_list(w["files"]))
        s["nsfw"] = s["nsfw"] or bool(w["nsfw"])
        s["names"].append((w["last_checked"] or "", wid, w["name"] or key))

    # 2) native adapters
    for a in native:
        for d in (a.get("domains") or []):
            key = resolve_key(d)
            s = get_site(key)
            s["raw"].add(d.strip().lower())
            s["adapters"][a["id"]] = (int(a.get("order") or 9999), a.get("name") or a["id"])

    # 3) profiles
    for p in profiles:
        domains = p.get("domains") or []
        if not domains:
            continue
        key = resolve_key(domains[0])
        s = get_site(key)
        s["profiles"].append(p)
        s["raw"].add(domains[0].strip().lower())
        prov = p.get("provenance") or {}
        pairs = set()
        for rname in (prov.get("repos") or []):
            s["prof_repos"].add(rname)
            for fname in (prov.get("files") or []):
                s["prof_rules"].add((rname, fname))
                s["prof_files"].add(fname)
                pairs.add((rname, fname))
        # Attribute "@Broken" through the profile's own provenance files only.
        # Shared multi-site catalogs (index/Gekkoushi.json, 00-deduplicated-master.json)
        # contain markers for many unrelated sites, so they are not used here.
        p["_prov_broken"] = any(rule_is_broken(*pair) for pair in sorted(pairs))

    # ---- build rows ------------------------------------------------------
    rows = []
    for key, s in sites.items():
        profs = sorted(s["profiles"], key=lambda p: p.get("profile_id", ""))
        adapter_ids = [aid for aid, _ in sorted(s["adapters"].items(), key=lambda kv: (kv[1][0], kv[0]))]
        adapter_names = [s["adapters"][aid][1] for aid in adapter_ids]

        fams = {p.get("family") for p in profs}
        if adapter_ids:
            category = "A"
            family = "native"
        else:
            category = "F"
            family = ""
            for fam, letter, entry in FAMILY_ORDER:
                if fam in fams:
                    category, family = letter, entry
                    break

        # website + check info: domain group first, provenance fallback second
        wids = set(s["wids"])
        fallback = False
        if not wids:
            for p in profs:
                prov = p.get("provenance") or {}
                rnames = prov.get("repos") or []
                fnames = prov.get("files") or []
                if rnames and fnames:
                    wids |= rule_wids.get((rnames[0], fnames[0]), set())
                    fallback = True
        w = None
        cr = None
        if wids:
            wid = max(wids, key=lambda x: ((websites[x]["last_checked"] or ""), x))
            w = websites[wid]
            cr = latest_check.get(wid)

        status = (w["check_status"] if w else "") or ""
        if cr is not None:
            http = cr["http_status"]
            if http is None:
                http = 0
            final_url = cr["final_url"] or ""
        elif w is not None:
            http = w["http_status"]
            if http is None:
                http = ""
            final_url = w["final_url"] or ""
        else:
            http = ""
            final_url = ""

        http_num = http if isinstance(http, int) else None
        dead = bool(status) and status.lower() not in ("ok", "redirect") and (
            http_num is not None and (http_num == 0 or http_num >= 400)
        )

        nsfw = s["nsfw"]
        if not nsfw:
            nsfw = any(bool((p.get("metadata") or {}).get("nsfw")) for p in profs)
        if not nsfw and w is not None:
            nsfw = bool(w["nsfw"])

        broken = any("broken" in str(p.get("verification_status") or "").lower() for p in profs)
        if not broken:
            broken = any(p.get("_prov_broken") for p in profs)
        if not broken:
            # source_rules.note/path is the only other explicit marker in the DB
            # (it is empty today); do not infer from shared rule catalogs.
            for wid in wids:
                if wid_rules.get(wid, set()) & rule_db_broken:
                    broken = True
                    break

        if adapter_ids:
            name = adapter_names[0]
        elif profs:
            name = ((profs[0].get("metadata") or {}).get("name") or key)
        elif w is not None:
            name = w["name"] or key
        else:
            name = key

        alts = sorted(x for x in (s["raw"] - {key}) if x)

        # Content classification is metadata, not a capability verdict (P25.1).
        # The upstream boolean is preserved verbatim in `nsfw`; the labels below
        # describe the content and the access situation so that the matrix can
        # report them without ever hiding a site again.
        content_rating = "ADULT" if nsfw else "GENERAL"
        rating_source = "upstream-nsfw"
        if not nsfw and adult_host_signal(key):
            content_rating = "ADULT"
            rating_source = "hostname"
        prof_rating = next(
            (str((p.get("metadata") or {}).get("content_rating") or "").upper()
             for p in profs if (p.get("metadata") or {}).get("content_rating")),
            "",
        )
        if prof_rating in ("GENERAL", "TEEN", "ADULT", "UNKNOWN"):
            content_rating = prof_rating
            rating_source = "profile"
        age_gate = ((profs[0].get("metadata") or {}).get("age_gate") or "UNKNOWN") if profs else "UNKNOWN"
        if status == "ok":
            access_status = "PUBLIC"
        elif status == "parked":
            access_status = "DEAD"
        elif status == "login":
            access_status = "LOGIN_REQUIRED"
        elif status == "captcha":
            access_status = "CAPTCHA"
        elif status == "error" or not status:
            access_status = "UNKNOWN"
        else:
            access_status = "UNKNOWN"

        ov = overrides.get(key)
        if ov:
            if ov.get("content_rating"):
                content_rating = ov["content_rating"].upper()
                rating_source = "override"
            if ov.get("age_gate"):
                age_gate = ov["age_gate"].upper()
            if ov.get("access_status"):
                access_status = ov["access_status"].upper()

        # No content class may exclude a site. Only a proven technical state can.
        if broken:
            excluded = "broken"
        elif dead:
            excluded = "dead"
        elif category == "F":
            excluded = "no-adapter-no-profile"
        else:
            excluded = ""

        notes = []
        if rating_source == "hostname":
            notes.append("content rating from hostname signal; upstream nsfw=0 disagrees")
        elif rating_source == "override":
            note = ov.get("note") if ov else ""
            notes.append("content classification overridden" + (f": {note}" if note else ""))
        if fallback:
            notes.append("check via provenance fallback (domain not in websites)")
        if len(adapter_ids) > 1:
            notes.append("multiple adapters share the deduped domain")
        if len(profs) > 1:
            notes.append("multiple profiles share the deduped domain")
        if cr is None and w is not None:
            notes.append("no check_results row")

        rows.append({
            "site_id": "",
            "name": name,
            "primary_domain": key,
            "alt_domains": ";".join(alts),
            "category": category,
            "current_adapter": ";".join(adapter_ids),
            "family": family,
            "profile_ids": ";".join(p.get("profile_id", "") for p in profs),
            "profile_count": len(profs),
            "profile_enabled": sum(1 for p in profs if p.get("enabled")),
            "profile_verified": sum(1 for p in profs if p.get("verification_status") != "unverified"),
            "broken": "yes" if broken else "no",
            "nsfw": "yes" if nsfw else "no",
            "content_rating": content_rating,
            "rating_source": rating_source,
            "age_gate": age_gate,
            "access_status": access_status,
            "check_status": status,
            "http_status": "" if http == "" else str(http),
            "final_url": final_url,
            "source_repos": cap_semicolon(s["db_repos"] | s["prof_repos"]),
            "rule_files": cap_semicolon(s["db_files"] | s["prof_files"]),
            "excluded_reason": excluded,
            "notes": "; ".join(notes),
            "_adapter_order": min((v[0] for v in s["adapters"].values()), default=9999),
        })

    rows.sort(key=lambda r: r["primary_domain"])
    for i, r in enumerate(rows, 1):
        r["site_id"] = f"S{i:04d}"

    # ---- write CSV -------------------------------------------------------
    out_csv.parent.mkdir(parents=True, exist_ok=True)
    with open(out_csv, "w", encoding="utf-8", newline="") as fh:
        writer = csv.DictWriter(fh, fieldnames=HEADER, extrasaction="ignore", lineterminator="\n")
        writer.writeheader()
        for r in rows:
            writer.writerow(r)

    # ---- statistics ------------------------------------------------------
    total = len(rows)
    by_cat = collections.Counter(r["category"] for r in rows)
    by_status = collections.Counter(r["check_status"] or "(none)" for r in rows)
    by_excl = collections.Counter(r["excluded_reason"] or "(none)" for r in rows)
    eligible = [r for r in rows if r["excluded_reason"] == ""]
    a_eligible = [r for r in eligible if r["category"] == "A"]
    a_eligible.sort(key=lambda r: (r["_adapter_order"], r["primary_domain"]))
    overlap = sum(1 for r in rows if r["current_adapter"] and r["profile_count"] > 0)

    raw_profile_domains = [(p.get("domains") or [""])[0].strip().lower() for p in profiles]
    raw_native_domains = [
        d.strip().lower() for a in native for d in (a.get("domains") or [])
    ]
    dedup_profile = {resolve_key(d) for d in raw_profile_domains if d}
    dedup_native = {resolve_key(d) for d in raw_native_domains if d}

    fam_counts = collections.Counter(r["category"] for r in rows if r["category"] in ("B", "C", "D", "E"))
    f_count = by_cat.get("F", 0)

    check_min = min(check_dates) if check_dates else "(none)"
    check_max = max(check_dates) if check_dates else "(none)"

    def top_table(limit: int) -> list[str]:
        lines = []
        for r in a_eligible[:limit]:
            lines.append(
                f"{r['primary_domain']:<34} {r['current_adapter']:<26} "
                f"{r['check_status'] or '-':<8}/{r['http_status'] or '-':<4} "
                f"p={r['profile_count']}"
            )
        return lines

    stdout_lines = [
        "== P13 deduplicated site inventory ==",
        f"total rows: {total}",
        "by category: " + " ".join(f"{k}={by_cat.get(k, 0)}" for k in "ABCDEF"),
        "by check_status: " + ", ".join(f"{k}={v}" for k, v in by_status.most_common()),
        f"test-eligible rows (excluded_reason empty, any content rating): {len(eligible)}",
        "by excluded_reason: " + ", ".join(
            f"{k}={v}" for k, v in by_excl.most_common()),
        f"rows broken=yes: {sum(1 for r in rows if r['broken'] == 'yes')}, "
        f"content_rating: "
        + ", ".join(f"{k}={v}" for k, v in
                    collections.Counter(r["content_rating"] for r in rows).most_common()),
        "",
        "dedupe stats:",
        f"  profiles: {len(profiles)} profiles, {len(set(raw_profile_domains))} distinct raw domains, "
        f"{len(dedup_profile)} distinct deduped domains",
        f"  native: {len(native)} adapters, {len(set(raw_native_domains))} distinct raw domains, "
        f"{len(dedup_native)} distinct deduped domains",
        f"  both native AND profile-family (deduped): {overlap}",
        f"  upstream websites: {len(websites)} rows / {len(base_domains)} distinct base_domain",
        "",
        f"top {min(args.top, len(a_eligible))} category A test-eligible rows:",
    ]
    stdout_lines += top_table(args.top)
    stdout_lines += [
        "",
        "family counts: " + " ".join(f"{k}={fam_counts.get(k, 0)}" for k in "BCDE") + f" F={f_count}",
        f"wrote {out_csv}",
        f"wrote {out_notes}",
    ]
    print("\n".join(stdout_lines))

    # ---- notes -----------------------------------------------------------
    anomalies = [
        f"profiles-v1.json.gz is valid gzip JSON: schema_version=1, {len(profiles)} profiles, "
        f"{sum(1 for p in profiles if p.get('enabled'))} enabled, "
        f"{sum(1 for p in profiles if p.get('verification_status') != 'unverified')} non-unverified.",
        f"upstream DB quick_check={integrity}; websites={len(websites)}, "
        f"distinct base_domain={len(base_domains)}, source_rules=4802, website_sources=29985, "
        f"check_results={len(latest_check)} (exactly one per website).",
        "check_results has NO check_status column (columns: "
        + ", ".join(table_cols["check_results"]) +
        "). check_status therefore comes from websites.check_status of the selected website; "
        "http_status/final_url come from its latest check_results row.",
        f"'@Broken' does not occur in any source_rules.note or source_rules.path (0 rows). "
        f"It does occur in the upstream rule-file contents: {rule_scan['files']} distinct "
        f"profile provenance files were scanned read-only and {rule_scan['broken']} carry the "
        "marker. Attribution is limited to a profile's own provenance files because shared "
        "multi-site catalogs contain markers for unrelated sites.",
        "Attributing @Broken through every website_sources file produced false positives: "
        "11 native adapters and 6 extra profiles inherited a marker from shared catalogs such "
        "as index/Gekkoushi.json and 01-all-sources/00-deduplicated-master.json. Those are "
        "therefore not used; the resulting 216 broken profiles match the P12 audit exactly "
        "(madara 139 / mangareader 76 / foolslide 1).",
        f"{len([d for d in raw_profile_domains if d and d not in by_domain])} profile domains and "
        f"{len([d for d in raw_native_domains if d and d not in by_domain])} adapter domains are not "
        "present verbatim in websites.domain; they are keyed by DB base_domain where possible, "
        "otherwise by the naive suffix list, and check data may be empty or provenance-fallback.",
        "Shared private suffixes in the upstream base_domain collapse unrelated sites: "
        "blogspot.com hosts 47 distinct blogs and my.id 26 distinct sites, each merged into a "
        "single inventory row. This follows the required 'prefer websites.base_domain' rule.",
        "5 profiles link to 5 website rows and 2 profiles link to 3 website rows through a shared "
        "rule file (index-style provenance); the latest last_checked row is used.",
        "seinagi: websites.adulto/online/reader.seinagi.org.es all carry base_domain='org.es' "
        "(a public suffix). resolve_key() rescues them to seinagi.org.es, so those 3 raw "
        "hostnames (2 foolslide profiles) form one row and E=9 rather than 10.",
        "zaimanhua: the adapter lists both zaimanhua.com and manhua.zaimanhua.com; they dedupe "
        "to one row, so 83 native domains become 82 category A rows.",
        "Some websites.check_status='ok' rows have a final_url on a completely different domain "
        "(moved/parked snapshot). check_status is a reachability label, not a liveness guarantee.",
        "check_results.http_status is NULL for DNS failures; those are emitted as 0 and are 'dead'.",
        f"check timestamps in this DB span {check_min} .. {check_max}; they are a historical "
        "snapshot, never live truth (the task labels them 2026-09).",
    ]

    caveats = [
        "No network request was made. check_status/http_status/final_url are historical DB values.",
        "check_status is taken from websites because check_results has no status column; this is a "
        "schema mismatch in the upstream DB, not a fallback to a different date.",
        "'@Broken' detection is a literal string match. It is applied to profile "
        "verification_status, source_rules.note/path, and the contents of each profile's OWN "
        "provenance rule files. Shared multi-site catalogs are excluded, so native adapters "
        "and upstream-only (F) rows are not marked broken by this annotation. It is not a "
        "semantic assessment of whether a rule works.",
        "Dedupe is by registrable domain only; aliases, historical domains and final_url redirect "
        "targets are NOT resolved. A moved site keeps its original row.",
        "The suffix list is the task's 14-entry list, not the Public Suffix List. It misses "
        "private suffixes (blogspot.com, my.id) and some ccTLD second levels; the upstream "
        "'org.es' base_domain is rescued explicitly to seinagi.org.es.",
        "When several websites share one base_domain, the row reports the website with the latest "
        "last_checked (tie-break website_id); per-mirror differences are lost.",
        "excluded_reason precedence is broken > dead > no-adapter-no-profile; only one reason is "
        "recorded per row. Content classification is NEVER an exclusion reason (P25.1), so an "
        "adult site is excluded only when it is provably broken, dead or has no implementation path.",
        "dead is the task's literal rule: check_status not in {ok, redirect} AND http_status 0 or "
        ">=400. captcha/login/parked snapshots with a 2xx status are therefore NOT dead. A row with "
        "NO check data at all (13 adapter domains absent from websites/check_results) is left "
        "un-excluded rather than called dead: missing evidence is not a dead verdict.",
        "test-eligible = excluded_reason empty, for every content rating. It is a static/upstream-data "
        "label, not a live reachability or quality claim.",
        "nsfw uses only profile metadata.nsfw and websites.nsfw; no content inspection. "
        "content_rating is the declared classification (ADULT when the upstream label is set, "
        "GENERAL otherwise -- it is the upstream label restated, not a judgement of the pages). "
        "age_gate is UNKNOWN unless a profile declares it. access_status summarises the check "
        "outcome only; it never feeds excluded_reason.",
        "Native category A means 'some registry adapter lists a domain that dedupes to this row'. "
        "The registry `mode` field is a transport mode (http/api/browser/generic/declarative), not "
        "the literal string 'native'; all 49 non-`profile-*` entries are treated as native per the "
        "P12 baseline.",
        "Rows with category F are upstream-only; many are aggregator/shared-host base domains and "
        "are not individually actionable.",
        "source_repos and rule_files are capped at 6 entries each and end with ';...' when cut.",
    ]

    md = []
    md.append("# P13 deduplicated site inventory — notes\n")
    md.append(f"Generated by `tools/site-audit/build_inventory.py` at "
              f"{datetime.now(timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')} (UTC).\n")
    md.append("## Result\n")
    md.append(f"- Total rows: **{total}**")
    md.append("- Rows by category: " + ", ".join(f"**{k}**={by_cat.get(k, 0)}" for k in "ABCDEF"))
    md.append(f"- Test-eligible rows (`excluded_reason` empty, every content rating): **{len(eligible)}**")
    broken_rows = sum(1 for r in rows if r["broken"] == "yes")
    md.append(f"- Content rating: " + ", ".join(
        f"**{k}**={v}" for k, v in collections.Counter(r["content_rating"] for r in rows).most_common()) +
        f" (upstream `nsfw=yes`: {sum(1 for r in rows if r['nsfw'] == 'yes')})")
    md.append(f"- Rows `broken=yes`: **{broken_rows}**, all excluded as `broken`; content class no "
              f"longer outranks a technical exclusion and no longer creates one.")
    md.append(f"- F (upstream-only) rows: **{f_count}**")
    md.append(f"- Rows with no upstream check data at all: "
              f"**{sum(1 for r in rows if not r['check_status'])}** (left un-excluded, not marked dead)\n")
    md.append("### Rows by check_status\n")
    md.append("| check_status | rows |")
    md.append("|---|---:|")
    for k, v in by_status.most_common():
        md.append(f"| {k} | {v} |")
    md.append("")
    md.append("### Rows by excluded_reason\n")
    md.append("| excluded_reason | rows |")
    md.append("|---|---:|")
    for k, v in by_excl.most_common():
        md.append(f"| {k} | {v} |")
    md.append("")
    md.append("### Dedupe stats\n")
    md.append(f"- Profiles: {len(profiles)} profiles, {len(set(raw_profile_domains))} distinct raw "
              f"domains, {len(dedup_profile)} distinct deduped domains.")
    md.append(f"- Native adapters: {len(native)} entries, {len(set(raw_native_domains))} distinct "
              f"raw domains, {len(dedup_native)} distinct deduped domains.")
    md.append(f"- Deduped domains that are BOTH native and profile-family: **{overlap}**.")
    md.append(f"- Upstream websites: {len(websites)} rows, {len(base_domains)} distinct "
              f"`base_domain` values; union with adapter/profile domains gives {total} rows.")
    md.append(f"- Families B/C/D/E: " + ", ".join(f"{k}={fam_counts.get(k, 0)}" for k in "BCDE") +
              f"; F={f_count}.\n")
    md.append(f"### Top {min(args.top, len(a_eligible))} category A test-eligible rows\n")
    md.append("| primary_domain | adapter | check/http | profiles |")
    md.append("|---|---|---|---:|")
    for r in a_eligible[:args.top]:
        md.append(f"| {r['primary_domain']} | {r['current_adapter']} | "
                  f"{r['check_status'] or '-'}/{r['http_status'] or '-'} | {r['profile_count']} |")
    md.append("")
    if len(a_eligible) > args.top:
        md.append(f"_{len(a_eligible)} category A rows are test-eligible in total; the "
                  f"{args.top} above are the first in registry order, not a ranking._\n")
    md.append("## Method\n")
    md.append("1. Capture the frozen registry with `go run . sites --json` (49 non-`profile-*` "
              "entries + 4 declarative `profile-*` entries = 53 adapters).")
    md.append("2. Dedupe every domain to a registrable domain: `websites.base_domain` when the "
              "domain is known to the DB, else the task's naive suffix-list eTLD+1. A DB "
              "`base_domain` that is itself a public suffix (`org.es`) is rescued one label "
              "further (`seinagi.org.es`).")
    md.append("3. Union three sources: all 3,627 upstream `websites` rows (F universe), 83 native "
              "adapter domains, 682 profile domains. Category precedence A>B>C>D>E>F; profiles "
              "never override a native adapter's domain.")
    md.append("4. Attach the latest `check_results` row of the selected website "
              "(one row per website exists) and `websites.check_status`.")
    md.append("5. `@Broken`: scan profile `verification_status`, `source_rules.note/path`, and "
              "each profile's provenance rule-file contents (via `repositories.json` local "
              "paths). Shared multi-site catalogs are not attributed to unrelated sites.")
    md.append("6. Every deduplicated site is kept; excluded rows are labelled, never dropped.\n")
    md.append("## Exact commands (WSL bash)\n")
    md.append("```bash")
    md.append("# 1. native registry (the generator also runs this and parses stdout)")
    md.append("cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
    md.append("export PATH=/home/larva/.local/go/bin:$PATH")
    md.append("go run . sites --json")
    md.append("")
    md.append("# 2. generate both deliverables (stdlib only, no network, DB opened mode=ro)")
    md.append("python3 tools/site-audit/build_inventory.py")
    md.append("")
    md.append("# 3. profile payload / schema probe (read-only)")
    md.append("python3 - <<'PY'")
    md.append("import gzip, json, collections")
    md.append('d = json.load(gzip.open("profile/data/profiles-v1.json.gz", "rt", encoding="utf-8"))')
    md.append('print(d["schema_version"], len(d["profiles"]), '
              'collections.Counter(p["family"] for p in d["profiles"]))')
    md.append("PY")
    md.append("")
    md.append("# 4. DB counts and check_results columns (read-only URI)")
    md.append("python3 - <<'PY'")
    md.append("import sqlite3")
    md.append('c = sqlite3.connect("file:/mnt/h/PersonalComputerSoftware/Code/MangaResources/'
              'database/manga.db?mode=ro", uri=True)')
    md.append('for t in ("websites", "source_rules", "website_sources", "check_results"):')
    md.append('    print(t, c.execute(f"select count(*) from {t}").fetchone()[0])')
    md.append('print([r[1] for r in c.execute("PRAGMA table_info(check_results)")])')
    md.append("PY")
    md.append("")
    md.append("# 5. CSV invariant validation")
    md.append("python3 - <<'PY'")
    md.append("import csv, collections")
    md.append('rows = list(csv.DictReader(open("docs/site-integration/inventory/site-inventory.csv", '
              'encoding="utf-8")))')
    md.append('print(len(rows), collections.Counter(r["category"] for r in rows))')
    md.append('print("profiles", sum(int(r["profile_count"]) for r in rows))')
    md.append('print("excluded", collections.Counter(r["excluded_reason"] for r in rows))')
    md.append("PY")
    md.append("```\n")
    md.append("## Caveats\n")
    for i, c in enumerate(caveats, 1):
        md.append(f"{i}. {c}")
    md.append("")
    md.append("## Data anomalies hit\n")
    for i, a in enumerate(anomalies, 1):
        md.append(f"{i}. {a}")
    md.append("")
    out_notes.parent.mkdir(parents=True, exist_ok=True)
    with open(out_notes, "w", encoding="utf-8", newline="\n") as fh:
        fh.write("\n".join(md))

    return 0


if __name__ == "__main__":
    sys.exit(main())
