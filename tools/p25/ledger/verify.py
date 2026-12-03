# -*- coding: utf-8 -*-
"""Verify ledger/alias outputs; compute the report's cross-checks."""
import csv, json, os, collections, sqlite3

REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"
OUT = os.path.join(REPO, "docs", "p25", "ledger")
def load(p):
    with open(p, encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))

led = load(os.path.join(OUT, "resource-ledger.csv"))
ag = load(os.path.join(OUT, "alias-groups.csv"))
fc = load(os.path.join(OUT, "filter-chain.csv"))

print("ledger rows", len(led), "unique ids", len(set(r["website_id"] for r in led)))
print("blank canonical", sum(1 for r in led if not r["canonical_domain"]))
print("content_rating", collections.Counter(r["content_rating"] for r in led))
print("access_status", collections.Counter(r["access_status"] for r in led))
print("in_inventory", collections.Counter(r["in_inventory"] for r in led))
print("has_adapter", collections.Counter(r["has_adapter"] for r in led))
print("download_evidence", collections.Counter(r["download_evidence"] for r in led))
print("probe_status", collections.Counter(r["probe_status"] for r in led).most_common(8))
print("age_gate", collections.Counter(r["age_gate"] for r in led))

# alias groups: real cross-domain merges
def reg(d):
    return d
multi = [r for r in ag if r["size"] != "1"]
print("\ngroups", len(ag), "members total", sum(int(r["size"]) for r in ag), "multi", len(multi))
by_ev = collections.Counter()
for r in ag:
    if r["size"] != "1":
        by_ev[r["evidence"]] += 1
print("multi-group evidence", by_ev.most_common())
print("largest groups:")
for r in sorted(ag, key=lambda r: -int(r["size"]))[:8]:
    print("  ", r["group_id"], r["size"], r["evidence"][:40], r["member_domains"][:150])

# ledger canonical groups vs alias sizes
canon_count = collections.Counter(r["canonical_domain"] for r in led)
print("\ndistinct canonical in ledger", len(canon_count), "canon with >1 row", sum(1 for v in canon_count.values() if v > 1))

fcc = collections.Counter(r["bucket"] for r in fc)
print("\nfilter-chain", len(fc), dict(fcc))
for b in ("A", "C", "E"):
    for r in fc:
        if r["bucket"] == b: print("  ", b, r["domain"], "|", r["currently_usable"], "|", r["evidence"][:110])

# nsfw=1 rows and their canonical
db = "file:H:/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro"
con = sqlite3.connect(db, uri=True)
ns = dict(con.execute("SELECT domain, nsfw FROM websites"))
print("\nnsfw=1 in ledger", sum(1 for r in led if r["nsfw_raw"] == "1"))
print("nsfw=0 in ledger", sum(1 for r in led if r["nsfw_raw"] == "0"))

# profile summary
print("\nprofile summary", open(os.path.join(OUT, "profile-coverage-summary.json"), encoding="utf-8").read())
pc = load(os.path.join(OUT, "profile-coverage.csv"))
print("profile-coverage rows", len(pc), "domains", len(set(r["domain"] for r in pc)),
      "in_db", collections.Counter(r["in_db"] for r in pc),
      "nsfw1", [r["domain"] for r in pc if r["nsfw_raw"] == "1"],
      "in_matrix", collections.Counter(r["in_matrix"] for r in pc))

# adult-keyword LIVE rows that are GENERAL
import re
HINT = re.compile(r"hentai|porn|nsfw|adult|xxx|18\+|doujin|yaoi|yuri|milf", re.I)
print("\nadult-keyword rows in ledger:")
for r in led:
    if HINT.search(r["canonical_domain"]):
        print("  ", r["website_id"], r["canonical_domain"], "nsfw=" + r["nsfw_raw"], "probe=" + (r["probe_status"] or "-"),
              "dl=" + r["download_evidence"], "inv=" + r["in_inventory"], "excl=" + (r["excluded_reason"] or "-"))
