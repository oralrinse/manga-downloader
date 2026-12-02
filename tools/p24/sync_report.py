"""Rewrite the headline numbers in docs/p24/report.md from the generated matrix.

Run after the round archive and matrix regeneration so the prose cannot drift
from the ledger. Only the "Numbers" section is rewritten; the rest of the report
is hand-written analysis.
"""

from __future__ import annotations

import csv
import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[2]
MATRIX = ROOT / "docs/site-integration/inventory/site-test-matrix.csv"
REPORT = ROOT / "docs/p24/report.md"
ROUND = "p24-20261203"

HEAD = """# P24 frontier round: what the pool actually still held

Round `{round}`. Everything below comes from the generated matrix
(`tools/site-matrix/gen_matrix.py`) and the raw ledgers under
`docs/site-integration/raw/`, not from hand counting.

## Numbers

| measure | before p24 | after p24 |
|---|---|---|
| matrix rows | 199 (209 once the P23 late rows landed) | {rows} |
| live (download verified) | 132 (136 once the P23 late rows landed) | {live} |
| with L8 | 126 (130 once the P23 late rows landed) | {l8} |
| archived CBZ, round | 45 (p23) | {cbz} |
| distinct archived sha256 | 125 | {sha} |

"""


def main() -> None:
    rows = list(csv.DictReader(MATRIX.open(encoding="utf-8")))
    # "live" means download-verified in this project's vocabulary; the
    # LIVE_HISTORICAL rows are kept apart on purpose (see the matrix README).
    live_rows = [r for r in rows if r["status"] == "LIVE_DOWNLOAD_VERIFIED"]
    live = len(live_rows)
    l8 = sum(1 for r in rows if r["l8"] == "yes")
    mine = [r for r in rows if r["round"] == ROUND]
    shas = {r["cbz_sha256"] for r in live_rows if r["cbz_sha256"]}
    head = HEAD.format(round=ROUND, rows=len(rows), live=live, l8=l8,
                       cbz=len(mine), sha=len(shas))
    text = REPORT.read_text(encoding="utf-8")
    body = text[text.index("## Where the candidates came from"):]
    REPORT.write_text(head + body, encoding="utf-8")
    print(f"rows={len(rows)} live={live} l8={l8} round_rows={len(mine)} shas={len(shas)}")


if __name__ == "__main__":
    main()
