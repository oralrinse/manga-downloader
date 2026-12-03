#!/usr/bin/env python3
"""P25-B: review the historical ACTIVATE_FAILED population.

Reads the P23/P24 activation ledgers from WSL /tmp (read-only) and the C1 retry
ledgers, then writes docs/p25/agents/b/activate-failed.csv.

Classification of each distinct site:
  nsfw-block     the profile/site is adult, or the only failure is one the
                 removed NSFW guard used to cause (Test() returning false)
  real-breakage  a concrete parser/transport failure (no chapters, no images,
                 401/403, host not covered, TLS, DNS)
  other          anything that does not fit either bucket
"""
from __future__ import annotations

import csv
import glob
import json
import re
from pathlib import Path

OUT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/p25/agents/b")

ADULT_WORDS = (
    "hentai", "porn", "sex", "adult", "xxx", "nsfw", "doujin", "lewd", "smut",
    "milf", "erotic", "ecchi", "18", "toonily", "manhwa18", "hiperdex", "adulto",
)
# Reasons that a removed NSFW gate could have produced. A profile Test() that
# declined because Metadata.NSFW was true would surface as "verification failed"
# with no network step named; we keep the raw reason and judge case by case.
NSFW_HINT = ("nsfw", "adult", "verification failed, profile left disabled: profile")


def norm_reason(r: str) -> str:
    r = (r or "").strip()
    # strip the common "verification failed, profile left disabled: profile <id>: "
    r = re.sub(r"^verification failed, profile left disabled: profile [^:]+:\s*", "", r)
    return r


def main() -> int:
    files = (
        sorted(glob.glob("/tmp/p23/prof-ledger-*.jsonl"))
        + sorted(glob.glob("/tmp/p23/retry-ledger-*.jsonl"))
        + ["/tmp/p23/prof-test.jsonl"]
    )
    af: dict[str, dict] = {}
    for f in files:
        try:
            fh = open(f, encoding="utf-8")
        except OSError:
            continue
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                r = json.loads(line)
            except json.JSONDecodeError:
                continue
            if r.get("status") != "ACTIVATE_FAILED":
                continue
            site = r.get("site") or ""
            if not site:
                continue
            cur = af.setdefault(site, {
                "site": site,
                "profile_id": r.get("profile_id", ""),
                "family": r.get("family", ""),
                "series_url": r.get("series_url", ""),
                "attempts": 0,
                "reasons": [],
                "adult_db": "",
                "profile_nsfw": "",
            })
            cur["attempts"] += 1
            reason = norm_reason(r.get("notes") or "")
            if reason and reason not in cur["reasons"]:
                cur["reasons"].append(reason)

    # C1 retry outcomes (p24, fixed binary + proxy)
    retry: dict[str, dict] = {}
    for f in sorted(glob.glob("/tmp/p24/retry-af-*.jsonl")):
        for line in open(f, encoding="utf-8"):
            line = line.strip()
            if not line:
                continue
            try:
                r = json.loads(line)
            except json.JSONDecodeError:
                continue
            site = r.get("site") or ""
            if not site:
                continue
            rec = retry.setdefault(site, {"statuses": [], "adapter": "", "notes": ""})
            st = r.get("status", "")
            if st not in rec["statuses"]:
                rec["statuses"].append(st)
            if r.get("adapter"):
                rec["adapter"] = r["adapter"]
            if st != "ACTIVATE_FAILED" and r.get("notes"):
                rec["notes"] = r["notes"]

    # adult signal from the profile bundle
    import gzip
    bundle = json.load(gzip.open(
        "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/profile/data/profiles-v1.json.gz",
        "rt", encoding="utf-8"))
    prof = {p["profile_id"]: p for p in bundle["profiles"]}
    prof_by_dom = {}
    for p in bundle["profiles"]:
        for d in p["domains"]:
            prof_by_dom[d.lower()] = p

    rows = []
    for site, cur in sorted(af.items()):
        p = prof.get(cur["profile_id"])
        dom = site.lower()
        name = (p or {}).get("metadata", {}).get("name", "") or dom
        adult_name = bool(re.search("|".join(ADULT_WORDS), dom)) or any(
            w in name.lower() for w in ADULT_WORDS)
        reasons = " | ".join(cur["reasons"])
        rt = retry.get(site)
        retry_status = ",".join(rt["statuses"]) if rt else ""
        # classification
        if rt and "LIVE" in rt["statuses"]:
            cls = "retry-live"
        elif adult_name:
            cls = "nsfw-plausible"
        elif "is not covered by profile domains" in reasons:
            cls = "real-breakage:host-moved"
        elif "no chapters found" in reasons or "no page image" in reasons:
            cls = "real-breakage:parser"
        elif re.search(r"received (401|403|429|5\d\d)", reasons):
            cls = "real-breakage:blocked"
        elif "no such host" in reasons or "tls" in reasons.lower():
            cls = "real-breakage:transport"
        else:
            cls = "unclassified"
        rows.append({
            "site": site,
            "profile_id": cur["profile_id"],
            "family": cur["family"],
            "attempts": cur["attempts"],
            "profile_name": name,
            "adult_name_signal": "yes" if adult_name else "no",
            "c1_retry_status": retry_status,
            "c1_retry_adapter": (rt or {}).get("adapter", ""),
            "classification": cls,
            "reasons": reasons[:400],
        })

    OUT.mkdir(parents=True, exist_ok=True)
    with (OUT / "activate-failed.csv").open("w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)
    print("sites", len(rows))
    from collections import Counter
    print(Counter(r["classification"] for r in rows))
    print(Counter(r["c1_retry_status"] for r in rows))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
