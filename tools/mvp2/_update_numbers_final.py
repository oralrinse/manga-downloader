#!/usr/bin/env python3
"""One-off: update the MVP-2 reports to the final 27-source numbers."""
import pathlib
import sys

DOCS = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/mvp2")

EDITS = {
    "README.md": [
        (
            "- **268** rows in the canonical matrix, **201 LIVE**, **194 at L8**, **195",
            "- **270** rows in the canonical matrix, **203 LIVE**, **196 at L8**, **197",
        ),
        (
            "- **25 new independent sources** this round, all L8: two independent CLI runs,",
            "- **27 new independent sources** this round, all L8: two independent CLI runs,",
        ),
        ("- The 201 LIVE rows are not one round's work:", "- The 203 LIVE rows are not one round's work:"),
    ],
    "site-results.md": [
        ("| canonical matrix rows | 268 |", "| canonical matrix rows | 270 |"),
        (
            "| LIVE_DOWNLOAD_VERIFIED (all rounds) | 201 |",
            "| LIVE_DOWNLOAD_VERIFIED (all rounds) | 203 |",
        ),
        (
            "| L8 (two independent runs, identical archives) | 194 |",
            "| L8 (two independent runs, identical archives) | 196 |",
        ),
        (
            "| distinct CBZ sha256 among LIVE rows | 195 |",
            "| distinct CBZ sha256 among LIVE rows | 197 |",
        ),
        (
            "268 / 201 / 194. Of the 35 new LIVE rows",
            "270 / 203 / 196. Of the 37 new LIVE rows",
        ),
        (
            "## 3. The 25 new independent sources",
            "## 3. The 27 new independent sources",
        ),
        (
            "round's 25 downloads are visible as `mvp2-20261203=25`",
            "round's 27 downloads are visible as `mvp2-20261203=27`",
        ),
        (
            "de-duplicated count is what the reports quote (201 rows → 195 distinct\n"
            "  archives; alias grouping gives 194 grouped sites in `docs/mvp2/data/stats.json`).",
            "de-duplicated count is what the reports quote (203 rows → 197 distinct\n"
            "  archives; alias grouping gives 196 grouped sites in `docs/mvp2/data/stats.json`).",
        ),
        (
            "| jjmhw.cc | jjmhw (new native adapter) | 220 | 19,940,100 | `0c0f369b28845361` |",
            "| jjmhw.cc | jjmhw (new native adapter) | 220 | 19,940,100 | `0c0f369b28845361` |\n"
            "| leemiau.com | plain-html (entry point to `leer.lectovela.com`) | 41 | 40,852,813 | `54eba63f43cffa8b` |\n"
            "| doujinx-h.com | not identified at promotion time | 60 | 13,900,323 | `beb3bd47a1640f79` |",
        ),
    ],
    "remaining-issues.md": [
        (
            "deleted: the rows are historical evidence. Alias grouping gives 194 grouped\n"
            "   LIVE sites from 201 rows.",
            "deleted: the rows are historical evidence. Alias grouping gives 196 grouped\n"
            "   LIVE sites from 203 rows.",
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
    for item in missing:
        print("MISSING " + item, file=sys.stderr)
    raise SystemExit(1)
print("updated reports to the 27-source numbers")
