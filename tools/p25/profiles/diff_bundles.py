"""Compare the patched adult bundle with the stock baseline bundle."""
import gzip
import json
from collections import Counter
from pathlib import Path

B = Path(r"H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\p25\agents\b")


def load(p):
    return json.load(gzip.open(p, "rt", encoding="utf-8"))["profiles"]


base = load(B / "profiles-baseline" / "profiles-v1.json.gz")
adult = load(B / "profiles-adult" / "profiles-v1.json.gz")
bids = {p["profile_id"] for p in base}
new = [p for p in adult if p["profile_id"] not in bids]
gone = [p for p in base if p["profile_id"] not in {x["profile_id"] for x in adult}]
print("baseline", len(base), "adult", len(adult), "new", len(new), "dropped", len(gone))
print("new by family", Counter(p["family"] for p in new))
print("new nsfw true", sum(1 for p in new if p["metadata"].get("nsfw")))
print("new content_rating", Counter(p["metadata"].get("content_rating") for p in new))
print("adult bundle nsfw true", sum(1 for p in adult if p["metadata"].get("nsfw")))
print("enabled any", sum(1 for p in adult if p["enabled"]))
print("verified any", Counter(p["verification_status"] for p in adult))
print("authorization", Counter(p["authorization_status"] for p in adult))
for p in new[:5]:
    print(" sample", p["profile_id"], p["metadata"]["content_rating"], p["domains"], p["base_url"])
Path(B / "new-adult-profile-ids.txt").write_text(
    "\n".join(sorted(p["profile_id"] for p in new)) + "\n", encoding="utf-8")
