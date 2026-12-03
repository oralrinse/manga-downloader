#!/usr/bin/env python3
"""Shared loaders and identity primitives for the mvp2 data-consistency layer.

Every script under tools/mvp2/data imports this module. It is deliberately
stdlib-only so it runs with the WSL python3 the repo already uses.

Inputs (all read-only):
  catalog/data/catalog-v1.json.gz                     embedded snapshot
  docs/site-integration/inventory/site-inventory.csv  shipped inventory
  docs/site-integration/inventory/site-test-matrix.csv live test matrix
  docs/site-integration/inventory/content-overrides.csv
  docs/p25/ledger/alias-groups.csv                    p25 mirror groups
  grabber/registry.go                                 adapter mirror families
  ../../MangaResources/database/manga.db              upstream DB (mode=ro)

Nothing here writes to any of those paths. Outputs go to docs/mvp2/data/.
"""
from __future__ import annotations

import csv
import glob
import gzip
import hashlib
import io
import json
import os
import re
import sqlite3
import sys
import time
from datetime import datetime, timezone

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", ".."))
DATA_DIR = os.path.join(ROOT, "docs", "mvp2", "data")
CATALOG_PATH = os.path.join(ROOT, "catalog", "data", "catalog-v1.json.gz")
CATALOG_V2_PATH = os.path.join(DATA_DIR, "catalog-mvp2.json.gz")
INVENTORY_PATH = os.path.join(
    ROOT, "docs", "site-integration", "inventory", "site-inventory.csv"
)
MATRIX_PATH = os.path.join(
    ROOT, "docs", "site-integration", "inventory", "site-test-matrix.csv"
)
OVERRIDES_PATH = os.path.join(
    ROOT, "docs", "site-integration", "inventory", "content-overrides.csv"
)
ALIAS_PATH = os.path.join(ROOT, "docs", "p25", "ledger", "alias-groups.csv")
REGISTRY_PATH = os.path.join(ROOT, "grabber", "registry.go")
DB_PATH = os.path.abspath(
    os.path.join(ROOT, "..", "..", "MangaResources", "database", "manga.db")
)

# --- rating / hostname vocabulary (kept identical to build_inventory.py) ----
ADULT_HOST_WORDS = [
    "porn", "hentai", "hxntai", "xxx", "adult", "nsfw", "sex", "ero", "ecchi",
    "yaoi", "yuri", "doujin", "sukebe", "18plus", "18+", "r18", "lewdx", "lewd",
]
HOSTNAME_STRIP_RE = re.compile(r"[0-9]+$")

# Public suffixes that matter to this corpus. This is intentionally the union
# of build_inventory.py's 14-entry list and the suffixes p25/final_stats.py
# already had to special-case (free hosts). A host that equals one of these is
# a placeholder, not a site.
PUBLIC_SUFFIXES = {
    "com", "net", "org", "info", "biz", "xyz", "top", "site", "online", "club",
    "live", "app", "dev", "me", "tv", "cc", "io", "co", "to", "us", "uk", "fr",
    "de", "es", "it", "ru", "jp", "kr", "cn", "tw", "hk", "id", "ph", "th",
    "vn", "my", "sg", "in", "br", "mx", "ar", "pl", "nl", "se", "no", "fi",
    "dk", "cz", "sk", "hu", "ro", "bg", "gr", "pt", "tr", "ir", "il", "ae",
    "sa", "za", "au", "nz", "ca", "moe", "wiki", "fans", "art", "blog",
    "shop", "store", "press", "media", "world", "life", "zone", "space",
    "website", "fun", "icu", "vip", "loan", "work", "today", "mom", "life",
    "com.es", "org.es", "nom.es", "gob.es", "edu.es", "co.uk", "org.uk",
    "ac.uk", "co.jp", "ne.jp", "or.jp", "co.kr", "or.kr", "com.cn", "net.cn",
    "org.cn", "com.tw", "net.tw", "org.tw", "com.hk", "com.au", "net.au",
    "org.au", "co.nz", "co.id", "or.id", "web.id", "com.my", "com.sg",
    "com.br", "com.mx", "com.ar", "co.za", "github.io", "blogspot.com",
    "wixsite.com", "my.id", "pages.dev", "vercel.app", "netlify.app",
    "workers.dev", "herokuapp.com", "glitch.me", "repl.co", "gitbook.io",
    "substack.com", "wordpress.com", "tumblr.com", "weebly.com", "godaddysites.com",
}

