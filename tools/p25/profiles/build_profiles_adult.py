#!/usr/bin/env python3
"""Build constrained declarative profile candidates from the research database.

Only four HTML families with an implemented Go parser are considered:
Madara, MangaReader, MangaThemesia and FoolSlide. Every emitted profile is
disabled and marked ``authorization_status=unknown``; nothing here enables
content access.

Two P10 defects are fixed here:

* the Mihon branch scanned ``module/*.kt`` non-recursively, but Mihon modules
  keep their sources under ``src/<lang>/<name>/src/...`` so the whole branch
  silently produced zero candidates;
* Kotatsu ``/site/zeistmanga/`` parsers were classified as MangaThemesia even
  though ZeistManga is a Blogger JSON-API theme with a completely different
  DOM/API; those mismatched candidates are no longer emitted.
"""

from __future__ import annotations

import argparse
import csv
import gzip
import hashlib
import json
import re
import sqlite3
from collections import defaultdict
from datetime import datetime, timezone
from pathlib import Path

SCHEMA_VERSION = 1
# P25-B patch: this copy lives inside the manga-downloader repo, but the
# generator's data root is the research tree.  Keep that root explicit instead
# of deriving it from this file's location.
import os as _os
ROOT = Path(_os.environ.get("MANGA_RESEARCH_ROOT", r"H:\PersonalComputerSoftware\Code\MangaResources"))
DB = ROOT / "database" / "manga.db"
OUT = ROOT / "catalog"
REGISTRY = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\grabber\registry.go")

FAMILY_PRIORITY = {"madara": 1, "mangathemesia": 2, "mangareader": 3, "foolslide": 4}
KOTATSU_RE = re.compile(r"/site/(madara|mangareader|foolslide)/", re.I)
MIHON_CLASS_RE = re.compile(r":\s*(Madara|MangaThemesia|MangaReader|FoolSlide)\b")
# Two-label public suffixes: when the catalog's base_domain is one of these the
# registrable domain was mis-extracted (it happened for reader.seinagi.org.es),
# so the full host is used instead of emitting a profile for "org.es".
PUBLIC_SUFFIX_2 = {
    "org.es", "com.es", "com.br", "co.uk", "com.au", "co.jp", "com.mx",
    "com.ar", "co.id", "com.tr", "com.tw", "co.kr", "com.cn", "net.cn", "org.cn",
}
DEFAULT_TIMEOUT = 15
DEFAULT_REDIRECTS = 3
DEFAULT_BODY = 8 << 20


AUTHORIZED_STATES = {"documented", "not-required", "test-fixture"}
VERIFIED_STATES = {"fixture-verified", "live-verified"}


def load_decisions(path: Path) -> dict:
    """Load operator decisions keyed by profile_id.

    Decisions are kept outside the generated bundle so a rebuild cannot wipe
    an authorization record. Missing file means "no decisions yet".
    """
    if not path.exists():
        return {}
    data = json.loads(path.read_text(encoding="utf-8"))
    if isinstance(data, dict) and isinstance(data.get("profiles"), dict):
        data = data["profiles"]
    if not isinstance(data, dict):
        raise SystemExit(f"{path}: decisions must be an object keyed by profile_id")
    return data


def apply_decisions(profiles: list[dict], decisions: dict, stats: dict) -> None:
    by_id = {p["profile_id"]: p for p in profiles}
    applied = enabled = 0
    for pid, dec in sorted(decisions.items()):
        profile = by_id.get(pid)
        if profile is None:
            if dec.get("enabled"):
                raise SystemExit(f"decision enables unknown profile {pid!r}; refusing to build")
            continue
        auth = dec.get("authorization_status", "unknown")
        ver = dec.get("verification_status", "unverified")
        if auth not in AUTHORIZED_STATES | {"unknown"}:
            raise SystemExit(f"{pid}: bad authorization_status {auth!r}")
        if ver not in VERIFIED_STATES | {"unverified"}:
            raise SystemExit(f"{pid}: bad verification_status {ver!r}")
        want_enabled = bool(dec.get("enabled"))
        if want_enabled and (auth == "unknown" or ver == "unverified"):
            raise SystemExit(f"{pid}: cannot enable before authorization and verification")
        profile["authorization_status"] = auth
        profile["verification_status"] = ver
        profile["enabled"] = want_enabled
        applied += 1
        enabled += 1 if want_enabled else 0
    stats["decisions_applied"] = applied
    stats["profiles_enabled"] = enabled


