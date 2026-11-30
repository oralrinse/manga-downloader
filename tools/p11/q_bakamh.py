import sqlite3

db = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"
c = sqlite3.connect(db)
print("websites:")
for r in c.execute(
    "select website_id,name,domain,base_domain,language,nsfw,check_status,license_status from websites "
    "where domain like '%bakamh%' or name like '%bakamh%'"
):
    print(r)
print("rules:")
for r in c.execute(
    "select repo,path,format,language from source_rules where path like '%bakamh%'"
):
    print(r)
