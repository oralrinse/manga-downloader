#!/usr/bin/env python3
"""Regenerate the site coverage CSVs from recorded download evidence.

Single source of truth rule (P14-C6): the matrix, the inventory and the error
list are *derived* files. They are computed here from the raw JSONL ledgers in
``docs/site-integration/raw/`` plus the frozen baseline matrix of 2026-11-29
(``inventory/site-baseline-2026-11-29.csv``), and never hand-edited afterwards.

Evidence rules
--------------
* A site counts as ``LIVE_DOWNLOAD_VERIFIED`` only when a record with
  ``verify_exit == 0`` and at least one page downloaded exists in one of the
  recorded rounds (p14, p15, p16). The ``round`` and ``evidence_date`` columns
  say which round produced the evidence, and the summary breaks the count down
  per round: a site verified in p14 is still a real capability, but it is not
  this round's evidence and the summary never presents it as such.
* Rows inherited from the baseline whose site was never re-tested become
  ``LIVE_HISTORICAL_2026-11-29``: they are history, not verified capability.
* ``cbz_on_disk`` says whether the recorded CBZ can still be re-examined
  (``yes``), only exists in the hash-verified evidence archive (``archived``),
  or is gone (``missing``).
* ``l8`` is set only for sites that also appear in a regression ledger with
  ``l8 == true`` and no differing pages between the two independent runs.

Usage: python3 tools/site-matrix/gen_matrix.py [--check]
  --check  exit non-zero if the on-disk CSVs differ from freshly generated data
"""
from __future__ import annotations

import argparse
import csv
import glob
import json
import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SITE = os.path.join(ROOT, "docs", "site-integration")
RAW = os.path.join(SITE, "raw")
INV = os.path.join(SITE, "inventory")
ERR = os.path.join(SITE, "errors")

BASELINE = os.path.join(INV, "site-baseline-2026-11-29.csv")
# P25.1: the matrix carries a content-rating column so adult rows are labelled
# in the published table instead of being invisible. The classification is
# rendered by tools/site-audit/build_inventory.py; run that first.
CLASSIFICATION = os.path.join(INV, "site-inventory.csv")
MATRIX = os.path.join(INV, "site-test-matrix.csv")
INVENTORY = os.path.join(INV, "site-coverage.csv")
ERRORS = os.path.join(ERR, "site-errors.csv")
SUMMARY = os.path.join(INV, "matrix-summary.txt")
ARCHIVE_GLOB = "cbz-archive-*.csv"

CURRENT_ROUND = "mvp2e-20261204"
# Every round that produced real CLI evidence. Rows are LIVE when one of
# these rounds has a record, but the summary reports the per-round split so
# that earlier rounds are never counted as this round's work.
VERIFIED_ROUNDS = {
    "p14-2026-11-30",
    "p15-2026-11-30",
    "p16-2026-12-01",
    "p18-2026-12-01",
    "p19-2026-12-01",
    "p20-2026-12-02",
    "p21-2026-12-02",
    "p22-2026-12-02",
    "p23-20261203",
    "p24-20261203",
    "p25-20261203",
    "mvp-20261203",
    "mvp2-20261203",
    "mvp2b-20261203",
    "mvp2c-20261203",
    "mvp2d-20261204",
    "mvp2e-20261204",
}
CURRENT_ROUND_DATE = "2026-12-04"

ADAPTER_NAMES = {
    "mangapark": "Mangapark", "mangitto": "Mangitto", "keyoapp": "Keyoapp",
    "baozimh": "Baozimh", "renrensm": "Renrensm", "guya": "Guya",
    "mangalib": "Mangalib", "mangahere": "Mangahere", "mangadex": "Mangadex",
    "comix": "Comix", "teamshadowi": "Teamshadowi", "taiyo": "Taiyo",
    "kencomics": "Kencomics", "bigsolo": "Bigsolo", "bluesolo": "Bluesolo",
}

MATRIX_FIELDS = [
    "domain", "content_rating", "adapter", "family", "baseline_status", "status", "l7", "l8",
    "evidence_level", "evidence_date", "round", "latest_result", "runs", "last_run",
    "pages_downloaded", "cbz_bytes", "cbz_sha256", "cbz_on_disk",
    "verify_exit", "network", "overlay_required", "source", "notes",
]