def native_domains() -> set[str]:
    if not REGISTRY.exists():
        return set()
    text = REGISTRY.read_text(encoding="utf-8")
    out: set[str] = set()
    for block in re.findall(r"Domains:\s*\[\]string\{([^}]*)\}", text):
        for domain in re.findall(r'"([^"]+)"', block):
            out.add(domain.lower().strip("."))
    return out


def canonical_domain(domain: str | None, base_domain: str | None) -> str:
    """Return the domain a profile should be keyed on.

    ``base_domain`` is preferred because it merges mirror subdomains, but when
    it is a bare public suffix (the catalog has a few, e.g. ``org.es``) or
    missing, the site's own host is used instead.
    """
    base = (base_domain or "").lower().strip(".")
    host = (domain or "").lower().strip(".")
    chosen = base if base and base not in PUBLIC_SUFFIX_2 else host
    return chosen[4:] if chosen.startswith("www.") else chosen


def module_family(local_path: Path, module: str) -> str | None:
    mod_dir = local_path / module
    if not mod_dir.is_dir():
        return None
    # Recursive: Mihon modules keep sources in src/<lang>/<name>/src/*.kt.
    kt_files = sorted(mod_dir.rglob("*.kt"))[:200]
    for kt in kt_files:
        try:
            text = kt.read_text(encoding="utf-8", errors="ignore")
        except OSError:
            continue
        m = MIHON_CLASS_RE.search(text)
        if m:
            return {
                "Madara": "madara",
                "MangaThemesia": "mangathemesia",
                "MangaReader": "mangareader",
                "FoolSlide": "foolslide",
            }[m.group(1)]
    return None


