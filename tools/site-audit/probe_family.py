import gzip
import json
import sqlite3
import subprocess
import sys

ROOT = "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"
db = sqlite3.connect("file:/mnt/h/PersonalComputerSoftware/Code/MangaResources/database/manga.db?mode=ro", uri=True)
db.row_factory = sqlite3.Row
rows = {r["base_domain"]: r for r in db.execute(
    "select name, base_domain, check_status, nsfw, language from websites")}

data = json.loads(gzip.open(ROOT + "/profile/data/profiles-v1.json.gz", "rt", encoding="utf-8").read())
profiles = data["profiles"] if isinstance(data, dict) else data
groups = {"mangareader": set(), "mangathemesia": set()}
for p in profiles:
    fam = (p.get("family") or "")
    if fam not in groups:
        continue
    for d in p.get("domains") or []:
        groups[fam].add(d.lower().removeprefix("www."))

want = sys.argv[1]
skip = {"cosmic-scans.com", "rokaricomics.com"}
# P25.1: content class must not narrow the candidate pool. The only filter here
# is technical state (a site that answered its probe) plus the hand-maintained
# skip list.
cands = [d for d in groups[want] if d in rows and rows[d]["check_status"] == "ok"
         and d not in skip]
cands.sort(key=lambda d: (rows[d]["language"] != "en", d))
print(f"{want} candidates: {len(cands)}", file=sys.stderr)

ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"
live = []
for d in cands[:35]:
    try:
        out = subprocess.run(
            ["curl", "-sS", "-o", "/dev/null", "-w", "%{http_code} %{url_effective}", "-A", ua,
             "-m", "15", "-L", f"https://{d}/"],
            capture_output=True, text=True, timeout=25).stdout.strip()
    except Exception as e:  # noqa: BLE001
        out = f"ERR {e}"
    print(f"{out}\t{d}", file=sys.stderr)
    if out.startswith("200") and d in out.split()[1]:
        live.append(d)

print(json.dumps(live))