MATRIX_STATUS_RANK = {
    "LIVE_DOWNLOAD_VERIFIED": 5,
    "LIVE": 5,
    "LIVE_HISTORICAL": 4,
    "BLOCKED": 3,
    "UNREACHABLE": 2,
    "ALIAS": 1,
}
STATUS_BUCKETS = ["LIVE", "HISTORICAL", "BLOCKED", "UNREACHABLE", "ALIAS"]

ACCESS_BY_CHECK = {
    "ok": "PUBLIC",
    "parked": "DEAD",
    "login": "LOGIN_REQUIRED",
    "captcha": "CAPTCHA",
    "http_403": "WAF_BLOCKED",
    "http_429": "CAPTCHA",
    "http_503": "UNKNOWN",
    "error": "UNKNOWN",
}


def fail(msg: str, code: int = 2) -> "NoReturn":
    print("ERROR: " + msg, file=sys.stderr)
    raise SystemExit(code)


def utcnow() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat()


def data_stamp() -> str:
    """Timestamp of the *newest input*, not of the wall clock.

    The generated documents are checksummed into `docs/mvp2/SHA256SUMS.txt`, so a
    wall-clock `generated_at` made every rebuild produce a different file and the
    manifest could never be verified. Stamping the newest input keeps the field
    meaningful ("the data is as fresh as this") and the output reproducible.
    """
    candidates = [os.path.join(ROOT, "docs/site-integration/inventory/site-test-matrix.csv")]
    candidates += sorted(glob.glob(os.path.join(ROOT, "docs/site-integration/raw", "*.jsonl")))
    db = os.path.join(
        "/mnt/h/PersonalComputerSoftware/Code/MangaResources/database/manga.db"
    )
    if os.path.exists(db):
        candidates.append(db)
    stamps = [os.path.getmtime(p) for p in candidates if os.path.exists(p)]
    if not stamps:
        return utcnow()
    return datetime.fromtimestamp(max(stamps), timezone.utc).replace(microsecond=0).isoformat()


