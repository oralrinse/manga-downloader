#!/usr/bin/env python3
"""Dump the top flight arrays per host with sample entries, for manual triage."""
import gzip
import json
import os
import re
import sys

import parse_flight as pf

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))


def main():
    ev = {}
    with open(os.path.join(HERE, "evidence.jsonl"), encoding="utf-8") as fh:
        for line in fh:
            if line.strip():
                o = json.loads(line)
                ev[o["domain"]] = o
    for domain, e in ev.items():
        snap = e.get("page_snapshot")
        if not snap:
            print(f"\n=== {domain}: no snapshot")
            continue
        html = gzip.open(os.path.join(HERE, snap), "rb").read().decode("utf-8", "replace")
        stream, pushes, bad = pf.flight_stream(html)
        print(f"\n=== {domain}  http={e.get('http_status')} bytes={e.get('bytes')} "
              f"pushes={pushes} stream={len(stream)} next_data={e.get('has_next_data')} "
              f"buildId={e.get('build_id')!r} ch_anchors={e.get('anchors_chapterish')}")
        if not stream:
            continue
        # chapter-ish key occurrences regardless of array shape
        hits = {}
        for m in re.finditer(r'"([A-Za-z0-9_$]*(?:[Cc]hapter|[Ee]pisode|[Bb]olum|'
                             r'[Ss]lug|[Ii]ssue)[A-Za-z0-9_$]*)"\s*:', stream):
            k = m.group(1)
            hits[k] = hits.get(k, 0) + 1
        if hits:
            print("  keys:", json.dumps(dict(sorted(hits.items(), key=lambda x: -x[1])[:12])))
        found = []
        seen = set()
        for m in pf.ARRAY_KEY_RE.finditer(stream):
            key = m.group(1)
            if key in seen:
                continue
            seen.add(key)
            raw = pf.balanced(stream, m.end() - 1)
            if not raw:
                continue
            try:
                arr = json.loads(raw)
            except json.JSONDecodeError:
                continue
            if isinstance(arr, list) and arr and all(isinstance(x, dict) for x in arr):
                score, info = pf.chapter_score(key, arr)
                if score >= 5:
                    found.append((score, key, arr, info))
        found.sort(key=lambda x: -x[0])
        for score, key, arr, info in found[:4]:
            print(f"  * {key!r} score={score} n={len(arr)} ch_like={info['chapter_like']} "
                  f"fields={info['fields']}")
            for entry in arr[:2]:
                s = json.dumps(entry, ensure_ascii=False)
                print("      ", s[:460])
        if not found:
            # show any arrays at all, largest first, to spot non-dict chapter shapes
            generic = []
            for m in pf.ARRAY_KEY_RE.finditer(stream):
                key = m.group(1)
                raw = pf.balanced(stream, m.end() - 1)
                if not raw:
                    continue
                try:
                    arr = json.loads(raw)
                except json.JSONDecodeError:
                    continue
                if isinstance(arr, list) and len(arr) >= 2:
                    generic.append((len(arr), key, arr))
            generic.sort(key=lambda x: -x[0])
            for n, key, arr in generic[:6]:
                sample = json.dumps(arr[:2], ensure_ascii=False)[:300]
                print(f"  . {key!r} n={n} sample={sample}")


if __name__ == "__main__":
    main()
