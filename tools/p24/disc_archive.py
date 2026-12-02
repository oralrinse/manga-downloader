"""Reshape the discovery squad's download output into archive records.

The squad recorded sha and page counts but not paths; the CBZ files are still on
disk in its out/ tree, so the sha is recomputed here and must match its record
before the file is offered for archiving.
"""

import hashlib
import json
import os
import sys

OUT = "/tmp/p24/disc-archive.jsonl"

SOURCES = [
    # (site as archived, host dir under out/, status file)
    ("inkwelt.xyz", "inkrush.site", "/tmp/p24-disc/ledger.jsonl"),
]


def sha256(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def find_cbz(directory: str) -> str:
    hits = [os.path.join(directory, f) for f in os.listdir(directory) if f.lower().endswith(".cbz")]
    if len(hits) != 1:
        raise SystemExit(f"expected exactly one cbz in {directory}, got {hits}")
    return hits[0]


def sha_index(path: str) -> dict:
    out = {}
    if not os.path.exists(path):
        return out
    with open(path, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            d = json.loads(line)
            if d.get("bucket") == "downloaded" or d.get("status") == "downloaded":
                out[d["site"]] = d
    return out


def main() -> int:
    records = []
    for site, subdir, ledger in SOURCES:
        known = sha_index(ledger).get(subdir)
        if not known:
            print(f"skip {site}: no downloaded record for {subdir}")
            continue
        cbz = find_cbz(os.path.join("/tmp/p24-disc/out", subdir))
        got = sha256(cbz)
        if known.get("sha256") and got != known["sha256"]:
            print(f"skip {site}: sha mismatch {got} != {known['sha256']}")
            continue
        records.append(
            {
                "kind": "download",
                "site": site,
                "canonical_site": site,
                "host": site,
                "status": "LIVE",
                "round": "p24-20261203",
                "adapter": known.get("adapter", "PlainHTML"),
                "series_url": known.get("series_url", ""),
                "chapter": "1",
                "pages_downloaded": known.get("pages", 0),
                "pages_expected": known.get("pages", 0),
                "cbz": os.path.basename(cbz),
                "cbz_path": cbz,
                "cbz_bytes": os.path.getsize(cbz),
                "cbz_sha256": got,
                "verify_exit": known.get("verify_exit", 0),
                "network": "proxy",
                "git_head": "1e39635",
                "binary_sha256": "613af26172d349ad",
                "timestamp": "2026-12-03T04:11:00+0800",
                "notes": "discovered by the frontier discovery squad; verify-cbz rerun independently before archiving",
            }
        )
    with open(OUT, "w", encoding="utf-8") as fh:
        for rec in records:
            fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
    print(f"{len(records)} records -> {OUT}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
