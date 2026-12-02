"""Summarise download ledgers: status counts plus a failure-reason histogram.

Reason normalisation is deliberately crude but stable: the first sentence of
``notes`` (or the first ``error:`` fragment of ``cli_tail``) with digits and
URLs masked, so the same root cause groups across sites.

Usage: ledger_stats.py LEDGER [LEDGER ...]
"""
import collections
import json
import re
import sys

MASK_URL = re.compile(r"https?://\S+")
MASK_NUM = re.compile(r"\b\d+\b")


def reason_of(rec):
    text = (rec.get("notes") or "").strip()
    if not text:
        tail = rec.get("cli_tail") or []
        text = next((line for line in tail if line.strip()), "")
    text = MASK_URL.sub("<url>", text)
    text = MASK_NUM.sub("N", text)
    text = re.sub(r"\s+", " ", text).strip()
    return text[:110] or "(no reason recorded)"


def main():
    if len(sys.argv) < 2:
        print("usage: ledger_stats.py LEDGER ...", file=sys.stderr)
        return 2
    status = collections.Counter()
    reasons = collections.Counter()
    live = []
    for path in sys.argv[1:]:
        for line in open(path, encoding="utf-8"):
            line = line.strip()
            if not line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError:
                continue
            st = rec.get("status") or ("L8" if rec.get("l8") else "?")
            status[st] += 1
            if st == "LIVE":
                live.append((rec.get("site"), rec.get("adapter"), rec.get("pages_downloaded"),
                             (rec.get("cbz_sha256") or "")[:12]))
            elif st not in ("LIVE", "L8"):
                reasons[reason_of(rec)] += 1
    print("status:", dict(status))
    print("live sites:")
    for item in live:
        print("   ", item)
    print("failure reasons:")
    for reason, count in reasons.most_common(25):
        print(f"  {count:4} {reason}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
