#!/usr/bin/env python3
"""One-off: bring the MVP-2 reports onto the post-jjmhw numbers.

Adding the 久久/jjmhw source after the first draft of the reports moved four
headline numbers and the per-round split. Rather than hand-edit prose in ten
places (and risk two of them drifting), this rewrites the exact sentences and
fails loudly if any anchor is missing.
"""
import pathlib
import sys

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
DOCS = REPO / "docs/mvp2"

EDITS = {
    "README.md": [
        (
            "- **267** rows in the canonical matrix, **200 LIVE**, **193 at L8**, **194",
            "- **268** rows in the canonical matrix, **201 LIVE**, **194 at L8**, **195",
        ),
        (
            "- **24 new independent sources** this round, all L8: two independent CLI runs,",
            "- **25 new independent sources** this round, all L8: two independent CLI runs,",
        ),
        (
            "- The 200 LIVE rows are not one round's work:",
            "- The 201 LIVE rows are not one round's work:",
        ),
    ],
    "site-results.md": [
        ("| canonical matrix rows | 267 |", "| canonical matrix rows | 268 |"),
        (
            "| LIVE_DOWNLOAD_VERIFIED (all rounds) | 200 |",
            "| LIVE_DOWNLOAD_VERIFIED (all rounds) | 201 |",
        ),
        (
            "| L8 (two independent runs, identical archives) | 193 |",
            "| L8 (two independent runs, identical archives) | 194 |",
        ),
        (
            "| distinct CBZ sha256 among LIVE rows | 194 |",
            "| distinct CBZ sha256 among LIVE rows | 195 |",
        ),
        (
            "267 / 200 / 193. Of the 34 new LIVE rows",
            "268 / 201 / 194. Of the 35 new LIVE rows",
        ),
        (
            "## 3. The 24 new independent sources",
            "## 3. The 25 new independent sources",
        ),
        (
            "round's 24 downloads are visible as `mvp2-20261203=24`",
            "round's 25 downloads are visible as `mvp2-20261203=25`",
        ),
        (
            "de-duplicated count is what the reports quote (200 rows → 194 distinct\n"
            "  archives; alias grouping gives 185 grouped sites in `docs/mvp2/data/stats.json`).",
            "de-duplicated count is what the reports quote (201 rows → 195 distinct\n"
            "  archives; alias grouping gives 194 grouped sites in `docs/mvp2/data/stats.json`).",
        ),
        (
            "| azorafly.com | tcb | 16 | 37,964,396 | `1b9ac6d47a5f1735` |",
            "| azorafly.com | tcb | 16 | 37,964,396 | `1b9ac6d47a5f1735` |\n"
            "| jjmhw.cc | jjmhw (new native adapter) | 220 | 19,940,100 | `0c0f369b28845361` |",
        ),
    ],
    "remaining-issues.md": [
        (
            "deleted: the rows are historical evidence. Alias grouping gives 193 grouped\n"
            "   LIVE sites from 200 rows.",
            "deleted: the rows are historical evidence. Alias grouping gives 194 grouped\n"
            "   LIVE sites from 201 rows.",
        ),
    ],
}

missing = []
for name, pairs in EDITS.items():
    path = DOCS / name
    text = path.read_text(encoding="utf-8")
    for old, new in pairs:
        if old not in text:
            missing.append(f"{name}: {old[:70]!r}")
            continue
        text = text.replace(old, new, 1)
    path.write_text(text, encoding="utf-8")

if missing:
    print("MISSING ANCHORS:", file=sys.stderr)
    for item in missing:
        print("  " + item, file=sys.stderr)
    raise SystemExit(1)
print(f"updated {len(EDITS)} documents")
