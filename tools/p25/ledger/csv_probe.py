# -*- coding: utf-8 -*-
import csv, json, gzip, os, collections, sys
csv.field_size_limit(10**7)
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"

def load(p):
    with open(os.path.join(REPO, p), encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))

inv = load(r"docs\site-integration\inventory\site-inventory.csv")
mat = load(r"docs\site-integration\inventory\site-test-matrix.csv")
cov = load(r"docs\site-integration\inventory\site-coverage.csv")
print("inventory rows", len(inv), "cols", len(inv[0]))
print("matrix rows", len(mat), "cols", len(mat[0]))
print("coverage rows", len(cov), "cols", len(cov[0]))

print("\n### inventory excluded_reason")
for k, v in collections.Counter(r["excluded_reason"] for r in inv).most_common():
    print("  %-40s %d" % (k, v))
print("\n### inventory nsfw")
for k, v in collections.Counter(r["nsfw"] for r in inv).most_common():
    print("  %r %d" % (k, v))
print("\n### inventory check_status")
for k, v in collections.Counter(r["check_status"] for r in inv).most_common(12):
    print("  %r %d" % (k, v))
print("\n### inventory profile_count dist")
for k, v in collections.Counter(r["profile_count"] for r in inv).most_common(10):
    print("  %r %d" % (k, v))
print("\n### inventory current_adapter top")
for k, v in collections.Counter(r["current_adapter"] for r in inv).most_common(15):
    print("  %r %d" % (k, v))
print("\n### inventory family top")
for k, v in collections.Counter(r["family"] for r in inv).most_common(15):
    print("  %r %d" % (k, v))

print("\n### matrix status")
for k, v in collections.Counter(r["status"] for r in mat).most_common():
    print("  %-32s %d" % (k, v))
print("\n### matrix l7/l8")
print("  l7", collections.Counter(r["l7"] for r in mat))
print("  l8", collections.Counter(r["l8"] for r in mat))
print("\n### matrix evidence_level")
for k, v in collections.Counter(r["evidence_level"] for r in mat).most_common():
    print("  %r %d" % (k, v))
print("\n### matrix cbz_sha256 non-empty", sum(1 for r in mat if r["cbz_sha256"].strip()))
print("### matrix distinct sha", len(set(r["cbz_sha256"].strip().lower() for r in mat if r["cbz_sha256"].strip())))
print("\n### matrix sample alternate statuses")
seen = {}
for r in mat:
    if r["status"] not in seen:
        seen[r["status"]] = r
for k, r in seen.items():
    print(" ", k, "| domain", r["domain"], "| l7", r["l7"], "| l8", r["l8"], "| ev", r["evidence_level"], "| notes", r["notes"][:120])
print("\n### matrix domains count", len(mat), "distinct", len(set(r["domain"].lower().strip() for r in mat)))
