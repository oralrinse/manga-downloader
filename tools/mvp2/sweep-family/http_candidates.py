#!/usr/bin/env python3
"""List domains whose https certificate the pinned Go binary rejects but whose
plain-http endpoint answered 200, so they can be re-probed over http.

Usage: python3 http_candidates.py   -> prints comma-separated domains
"""
from __future__ import annotations

import json
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"


def main() -> int:
    audit = [json.loads(l) for l in (AG / "tls-audit.jsonl").read_text(encoding="utf-8").splitlines() if l.strip()]
    res = {json.loads(l)["domain"]: json.loads(l) for l in
           (AG / "results.jsonl").read_text(encoding="utf-8").splitlines() if l.strip()}
    out = []
    for a in audit:
        if a["https_status"] is not None:
            continue
        r = res.get(a["domain"])
        if not r or r["status"] in ("LIVE", "LIVE_PARTIAL"):
            continue
        if a["http_status"] == 200:
            out.append(a["domain"])
    print(",".join(out))
    print(f"# {len(out)} candidates", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