def build_rating_lookup():
    """Map a matrix host to its content rating, alias- and base-domain-aware.

    The matrix is keyed by host (``www.pornhwaz.com``) while the inventory is
    keyed by registrable domain, so a direct hit is tried first, then the row's
    aliases, then the base domain. Anything unknown stays UNKNOWN rather than
    being guessed.
    """
    exact, base = {}, {}

    def base_of(host: str) -> str:
        host = host.lower().strip().strip(".")
        parts = host.split(".")
        if len(parts) <= 2:
            return host
        # Good enough for the suffixes this dataset actually contains; the
        # inventory already resolved the hard cases for us.
        two = ".".join(parts[-2:])
        if two in {"co.uk", "org.uk", "com.tr", "com.br", "com.au", "com.cn",
                   "com.tw", "co.jp", "co.kr", "co.id", "my.id", "org.es",
                   "com.es", "com.mx", "com.ar", "web.id", "or.id", "ac.id"}:
            return ".".join(parts[-3:])
        return two

    if not os.path.exists(CLASSIFICATION):
        return lambda host: "UNKNOWN"
    with open(CLASSIFICATION, encoding="utf-8") as fh:
        for row in csv.DictReader(fh):
            dom = (row.get("primary_domain") or "").lower()
            if not dom:
                continue
            rating = row.get("content_rating") or "UNKNOWN"
            exact[dom] = rating
            for alt in (row.get("alt_domains") or "").split(";"):
                alt = alt.strip().lower()
                if alt:
                    exact.setdefault(alt, rating)
            bd = base_of(dom)
            if base.get(bd) != "ADULT":
                base[bd] = rating

    def rating_of(host: str) -> str:
        host = (host or "").lower().strip()
        if host.startswith("www."):
            host = host[4:]
        if host in exact:
            return exact[host]
        return base.get(base_of(host), "UNKNOWN")

    return rating_of


def load_jsonl(pattern: str) -> list[dict]:
    recs = []
    for path in sorted(glob.glob(os.path.join(RAW, pattern))):
        for lineno, line in enumerate(open(path, encoding="utf-8"), 1):
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError as exc:
                print(f"{path}:{lineno}: {exc}", file=sys.stderr)
                continue
            rec["_src"] = os.path.basename(path)
            recs.append(rec)
    return recs


def domain_of(rec: dict) -> str:
    dom = (rec.get("host") or rec.get("site") or rec.get("domain") or "").lower().strip()
    # www. is a host alias, never a separate site: twmanga.com and
    # www.twmanga.com are the same content source.
    return dom[4:] if dom.startswith("www.") else dom


def record_round(rec: dict) -> str:
    # Records written by the merge step carry their round explicitly; older
    # ledgers predate the field, so fall back to the campaign start date.
    if rec.get("round"):
        return rec["round"]
    ts = (rec.get("timestamp") or "")[:10]
    if ts >= "2026-12-02":
        return "p21-2026-12-02"
    if ts >= "2026-12-01":
        return "p16-2026-12-01"
    if ts >= "2026-11-30":
        return "p14-2026-11-30"
    return "2026-11-29"


def level_of(rec: dict) -> int:
    marker = (rec.get("status") or "").upper()
    if marker in ("BLOCKED", "L0", "ALIAS"):
        return 0
    if rec.get("verify_exit") == 0 and int(rec.get("pages_downloaded") or 0) > 0:
        return 7
    if rec.get("exit") == 0 and int(rec.get("images_ok") or 0) > 0:
        return 6
    if rec.get("status") == "L5" or rec.get("pages_expected"):
        return 5
    if rec.get("status") == "L3":
        return 3
    if rec.get("status") == "L2":
        return 2
    return 1


def load_archive() -> dict[str, dict]:
    """sha256 -> archive row, so CBZ evidence stays checkable after /tmp is gone."""
    out = {}
    for path in sorted(glob.glob(os.path.join(RAW, ARCHIVE_GLOB))):
        for row in csv.DictReader(open(path, encoding="utf-8")):
            row["_src"] = os.path.basename(path)
            out[row["cbz_sha256"]] = row
    return out


def cbz_state(rec: dict, archive: dict[str, dict]) -> str:
    path = rec.get("cbz_path") or ""
    if path and os.path.exists(path):
        return "yes"
    sha = rec.get("cbz_sha256") or ""
    if sha and sha in archive:
        row = archive[sha]
        name = row.get("archive_name", "")
        directory = row.get("archive_dir", "p14-20261130")
        archived = os.path.join(
            ROOT, "..", "..", "artifacts", "manga-downloader-cbz", directory, name
        )
        if name and os.path.exists(archived):
            return "archived"
        return "archived-index-only"
    if not path:
        return "no-path"
    return "missing"


