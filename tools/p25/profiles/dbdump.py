"""Read-only helper: dump MangaResources DB schema and sample rows.

Usage:
  python dbdump.py schema
  python dbdump.py sample
"""
import sqlite3
import sys

DB = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"


def main() -> int:
    c = sqlite3.connect(DB)
    c.row_factory = sqlite3.Row
    if len(sys.argv) > 1 and sys.argv[1] == "schema":
        for row in c.execute("select name, sql from sqlite_master where type='table' order by name"):
            print("###", row["name"])
            print(row["sql"])
            print()
        return 0
    for table in ("websites", "source_rules", "website_sources", "repositories"):
        try:
            n = c.execute(f"select count(*) from {table}").fetchone()[0]
        except sqlite3.Error as exc:
            print(table, "ERR", exc)
            continue
        print(f"### {table} rows={n}")
        cur = c.execute(f"select * from {table} limit 2")
        cols = [d[0] for d in cur.description]
        print("cols:", cols)
        for r in cur:
            print({k: r[k] for k in cols})
        print()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
