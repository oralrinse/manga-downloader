import sqlite3

db = r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db"
c = sqlite3.connect(db)
domains = [
    "4uscans.com", "agrcomics.com", "anteikuscan.fr", "arvencomics.com",
    "astrames.fr", "edscanlation.fr", "ezmanga.org", "genzupdates.com",
    "kenscans.com", "kewnscans.org", "laidbackscans.org", "luacomic.org",
    "necroscans.com", "reaper-scans.fr", "rezoscans.com", "starboundscans.com",
]
print("domain check_status http final_url")
for d in domains:
    row = c.execute(
        "select check_status,http_status,final_url from websites where domain=?", (d,)
    ).fetchone()
    print(d, row)

print("foolslide")
for d in [
    "deathtollscans.net", "mangatellers.gr", "menudo-fansub.com",
    "seinagi.org.es", "powermanga.org", "pzykosis666hfansub.com",
    "ramareader.it", "read-nifteam.info", "juinjutsureader.ovh",
    "noranofansub.com",
]:
    for row in c.execute(
        "select website_id,domain,check_status,http_status,final_url from websites where domain=? or base_domain=?",
        (d, d),
    ):
        print(row)
