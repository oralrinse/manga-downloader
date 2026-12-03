#!/usr/bin/env python3
"""Merge the sweep's result fragments into one row per domain.

Precedence (later wins): results.jsonl (base) < results-http.jsonl (re-probed
over plain http) < results-fix.jsonl (re-run with the improved driver) <
results-direct.jsonl (direct probe of a series URL the heuristic could not see).

Also stamps tls_bad from tls-audit.jsonl so the report can separate certificate
walls from content walls. Writes results.jsonl and keeps results.jsonl.bak-merge.
"""
from __future__ import annotations

import json
import shutil
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"
BASE = AG / "results.jsonl"
PARTS = ["results-http.jsonl", "results-429.jsonl", "results-fix.jsonl", "results-direct.jsonl"]


def load(p: Path):
    if not p.exists():
        return []
    out = []
    for line in p.read_text(encoding="utf-8").splitlines():
        if line.strip():
            out.append(json.loads(line))
    return out


def main() -> int:
    rows = {}
    order = []
    for rec in load(BASE):
        if rec["domain"] not in rows:
            order.append(rec["domain"])
        rows[rec["domain"]] = rec
    for part in PARTS:
        for rec in load(AG / part):
            if rec["domain"] not in rows:
                order.append(rec["domain"])
            else:
                prev = rows[rec["domain"]]
                # keep evidence of the earlier verdict but let the newer one win
                if prev.get("status") != rec.get("status"):
                    note = f"superseded {prev['status']}"
                    rec["notes"] = (f"{rec['notes']} | {note}" if rec.get("notes") else note)
            rows[rec["domain"]] = rec

    audit = {r["domain"]: r for r in load(AG / "tls-audit.jsonl")}
    for dom, rec in rows.items():
        a = audit.get(dom)
        rec["tls_bad"] = bool(a and a["https_status"] is None)

    bak = AG / "results.jsonl.bak-merge"
    if not bak.exists():
        shutil.copy2(BASE, bak)
    tmp = AG / "results.jsonl.tmp"
    with tmp.open("w", encoding="utf-8") as fh:
        for dom in order:
            fh.write(json.dumps(rows[dom], ensure_ascii=False) + "\n")
    tmp.replace(BASE)

    counts = {}
    for rec in rows.values():
        counts[rec["status"]] = counts.get(rec["status"], 0) + 1
    print(f"merged rows={len(rows)} parts={PARTS}")
    print("counts:", json.dumps(counts, sort_keys=True))
    tls = sum(1 for r in rows.values() if r["tls_bad"])
    print(f"tls_bad={tls}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
