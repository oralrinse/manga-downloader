"""Distinguish genuinely new p24 domains from ones P23 already proved.

A domain counts as new for the round only if it does not appear in the earlier
round's download ledger. Re-verified domains inflate nothing but the archive.
"""

import json
import os

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
RAW = os.path.join(REPO, "docs", "site-integration", "raw")
ALIAS = {
    # domains proved to be byte-identical aliases of another site, so they add
    # reachability but no independent content
    "twbzmg.com": "www.twmanga.com (same chapter bytes, sha ccf7bd0ca00f / 684e8893ca00)",
    "hxy10.com": "hxy4.com (chapter 40 of /manhua/125930 both give ef736c047ea7, 25 pages, 7,124,251 B)",
}


def sites(path):
    out = set()
    if not os.path.exists(path):
        return out
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            d = json.loads(line)
            if d.get("status") == "LIVE":
                out.add(d.get("site") or d.get("host") or "")
    return out


def main():
    prev = sites(os.path.join(RAW, "downloads-p23-20261203.jsonl"))
    prev |= sites(os.path.join(RAW, "downloads-p22-20261202.jsonl"))
    cur = sites(os.path.join(RAW, "downloads-p24-20261203.jsonl"))
    new = sorted(cur - prev)
    redo = sorted(cur & prev)
    print(f"p24 live domains: {len(cur)}")
    print(f"new for this round: {len(new)}")
    for d in new:
        print(f"  {d}" + (f"  [alias of {ALIAS[d]}]" if d in ALIAS else ""))
    print(f"re-verified from an older round: {len(redo)}")
    for d in redo:
        print(f"  {d}")


if __name__ == "__main__":
    main()
