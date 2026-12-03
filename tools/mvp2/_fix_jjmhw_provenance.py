#!/usr/bin/env python3
"""Correct the provenance of the jjmhw.cc evidence row (one-off, audit AUD-010).

The adapter was written in a worktree while HEAD was d5eb54a and only committed
later in 96220d1, so naming 503036b as the git_head was wrong. The binary hash is
real (the builder's /tmp/md-hard) and the timestamp is taken from the archived
file's mtime instead of a rounded value.
"""
import csv
import json
import pathlib
import sys
import datetime

ROOT = pathlib.Path(__file__).resolve().parents[2]
DOWNLOADS = ROOT / "docs/site-integration/raw/downloads-mvp2-20261203.jsonl"
REGRESSION = ROOT / "docs/site-integration/raw/regression-mvp2-20261203.jsonl"
ARCHIVE = ROOT / "docs/site-integration/raw/cbz-archive-mvp2-20261203.csv"
ARTIFACTS = pathlib.Path(
    "/mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp2-20261203"
)

row = None
lines = DOWNLOADS.read_text(encoding="utf-8").splitlines()
for i, line in enumerate(lines):
    rec = json.loads(line)
    if rec.get("host") == "jjmhw.cc":
        row = (i, rec)
        break
if row is None:
    sys.exit("jjmhw.cc row not found")

idx, rec = row
cbz = pathlib.Path(rec["cbz_path"])
if not cbz.is_file():
    matches = list(ARTIFACTS.glob("jjmhw.cc-*.cbz"))
    if not matches:
        sys.exit("archive not found")
    cbz = matches[0]

stamp = datetime.datetime.fromtimestamp(cbz.stat().st_mtime).astimezone()
rec["timestamp"] = stamp.isoformat(timespec="seconds")
rec["git_head"] = "d5eb54a"
rec["build"] = (
    "worktree at d5eb54a carrying the uncommitted jjmhw adapter; "
    "the adapter was committed later in 96220d1, so this binary's hash does not "
    "match any commit build"
)
rec["note"] = (
    "provenance corrected after the MVP-2 audit (AUD-010): timestamp is the archive "
    "mtime and git_head is the HEAD the worktree carried, not the commit that "
    "eventually shipped the adapter"
)
lines[idx] = json.dumps(rec, ensure_ascii=False)
DOWNLOADS.write_text("\n".join(lines) + "\n", encoding="utf-8")
print("downloads row:", rec["timestamp"], rec["git_head"], rec["binary_sha256"][:12])

# The regression row keys off the same host; it needs no git_head of its own but
# keep its timestamp consistent.
rlines = REGRESSION.read_text(encoding="utf-8").splitlines()
for i, line in enumerate(rlines):
    r = json.loads(line)
    if r.get("host") == "jjmhw.cc":
        r["timestamp"] = rec["timestamp"]
        rlines[i] = json.dumps(r, ensure_ascii=False)
        print("regression row timestamp aligned")
REGRESSION.write_text("\n".join(rlines) + "\n", encoding="utf-8")

rows = list(csv.DictReader(ARCHIVE.open(newline="", encoding="utf-8")))
fields = list(rows[0].keys())
for r in rows:
    if r["domain"] == "jjmhw.cc":
        r["note"] = (r.get("note") or "") + (
            " | provenance corrected after audit AUD-010: adapter was uncommitted at download time"
        )
with ARCHIVE.open("w", newline="", encoding="utf-8") as f:
    w = csv.DictWriter(f, fieldnames=fields)
    w.writeheader()
    w.writerows(rows)
print("archive row note updated")
