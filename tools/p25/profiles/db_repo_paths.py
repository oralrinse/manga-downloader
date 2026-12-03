import sqlite3
from pathlib import Path

DB = Path(r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db")
c = sqlite3.connect(DB)
c.row_factory = sqlite3.Row
print("repositories with local_path:", c.execute("SELECT count(*) FROM repositories WHERE local_path IS NOT NULL AND local_path <> ''").fetchone()[0])
print("repositories total:", c.execute("SELECT count(*) FROM repositories").fetchone()[0])
for r in c.execute("SELECT full_name, local_path FROM repositories ORDER BY full_name LIMIT 8"):
    print(" ", r["full_name"], "->", r["local_path"])
print("--- missing local_dir examples")
n = 0
for r in c.execute("SELECT full_name, local_path FROM repositories WHERE local_path IS NOT NULL AND local_path <> ''"):
    if not Path(r["local_path"]).is_dir():
        n += 1
        if n <= 5:
            print("  MISSING:", r["full_name"], r["local_path"])
print("missing dirs:", n)
