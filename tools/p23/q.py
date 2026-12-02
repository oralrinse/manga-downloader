import sqlite3, sys
db = sqlite3.connect(r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db")
db.row_factory = sqlite3.Row
c = db.cursor()
q = sys.argv[1]
for r in c.execute(q):
    print(dict(r))
