#!/usr/bin/env python3
"""Apply the documentation corrections raised by the MVP-2 audit (one-off)."""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def patch(rel, subs):
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    for item in subs:
        old, new = item[0], item[1]
        count = item[2] if len(item) > 2 else 1
        found = t.count(old)
        if found < count:
            sys.exit(f"{rel}: anchor {old!r} found {found}x, wanted {count}")
        t = t.replace(old, new, count)
    p.write_text(t, encoding="utf-8")
    print(f"patched {rel} ({len(subs)} anchors)")


patch("docs/mvp2/site-results.md", [
    ("| ... GENERAL / ADULT / UNKNOWN | 158 / 38 / 4 |",
     "| ... GENERAL / ADULT / UNKNOWN | 161 / 38 / 4 |"),
    ("| **new independent sources this round** | **24** |",
     "| **new independent sources this round** | **27** |"),
    ("| pages / bytes across those sources | 603 / 357,591,577 |",
     "| pages / bytes across those sources | 924 / 432,284,813 |"),
    ("| archives written this round | 24 |",
     "| archives written this round | 27 |"),
    ("and 24 are this round's own",
     "and 27 are this round's own"),
    ("| CLOSED_LIVE | 164 | verified download recorded (an earlier round) |",
     "| CLOSED_LIVE | 42 | verified download recorded, L7 not claimed |\n"
     "| CLOSED_LIVE_L7 | 119 | one verified download recorded this round |"),
    ("| CLOSED_LIVE_L8 | 37 | verified twice this round, byte-identical |",
     "| CLOSED_LIVE_L8 | 51 | verified twice, byte-identical archives |"),
    ("(`drakecomic.net/org`, `genztoons.org/genzupdates.com`, `guya.moe/guya.cubari.moe`,\n"
     "  `cnbzmg.com/twmanga.com`, `manhuabug.com/manhuathai.com`, `renrensm.com/.org`).",
     "(`aurorascans.com/qimanhwa.com`, `cnbzmg.com/twmanga.com`, `drakecomic.net/.org`,\n"
     "  `genztoons.org/genzupdates.com`, `guya.cubari.moe/guya.moe`,\n"
     "  `manhuabug.com/manhuathai.com`)."),
])

patch("docs/mvp2/README.md", [
    ("  252 blocked, 210 unrecognised, 164 already LIVE, 81 unreachable, 29 no",
     "  252 blocked, 210 unrecognised, 42 already LIVE + 119 at L7 + 51 at L8, 81\n"
     "  unreachable, 29 no"),
    ("This round contributed 24 of them.",
     "This round contributed 27 of them."),
])

patch("docs/mvp2/product-results.md", [
    ("- **282 sites** with", "- **284 sites** with"),
    ('Error: No chapters found for the specified ranges',
     'No chapters found for the specified ranges'),
])

patch("docs/mvp2/install/install.md", [
    ("`sites` lists the 57 adapters this", "`sites` lists the 59 adapters this"),
    ("does not match any of the 57 adapters", "does not match any of the 59 adapters"),
    ("| `sites` | 0 | 57 adapters |", "| `sites` | 0 | 59 adapters |"),
    ("A fresh run directory (`/tmp/mvp2-clean`) with an empty `HOME`, no repo CWD and\n"
     "only `PATH=/usr/local/bin:/usr/bin:/bin` was used with the real linux/amd64\n"
     "binary. All steps passed:",
     "A fresh run directory (`/tmp/mvp2-clean`) with an empty `HOME`, no repo CWD and\n"
     "only `PATH=/usr/local/bin:/usr/bin:/bin` was used with the real linux/amd64\n"
     "binary of the `b6180b0` build. All steps passed (the final release candidate\n"
     "was re-run the same way; see `install-verification.md` §12):"),
    ("| `--version` | 0 | `503036b (v1.9.2-mvp2)` |",
     "| `--version` | 0 | `b6180b0 (v1.9.1-mvp2)` |"),
])

patch("docs/mvp2/install/install-verification.md", [
    ("section 12 re-runs the\n  acceptance against the final release candidate, commit `503036b`.",
     "section 12 re-runs the\n  acceptance against the final release candidate, commit `c72e3bb` (shipped as\n  `0c4ae97`, documentation-only difference)."),
    ("| 4 | adapters | `sites` | 0 | PASS — 57 adapters |",
     "| 4 | adapters | `sites` | 0 | PASS — 59 adapters |"),
    ("57 adapters including `zaimanhua`", "59 adapters including `zaimanhua`"),
    ("| `sites` | 0 | PASS — 57 adapters |", "| `sites` | 0 | PASS — 59 adapters |"),
])

# The bare "57 adapters" line inside the transcript block.
p = ROOT / "docs/mvp2/install/install-verification.md"
t = p.read_text(encoding="utf-8")
if "\n57 adapters\n" in t:
    t = t.replace("\n57 adapters\n", "\n59 adapters\n", 1)
    p.write_text(t, encoding="utf-8")
    print("patched install-verification.md (transcript line)")

print("done")
