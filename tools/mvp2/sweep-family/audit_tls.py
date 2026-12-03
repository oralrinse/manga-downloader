#!/usr/bin/env python3
"""Audit TLS reachability for every swept domain with certificate verification ON.

The sweep driver fetched homepages with verify=False so it could force http
fallback, which means expired/invalid certificates were silently accepted while
the pinned Go binary (which validates certificates) rejected the site. This audit
records, per domain, whether https works with verification, the TLS error text,
and whether a plain-http fallback serves anything.

Writes docs/mvp2/agents/sweep-family/tls-audit.jsonl, one line per domain.
"""
from __future__ import annotations

import json
import ssl
import sys
from pathlib import Path

import requests

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
QUEUE = ROOT / "docs" / "mvp2" / "queue.csv"
OUT = ROOT / "docs" / "mvp2" / "agents" / "sweep-family" / "tls-audit.jsonl"
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")


def rows():
    import csv
    with QUEUE.open(encoding="utf-8", newline="") as fh:
        for r in csv.DictReader(fh):
            if r.get("state") == "QUEUED_ELIGIBLE" and r.get("tier") == "C1_FAMILY_PROFILE":
                yield r


def check(url: str):
    try:
        r = requests.get(url, proxies={"http": PROXY, "https": PROXY}, timeout=25,
                         headers={"User-Agent": UA}, allow_redirects=True)
        return r.status_code, r.url, ""
    except requests.exceptions.SSLError as exc:
        return None, "", f"SSL: {str(exc)[:220]}"
    except Exception as exc:  # noqa: BLE001 - record, do not crash the audit
        return None, "", f"{type(exc).__name__}: {str(exc)[:200]}"


def main() -> int:
    domains = [r["domain"].strip() for r in rows()]
    done = set()
    if OUT.exists():
        for line in OUT.read_text(encoding="utf-8").splitlines():
            if line.strip():
                done.add(json.loads(line)["domain"])
    with OUT.open("a", encoding="utf-8") as fh:
        for d in domains:
            if d in done:
                continue
            st, final, err = check(f"https://{d}/")
            http_st, http_final, http_err = (None, "", "")
            if st is None:
                http_st, http_final, http_err = check(f"http://{d}/")
            rec = {"domain": d, "https_status": st, "https_final": final,
                   "https_error": err, "http_status": http_st, "http_final": http_final,
                   "http_error": http_err}
            fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
            fh.flush()
            flag = "OK" if st else "TLS/ERR"
            print(f"{d:26s} {flag:8s} https={st} {err[:70]} http={http_st}")
    print("audit done")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
