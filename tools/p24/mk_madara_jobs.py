#!/usr/bin/env python3
"""Turn the Madara-ish probe rows into site-probe jobs (series URL + reason)."""
import csv
import json

rows = list(csv.DictReader(open("docs/p24/madara-path-probe.csv")))
sel = [r for r in rows if r["status"] in ("madara-dom", "has-chapterlist")]
jobs = [{"site": r["site"], "series_url": r["series_url"], "why": r["status"]} for r in sel]
open("/tmp/p24/madara-jobs.json", "w").write(json.dumps(jobs, indent=1))
print("jobs", len(jobs))
