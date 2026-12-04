#!/usr/bin/env python3
"""Patch the mvp2d round into the reports, asserting every anchor first.

The numbers come from tools/mvp2/report_numbers.py and the matrix; this script
only writes them, and fails loudly if a heading it expects has moved.
"""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def patch(rel, pairs):
    p = ROOT / rel
    text = p.read_text(encoding="utf-8")
    for old, new in pairs:
        if old not in text:
            sys.exit("anchor missing in %s: %r" % (rel, old[:70]))
        text = text.replace(old, new, 1)
    p.write_text(text, encoding="utf-8")
    print("patched", rel)


patch(
    "docs/mvp2/site-results.md",
    [
        (
            """The `mvp2d-20261204` Flight and Madara changes have zero new verified
archives. WSL refused to start in the implementation session. The
[mvp2d report](agents/codex/t1/report.md) records the eight pending pairs.""",
            """The `mvp2d-20261204` round added **6** new independent sources, all L8:
the Flight chapter decoder plus the shared `nextflight` adapter produced four
(`asuratoons.info`, `mangamori.dev`, `toon-hub.com`, `monomanga.com.tr`), the
`Tcb` `window.getChaptersUrl` pagination unblocked `clanmanhwa.com`, and one T2
PlainHTML selector entry unblocked `hentaimanga.me`. The code was written in the
[mvp2d implementation report](agents/codex/t1/report.md); WSL refused to start
there, so the Go build, the double runs and `verify-cbz` were executed by the
Lead and are recorded in [engineering.md](engineering.md) §11.""",
        ),
        ("| canonical matrix rows | 279 |", "| canonical matrix rows | 285 |"),
        ("| LIVE_DOWNLOAD_VERIFIED (all rounds) | 212 |", "| LIVE_DOWNLOAD_VERIFIED (all rounds) | 218 |"),
        ("| ... GENERAL / ADULT / UNKNOWN | 170 / 38 / 4 |", "| ... GENERAL / ADULT / UNKNOWN | 175 / 39 / 4 |"),
        ("| L8 (two independent runs, identical archives) | 205 |", "| L8 (two independent runs, identical archives) | 211 |"),
        ("| distinct CBZ sha256 among LIVE rows | 206 |", "| distinct CBZ sha256 among LIVE rows | 212 |"),
        (
            "| **new independent sources, `mvp2c-20261203`** | **2** |\n| pages / bytes across those 2 | 272 / 35,509,382 |\n| archives written across the three rounds | 36 |",
            "| **new independent sources, `mvp2c-20261203`** | **2** |\n| pages / bytes across those 2 | 272 / 35,509,382 |\n| **new independent sources, `mvp2d-20261204`** | **6** |\n| pages / bytes across those 6 | 199 / 63,316,530 |\n| archives written across the four rounds | 42 |",
        ),
        (
            """The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
279 / 212 / 205. Of the 46 new LIVE rows, 12 are the MVP round finally being
published in the matrix (it had never been merged), 27 are the `mvp2` round's
own downloads, 7 come from the restarted subtasks (`mvp2b`), which closed the
two "parser gap" clusters the earlier sweep had only described, and 2 (`mvp2c`)
are sites the recovery round's parser fixes unlocked.""",
            """The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
285 / 218 / 211. Of the 52 new LIVE rows, 12 are the MVP round finally being
published in the matrix (it had never been merged), 27 are the `mvp2` round's
own downloads, 7 come from the restarted subtasks (`mvp2b`), which closed the
two "parser gap" clusters the earlier sweep had only described, 2 (`mvp2c`)
are sites the recovery round's parser fixes unlocked, and 6 (`mvp2d`) came from
the shared Flight decoder, the Madara chapter-API paging and one T2 selector.""",
        ),
        (
            "| CLOSED_LIVE_L8 | 58 | verified twice, byte-identical archives |",
            "| CLOSED_LIVE_L8 | 66 | verified twice, byte-identical archives |",
        ),
        ("| CLOSED_UNRECOGNISED | 203 |", "| CLOSED_UNRECOGNISED | 197 |"),
        ("| CLOSED_NO_CHAPTERS | 29 |", "| CLOSED_NO_CHAPTERS | 26 |"),
    ],
)

patch(
    "docs/mvp2/README.md",
    [
        (
            """- **279** rows in the canonical matrix, **212 LIVE**, **204 at L8**, **205
  distinct archives** among LIVE rows.
- **36 new independent sources** across the three evidence rounds of this task,
  all L8: 27 in `mvp2-20261203`, 7 in `mvp2b-20261203` and 2 in
  `mvp2c-20261203`, each proved by two""",
            """- **285** rows in the canonical matrix, **218 LIVE**, **211 at L8**, **212
  distinct archives** among LIVE rows.
- **42 new independent sources** across the four evidence rounds of this task,
  all L8: 27 in `mvp2-20261203`, 7 in `mvp2b-20261203`, 2 in
  `mvp2c-20261203` and 6 in `mvp2d-20261204`, each proved by two""",
        ),
        (
            """- **3,379 sites closed**, **0 unprocessed**: 1,237 dead, 1,057 no series link,
  252 blocked, 202 unrecognised, 213 broken rule/adapter,
  221 LIVE (42 earlier rounds, 119 at L7, 60 at L8), 81 unreachable,""",
            """- **3,379 sites closed**, **0 unprocessed**: 1,237 dead, 1,057 no series link,
  252 blocked, 197 unrecognised, 213 broken rule/adapter,
  227 LIVE (42 earlier rounds, 119 at L7, 66 at L8), 81 unreachable,""",
        ),
        (
            """- The 212 LIVE rows are not one round's work: the matrix carries a per-round
  split (`p18 … p25`, `mvp`, `mvp2`, `mvp2b`, `mvp2c`) so an older download can never be
  presented as new work. This task contributed 36 of them.""",
            """- The 218 LIVE rows are not one round's work: the matrix carries a per-round
  split (`p18 … p25`, `mvp`, `mvp2`, `mvp2b`, `mvp2c`, `mvp2d`) so an older download
  can never be presented as new work. This task contributed 42 of them.""",
        ),
        (
            """- Three more native adapters (`webtoonoku`, `tonarinoyj`, `readfairy`) and one
  shared PlainHTML selector entry (`w-number`) came out of the restarted
  subtasks; the registry now carries **62 adapters**.""",
            """- Three more native adapters (`webtoonoku`, `tonarinoyj`, `readfairy`), one
  `nextflight` adapter over 20 Flight sites, Madara chapter-API paging inside
  `tcb`, and three PlainHTML selector entries (`w-number`, `hentaimanga.me`,
  `fliptru.com.br`) came out of the restarted and handed-over subtasks; the
  registry now carries **63 adapters**.""",
        ),
    ],
)
print("done")
