# -*- coding: utf-8 -*-
"""P25.1 recon: schema, table counts, sample rows. Read-only."""
import sqlite3, json, os, sys, csv

DB = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"
REPO = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader"

con = sqlite3.connect("file:%s?mode=ro" % DB.replace("\\", "/"), uri=True)
con.row_factory = sqlite3.Row
cur = con.cursor()

print("=== TABLES ===")
for r in cur.execute("SELECT name,type FROM sqlite_master WHERE type IN ('table','view') ORDER BY type,name"):
    print(r["type"], r["name"])

print("\n=== COUNTS ===")
for (t,) in cur.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
    try:
        n = cur.execute("SELECT COUNT(*) FROM [%s]" % t).fetchone()[0]
        print("%-24s %d" % (t, n))
    except Exception as e:
        print(t, "ERR", e)

print("\n=== SCHEMA ===")
for r in cur.execute("SELECT name,sql FROM sqlite_master WHERE type='table' ORDER BY name"):
    print("--", r["name"])
    print(r["sql"])

print("\n=== websites sample ===")
for r in cur.execute("SELECT * FROM websites LIMIT 2"):
    print(json.dumps(dict(r), ensure_ascii=False, indent=1))

print("\n=== check_results sample ===")
for r in cur.execute("SELECT * FROM check_results LIMIT 3"):
    print(json.dumps(dict(r), ensure_ascii=False))

print("\n=== source_rules sample ===")
for r in cur.execute("SELECT * FROM source_rules LIMIT 2"):
    print(json.dumps(dict(r), ensure_ascii=False)[:1200])

print("\n=== website_sources sample ===")
for r in cur.execute("SELECT * FROM website_sources LIMIT 3"):
    print(json.dumps(dict(r), ensure_ascii=False)[:600])

print("\n=== repositories sample ===")
for r in cur.execute("SELECT * FROM repositories LIMIT 2"):
    print(json.dumps(dict(r), ensure_ascii=False)[:800])

print("\n=== domains sample ===")
for r in cur.execute("SELECT * FROM domains LIMIT 3"):
    print(json.dumps(dict(r), ensure_ascii=False)[:600])
