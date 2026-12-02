"""Split resolved preflight rows into N job files of {"site","series_url"} for sweep.py."""
import csv
import json
import sys
from pathlib import Path


def main():
    src = Path(sys.argv[1])
    outdir = Path(sys.argv[2])
    parts = int(sys.argv[3]) if len(sys.argv) > 3 else 3
    outdir.mkdir(parents=True, exist_ok=True)
    rows = [r for r in csv.DictReader(open(src, encoding="utf-8", newline="")) if r["series_url"]]
    rows.sort(key=lambda r: r["domain"])
    buckets = [[] for _ in range(parts)]
    for i, r in enumerate(rows):
        buckets[i % parts].append({"site": r["domain"], "series_url": r["series_url"]})
    for i, b in enumerate(buckets):
        p = outdir / f"jobs-{i}.json"
        p.write_text(json.dumps(b, ensure_ascii=False, indent=1), encoding="utf-8")
        print(f"{p} {len(b)} jobs")
    print(f"total {len(rows)}")


if __name__ == "__main__":
    main()
