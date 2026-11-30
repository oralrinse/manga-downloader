#!/usr/bin/env python3
"""Derive docs/site-integration/errors/site-errors.csv from site-test-matrix.csv.

Every non-verified row gets an error record with the P13 taxonomy code
(E01..E18), the observed step, the raw message and the suspected owner
(global / family / site / site-side). Root causes that were already fixed are
not listed here; they live in fixes.md and the rows are LIVE_DOWNLOAD_VERIFIED.
"""
import csv
import os

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MATRIX = os.path.join(ROOT, "docs", "site-integration", "inventory", "site-test-matrix.csv")
OUT = os.path.join(ROOT, "docs", "site-integration", "errors", "site-errors.csv")

STEP = {
    "E01": "identify", "E02": "identify", "E03": "identify", "E04": "identify",
    "E05": "identify", "E06": "search", "E07": "title", "E08": "chapters",
    "E09": "chapters", "E10": "chapters", "E11": "chapter", "E12": "chapter",
    "E13": "download", "E14": "download", "E15": "pack", "E16": "verify",
    "E17": "cancel", "E18": "other",
}
OWNER = {
    "E01": "site-side", "E02": "site-side", "E03": "site-side", "E04": "site",
    "E05": "global", "E06": "site", "E07": "site", "E08": "site",
    "E09": "family", "E10": "family", "E11": "site", "E12": "site-side",
    "E13": "global", "E14": "site", "E15": "global", "E16": "global",
    "E17": "global", "E18": "unknown",
}


def main():
    with open(MATRIX, encoding="utf-8") as f:
        rows = list(csv.DictReader(f))

    out = []
    for r in rows:
        if r["status"] in ("LIVE_DOWNLOAD_VERIFIED",):
            continue
        code = r["error_code"] or "E18"
        out.append({
            "site_id": r["domain"],
            "adapter": r["adapter"],
            "step": STEP.get(code, "other"),
            "error_code": code,
            "observed": r["notes"] or ("no series URL discovered" if r["status"] == "IDENTIFIED" else ""),
            "status": r["status"],
            "owner": OWNER.get(code, "unknown"),
            "next_action": next_action(code),
        })

    with open(OUT, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=["site_id", "adapter", "step", "error_code",
                                          "observed", "status", "owner", "next_action"])
        w.writeheader()
        w.writerows(out)
    print(f"wrote {OUT}: {len(out)} errors")
    from collections import Counter
    print(Counter(x["error_code"] for x in out).most_common())


def next_action(code):
    return {
        "E01": "record as dead, keep row",
        "E02": "find new domain from upstream DB, else record dead",
        "E03": "retry later; 403/5xx => BLOCKED with evidence",
        "E04": "fix adapter URL/id extraction",
        "E05": "check registry order / plain-html preemption",
        "E06": "needs search support or a known series URL",
        "E07": "fix title parser / payload marker",
        "E08": "fix chapter list parser or add API path",
        "E09": "implement chapter pagination",
        "E10": "needs AJAX/API call (may need browser runtime)",
        "E11": "fix image URL extraction",
        "E12": "check paywall/login; else fix request",
        "E13": "content rejected by validator - inspect bytes",
        "E14": "fix page ordering",
        "E15": "pack failure - inspect log",
        "E16": "verifier rejected the CBZ - inspect entries",
        "E17": "cancel/error propagation bug",
        "E18": "triage manually",
    }[code]


if __name__ == "__main__":
    main()
