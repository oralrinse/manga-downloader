#!/usr/bin/env python3
"""Extract SiteSelector entries from a Go source file and compare two revisions.

Used to prove that hoisting the plainhtml selector table to package level did not
silently change any selector: only the container moved, plus new entries for the
sites added this round.

Usage: sel_compare.py <old-file> <new-file>
"""
import re
import sys
from collections import Counter

FIELD = re.compile(r'^\s*([A-Z][A-Za-z]*):\s*(`[^`]*`|"(?:[^"\\]|\\.)*")\s*,\s*$')


def parse_fields(block):
    fields = {}
    for line in block.splitlines():
        m = FIELD.match(line)
        if not m:
            continue
        name, raw = m.group(1), m.group(2)
        val = raw[1:-1] if raw.startswith("`") else raw[1:-1].encode().decode("unicode_escape")
        fields[name] = val
    return tuple(sorted(fields.items())) if fields else None


def table_entries(path):
    """Entries of the []SiteSelector literal (the ordered matching table)."""
    text = open(path, encoding="utf-8").read()
    start = text.find("[]SiteSelector{")
    if start < 0:
        raise SystemExit(f"{path}: no []SiteSelector literal found")
    i = text.index("{", start)
    depth = 0
    blocks, cur_start = [], None
    while i < len(text):
        ch = text[i]
        if ch == "{":
            depth += 1
            if depth == 2:
                cur_start = i + 1
        elif ch == "}":
            if depth == 2 and cur_start is not None:
                e = parse_fields(text[cur_start:i])
                if e:
                    blocks.append(e)
                cur_start = None
            depth -= 1
            if depth == 0:
                break
        i += 1
    return blocks


def standalone_entries(path):
    """Single `= SiteSelector{...}` values declared outside the table."""
    text = open(path, encoding="utf-8").read()
    out = []
    for m in re.finditer(r"=\s*SiteSelector\{\n", text):
        i = m.end() - 1
        if text[m.start() - 2:m.start()] == "[]":
            continue
        depth, j = 0, i
        while j < len(text):
            if text[j] == "{":
                depth += 1
            elif text[j] == "}":
                depth -= 1
                if depth == 0:
                    break
            j += 1
        e = parse_fields(text[i + 1:j])
        if e:
            out.append(e)
    return out


def show(label, entries):
    print(f"{label}: {len(entries)}")


def main():
    old = table_entries(sys.argv[1])
    new = table_entries(sys.argv[2])
    show("old table entries", old)
    show("new table entries", new)
    oldc, newc = Counter(old), Counter(new)
    removed, added = oldc - newc, newc - oldc
    if removed:
        print(f"REMOVED/CHANGED ({sum(removed.values())}):")
        for e, n in removed.items():
            print(f"  x{n} {dict(e)}")
    if added:
        print(f"ADDED ({sum(added.values())}):")
        for e, n in added.items():
            print(f"  x{n} {dict(e)}")
    standalone = standalone_entries(sys.argv[2])
    if standalone:
        print(f"standalone entries in new file: {len(standalone)}")
        for e in standalone:
            print(f"  {dict(e)}")
    if not removed and not added:
        print("table selector sets identical")
    return 1 if removed else 0


if __name__ == "__main__":
    sys.exit(main())
