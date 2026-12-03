"""Second half of the recovery-round document refresh (README headline block).

Anchored replacements; aborts when an anchor is missing.
"""
import io
import sys

EDITS = [
    (
        "docs/mvp2/README.md",
        """- **277** rows in the canonical matrix, **210 LIVE**, **203 at L8**, **204
  distinct archives** among LIVE rows.
- **34 new independent sources** across the two evidence rounds of this task,
  all L8: 27 in `mvp2-20261203` and 7 in `mvp2b-20261203`, each proved by two""",
        """- **279** rows in the canonical matrix, **212 LIVE**, **204 at L8**, **205
  distinct archives** among LIVE rows.
- **36 new independent sources** across the three evidence rounds of this task,
  all L8: 27 in `mvp2-20261203`, 7 in `mvp2b-20261203` and 2 in
  `mvp2c-20261203`, each proved by two""",
    ),
    (
        "docs/mvp2/README.md",
        """  252 blocked, 203 unrecognised, 213 broken rule/adapter,
  219 LIVE (42 earlier rounds, 119 at L7, 58 at L8), 81 unreachable,""",
        """  252 blocked, 202 unrecognised, 213 broken rule/adapter,
  221 LIVE (42 earlier rounds, 119 at L7, 60 at L8), 81 unreachable,""",
    ),
    (
        "docs/mvp2/README.md",
        "- The 210 LIVE rows are not one round's work: the matrix carries a per-round",
        "- The 212 LIVE rows are not one round's work: the matrix carries a per-round",
    ),
    (
        "docs/mvp2/remaining-issues.md",
        "203 unrecognised",
        "202 unrecognised",
    ),
]

for path, old, new in EDITS:
    src = io.open(path, encoding="utf-8").read()
    if old not in src:
        sys.exit("anchor not found in %s: %r" % (path, old[:70]))
    io.open(path, "w", encoding="utf-8", newline="").write(src.replace(old, new, 1))
    print("patched", path)
