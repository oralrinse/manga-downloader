#!/usr/bin/env python3
"""Join the TLS audit with sweep results and report the sites whose certificate
the pinned Go binary cannot accept (so any "homepage 200" there was obtained
only with TLS verification disabled and the site is unusable for downloads).

Usage: python3 tls_join.py [--patch]
  --patch  rewrite results.jsonl: for affected rows set status=UNREACHABLE and
           append a TLS note (keeps a .bak next to the file).
"""
from __future__ import annotations

import json
import shutil
import sys
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"


def load_jsonl(p: Path):
    out = []
    for line in p.read_text(encoding="utf-8").splitlines():
        if line.strip():
            out.append(json.loads(line))
    return out


def main() -> int:
    patch = "--patch" in sys.argv
    audit = {r["domain"]: r for r in load_jsonl(AG / "tls-audit.jsonl")}
    results = load_jsonl(AG / "results.jsonl")
    bad = [r for r in audit.values() if r["https_status"] is None]
    print(f"audit rows={len(audit)} tls_not_ok={len(bad)}")
    affected = []
    for rec in results:
        a = audit.get(rec["domain"])
        if not a or a["https_status"] is not None:
            continue
        # the binary could not reach https with a valid cert
        affected.append((rec, a))
        print(f"  {rec['domain']:26s} status={rec['status']:14s} final={rec['final_host']:28s} "
              f"http={a['http_status']} err={a['https_error'][:80]}")
    if patch:
        bak = AG / "results.jsonl.bak"
        if not bak.exists():
            shutil.copy2(AG / "results.jsonl", bak)
        for rec, a in affected:
            if rec["status"] in ("LIVE", "LIVE_PARTIAL", "L7"):
                continue  # impossible: binary validated cert to download
            note = (f"TLS cert rejected by Go: {a['https_error'][:110]}; "
                    f"home 200 only with verification off, http={a['http_status']}")
            if rec["status"] not in ("UNREACHABLE", "ALIAS"):
                rec["status"] = "UNREACHABLE"
                rec["pages"] = rec.get("pages") or 0
            rec["notes"] = (f"{rec['notes']} | {note}" if rec.get("notes") else note)
        tmp = AG / "results.jsonl.tmp"
        with tmp.open("w", encoding="utf-8") as fh:
            for rec in results:
                fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
        tmp.replace(AG / "results.jsonl")
        print(f"patched {len(affected)} rows; backup at {bak}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
