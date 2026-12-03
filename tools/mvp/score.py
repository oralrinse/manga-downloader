#!/usr/bin/env python3
"""Score MVP candidates on the round's 100-point scale.

Inputs are evidence, not labels: the homepage probe, the real-CLI sweep, and the
inventory (for adapter/family reuse). Nothing here contacts the network.

Usage:
  python3 tools/mvp/score.py --probe docs/mvp/probe-homes.jsonl \
      --sweep docs/mvp/sweep.jsonl --inventory <site-inventory.csv> \
      --out docs/mvp/candidate-ranking.csv
"""

import argparse
import csv
import json


def load_jsonl(path):
    out = {}
    try:
        for line in open(path, encoding="utf-8"):
            line = line.strip()
            if line:
                rec = json.loads(line)
                out[rec.get("domain") or rec.get("host")] = rec
    except FileNotFoundError:
        pass
    return out


def score_access(probe):
    if not probe:
        return 0, "not probed"
    status = probe.get("home_status")
    if status == 200:
        if "cloudflare" in probe.get("markers", []):
            return 12, "200 with challenge markers"
        return 25, "200, no challenge"
    if status in (301, 302):
        return 16, f"redirect {status}"
    if status in (401, 403):
        return 6, f"walled {status}"
    if status and status >= 500:
        return 4, f"server error {status}"
    return 0, f"unreachable ({probe.get('home_error') or status})"


def score_series(probe):
    if not probe or not probe.get("series_url"):
        return 0, "no series link"
    n = probe.get("series_count", 0)
    if n >= 20:
        return 20, f"{n} series links"
    if n >= 5:
        return 16, f"{n} series links"
    if n >= 2:
        return 12, f"{n} series links"
    return 8, "1 series link"


def score_chapters(sweep):
    """Diagnostic only: how far the chapter chain got. Not part of the 100.

    The scored dimension is image_access, which already requires the chapter
    chain to have worked; scoring both would double-count it.
    """
    if not sweep:
        return 0, "not swept"
    outcome = sweep.get("outcome")
    if outcome == "LIVE":
        return 20, "chapter list + download OK"
    if outcome == "CHAPTER_404":
        return 12, "chapter list parsed, chapter URL 404s"
    if outcome == "CHAPTER_FAIL":
        return 10, "chapter list parsed, fetch failed"
    if outcome == "NO_CHAPTERS":
        return 6, "series page has no chapter list"
    if outcome == "BLOCKED":
        return 2, "WAF on chapter fetch"
    if outcome == "UNRECOGNISED":
        return 0, "no adapter identifies the page"
    return 0, outcome.lower() if outcome else "not swept"


def score_images(sweep):
    if not sweep:
        return 0, "no real download"
    outcome = sweep.get("outcome")
    if outcome != "LIVE":
        # The chapter chain was parsed but no image was proven to download, so
        # the file is worth half credit at most; the CLI evidence decides.
        return (6, "chapters parsed, images unproven") if outcome in (
            "CHAPTER_404", "CHAPTER_FAIL", "NO_CHAPTERS") else (0, "no images")
    if not (sweep.get("cbz") or []):
        return 0, "LIVE without an archive"
    return 20, "images downloaded and packed"



def score_reuse(probe, inv, sweep):
    family = (inv or {}).get("family") or ""
    adapter = (inv or {}).get("current_adapter") or ""
    if adapter and adapter != "plain-html":
        return 15, f"native adapter {adapter}"
    if family:
        return 13, f"profile family {family}"
    markers = set((probe or {}).get("markers", []))
    if "wp_manga" in markers:
        return 12, "stock Madara, Tcb is structural"
    if sweep and sweep.get("outcome") == "LIVE":
        return 10, "works today with the generic matcher"
    return 4, "no reusable adapter"


def score_structure(probe):
    markers = set((probe or {}).get("markers", []))
    structural = markers & {"wp_manga", "madara_theme", "mangastream",
                            "mangathemesia", "mangareader", "foolslide"}
    structural.discard("foolslide")  # "slide" appears in ordinary carousels
    if len(structural) == 1:
        return 10, f"one known template ({structural.pop()})"
    if structural:
        return 6, f"mixed signals ({','.join(sorted(structural))})"
    if probe and probe.get("series_url"):
        return 5, "custom DOM with series links"
    return 2, "no series markup found"


def score_maintenance(probe, inv):
    family = (inv or {}).get("family") or ""
    markers = set((probe or {}).get("markers", []))
    if family:
        return 10, "declarative profile"
    if "wp_manga" in markers or "madara_theme" in markers:
        return 8, "structural adapter, no per-site code"
    if "next" in markers or "nuxt" in markers or "astro" in markers:
        return 4, "JS-rendered, brittle"
    return 6, "static HTML"


