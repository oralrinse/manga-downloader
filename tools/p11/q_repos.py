import sqlite3

c = sqlite3.connect(r"H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db")
with_rules = {r[0] for r in c.execute("select distinct repo from source_rules")}
all_repos = [(r[0], r[1]) for r in c.execute("select full_name, coalesce(category,'') from repositories")]
print("repos total", len(all_repos), "with rules", len(with_rules))
print("without rules:")
for name, cat in sorted(all_repos):
    if name not in with_rules:
        print(" ", name, cat)
