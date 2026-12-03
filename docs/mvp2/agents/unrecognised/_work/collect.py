import json, glob, re, urllib.parse, collections, os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
REPO = "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"

rows = []
for f in sorted(glob.glob(REPO + "/docs/mvp2/agents/*/results.jsonl")):
    for i, l in enumerate(open(f)):
        l = l.strip()
        if not l:
            continue
        try:
            d = json.loads(l)
        except Exception:
            continue
        if d.get("status") == "UNRECOGNISED":
            d["_file"] = f.replace(REPO + "/", "")
            d["_line"] = i + 1
            rows.append(d)
rows.sort(key=lambda r: r["domain"])


def bad(u):
    return (not u) or ("href=" in u) or ('"' in u) or (" " in u) or not re.match(r"^https?://[^/]+", u)


print("total", len(rows), "bad url", sum(1 for r in rows if bad(r.get("series_url", ""))))
pat = collections.Counter()
for r in rows:
    u = r.get("series_url", "")
    if bad(u):
        pat["BAD_EXTRACTION"] += 1
        continue
    p = urllib.parse.urlparse(u).path
    if re.search(r"/manga/", p):
        pat["/manga/"] += 1
    elif re.search(r"/series/", p):
        pat["/series/"] += 1
    elif re.search(r"/comic", p):
        pat["/comic"] += 1
    elif re.search(r"/manhwa", p):
        pat["/manhwa"] += 1
    elif re.search(r"/book/", p):
        pat["/book/"] += 1
    elif re.search(r"/comics/", p):
        pat["/comics/"] += 1
    else:
        pat["other:" + p[:30]] += 1
print(pat)
with open(ROOT + "/_work/targets.jsonl", "w") as f:
    for r in rows:
        f.write(json.dumps(r, ensure_ascii=False) + "\n")
print("wrote", ROOT + "/_work/targets.jsonl")