def adapter_name(rec: dict) -> str:
    raw = (rec.get("adapter") or "").strip()
    key = raw.rsplit("/", 1)[-1]
    if key.endswith(".go"):
        key = key[:-3]
    key = key.lower()
    return ADAPTER_NAMES.get(key, raw)


def best_records(recs: list[dict]) -> dict[str, dict]:
    """Newest, highest-level record per domain; keep the older ones as runs."""
    by_domain: dict[str, dict] = {}
    for rec in recs:
        dom = domain_of(rec)
        if not dom:
            continue
        lvl, pages = level_of(rec), int(rec.get("pages_downloaded") or 0)
        cur = by_domain.get(dom)
        key = (lvl, pages, rec.get("timestamp", ""))
        if cur is None:
            by_domain[dom] = {"level": lvl, "size": pages, "rec": rec, "runs": 1}
            continue
        cur_key = (cur["level"], cur["size"], cur["rec"].get("timestamp", ""))
        if key >= cur_key:
            by_domain[dom] = {"level": lvl, "size": pages, "rec": rec, "runs": cur["runs"] + 1}
        else:
            cur["runs"] += 1
    return by_domain


def l8_domains() -> dict[str, dict]:
    out = {}
    for rec in load_jsonl("regression-*.jsonl"):
        if rec.get("l8") and not rec.get("differing_pages"):
            out[domain_of(rec)] = rec
    return out


def latest_marks(recs: list[dict]) -> dict[str, dict]:
    """Newest observation per domain, whatever its outcome.

    best_records() keeps the *strongest* evidence, which is what L7/L8 mean.
    A site that succeeded in P15 and answers 523 in P18 is still a verified
    site, but the matrix must not pretend the last attempt worked: this
    records the newest attempt so the row can say "LIVE, regressed on
    <date>" instead of silently showing the old success.
    """
    out: dict[str, dict] = {}
    for rec in recs:
        dom = domain_of(rec)
        if not dom:
            continue
        ts = rec.get("timestamp", "")
        prev = out.get(dom)
        if prev is not None and ts < prev["timestamp"]:
            continue
        status = (rec.get("status") or "").upper()
        if rec.get("verify_exit") == 0 and int(rec.get("pages_downloaded") or 0) > 0:
            outcome = "downloaded"
        elif status:
            outcome = status.lower()
        elif rec.get("exit") not in (None, 0):
            outcome = f"failed (exit {rec.get('exit')})"
        else:
            outcome = "unknown"
        out[dom] = {
            "timestamp": ts,
            "round": record_round(rec),
            "outcome": outcome,
            "error": (rec.get("error") or "")[:160],
        }
    return out


