"""Compare two preflight CSVs: what the discovery change actually gained/lost."""
import csv
import sys


def load(path):
    with open(path, encoding="utf-8", newline="") as f:
        return {r["domain"]: r for r in csv.DictReader(f)}


def main():
    a = load(sys.argv[1])
    b = load(sys.argv[2])
    new = [d for d in b if b[d]["series_url"] and not a.get(d, {"series_url": ""})["series_url"]]
    lost = [d for d in b if a.get(d, {"series_url": ""})["series_url"] and not b[d]["series_url"]]
    changed = [d for d in b if b[d]["series_url"] != a.get(d, {"series_url": ""})["series_url"]]
    print(f"new={len(new)} lost={len(lost)} changed={len(changed)}")
    for d in new:
        print("  +", d, b[d]["series_url"])
    for d in lost:
        print("  -", d)
    for d in changed:
        print("  ~", d, a[d]["series_url"], "->", b[d]["series_url"])


if __name__ == "__main__":
    main()
