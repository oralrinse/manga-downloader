#!/usr/bin/env bash
set -e
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader || exit 1
GO=/home/larva/.local/go/bin/go
STORE=/tmp/p11-catalog-store
SRC=/mnt/h/PersonalComputerSoftware/Code/MangaResources/catalog/catalog-v1.json.gz
rm -rf "$STORE"
"$GO" run . catalog install --file "$SRC" --store "$STORE"
"$GO" run . catalog --catalog "$STORE/current.json.gz" stats
# Simulate a newer MangaResources export: same snapshot plus one extra site.
python3 - "$SRC" /tmp/p11-catalog-plus.json.gz <<'PY'
import gzip, json, sys
src, dst = sys.argv[1], sys.argv[2]
with gzip.open(src, "rt", encoding="utf-8") as f:
    snap = json.load(f)
sites = snap["sites"]
sites.append({
    "id": "p11-incremental-fixture",
    "name": "P11 Incremental Fixture",
    "domains": ["p11-fixture.invalid"],
    "language": "zh-Hans",
    "url": "https://p11-fixture.invalid/",
    "ecosystems": ["native"],
    "repos": ["P11/fixture"],
    "files": [],
})
with gzip.open(dst, "wt", encoding="utf-8") as f:
    snap["source"]["sites"] = len(sites)
    json.dump(snap, f, ensure_ascii=False, sort_keys=True)
print("wrote", dst, len(sites))
PY
"$GO" run . catalog install --file /tmp/p11-catalog-plus.json.gz --store "$STORE"
"$GO" run . catalog --catalog "$STORE/current.json.gz" stats
"$GO" run . catalog history --store "$STORE"
"$GO" run . catalog rollback --store "$STORE"
"$GO" run . catalog --catalog "$STORE/current.json.gz" stats
"$GO" run . catalog history --store "$STORE"
