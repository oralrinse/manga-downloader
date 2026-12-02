"""Probe the candidates a discovery run produced, and report which yield chapters.

Usage: disc_probe.py <discover.jsonl> [limit]
"""

import json
import sys

from subprocess import run

PROBE = "/tmp/p20-scripts/bin/p24k/site-probe"
PROXY = "http://127.0.0.1:10808"


def first_candidates(path):
    out = []
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                d = json.loads(line)
            except json.JSONDecodeError:
                continue
            cands = d.get("candidates") or []
            if not cands:
                continue
            c = cands[0]
            u = c.get("url") if isinstance(c, dict) else str(c)
            if u:
                out.append(u)
    return out


def main():
    path = sys.argv[1]
    hosts = first_candidates(path)
    print(f"{len(hosts)} hosts with a first candidate")
    ok = 0
    for u in hosts:
        p = run(
            [PROBE, "-url", u, "-timeout", "45s", "-proxy", PROXY],
            capture_output=True,
            text=True,
        )
        line = (p.stdout or "").strip().splitlines()
        rec = {}
        for l in line:
            l = l.strip()
            if l.startswith("{"):
                try:
                    rec = json.loads(l)
                except json.JSONDecodeError:
                    pass
        adapter = rec.get("adapter") or "-"
        chapters = rec.get("chapters") or 0
        pages = rec.get("pages") or 0
        step = rec.get("failed_step") or ""
        err = (rec.get("error") or "")[:60]
        good = adapter not in ("", "-") and chapters > 0
        ok += 1 if good else 0
        print(f"{'OK ' if good else '   '} {u} adapter={adapter} chapters={chapters} pages={pages} {step} {err}")
    print(f"{ok}/{len(hosts)} recognise with chapters")


if __name__ == "__main__":
    main()
