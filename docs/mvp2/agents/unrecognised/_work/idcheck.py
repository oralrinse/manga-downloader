#!/usr/bin/env python3
"""Run the built CLI against every collected series URL (identification only).

Uses range 99999 so nothing is downloaded; the CLI prints
  "No chapters found for the specified ranges"  -> adapter identified the page
  "Site not recognised"                         -> no adapter matched
and any other text is an error banner worth recording.
"""
import json, os, subprocess, sys, time

BIN = "/tmp/md-mvp2"
OUT = "docs/mvp2/agents/unrecognised/_work/idcheck.jsonl"
PROXY = "http://127.0.0.1:10808"


def rows():
    seen = set()
    out = []
    for f, tag in (("targets.jsonl", "orig"), ("targets2.jsonl", "clean")):
        p = "docs/mvp2/agents/unrecognised/_work/" + f
        for line in open(p):
            r = json.loads(line)
            u = r["series_url"]
            if tag == "clean":
                u = u
            if u in seen:
                continue
            seen.add(u)
            out.append({"domain": r["domain"], "url": u, "tag": tag})
    return out


def classify(code, out):
    low = out.lower()
    if "site not recognised" in low:
        return "UNRECOGNISED"
    if "no chapters found for the specified ranges" in low:
        return "IDENTIFIED"
    if "blocked" in low or "challenge" in low or "cloudflare" in low:
        return "BLOCKED"
    if code != 0:
        return "ERROR"
    return "OTHER"


def main():
    todo = rows()
    print("checking", len(todo))
    with open(OUT, "w") as f:
        for i, r in enumerate(todo):
            cmd = [BIN, "-x", PROXY, "--timeout", "40s",
                   "--browser-visible-timeout", "0s", r["url"], "99999"]
            try:
                p = subprocess.run(cmd, capture_output=True, text=True, timeout=70)
                code, out = p.returncode, (p.stdout + p.stderr)
            except subprocess.TimeoutExpired:
                code, out = -1, "TIMEOUT"
            verdict = classify(code, out)
            rec = {"domain": r["domain"], "url": r["url"], "tag": r["tag"],
                   "exit": code, "verdict": verdict,
                   "message": " ".join(out.split())[:400]}
            f.write(json.dumps(rec, ensure_ascii=False) + "\n")
            f.flush()
            print("%-3d %-30s %-12s %s" % (i + 1, r["domain"], verdict,
                                           rec["message"][:90]), flush=True)
    print("done")


if __name__ == "__main__":
    main()
