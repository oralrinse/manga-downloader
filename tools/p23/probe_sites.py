"""Run site-probe over a jobs JSON and print one line per site.

Written as a file rather than an inline heredoc because nested f-strings with
escaped quotes do not survive the PowerShell -> wsl -> bash -> python quoting
chain.

Usage: probe_sites.py jobs.json [--probe PATH] [--proxy URL] [--timeout 60s]
"""
import argparse
import json
import subprocess


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("jobs")
    ap.add_argument("--probe", default="/tmp/p20-scripts/bin/7149d71/site-probe")
    ap.add_argument("--proxy", default="")
    ap.add_argument("--timeout", default="60s")
    args = ap.parse_args()

    jobs = json.load(open(args.jobs, encoding="utf-8"))
    for job in jobs:
        cmd = [args.probe, "-url", job["series_url"], "-timeout", args.timeout]
        if args.proxy:
            cmd += ["-proxy", args.proxy]
        proc = subprocess.run(cmd, capture_output=True, text=True, timeout=300)
        line = ""
        for candidate in proc.stdout.strip().splitlines():
            if candidate.startswith("{"):
                line = candidate
        if not line:
            err = (proc.stderr or proc.stdout).strip().splitlines()
            print(f"{job['site']:28} PROBE_FAIL {err[-1][:80] if err else ''}")
            continue
        rec = json.loads(line)
        err = (rec.get("error") or "")[:70]
        print(f"{job['site']:28} adapter={rec.get('adapter', '-')!s:20} "
              f"chapters={rec.get('chapters')} pages={rec.get('pages')} "
              f"failed={rec.get('failed_step')} err={err}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
