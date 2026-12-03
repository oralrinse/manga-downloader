#!/usr/bin/env python3
"""Reconcile sweep-probe-a results with the final classification rules.

- A failed run whose verify error says "only N image entries" is a short
  chapter (N < 3), not a generic chapter failure.
- A failed run that left a >=3-page archive which verifies is flagged
  archive_ok (usable archive, site still not LIVE).
Idempotent; rewrites results.jsonl in place.
"""

import json
import os
import re
import subprocess
import sys

REPO = "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"
BASE = "/tmp/mvp2/sweep-probe-a"


def main():
    path = sys.argv[1]
    rows = []
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            if line.strip():
                rows.append(json.loads(line))
    changed = []
    for r in rows:
        notes = r.get("notes") or ""
        m = re.search(r"only (\d+) image entries", notes)
        if r.get("status") == "CHAPTER_FAIL" and m and int(m.group(1)) < 3:
            r["status"] = "SHORT_CHAPTER"
            r["notes"] = f"only {int(m.group(1))} pages; " + notes
            changed.append((r["domain"], "SHORT_CHAPTER"))
        if (r.get("status") != "LIVE" and not r.get("archive_ok")
                and r.get("pages", 0) >= 3):
            d = os.path.join(BASE, r["domain"], "run1")
            cbz = ""
            for root, _dirs, files in os.walk(d):
                for f in files:
                    if f.lower().endswith(".cbz"):
                        cbz = os.path.join(root, f)
                        break
                if cbz:
                    break
            if cbz:
                p = subprocess.run(["/home/larva/.local/go/bin/go", "run", "./tools/verify-cbz", cbz],
                                   capture_output=True, text=True, cwd=REPO, timeout=180)
                r["verify_exit"] = p.returncode
                if p.returncode == 0:
                    r["archive_ok"] = True
                    r["notes"] = (notes + "; usable archive despite failed run").strip("; ")
                    changed.append((r["domain"], "archive_ok"))
    with open(path, "w", encoding="utf-8") as fh:
        for r in rows:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")
    print("changed:", changed)


if __name__ == "__main__":
    main()