def classify(rule: sqlite3.Row, local_paths: dict[str, Path], cache: dict[tuple[str, str], str | None]) -> str | None:
    eco, repo, path = rule["ecosystem"], rule["repo"], rule["path"]
    if eco == "Kotatsu":
        m = KOTATSU_RE.search(path)
        if not m:
            return None
        # ZeistManga is a Blogger JSON-API theme, not MangaThemesia; it has no
        # generic Go implementation, so those parsers are not candidates.
        return m.group(1).lower()
    if eco == "Mihon" and rule["format"] == "gradle-kts":
        module = str(Path(path).parent).replace("\\", "/")
        key = (repo, module)
        if key in cache:
            return cache[key]
        lp = local_paths.get(repo)
        fam = module_family(lp, module) if lp else None
        cache[key] = fam
        return fam
    return None


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--db", default=str(DB))
    ap.add_argument("--out", default=str(OUT))
    ap.add_argument("--app-data", default="")
    ap.add_argument("--decisions", default=str(OUT / "profile-decisions.json"))
    # P25-B patch: the upstream generator hard-skips every site whose DB row is
    # nsfw=1 (``excluded_nsfw``).  ``--allow-adult`` keeps them and marks the
    # resulting profile metadata nsfw=true.  Default off = stock behaviour.
    ap.add_argument("--allow-adult", action="store_true")
    args = ap.parse_args()
    allow_adult = args.allow_adult

    db = sqlite3.connect(args.db)
    db.row_factory = sqlite3.Row
    local_paths = {
        r["full_name"]: Path(r["local_path"])
        for r in db.execute("SELECT full_name, local_path FROM repositories WHERE local_path <> ''")
    }
    natives = native_domains()

    rules = list(db.execute("SELECT * FROM source_rules"))
    by_rule_sites: dict[str, list[sqlite3.Row]] = defaultdict(list)
    for ws in db.execute(
        "SELECT ws.rule_id, w.* FROM website_sources ws JOIN websites w ON w.website_id = ws.website_id WHERE ws.rule_id IS NOT NULL"
    ):
        by_rule_sites[ws["rule_id"]].append(ws)

    cache: dict[tuple[str, str], str | None] = {}
    family_rules: dict[str, int] = defaultdict(int)
    pairs: list[tuple[str, sqlite3.Row, str, sqlite3.Row]] = []
    for rule in rules:
        fam = classify(rule, local_paths, cache)
        if not fam:
            continue
        family_rules[fam] += 1
        for site in by_rule_sites.get(rule["rule_id"], []):
            pairs.append((fam, rule, canonical_domain(site["domain"], site["base_domain"]), site))

    stats = {
        "raw_rule_family_pairs": len(pairs),
        "rules_with_family": dict(family_rules),
        "sites_seen": len({p[2] for p in pairs}),
        "excluded_nsfw": 0,
        "excluded_no_domain": 0,
        "excluded_native": 0,
        "excluded_duplicate_domain": 0,
    }

    nsfw_domains: set[str] = set()
    native_hit_domains: set[str] = set()
    eligible_domains: set[str] = set()
    for fam, rule, base_domain, site in pairs:
        if site["nsfw"]:
            if not allow_adult:
                stats["excluded_nsfw"] += 1
                if base_domain:
                    nsfw_domains.add(base_domain.lower().strip("."))
                continue
            if base_domain:
                nsfw_domains.add(base_domain.lower().strip("."))
        if not base_domain:
            stats["excluded_no_domain"] += 1
            continue
        domain = base_domain.lower().strip(".")
        if any(domain == d or domain.endswith("." + d) for d in natives):
            stats["excluded_native"] += 1
            native_hit_domains.add(domain)
            continue
        eligible_domains.add(domain)

    best: dict[str, tuple[int, str, sqlite3.Row, sqlite3.Row]] = {}
    for fam, rule, base_domain, site in pairs:
        if (site["nsfw"] and not allow_adult) or not base_domain:
            continue
        domain = base_domain.lower().strip(".")
        if domain in native_hit_domains:
            continue
        prio = FAMILY_PRIORITY[fam]
        cur = best.get(domain)
        if cur is None or prio < cur[0]:
            best[domain] = (prio, fam, rule, site)

    stats["excluded_duplicate_domain"] = len(eligible_domains - set(best))

    profiles = []
    for domain, (prio, fam, rule, site) in sorted(best.items()):
        profile_id = "auto-" + fam + "-" + re.sub(r"[^a-z0-9.-]+", "-", domain).strip("-")[:54]
        profiles.append(
            {
                "schema_version": SCHEMA_VERSION,
                "profile_id": profile_id,
                "family": fam,
                "domains": [domain],
                "base_url": site["url"] if site["url"].startswith("http") else "https://" + domain,
                "metadata": {
                    "name": (site["name"] or domain)[:256],
                    "language": (site["language"] or "unknown")[:32],
                    "region": (site["region"] or "")[:16],
                    "nsfw": bool(site["nsfw"]) if allow_adult else False,
                    "content_rating": "ADULT" if (allow_adult and site["nsfw"]) else "GENERAL",
                },
                "provenance": {"repos": [rule["repo"]], "files": [rule["path"]]},
                "license": rule["license"] or "unknown",
                "authorization_status": "unknown",
                "verification_status": "unverified",
                "enabled": False,
                "limits": {
                    "max_chapters": 1000,
                    "max_pages": 300,
                    "max_body_bytes": DEFAULT_BODY,
                    "timeout_seconds": DEFAULT_TIMEOUT,
                    "max_redirects": DEFAULT_REDIRECTS,
                },
            }
        )

    bundle = {
        "schema_version": SCHEMA_VERSION,
        "generated_at": datetime.now(timezone.utc).replace(microsecond=0).isoformat(),
        "generator": "build_profiles.py",
        "profiles": profiles,
    }
    apply_decisions(profiles, load_decisions(Path(args.decisions)), stats)
    raw = json.dumps(bundle, ensure_ascii=False, separators=(",", ":")).encode()
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    (out / "profiles-v1.json").write_bytes(raw)
    gz = gzip.compress(raw, mtime=0)
    (out / "profiles-v1.json.gz").write_bytes(gz)
    digest = hashlib.sha256(raw).hexdigest()
    (out / "profiles-v1.sha256").write_text(digest + "\n", encoding="utf-8")

    by_family: dict[str, int] = defaultdict(int)
    for p in profiles:
        by_family[p["family"]] += 1
    meta = {
        "generated_at": bundle["generated_at"],
        "schema_version": SCHEMA_VERSION,
        "profiles": len(profiles),
        "by_family": dict(by_family),
        "stats": stats,
        "sha256": digest,
        "bytes": len(raw),
        "gzip_bytes": len(gz),
    }
    (out / "profiles-meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=2), encoding="utf-8")

    with (out / "profiles-candidates.csv").open("w", newline="", encoding="utf-8") as fh:
        w = csv.writer(fh)
        w.writerow(["profile_id", "family", "domain", "name", "language", "nsfw", "license", "authorization", "verification", "enabled", "repo", "file"])
        for p in profiles:
            w.writerow([
                p["profile_id"], p["family"], p["domains"][0], p["metadata"]["name"],
                p["metadata"]["language"], p["metadata"]["nsfw"], p["license"],
                p["authorization_status"], p["verification_status"], p["enabled"],
                p["provenance"]["repos"][0], p["provenance"]["files"][0],
            ])

    if args.app_data:
        target = Path(args.app_data)
        target.mkdir(parents=True, exist_ok=True)
        (target / "profiles-v1.json.gz").write_bytes(gz)

    print(json.dumps(meta, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
