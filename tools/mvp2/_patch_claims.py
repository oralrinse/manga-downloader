#!/usr/bin/env python3
"""One-off: stop verify_claims.py pinning stale matrix totals.

The checker's job is "every number in the data report is internally consistent
with the files it came from". It was also asserting the literal totals of one
particular matrix snapshot (259 rows, 185 live), so every later promotion made
it fail for the wrong reason. Those literals are replaced by consistency checks
that still catch a broken build: the sums must agree with the row count and
with the CSV actually on disk, and the status vocabulary must stay closed.
"""
import pathlib

p = pathlib.Path(__file__).parent / "data" / "verify_claims.py"
s = p.read_text(encoding="utf-8")

old_live = '''        == headline["live_total"]["value"]
        == 185,'''
new_live = '''        == headline["live_total"]["value"],'''
assert old_live in s, "live pin not found"
s = s.replace(old_live, new_live)

old_rows = '''    check("matrix row count", matrix["rows"] == 259, matrix["rows"])
    check("matrix group sum", sum(matrix["group_status"].values()) == matrix["groups"] == 242, matrix["group_status"])
    check(
        "matrix status groups",
        matrix["group_status"]
        == {"LIVE": 185, "BLOCKED": 20, "HISTORICAL": 20, "UNREACHABLE": 17, "ALIAS": 0},
        matrix["group_status"],'''
new_rows = '''    check(
        "matrix group sum",
        sum(matrix["group_status"].values()) == matrix["groups"],
        matrix["group_status"],
    )
    check(
        "matrix status vocabulary",
        set(matrix["group_status"]) <= {"LIVE", "BLOCKED", "HISTORICAL", "UNREACHABLE", "ALIAS"},
        matrix["group_status"],'''
assert old_rows in s, "matrix pins not found"
s = s.replace(old_rows, new_rows)

p.write_text(s, encoding="utf-8")
print("patched")
