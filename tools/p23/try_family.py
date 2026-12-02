"""P23 family reassignment probe (C2, no code change).

The generated bundle takes each candidate's family from the upstream rule file.
That label is wrong often enough to matter: a site whose page carries
`.chapter-item` rows is not a Madara site, and activating it as madara reports
"no chapters found" for a page that plainly lists them.

For one profile and its series URL this tries each family in turn by writing a
single-profile bundle with that family patched in, running the real activation
chain against it (identify -> title -> chapters -> one chapter's images), and
keeping the first family that passes. Nothing is written to the shared store:
each attempt gets its own XDG_CONFIG_HOME.

Usage: try_family.py --jobs jobs.json --out results.jsonl [--binary B] ...
jobs.json: [{"site","profile_id","series_url","families":[...]}]
"""
import argparse
import json
import os
import shutil
import subprocess
import sys

WORK = "/tmp/p23/tfwork"


def run(cmd, timeout, env=None):
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout, env=env)
        return p.returncode, (p.stdout or "") + (p.stderr or "")
    except subprocess.TimeoutExpired:
        return 124, "driver timeout"


def profile_record(binary, profile_id):
    rc, out = run([binary, "profiles", "show", profile_id, "--json"], 60)
    if rc != 0:
        return None, out.strip()
    for line in out.splitlines():
        line = line.strip()
        if line.startswith("{"):
            try:
                return json.loads(line), ""
            except json.JSONDecodeError:
                continue
    return None, "no json in profiles show output"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--jobs", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--binary", default="/tmp/p20-scripts/bin/p23b/manga-downloader")
    ap.add_argument("--proxy", default="")
    ap.add_argument("--max-seconds", type=int, default=240)
    ap.add_argument("--chapters", type=int, default=1)
    ap.add_argument("--images", type=int, default=3)
    args = ap.parse_args()

    jobs = json.load(open(args.jobs))
    os.makedirs(WORK, exist_ok=True)
    out = open(args.out, "a", encoding="utf-8")

    for job in jobs:
        rec = {"site": job["site"], "profile_id": job["profile_id"],
               "series_url": job["series_url"], "attempts": []}
        base, err = profile_record(args.binary, job["profile_id"])
        if base is None:
            rec["status"] = "NO_PROFILE"
            rec["notes"] = err[:200]
            out.write(json.dumps(rec) + "\n")
            out.flush()
            continue

        hit = None
        for family in job.get("families") or ["madara", "mangareader", "mangathemesia", "foolslide"]:
            patched = dict(base)
            patched["family"] = family
            bpath = os.path.join(WORK, f"{job['profile_id']}.{family}.json")
            with open(bpath, "w", encoding="utf-8") as fh:
                json.dump({"schema_version": 1, "profiles": [patched]}, fh)
            store = os.path.join(WORK, "store", f"{job['profile_id']}.{family}")
            shutil.rmtree(store, ignore_errors=True)
            os.makedirs(store, exist_ok=True)
            env = dict(os.environ)
            env["XDG_CONFIG_HOME"] = store
            cmd = [args.binary, "profiles", "activate",
                   "--id", job["profile_id"], "--url", job["series_url"],
                   "--authorization", "not-required",
                   "--chapters", str(args.chapters), "--images", str(args.images),
                   "--file", bpath]
            if args.proxy:
                cmd += ["--proxy", args.proxy]
            rc, txt = run(cmd, args.max_seconds + 90, env)
            tail = [l.strip() for l in txt.strip().splitlines() if l.strip()][-3:]
            attempt = {"family": family, "exit": rc, "tail": tail}
            ok = rc == 0 and "activated " in txt
            if ok:
                import re
                m = re.search(r"chapters\s+(\d+), pages (\d+), images_ok (\d+)", txt)
                if m:
                    attempt["chapters"] = int(m.group(1))
                    attempt["pages"] = int(m.group(2))
                    attempt["images_ok"] = int(m.group(3))
            rec["attempts"].append(attempt)
            if ok:
                hit = family
                rec["status"] = "OK"
                rec["family"] = family
                break
        if hit is None:
            rec["status"] = "ALL_FAILED"
        out.write(json.dumps(rec) + "\n")
        out.flush()
        print(f"{rec['status']:10} {job['site']:30} {rec.get('family','-')}", flush=True)
    out.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())
