#!/usr/bin/env python3
"""One-off: align report_numbers.py with the real ledger/queue column names."""
import pathlib

p = pathlib.Path(__file__).with_name("report_numbers.py")
s = p.read_text(encoding="utf-8")
old = '    ledger_state = collections.Counter(r["state"] for r in ledger)'
new = (
    '    ledger_state = collections.Counter(\n'
    '        (r.get("closure") or r.get("status") or "").upper() for r in ledger\n'
    '    )'
)
assert old in s, "ledger counter not found"
s = s.replace(old, new)
old_q = '    queue_tier = collections.Counter(r.get("tier", "") for r in queue)'
new_q = (
    '    queue_tier = collections.Counter(\n'
    '        r.get("tier", "") for r in queue if (r.get("state") or "") == "QUEUED_ELIGIBLE"\n'
    '    )'
)
assert old_q in s, "queue counter not found"
s = s.replace(old_q, new_q)
p.write_text(s, encoding="utf-8")
print("patched")
