"""Split profile-activation jobs into N files.

P25.1 removed the adult-name filter: profile activation is a technical operation
and the content class of a site is metadata, not a reason to skip it. Authorisation
for adult content is expressed at enable time (``--allow-adult``), not here.
"""
import json
import sys
from pathlib import Path


def main():
    src = Path(sys.argv[1])
    outdir = Path(sys.argv[2])
    parts = int(sys.argv[3])
    outdir.mkdir(parents=True, exist_ok=True)
    jobs = json.loads(src.read_text(encoding="utf-8"))
    buckets = [[] for _ in range(parts)]
    for i, j in enumerate(jobs):
        buckets[i % parts].append(j)
    for i, b in enumerate(buckets):
        p = outdir / f"prof-jobs-{i}.json"
        p.write_text(json.dumps(b, ensure_ascii=False, indent=1), encoding="utf-8")
        print(f"{p.name} {len(b)}")
    print(f"kept={len(jobs)}")


if __name__ == "__main__":
    main()
