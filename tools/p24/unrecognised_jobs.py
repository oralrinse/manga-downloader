#!/usr/bin/env python3
"""Collect the frontier download attempts that failed with "Site not recognised" and
print one site + one real series URL per line, so selector-hunt agents can be given
concrete work instead of a domain list."""
from __future__ import annotations

import json
import sys
from pathlib import Path

LEDGERS = sorted(Path("/tmp/p24/fq").glob("dl-*.jsonl"))


def main() -> int:
    seen: dict[str, str] = {}
    for path in LEDGERS:
        for line in path.read_text(encoding="utf-8", errors="replace").splitlines():
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError:
                continue
            if rec.get("status") != "FAILED":
                continue
            tail = " ".join(rec.get("cli_tail") or [])
            note = (rec.get("notes") or "") + " " + tail
            if "not recognised" not in note.lower() and "no adapter matched" not in note.lower():
                continue
            site = rec.get("site") or ""
            series = rec.get("series_url") or ""
            if not site or not series:
                continue
            seen.setdefault(site, series)

    for site in sorted(seen):
        print(f"{site}\t{seen[site]}")
    print(f"# total={len(seen)}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
