#!/usr/bin/env python3
"""Fold the seventh source (manhwabuddy.com) into the round's documentation."""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def patch(rel, pairs):
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    for old, new in pairs:
        if old not in t:
            sys.exit("anchor missing in %s: %r" % (rel, old[:70]))
        t = t.replace(old, new, 1)
    p.write_text(t, encoding="utf-8")
    print("patched", rel)


patch(
    "docs/mvp2/site-results.md",
    [
        (
            "The `mvp2d-20261204` round added **6** new independent sources, all L8:",
            "The `mvp2d-20261204` round added **7** new independent sources, all L8:",
        ),
        (
            "`Tcb` `window.getChaptersUrl` pagination unblocked `clanmanhwa.com`, and one T2\nPlainHTML selector entry unblocked `hentaimanga.me`.",
            "`Tcb` `window.getChaptersUrl` pagination unblocked `clanmanhwa.com`, one T2\nPlainHTML selector entry unblocked `hentaimanga.me`, and a retry of the T2 reader\nbatch found `manhwabuddy.com` already served by `tcb` once the reader page was\nfetched from the right host.",
        ),
        ("| canonical matrix rows | 285 |", "| canonical matrix rows | 286 |"),
        ("| LIVE_DOWNLOAD_VERIFIED (all rounds) | 218 |", "| LIVE_DOWNLOAD_VERIFIED (all rounds) | 219 |"),
        ("| ... GENERAL / ADULT / UNKNOWN | 175 / 39 / 4 |", "| ... GENERAL / ADULT / UNKNOWN | 176 / 39 / 4 |"),
        ("| L8 (two independent runs, identical archives) | 211 |", "| L8 (two independent runs, identical archives) | 212 |"),
        ("| distinct CBZ sha256 among LIVE rows | 212 |", "| distinct CBZ sha256 among LIVE rows | 213 |"),
        (
            "| **new independent sources, `mvp2d-20261204`** | **6** |\n| pages / bytes across those 6 | 199 / 63,316,530 |\n| archives written across the four rounds | 42 |",
            "| **new independent sources, `mvp2d-20261204`** | **7** |\n| pages / bytes across those 7 | 260 / 75,147,964 |\n| archives written across the four rounds | 43 |",
        ),
        (
            """The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
285 / 218 / 211. Of the 52 new LIVE rows, 12 are the MVP round finally being""",
            """The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
286 / 219 / 212. Of the 53 new LIVE rows, 12 are the MVP round finally being""",
        ),
        (
            """are sites the recovery round's parser fixes unlocked, and 6 (`mvp2d`) came from
the shared Flight decoder, the Madara chapter-API paging and one T2 selector.""",
            """are sites the recovery round's parser fixes unlocked, and 7 (`mvp2d`) came from
the shared Flight decoder, the Madara chapter-API paging and two T2 checks.""",
        ),
        ("| CLOSED_LIVE_L8 | 66 | verified twice, byte-identical archives |", "| CLOSED_LIVE_L8 | 67 | verified twice, byte-identical archives |"),
        (
            "| hentaimanga.me | plain-html | 10 | 14,284,427 | `c0d173c4e31b` | T2 selector entry (`section.chapter-panel ol#chapter-list`) |",
            "| hentaimanga.me | plain-html | 10 | 14,284,427 | `c0d173c4e31b` | T2 selector entry (`section.chapter-panel ol#chapter-list`) |\n| manhwabuddy.com | `tcb` | 61 | 11,831,434 | `d1a535b82df0` | T2 retry: reader already covered by the stock Tcb selectors |",
        ),
        (
            """Two candidates were **refused rather than forced**: `rocksmanga.com` produced a
genuinely 2-page chapter (below the `verify-cbz` floor of 3 — the same class as
`toonhunter.com`), and `toongrab.com` reports `Flight chapter list is incomplete:
20 payload entries, 32 visible chapter anchors, 12 unmatched`, so the adapter
aborts instead of archiving a truncated list.""",
            """Two candidates were **refused rather than forced**: `rocksmanga.com` produced a
genuinely 2-page chapter (below the `verify-cbz` floor of 3 — the same class as
`toonhunter.com`), and `toongrab.com` reports `Flight chapter list is incomplete:
20 payload entries, 32 visible chapter anchors, 12 unmatched`, so the adapter
aborts instead of archiving a truncated list. A third working site,
`hentai20.lol`, was **folded rather than counted**: its `Stop Smoking` chapter is
byte-identical (`73cb23ac620f5c5a…`, 336 pages) to `hentaideck.com` from round
`p25-20261203`, so it is recorded as a mirror in `identity-manual.csv`.""",
        ),
    ],
)

