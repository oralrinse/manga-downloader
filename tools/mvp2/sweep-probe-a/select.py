#!/usr/bin/env python3
"""sweep-probe-a STEP 2: rank probe.jsonl into candidates.jsonl (max 90).

Priority mirrors the brief:
  A) wp-manga / madara marker AND >=1 series link
  B) mangastream marker, or a plain-html-looking chapter list (>=5 chapter links)
  C) >=2 series links with any pattern
Skip parked pages, blogs, marketplaces, redirect-to-other-site rows and
Cloudflare challenge pages. Alias domains fold onto final_host.
"""

import argparse
import json
import sys

SKIP_KIND = {"parked", "blog", "redirect-other", "unreachable", "http-error", "error"}
CHALLENGE_TITLES = ("just a moment", "attention required", "verifying you are human",
                    "checking your browser", "ddos-guard", "access denied")


def priority(rec):
    m = set(rec.get("markers") or [])
    sc = rec.get("series_count", 0)
    ch = rec.get("chapter_links", 0)
    title = (rec.get("title") or "").lower()
    if any(t in title for t in CHALLENGE_TITLES):
        return None
    if "cloudflare" in m and rec.get("home_status") in (403, 503) and sc == 0 and ch < 5:
        return None
    if rec.get("site_kind") in SKIP_KIND:
        return None
    if rec.get("home_status") not in (200, 202):
        return None
    if not rec.get("series_url"):
        return None
    wp = ("wp_manga" in m) or ("madara_theme" in m)
    tier = None
    score = 0
    if wp and sc >= 1:
        tier = "A"
        score = 300
        if "madara_theme" in m:
            score += 40
        if "wp_manga" in m:
            score += 40
    elif "mangastream" in m or ch >= 5:
        tier = "B"
        score = 200
        if "mangastream" in m:
            score += 40
        score += min(ch, 40)
    elif sc >= 2:
        tier = "C"
        score = 100 + min(sc, 40)
    else:
        return None
    score += min(sc, 30)
    if "mangathemesia" in m:
        score += 25
    if rec.get("final_host") == rec.get("domain"):
        score += 5
    return tier, score


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("probe")
    ap.add_argument("--out", required=True)
    ap.add_argument("--max", type=int, default=90)
    args = ap.parse_args()

    recs = []
    with open(args.probe, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if not line:
                continue
            try:
                recs.append(json.loads(line))
            except json.JSONDecodeError:
                pass

    scored = []
    for r in recs:
        p = priority(r)
        if p:
            scored.append((p[0], p[1], r))
    scored.sort(key=lambda t: (t[0] != "A", t[0] != "B", -t[1]))

    picked, seen_final, seen_series, per_tier = [], {}, {}, {"A": 0, "B": 0, "C": 0}
    for tier, score, r in scored:
        fh = r.get("final_host") or r["domain"]
        su = r.get("series_url", "")
        if fh in seen_final or su in seen_series:
            continue
        seen_final[fh] = True
        seen_series[su] = True
        per_tier[tier] += 1
        picked.append({
            "domain": r["domain"], "final_host": fh,
            "home_status": r.get("home_status"), "markers": r.get("markers", []),
            "series_url": su, "series_pattern": r.get("series_pattern"),
            "series_count": r.get("series_count"),
            "probe_chapters": r.get("chapter_links", 0),
            "chapter_pattern": r.get("chapter_pattern"),
            "title": r.get("title", ""), "tier": tier, "rank": score,
        })
        if len(picked) >= args.max:
            break

    with open(args.out, "w", encoding="utf-8") as fh:
        for c in picked:
            fh.write(json.dumps(c, ensure_ascii=False) + "\n")
    print(f"probed_records={len(recs)} eligible={len(scored)} picked={len(picked)} "
          f"tiers={per_tier}", file=sys.stderr)
    for c in picked[:15]:
        print(f"  {c['tier']} {c['rank']:4d} {c['domain']:30s} -> {c['final_host']:26s} "
              f"{c['series_pattern']}/{c['series_count']} ch={c['probe_chapters']} "
              f"{','.join(c['markers'])}", file=sys.stderr)


if __name__ == "__main__":
    main()