def main() -> int:
    archive = load_archive()
    rating_of = build_rating_lookup()
    recs = load_jsonl("downloads-*.jsonl")
    by_domain = best_records(recs)
    latest = latest_marks(recs)
    stable = l8_domains()
    baseline = list(csv.DictReader(open(BASELINE, encoding="utf-8")))

    baseline_level = {"LIVE_DOWNLOAD_VERIFIED": 7, "PARTIAL": 5, "IDENTIFIED": 2, "UNREACHABLE": 0}

    rows, seen = [], set()
    for base in baseline:
        dom = base["domain"].strip().lower()
        seen.add(dom)
        hit = by_domain.get(dom)
        rec = hit["rec"] if hit else {}
        current = bool(hit) and record_round(rec) in VERIFIED_ROUNDS
        level = hit["level"] if current else baseline_level.get(base.get("status", ""), 0)

        marker = (rec.get("status") or "").upper()
        pages = int(rec.get("pages_downloaded") or 0)
        if current and level == 7:
            status = "LIVE_DOWNLOAD_VERIFIED"
        elif current and marker == "ALIAS":
            # Serves nothing itself: every path redirects elsewhere, so it is
            # never a separate content source and must not inflate the L7 count.
            status = "ALIAS"
        elif current and pages > 0:
            # Some pages really arrived: partial capability, not an external
            # wall. The note records what is still missing.
            status = "PARTIAL"
        elif current and marker == "BLOCKED":
            status = "BLOCKED"
        elif current and level >= 5:
            status = "PARTIAL"
        elif current:
            status = "IDENTIFIED"
        elif base.get("status") == "LIVE_DOWNLOAD_VERIFIED":
            status = "LIVE_HISTORICAL_2026-11-29"
        else:
            status = base.get("status", "IDENTIFIED")

        l8 = dom in stable and status == "LIVE_DOWNLOAD_VERIFIED"
        mark = latest.get(dom)
        latest_result = f"{mark['outcome']} @ {mark['round']}" if mark else ""
        if mark and mark["outcome"] not in ("downloaded",) and status == "LIVE_DOWNLOAD_VERIFIED":
            latest_result += " (verified earlier; last attempt did not download)"
        rows.append({
            "domain": base["domain"],
            "content_rating": rating_of(base["domain"]),
            "adapter": adapter_name(rec) if current else base.get("adapter", ""),
            "family": base.get("category", ""),
            "baseline_status": base.get("status", ""),
            "status": status,
            "l7": "yes" if status == "LIVE_DOWNLOAD_VERIFIED" else "no",
            "l8": "yes" if l8 else "no",
            "evidence_level": level,
            "evidence_date": (rec.get("timestamp", "")[:10] if current else "2026-11-29"),
            "round": record_round(rec) if current else "2026-11-29",
            "latest_result": latest_result,
            "runs": hit["runs"] if hit else 0,
            "last_run": rec.get("timestamp", "") if current else "",
            "pages_downloaded": rec.get("pages_downloaded", "") if current else base.get("pages", ""),
            "cbz_bytes": rec.get("cbz_bytes", "") if current else base.get("cbz_bytes", ""),
            "cbz_sha256": rec.get("cbz_sha256", "") if current else base.get("sha256", ""),
            "cbz_on_disk": cbz_state(rec, archive) if current else "not-retained",
            "verify_exit": rec.get("verify_exit", "") if current else base.get("verify_exit", ""),
            "network": rec.get("network", "") if current else "audited-2026-11-29",
            "overlay_required": rec.get("overlay_required", "") if current else "",
            "source": rec.get("_src", "") if current else "site-baseline-2026-11-29",
            "notes": (rec.get("error") or rec.get("notes", "")) if current else (base.get("notes") or base.get("error_code", "")),
        })

    for dom, hit in sorted(by_domain.items()):
        if dom in seen:
            continue
        rec = hit["rec"]
        current = record_round(rec) in VERIFIED_ROUNDS
        level = hit["level"]
        if not current:
            continue
        status = "LIVE_DOWNLOAD_VERIFIED" if level == 7 else ("BLOCKED" if rec.get("status") == "BLOCKED" else ("PARTIAL" if level >= 5 else "IDENTIFIED"))
        mark = latest.get(dom)
        latest_result = f"{mark['outcome']} @ {mark['round']}" if mark else ""
        if mark and mark["outcome"] != "downloaded" and status == "LIVE_DOWNLOAD_VERIFIED":
            latest_result += " (verified earlier; last attempt did not download)"
        rows.append({
            "domain": dom, "content_rating": rating_of(dom),
            "adapter": adapter_name(rec), "family": "",
            "baseline_status": "NOT_IN_BASELINE", "status": status,
            "l7": "yes" if status == "LIVE_DOWNLOAD_VERIFIED" else "no",
            "l8": "yes" if dom in stable and status == "LIVE_DOWNLOAD_VERIFIED" else "no",
            "evidence_level": level, "evidence_date": rec.get("timestamp", "")[:10],
            "round": record_round(rec), "latest_result": latest_result, "runs": hit["runs"], "last_run": rec.get("timestamp", ""),
            "pages_downloaded": rec.get("pages_downloaded", ""), "cbz_bytes": rec.get("cbz_bytes", ""),
            "cbz_sha256": rec.get("cbz_sha256", ""), "cbz_on_disk": cbz_state(rec, archive),
            "verify_exit": rec.get("verify_exit", ""), "network": rec.get("network", ""),
            "overlay_required": rec.get("overlay_required", ""), "source": rec.get("_src", ""),
            "notes": rec.get("error") or rec.get("notes", ""),
        })

    rows.sort(key=lambda r: (r["status"] != "LIVE_DOWNLOAD_VERIFIED", r["domain"]))

    matrix_text = render_csv(MATRIX_FIELDS, rows)
    inv_fields = ["domain", "adapter", "family", "status", "l7", "l8", "evidence_level", "evidence_date",
                  "runs", "last_run", "pages_downloaded", "cbz_bytes", "cbz_sha256", "cbz_on_disk",
                  "verify_exit", "network", "overlay_required", "source", "notes"]
    inv_text = render_csv(inv_fields, rows)
    err_fields = ["domain", "adapter", "status", "network", "last_run", "error", "source"]
    err_rows = [dict(r, error=(r["notes"] or "").strip()) for r in rows
                if r["status"] in ("BLOCKED", "UNREACHABLE", "PARTIAL")]
    err_text = render_csv(err_fields, err_rows)

    counts: dict[str, int] = {}
    for r in rows:
        counts[r["status"]] = counts.get(r["status"], 0) + 1
    l7 = sum(1 for r in rows if r["l7"] == "yes")
    l8 = sum(1 for r in rows if r["l8"] == "yes")
    fresh_hashes = {r["cbz_sha256"] for r in rows if r["l7"] == "yes" and r["cbz_sha256"]}
    live_by_rating: dict[str, int] = {}
    for r in rows:
        if r["l7"] == "yes":
            live_by_rating[r["content_rating"]] = live_by_rating.get(r["content_rating"], 0) + 1
    summary = [
        "Generated by tools/site-matrix/gen_matrix.py from docs/site-integration/raw/*.jsonl.",
        f"rows: {len(rows)}",
        f"LIVE_DOWNLOAD_VERIFIED (any recorded round): {l7}",
        "  by content rating: " + ", ".join(
            f"{k}={v}" for k, v in sorted(live_by_rating.items())),
        "  by round: " + ", ".join(
            f"{r}={n}" for r, n in sorted(
                (round_name, sum(1 for row in rows
                                 if row["l7"] == "yes"
                                 and row["round"] == round_name))
                for round_name in VERIFIED_ROUNDS)) + f", current round {CURRENT_ROUND}="
        + str(sum(1 for row in rows if row["l7"] == "yes" and row["round"] == CURRENT_ROUND)),
        f"LIVE_HISTORICAL_2026-11-29: {counts.get('LIVE_HISTORICAL_2026-11-29', 0)}",
        f"BLOCKED: {counts.get('BLOCKED', 0)}  PARTIAL: {counts.get('PARTIAL', 0)}  "
        f"IDENTIFIED: {counts.get('IDENTIFIED', 0)}  UNREACHABLE: {counts.get('UNREACHABLE', 0)}  "
        f"ALIAS: {counts.get('ALIAS', 0)}",
        f"L8 (two independent runs, identical page hashes): {l8}",
        f"distinct CBZ hashes among L7 rows: {len(fresh_hashes)}",
    ]
    # A verified site whose newest attempt failed is a regression, not a
    # capability. Keep it LIVE (the archive is real) but say so here.
    regressed = [r for r in rows
                 if r["l7"] == "yes" and "last attempt did not download" in r["latest_result"]]
    if regressed:
        summary.append("LIVE but last attempt failed: " + ", ".join(
            f"{r['domain']} ({r['latest_result'].split(' (')[0]})" for r in regressed))
    summary += [
        "",
        "L7 rows:",
    ]
    for r in rows:
        if r["l7"] == "yes":
            summary.append(f"  {r['domain']}: {r['pages_downloaded']} pages, {r['cbz_bytes']} B, "
                           f"{r['cbz_sha256'][:16]}…, cbz_on_disk={r['cbz_on_disk']}, l8={r['l8']}")
    summary_text = "\n".join(summary) + "\n"

    check = "--check" in sys.argv
    outputs = [(MATRIX, matrix_text), (INVENTORY, inv_text), (ERRORS, err_text), (SUMMARY, summary_text)]
    diffs = []
    for path, text in outputs:
        old = open(path, encoding="utf-8", newline="").read() if os.path.exists(path) else ""
        if old != text:
            diffs.append(path)
            if not check:
                with open(path, "w", encoding="utf-8", newline="") as fh:
                    fh.write(text)
    print(summary_text)
    if check:
        if diffs:
            print("STALE:", ", ".join(os.path.relpath(p, ROOT) for p in diffs))
            return 1
        print("matrix is up to date")
        return 0
    print(f"updated {len(diffs)} file(s)" if diffs else "no changes")
    return 0


def render_csv(fields: list[str], rows: list[dict]) -> str:
    import io
    buf = io.StringIO()
    w = csv.DictWriter(buf, fieldnames=fields, extrasaction="ignore", lineterminator="\n")
    w.writeheader()
    for row in rows:
        w.writerow({k: row.get(k, "") for k in fields})
    return buf.getvalue()


if __name__ == "__main__":
    raise SystemExit(main())