patch(
    "docs/mvp2/README.md",
    [
        (
            """- **285** rows in the canonical matrix, **218 LIVE**, **211 at L8**, **212
  distinct archives** among LIVE rows.""",
            """- **286** rows in the canonical matrix, **219 LIVE**, **212 at L8**, **213
  distinct archives** among LIVE rows.""",
        ),
        (
            """- **42 new independent sources** across the four evidence rounds of this task,
  all L8: 27 in `mvp2-20261203`, 7 in `mvp2b-20261203`, 2 in
  `mvp2c-20261203` and 6 in `mvp2d-20261204`, each proved by two""",
            """- **43 new independent sources** across the four evidence rounds of this task,
  all L8: 27 in `mvp2-20261203`, 7 in `mvp2b-20261203`, 2 in
  `mvp2c-20261203` and 7 in `mvp2d-20261204`, each proved by two""",
        ),
        (
            """  252 blocked, 197 unrecognised, 213 broken rule/adapter,
  227 LIVE (42 earlier rounds, 119 at L7, 66 at L8), 81 unreachable,""",
            """  252 blocked, 197 unrecognised, 213 broken rule/adapter,
  228 LIVE (42 earlier rounds, 119 at L7, 67 at L8), 81 unreachable,""",
        ),
        (
            """- The 218 LIVE rows are not one round's work: the matrix carries a per-round""",
            """- The 219 LIVE rows are not one round's work: the matrix carries a per-round""",
        ),
        (
            """  can never be presented as new work. This task contributed 42 of them.""",
            """  can never be presented as new work. This task contributed 43 of them.""",
        ),
    ],
)

patch(
    "docs/mvp2/engineering.md",
    [
        (
            """- `gen_matrix.py` — 285 rows / 218 LIVE / 211 L8 / 212 distinct CBZ; `ledger.py` —
  3,379 rows, 0 unprocessed, 227 live, 66 at L8; `data/build_all.py` plus
  `verify_claims.py` — `all checks passed`; `report_numbers.py` — round
  `mvp2d-20261204`, 6 downloads, 6 L8, 199 pages, 63,316,530 bytes.""",
            """- `gen_matrix.py` — 286 rows / 219 LIVE / 212 L8 / 213 distinct CBZ; `ledger.py` —
  3,379 rows, 0 unprocessed, 228 live, 67 at L8; `data/build_all.py` plus
  `verify_claims.py` — `all checks passed`; `report_numbers.py` — round
  `mvp2d-20261204`, 7 downloads, 7 L8, 260 pages, 75,147,964 bytes.

### A packaging defect this round found and fixed

The published candidate directory used WSL symlinks for the friendly file names
(`manga-downloader-windows-amd64.exe` → `windows-amd64/manga-downloader.exe`).
Windows sees such a link as a **0-byte file** and cannot follow it, so the one
name a Windows user is most likely to double-click was unusable while the
hashes all still verified (they were computed through the link). The three
friendly names are now real copies, and `sha256sum -c` still passes on the
subdirectory paths. A future packaging change should create copies, not links.""",
        ),
    ],
)
print("done")
