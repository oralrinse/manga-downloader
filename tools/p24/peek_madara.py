#!/usr/bin/env python3
"""Peek at docs/p24/madara-path-probe.csv: Madara-ish rows only."""
import csv

rows = [r for r in csv.DictReader(open("docs/p24/madara-path-probe.csv"))]
sel = [r for r in rows if r["status"] in ("madara-dom", "has-chapterlist")]
for r in sel:
    print("%-30s %-10s rows=%-4s list=%-3s ajax=%-4s %s" % (
        r["site"], r["path_shape"], r["madara_rows"], r["chapterlist"],
        r["manga_action"], r["series_url"][:88]))
print("total", len(sel), "of", len(rows))
