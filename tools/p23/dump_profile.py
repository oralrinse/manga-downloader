import gzip
import json

p = r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\profile\data\profiles-v1.json.gz"
with gzip.open(p, "rt", encoding="utf-8") as f:
    d = json.load(f)
print(json.dumps(d["profiles"][0], ensure_ascii=False, indent=1))
print("---- sampled 3 with most keys ----")
print(sorted({k for pr in d["profiles"] for k in pr}))
