#!/usr/bin/env python3
"""Print bucketed evidence for report.md (counts + a few examples per class)."""
from __future__ import annotations

import json
import re
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
AG = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"
rows = [json.loads(l) for l in (AG / "results.jsonl").read_text(encoding="utf-8").splitlines() if l.strip()]


def bucket(rec: dict) -> str:
    n = (rec.get("notes") or "").lower()
    st = rec["status"]
    if st == "BLOCKED":
        for k, label in (
            ("just a moment", "cloudflare-js"),
            ("challenge", "cloudflare/challenge"),
            ("cf-", "cloudflare"),
            ("captcha", "captcha"),
            ("403", "http-403"),
            ("429", "http-429"),
            ("ddos", "ddos-guard"),
            ("access denied", "access-denied"),
            ("age", "age-gate"),
        ):
            if k in n:
                return label
        return "other-block"
    if st == "UNREACHABLE":
        if rec.get("tls_bad"):
            return "tls-cert-rejected"
        for k, label in (
            ("name or service", "dns-nxdomain"),
            ("no route", "no-route"),
            ("connection refused", "conn-refused"),
            ("timeout", "tcp-timeout"),
            ("reset by peer", "conn-reset"),
        ):
            if k in n or k in str(rec.get("home_status") or "").lower():
                return label
        return f"other ({rec.get('home_status')})"
    if st == "NO_SERIES_LINK":
        host = (rec.get("final_host") or "")
        if re.match(r"^ww\d+\.", host):
            return "redirected to wwNN parked/adult template"
        if "placeholder" in n:
            return "placeholder/parked page"
        return "real page, no recognised series link"
    return ""


for status in ("BLOCKED", "UNREACHABLE", "NO_SERIES_LINK"):
    sub = [r for r in rows if r["status"] == status]
    c = Counter(bucket(r) for r in sub)
    print(f"== {status} ({len(sub)})")
    for k, v in c.most_common():
        ex = [r["domain"] for r in sub if bucket(r) == k][:3]
        print(f"   {v:3d}  {k}  e.g. {', '.join(ex)}")

for status in ("ALIAS", "SHORT_CHAPTER", "NO_CHAPTERS", "LIVE_PARTIAL"):
    sub = [r for r in rows if r["status"] == status]
    print(f"== {status} ({len(sub)})")
    for r in sub:
        print(f"   {r['domain']} -> {r.get('final_host')} pages={r.get('pages')} ser={r.get('series_url')}")
        print(f"      {(r.get('notes') or '')[:160]}")

print("== live rows raw")
for r in rows:
    if r["status"] in ("LIVE", "LIVE_PARTIAL"):
        print(json.dumps({k: r.get(k) for k in ("domain", "final_host", "home_status", "series_url", "series_source", "probe_chapters", "exit_code", "pages", "bytes", "cbz_sha256", "verify_exit", "l7", "l8", "run1", "run2")}, ensure_ascii=False))

h = Counter(r.get("home_status") for r in rows)
print("== home_status mix:", dict(h))
