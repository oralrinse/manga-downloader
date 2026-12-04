#!/usr/bin/env python3
"""Build a repaired access-status dataset from the check_results realignment.

The upstream research database `MangaResources/database/manga.db` has a real
defect: `check_results.final_url` was joined onto rows by position rather than by
site, so most rows describe some other site's fetch. The database is not ours to
rewrite, so this script publishes an independent, traceable repair instead:

  docs/mvp2/data/repaired-access-status.csv   one row per check_results row
  docs/mvp2/data/upstream-diff.md             what is wrong and what this does

Inputs (read-only):
  docs/mvp2/data/realign.csv                  per-check realignment evidence
  docs/mvp2/data/realign-summary.json         aggregate metrics
  docs/site-integration/inventory/site-inventory.csv   our own probe state

Rules, deliberately conservative:
  * only an `aligned` or `realigned` check may produce a status other than UNKNOWN
  * a status never overrides our own inventory probe; it is published beside it
  * UNKNOWN stays UNKNOWN; nothing is inferred from a host name
"""

from __future__ import annotations

import csv
import json
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[3]
DATA = ROOT / "docs/mvp2/data"
INVENTORY = ROOT / "docs/site-integration/inventory/site-inventory.csv"

OUT_CSV = DATA / "repaired-access-status.csv"
OUT_MD = DATA / "upstream-diff.md"

# Titles that name a parking page or a dead host. Kept as a list of exact
# substrings seen in the captured data, not as a broad heuristic: a false DEAD
# would be worse than an honest UNKNOWN.
PARKED_TITLES = (
    "domain is for sale",
    "buy this domain",
    "domain parking",
    "this domain has expired",
    "site not found",
    "account suspended",
)


def access_from_http(code: int, title: str) -> str:
    """Map an HTTP result onto the same vocabulary the Go classifier uses."""
    lower = (title or "").lower()
    if any(word in lower for word in PARKED_TITLES):
        return "DEAD"
    if code == 0:
        return "UNKNOWN"
    if code in (401, 403, 451):
        return "WAF_BLOCKED"
    if code == 402:
        return "PAYWALL"
    if code in (404, 410):
        return "DEAD"
    if code == 429:
        return "CAPTCHA"
    if 200 <= code < 300:
        return "PUBLIC"
    return "UNKNOWN"


def load_inventory() -> dict[str, dict]:
    rows: dict[str, dict] = {}
    if not INVENTORY.exists():
        return rows
    with INVENTORY.open(encoding="utf-8", newline="") as fh:
        for row in csv.DictReader(fh):
            key = (row.get("primary_domain") or "").lower()
            if key:
                rows[key] = row
    return rows


