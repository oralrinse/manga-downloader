"""Tiny read-only query helper for MangaResources/manga.db during P11 analysis."""
import sqlite3, sys, os

DB = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"


def con():
    c = sqlite3.connect(DB)
    c.row_factory = sqlite3.Row
    return c


def q(sql, args=()):
    with con() as c:
        return [dict(r) for r in c.execute(sql, args)]


if __name__ == "__main__":
    for row in q(sys.argv[1], tuple(sys.argv[2:])):
        print(row)
