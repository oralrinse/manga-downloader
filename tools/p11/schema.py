import sqlite3, sys

DB = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"
c = sqlite3.connect(f"file:{DB}?mode=ro", uri=True)
print("integrity:", c.execute("pragma integrity_check").fetchone()[0])
for name, sql in c.execute("select name,sql from sqlite_master where type in ('table','view') order by name"):
    n = c.execute(f"select count(*) from \"{name}\"").fetchone()[0]
    print(f"\n== {name} ({n} rows) ==\n{sql}")
for name, sql in c.execute("select name,sql from sqlite_master where type='index' and sql is not null order by name"):
    print(f"\n-- index {name}: {sql}")