def sha256_bytes(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def read_bytes(path: str) -> bytes:
    with open(path, "rb") as f:
        return f.read()


def read_json_gz(path: str):
    try:
        with gzip.open(path, "rb") as f:
            return json.loads(f.read().decode("utf-8"))
    except Exception as exc:  # noqa: BLE001 - report the actual file
        fail("cannot read %s: %s" % (path, exc))


def write_json_gz(path: str, obj) -> str:
    """Write deterministic gzip (mtime=0, sorted keys, UTF-8).

    Returns the sha256 of the *uncompressed* JSON bytes so callers can record
    a stable digest independent of gzip framing.
    """
    os.makedirs(os.path.dirname(path), exist_ok=True)
    raw = json.dumps(obj, ensure_ascii=False, sort_keys=True, indent=1).encode("utf-8")
    buf = io.BytesIO()
    with gzip.GzipFile(fileobj=buf, mode="wb", mtime=0) as gz:
        gz.write(raw)
    with open(path, "wb") as f:
        f.write(buf.getvalue())
    return sha256_bytes(raw)


def write_json(path: str, obj) -> str:
    os.makedirs(os.path.dirname(path), exist_ok=True)
    raw = json.dumps(obj, ensure_ascii=False, sort_keys=True, indent=2).encode("utf-8")
    with open(path, "wb") as f:
        f.write(raw)
    return sha256_bytes(raw)


def read_csv(path: str, required: list[str]) -> list[dict]:
    try:
        with open(path, "r", encoding="utf-8-sig", newline="") as f:
            rows = list(csv.DictReader(f))
    except Exception as exc:  # noqa: BLE001
        fail("cannot read %s: %s" % (path, exc))
    if not rows:
        fail("%s is empty" % path)
    missing = [c for c in required if c not in rows[0]]
    if missing:
        fail("%s is missing columns %s" % (path, missing))
    return rows


def write_csv(path: str, columns: list[str], rows: list[dict]) -> None:
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8", newline="") as f:
        w = csv.DictWriter(f, fieldnames=columns, extrasaction="ignore")
        w.writeheader()
        for row in rows:
            w.writerow({c: row.get(c, "") for c in columns})


# --- domain helpers ---------------------------------------------------------
def strip_www(host: str) -> str:
    host = (host or "").strip().lower().rstrip(".")
    return host[4:] if host.startswith("www.") else host


def host_from_url(url: str) -> str:
    if not url:
        return ""
    u = url.strip()
    if "://" not in u:
        u = "http://" + u
    try:
        from urllib.parse import urlsplit

        host = urlsplit(u).hostname or ""
    except ValueError:
        return ""
    return strip_www(host.rstrip("."))


def is_public_suffix(host: str) -> bool:
    host = strip_www(host)
    if host in PUBLIC_SUFFIXES:
        return True
    parts = host.split(".")
    return len(parts) == 2 and len(parts[-1]) == 2 and parts[0] in SECOND_LEVEL


SECOND_LEVEL = {
    "com", "net", "org", "co", "gov", "edu", "ac", "or", "ne", "go", "web",
    "my", "id", "biz", "info", "nom", "gob", "mil", "sch", "nhs", "police",
}


def registrable_domain(host: str) -> str:
    """Naive registrable domain using PUBLIC_SUFFIXES (no PSL dependency).

    Beyond the explicit suffix set, any ``<label>.<second-level>.<cc>`` is
    treated as a public suffix when the last label is a two-letter ccTLD and
    the middle label is a common second-level token (com.tr, com.ua, ...).
    This keeps the function honest for country domains that are not in the
    hard-coded list.
    """
    host = strip_www(host)
    if not host:
        return ""
    parts = host.split(".")
    if len(parts) <= 2:
        return host
    if len(parts) >= 3 and len(parts[-1]) == 2 and parts[-2] in SECOND_LEVEL:
        return ".".join(parts[-3:])
    # Longest suffix first so com.es / org.es / co.uk win over es / uk.
    for n in (3, 2):
        if ".".join(parts[-n:]) in PUBLIC_SUFFIXES:
            return ".".join(parts[-(n + 1):])
    return ".".join(parts[-2:])


def split_domains(value: str) -> list[str]:
    if not value:
        return []
    out = []
    for part in re.split(r"[;,\s]+", value):
        p = strip_www(part)
        if p and p not in out:
            out.append(p)
    return out


def norm_name(value: str) -> str:
    if not value:
        return ""
    value = value.lower()
    value = value.replace("’", "'").replace("–", "-").replace("—", "-")
    return re.sub(r"[^a-z0-9]+", "", value)


def title_matches(title: str, name: str) -> bool:
    """Loose corroboration only (never used as sole evidence)."""
    a, b = norm_name(title), norm_name(name)
    if len(a) < 4 or len(b) < 4:
        return False
    return a in b or b in a


def adult_hostname_token(host: str) -> tuple[str, str]:
    """Return (token, first-label) when the first label carries an ADULT word."""
    host = strip_www(host)
    if not host:
        return "", ""
    first = host.split(".")[0]
    bare = HOSTNAME_STRIP_RE.sub("", first)
    tokens = re.split(r"[^a-z0-9+]+", bare)
    for tok in tokens:
        if not tok:
            continue
        if tok in ADULT_HOST_WORDS:
            return tok, first
        # 18+ survives the split above as "18+"; handle glued forms too.
        for word in ADULT_HOST_WORDS:
            if word in ("18+", "r18", "18plus") and word in bare:
                return word, first
    return "", first


# --- loaders ----------------------------------------------------------------
def load_catalog() -> tuple[dict, bytes, str]:
    raw = read_bytes(CATALOG_PATH)
    try:
        obj = json.loads(gzip.decompress(raw).decode("utf-8"))
    except Exception as exc:  # noqa: BLE001
        fail("cannot parse %s: %s" % (CATALOG_PATH, exc))
    for key in ("schema_version", "sites", "rules", "repos", "source"):
        if key not in obj:
            fail("catalog snapshot missing key %r" % key)
    if not isinstance(obj["sites"], list) or len(obj["sites"]) != 3627:
        fail("catalog site count is %r, expected 3627" % len(obj.get("sites", [])))
    return obj, raw, sha256_bytes(raw)


def load_inventory() -> tuple[list[dict], bytes, str]:
    raw = read_bytes(INVENTORY_PATH)
    rows = read_csv(INVENTORY_PATH, ["site_id", "primary_domain", "content_rating"])
    if len(rows) != 3379:
        fail("inventory row count is %d, expected 3379" % len(rows))
    if len({r["site_id"] for r in rows}) != len(rows):
        fail("inventory site_id is not unique")
    return rows, raw, sha256_bytes(raw)


def load_matrix() -> tuple[list[dict], bytes, str, float]:
    """Read the live matrix defensively: another agent may be rewriting it."""
    last = None
    for attempt in range(4):
        try:
            raw = read_bytes(MATRIX_PATH)
            text = raw.decode("utf-8-sig")
            rows = list(csv.DictReader(io.StringIO(text)))
            if not rows:
                raise ValueError("empty matrix")
            if "domain" not in rows[0] or "status" not in rows[0]:
                raise ValueError("matrix missing domain/status columns")
            domains = [r.get("domain", "").strip().lower() for r in rows]
            if any(not d for d in domains):
                raise ValueError("matrix has an empty domain")
            if len(set(domains)) != len(domains):
                dup = sorted({d for d in domains if domains.count(d) > 1})
                raise ValueError("matrix has duplicate domains: %s" % dup[:5])
            mtime = os.path.getmtime(MATRIX_PATH)
            return rows, raw, sha256_bytes(raw), mtime
        except Exception as exc:  # noqa: BLE001
            last = exc
            time.sleep(0.5 * (attempt + 1))
    fail("cannot read a consistent %s: %s" % (MATRIX_PATH, last))


def load_alias_groups() -> tuple[list[dict], bytes, str]:
    raw = read_bytes(ALIAS_PATH)
    rows = read_csv(ALIAS_PATH, ["group_id", "canonical_domain", "member_domains", "evidence"])
    if len(rows) < 3000:
        fail("alias-groups has only %d rows; expected ~3438" % len(rows))
    return rows, raw, sha256_bytes(raw)


def load_overrides() -> tuple[dict, bytes, str]:
    raw = read_bytes(OVERRIDES_PATH)
    rows = read_csv(OVERRIDES_PATH, ["domain", "content_rating", "age_gate", "access_status"])
    by_domain = {}
    for r in rows:
        d = strip_www(r["domain"])
        if d in by_domain:
            fail("duplicate override for %s" % d)
        by_domain[d] = r
    return by_domain, raw, sha256_bytes(raw)


def parse_registry_families() -> tuple[list[dict], bytes, str]:
    """Extract (ID, Name, Domains[]) from grabber/registry.go.

    The Go file is the source of truth for which domains one adapter claims.
    Only adapters with >1 domain are mirror families; generic adapters are
    filtered by the caller (plain-html-browser must never merge sites).
    """
    raw = read_bytes(REGISTRY_PATH)
    text = raw.decode("utf-8")
    pattern = re.compile(
        r'\{\s*ID:\s*"([^"]+)"\s*,\s*Name:\s*"([^"]+)"[^{}]*?'
        r'Domains:\s*\[\]string\{([^}]*)\}',
        re.S,
    )
    families = []
    for m in pattern.finditer(text):
        adapter_id, name, body = m.group(1), m.group(2), m.group(3)
        domains = [strip_www(x) for x in re.findall(r'"([^"]+)"', body)]
        families.append({"id": adapter_id, "name": name, "domains": domains})
    if len(families) < 40:
        fail("parsed only %d adapters from %s" % (len(families), REGISTRY_PATH))
    return families, raw, sha256_bytes(raw)


def load_db() -> tuple[dict, dict, str]:
    """Load websites and check_results read-only. Returns (sites, checks, sha)."""
    if not os.path.exists(DB_PATH):
        fail("upstream DB not found at %s" % DB_PATH)
    sha = sha256_file(DB_PATH)
    try:
        con = sqlite3.connect("file:%s?mode=ro" % DB_PATH, uri=True)
    except sqlite3.Error as exc:
        fail("cannot open DB %s read-only: %s" % (DB_PATH, exc))
    con.row_factory = sqlite3.Row
    con.execute("PRAGMA query_only=1")
    try:
        sites = {
            r["website_id"]: dict(r)
            for r in con.execute(
                "SELECT website_id,name,aliases,url,domain,base_domain,nsfw,"
                "check_status,http_status,final_url,title,last_checked FROM websites"
            )
        }
        checks = {
            r["website_id"]: dict(r)
            for r in con.execute(
                "SELECT id,website_id,checked_at,method,dns_ok,https_ok,http_status,"
                "final_url,redirects,title,elapsed_ms,parked,login_required,captcha,error "
                "FROM check_results"
            )
        }
    except sqlite3.Error as exc:
        fail("cannot query DB %s: %s" % (DB_PATH, exc))
    finally:
        con.close()
    if len(sites) != 3627 or len(checks) != 3627:
        fail("DB row counts websites=%d check_results=%d, expected 3627/3627"
             % (len(sites), len(checks)))
    return sites, checks, sha


def db_domain_index(sites: dict) -> dict:
    """domain -> website_id, preferring exact rows over base_domain aliases."""
    idx = {}
    for wid, s in sites.items():
        d = strip_www(s["domain"] or "")
        if d:
            idx.setdefault(d, wid)
    return idx


def matrix_bucket(status: str) -> str:
    s = (status or "").strip().upper()
    if s.startswith("LIVE_HISTORICAL"):
        return "HISTORICAL"
    if s.startswith("LIVE"):
        return "LIVE"
    if s in ("BLOCKED", "UNREACHABLE", "ALIAS"):
        return s
    return ""


def matrix_rank(status: str) -> int:
    s = (status or "").strip().upper()
    if s in MATRIX_STATUS_RANK:
        return MATRIX_STATUS_RANK[s]
    if s.startswith("LIVE_HISTORICAL"):
        return 4
    if s.startswith("LIVE"):
        return 5
    return 0


def parse_aliases(raw: str) -> list[str]:
    if not raw:
        return []
    try:
        val = json.loads(raw)
    except (ValueError, TypeError):
        return split_domains(raw)
    out = []
    if isinstance(val, list):
        for x in val:
            d = strip_www(str(x))
            if d and d not in out:
                out.append(d)
    elif isinstance(val, str):
        out = split_domains(val)
    return out


def file_info(path: str) -> dict:
    return {
        "path": os.path.relpath(path, ROOT),
        "sha256": sha256_file(path),
        "bytes": os.path.getsize(path),
    }
