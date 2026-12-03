#!/usr/bin/env python3
"""Print the per-host fact table that feeds the classification."""
import json
import os
import sys

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))


def main():
    ev = [json.loads(l) for l in open(os.path.join(HERE, "evidence.jsonl"), encoding="utf-8")]
    fl = {}
    for l in open(os.path.join(HERE, "flight.jsonl"), encoding="utf-8"):
        o = json.loads(l)
        fl[o["domain"]] = o
    exits = {}
    for l in open(os.path.join(HERE, "cli-exits.txt"), encoding="utf-8"):
        if "exit=" in l:
            d, e = l.rsplit("exit=", 1)
            exits[d.strip()] = e.strip()
    first = {}
    for d in exits:
        p = os.path.join(HERE, "runs", d, "cli.log")
        if os.path.exists(p):
            with open(p, encoding="utf-8", errors="replace") as fh:
                first[d] = fh.readline().strip()
    print("domain\tstatus\tbytes\tanchors\tanch_num\tpushes\tnext_data\tbuild_id\tflight_best\tcli")
    for e in sorted(ev, key=lambda r: r["domain"]):
        d = e["domain"]
        f = fl.get(d, {})
        best = f.get("best") or {}
        b = f"{best.get('key')}({best.get('n')})" if best else "-"
        print("\t".join([
            d, str(e["http_status"]), str(e["bytes"]),
            str(e["anchors_chapterish"]), str(e["anchors_numbered_text"]),
            str(e["next_f_pushes"]), "y" if e["has_next_data"] else "n",
            (e.get("build_id") or "")[:14], b,
            first.get(d, f"exit={exits.get(d)}"),
        ]))


if __name__ == "__main__":
    main()