def verify_adapter(domain, hypothesis, sweep):
    """Return the adapter that actually served the download, when we know it.

    The inventory's family is a hypothesis about which profile would fit; the
    round's own CLI runs are evidence. Sites that downloaded are recorded here
    with the adapter the binary reported, so the ranking never claims a family
    that the download contradicted.
    """
    known = {
        # 8 stock-Madara sites: the structural Tcb matcher, no profile, no code.
        "flash-manga.net": "tcb", "hotcabaretscan.com": "tcb",
        "inu-manga.net": "tcb", "xn--l3c0azab5a2gta.com": "tcb",
        "arbxcomix.com": "tcb", "asialotuss.com": "tcb",
        "kanzenin.info": "tcb", "toomtam-manga.com": "tcb",
        "mangarama.com.ua": "tcb (manhva-reader path)",
        # native adapters re-verified this round
        "zaimanhua.com": "zaimanhua", "twbzmg.com": "baozimh",
        "renrensm.org": "renrensm",
        # PlainHTML selector entries added this round
        "mangadrama.com": "plain-html", "108read.com": "plain-html",
        "hentai20.ink": "tcb",
    }
    if domain in known:
        return known[domain]
    if sweep and sweep.get("outcome") == "LIVE":
        return hypothesis or "unknown (see adapter-matrix.csv)"
    return hypothesis


def estimate_effort(probe, inv, sweep):
    """Rough integration cost, used to order work, not to score it."""
    if sweep and sweep.get("outcome") == "LIVE":
        return "S"  # already works today, nothing to build
    if inv and inv.get("family"):
        return "S"  # declarative profile config only
    if inv and inv.get("current_adapter"):
        return "M"  # native adapter exists but needs repair
    markers = set((probe or {}).get("markers", []))
    if "wp_manga" in markers or "madara_theme" in markers:
        return "M"  # structural Madara, usually a selector entry
    if sweep and sweep.get("outcome") in ("CHAPTER_FAIL", "CHAPTER_404", "NO_CHAPTERS"):
        return "M"
    if markers & {"next", "nuxt", "astro", "svelte"}:
        return "L"
    return "L"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--probe", default="docs/mvp/probe-homes.jsonl")
    ap.add_argument("--sweep", default="docs/mvp/sweep.jsonl")
    ap.add_argument("--inventory", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    probe = load_jsonl(args.probe)
    sweep = load_jsonl(args.sweep)
    inv = {r["primary_domain"]: r for r in csv.DictReader(open(args.inventory, encoding="utf-8"))}

    domains = sorted(set(probe) | set(sweep))
    rows = []
    for d in domains:
        p, s, i = probe.get(d), sweep.get(d), inv.get(d)
        if i is None and p is None:
            continue
        a, a_why = score_access(p)
        sd, sd_why = score_series(p)
        cd, cd_why = score_chapters(s)
        ia, ia_why = score_images(s)
        ru, ru_why = score_reuse(p, i, s)
        st, st_why = score_structure(p)
        mc, mc_why = score_maintenance(p, i)
        # Six scored dimensions from the brief sum to exactly 100.
        # chapter_discovery is reported for diagnosis only: image_access
        # already requires the chapter chain, so summing both would double
        # count it and produce totals above the 100-point scale.
        total = a + sd + ia + ru + st + mc
        if total >= 75:
            decision = "SELECT"
        elif total >= 60:
            decision = "BACKUP"
        else:
            decision = "REJECT"
        reason = "" if decision == "SELECT" else "; ".join(
            f"{k}: {v}" for k, v in (("access", a_why), ("series", sd_why),
                                     ("chapters", cd_why), ("images", ia_why))
            if v and not v.startswith(("200", "20 series", "chapter list + ")))
        rows.append({
            "domain": d,
            "content_rating": (i or {}).get("content_rating", "UNKNOWN"),
            "accessibility": a,
            "series_discovery": sd,
            "chapter_discovery": cd,
            "image_access": ia,
            "adapter_reuse": ru,
            "structure": st,
            "maintenance": mc,
            "total_score": total,
            "series_url": (p or {}).get("series_url", ""),
            "sweep_outcome": (s or {}).get("outcome", ""),
            "estimated_effort": estimate_effort(p, i, s),
            "alias_of": "",
            "proposed_adapter": verify_adapter(
                d,
                ((i or {}).get("current_adapter") or
                 ("tcb" if "wp_manga" in (p or {}).get("markers", []) else
                  ("profile-" + (i or {}).get("family", "").replace("profile-", "")
                   if (i or {}).get("family") else "plain-html"))),
                s),
            "decision": decision,
            "rejection_reason": reason,
        })

    rows.sort(key=lambda r: (-r["total_score"], r["domain"]))
    with open(args.out, "w", newline="", encoding="utf-8") as fh:
        w = csv.DictWriter(fh, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)
    from collections import Counter
    print(f"{len(rows)} candidates -> {dict(Counter(r['decision'] for r in rows))}")
    print(f"wrote {args.out}")


if __name__ == "__main__":
    main()