def main() -> int:
    realign_path = DATA / "realign.csv"
    summary_path = DATA / "realign-summary.json"
    if not realign_path.exists() or not summary_path.exists():
        print(f"missing {realign_path} or {summary_path}; run data/build_all.py first", file=sys.stderr)
        return 1

    summary = json.loads(summary_path.read_text(encoding="utf-8"))
    inventory = load_inventory()

    rows = []
    counts: dict[str, int] = {}
    with realign_path.open(encoding="utf-8", newline="") as fh:
        for rec in csv.DictReader(fh):
            status = (rec.get("status") or "unknown").lower()
            try:
                code = int(rec.get("http_status") or 0)
            except ValueError:
                code = 0
            if status in ("aligned", "realigned"):
                repaired = access_from_http(code, rec.get("title") or "")
            else:
                # An unresolved row cannot describe any site, so it cannot assert
                # an access state either.
                repaired = "UNKNOWN"
            inv = inventory.get((rec.get("resolved_domain") or "").lower(), {})
            rows.append(
                {
                    "check_id": rec.get("check_id", ""),
                    "website_id": rec.get("resolved_website_id") or rec.get("assigned_website_id", ""),
                    "domain": rec.get("resolved_domain") or rec.get("assigned_domain", ""),
                    "final_host": rec.get("final_host", ""),
                    "upstream_check_status": inv.get("check_status", ""),
                    "upstream_final_url": rec.get("final_url", ""),
                    "resolved_domain": rec.get("resolved_domain", ""),
                    "realign_status": status,
                    "realign_reason": rec.get("reason", ""),
                    "access_status_repaired": repaired,
                    "evidence": rec.get("evidence", ""),
                    "confidence": rec.get("confidence", ""),
                }
            )
            counts[repaired] = counts.get(repaired, 0) + 1

    OUT_CSV.parent.mkdir(parents=True, exist_ok=True)
    with OUT_CSV.open("w", encoding="utf-8", newline="") as fh:
        writer = csv.DictWriter(fh, fieldnames=list(rows[0].keys()))
        writer.writeheader()
        writer.writerows(rows)

    total = len(rows)
    unknown = counts.get("UNKNOWN", 0)
    metrics = summary.get("misjoin_metrics", {})
    status = summary.get("status", {})
    lines = [
        "# Upstream `check_results` defect, and the repaired dataset",
        "",
        "The research database (`MangaResources/database/manga.db`) is read-only for this",
        "project. Its `check_results` table has a real join defect, so any `access_status`",
        "derived from it is a lower bound, not a fact.",
        "",
        "## What is wrong",
        "",
        f"- `check_results` rows: {summary.get('total_checks', 'UNKNOWN')}",
        f"- non-null `final_url`: {metrics.get('non_null_final_url', 'UNKNOWN')}",
        f"- `final_url` naming another row's exact domain: {metrics.get('host_other_exact_domain', 'UNKNOWN')}",
        f"- `final_url` naming a host under another row's base domain: {metrics.get('host_other_base_domain', 'UNKNOWN')}",
        f"- `final_url` naming the row's own host: {metrics.get('host_self', 'UNKNOWN')}",
        "",
        "A positional join means row N's fetch result is stored on row M. Re-alignment",
        "recovers the intended row where the evidence is unambiguous:",
        "",
        f"- aligned: {status.get('aligned', 'UNKNOWN')}",
        f"- realigned: {status.get('realigned', 'UNKNOWN')}",
        f"- unknown (kept UNKNOWN): {status.get('unknown', 'UNKNOWN')}",
        "",
        "Unknown reasons:",
        "",
    ]
    for reason, count in (summary.get("unknown_reasons") or {}).items():
        lines.append(f"- {reason}: {count}")
    lines += [
        "",
        "## What this dataset is",
        "",
        f"`repaired-access-status.csv` has {total} rows, one per `check_results` row.",
        f"{unknown} of them ({unknown / total:.1%}) are `UNKNOWN` because the evidence does not",
        "identify a site. The rest carry an `access_status_repaired` derived from the",
        "re-aligned HTTP result only: 401/403/451 → WAF_BLOCKED, 402 → PAYWALL, 404/410 → DEAD,",
        "429 → CAPTCHA, 2xx → PUBLIC, parking-page titles → DEAD, everything else UNKNOWN.",
        "",
        "Distribution in this build:",
        "",
    ]
    for name, count in sorted(counts.items(), key=lambda kv: -kv[1]):
        lines.append(f"- {name}: {count}")
    lines += [
        "",
        "## What this dataset is not",
        "",
        "- It is not a write-back. `manga.db` is unmodified (`-wal` is 0 bytes).",
        "- It is not a replacement for our own probe: `upstream_check_status` is carried",
        "  beside the repaired value so the two can disagree and be read as disagreement.",
        "- It is not a licence: an ADULT or PUBLIC classification never grants download",
        "  permission.",
        "",
        "Reproduce with `python3 tools/mvp2/data/build_repaired_access.py`.",
    ]
    OUT_MD.write_text("\n".join(lines) + "\n", encoding="utf-8")

    print(f"wrote {OUT_CSV.relative_to(ROOT)}: {total} rows")
    for name, count in sorted(counts.items(), key=lambda kv: -kv[1]):
        print(f"  {name}: {count}")
    print(f"wrote {OUT_MD.relative_to(ROOT)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
