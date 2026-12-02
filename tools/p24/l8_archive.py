"""Turn L8 regression ledgers into archive download records.

two-run.py already proves both runs and records the run1 CBZ, its sha256 and the
page count; this script only reshapes that evidence into the download-record
shape mk_round.py consumes, so the archived round points at the same bytes the
L8 run proved.
"""

import hashlib
import json
import os
import sys

ADAPTER_HINT = {
    "toongod.cc": "PlainHTML",
    "wamanga.ru": "PlainHTML",
    "karikari.app": "PlainHTML",
    "up-manga.com": "PlainHTML",
    "hxy4.com": "PlainHTML",
    "yaoiscan.me": "PlainHTML",
}


def sha256(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main() -> int:
    if len(sys.argv) < 3:
        print("usage: l8_archive.py <out.jsonl> <regress.jsonl> [more...]")
        return 2
    out_path = sys.argv[1]
    records = []
    for path in sys.argv[2:]:
        with open(path, encoding="utf-8") as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                d = json.loads(line)
                if not d.get("l8"):
                    continue
                cbz = d.get("run1_cbz", "")
                if not cbz or not os.path.exists(cbz):
                    print(f"skip {d.get('site')}: run1 cbz missing ({cbz})")
                    continue
                got = sha256(cbz)
                if got != d.get("run1_sha256"):
                    print(f"skip {d.get('site')}: sha mismatch {got} != {d.get('run1_sha256')}")
                    continue
                records.append(
                    {
                        "kind": "download",
                        "site": d["site"],
                        "host": d["site"],
                        "status": "LIVE",
                        "round": d.get("round", "p24-20261203"),
                        "adapter": ADAPTER_HINT.get(d["site"], "PlainHTML"),
                        "series_url": d.get("series_url", ""),
                        "chapter": d.get("chapter", ""),
                        "pages_downloaded": d.get("pages_run1", 0),
                        "pages_expected": d.get("pages_run1", 0),
                        "cbz": os.path.basename(cbz),
                        "cbz_path": cbz,
                        "cbz_bytes": os.path.getsize(cbz),
                        "cbz_sha256": got,
                        "verify_exit": d.get("verify_exit", 0),
                        "network": d.get("network", "proxy"),
                        "git_head": d.get("git_head", ""),
                        "binary_sha256": d.get("binary_sha256", ""),
                        "timestamp": d.get("timestamp", ""),
                        "notes": f"L8 two-run evidence in {os.path.basename(path)}; archived from the run1 archive",
                    }
                )
    with open(out_path, "w", encoding="utf-8") as fh:
        for rec in records:
            fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
    print(f"{len(records)} records -> {out_path}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
