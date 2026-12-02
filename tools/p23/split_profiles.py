"""Split profile-activation jobs into N files, filtering adult-looking candidates."""
import json
import sys
from pathlib import Path

ADULT = ("porn", "hentai", "sex", "adult", "18+", "xxx", "nsfw", "doujin", "lewd", "smut", "milf")


def main():
    src = Path(sys.argv[1])
    outdir = Path(sys.argv[2])
    parts = int(sys.argv[3])
    outdir.mkdir(parents=True, exist_ok=True)
    jobs = json.loads(src.read_text(encoding="utf-8"))
    keep, dropped = [], []
    for j in jobs:
        blob = (j["site"] + " " + j.get("family", "")).lower()
        if any(a in blob for a in ADULT):
            dropped.append(j["site"])
        else:
            keep.append(j)
    buckets = [[] for _ in range(parts)]
    for i, j in enumerate(keep):
        buckets[i % parts].append(j)
    for i, b in enumerate(buckets):
        p = outdir / f"prof-jobs-{i}.json"
        p.write_text(json.dumps(b, ensure_ascii=False, indent=1), encoding="utf-8")
        print(f"{p.name} {len(b)}")
    print(f"kept={len(keep)} dropped_adult={len(dropped)} {dropped}")


if __name__ == "__main__":
    main()
