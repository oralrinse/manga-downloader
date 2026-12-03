#!/usr/bin/env python3
"""Select the Madara-candidate sample from the UNRECOGNISED pool.

Inputs (read-only, relative to the repo root):
  docs/mvp2/remaining-ledger.csv
  docs/mvp2/agents/{lead-sweep,sweep-probe-a,sweep-probe-b}/results.jsonl

Output: candidates.json next to this script.

The curated list is deliberate: it mixes (1) hosts the sweep already tagged
with wp_manga/madara markers, (2) hosts present in profile/data/profiles-v1.json.gz
as family=madara but disabled, and (3) /series/ and /comic/ shaped hosts, which
the tcb adapter's URL gate cannot even consider. Every entry keeps the evidence
that justified selecting it so the sample can be audited.
"""
import csv, json, os, re, gzip
from collections import Counter

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))

CURATED = [
    # (domain, why)
    ("clanmanhwa.com", "marker:wp_manga; /manga/ trailing slash"),
    ("harimanga.co.uk", "marker:madara_theme+wp_manga; /manga/ no trailing slash"),
    ("heavenmanga.com", "marker:wp_manga; /manga/ no trailing slash"),
    ("kunmanga.co.uk", "marker:madara_theme+wp_manga; /manga/ no trailing slash"),
    ("kunmanga.online", "marker:wp_manga; /manga/ trailing slash"),
    ("rocksmanga.com", "marker:wp_manga; /manga/ trailing slash; rockscans.org moved here"),
    ("scantrad-union.com", "marker:wp_manga; /manga/ trailing slash"),
    ("ycscan.com", "marker:madara_theme+wp_manga; sweep saw 404"),
    ("zazamanga.com", "marker:madara_theme; /manga/ no trailing slash"),
    ("zinmanga.art", "marker:wp_manga; /manga/ trailing slash"),
    ("freemangatop.com", "profile bundle: family=madara, disabled"),
    ("diamondfansub.com", "profile bundle: family=madara; ledger URL is a zinmanga.art alias"),
    ("zinmanga.net", "profile bundle: family=madara, disabled"),
    ("woopread.com", "/series/ shape; profile bundle: family=madara"),
    ("9grid.cc", "/series/<id>/ shape"),
    ("bacakomik.pics", "/series/ shape, cloudflare marker"),
    ("luxmanhwa.com", "/series/ shape"),
    ("eternalmangas.org", "/series/ shape"),
    ("nexcomic.com", "/series/ shape"),
    ("revivalscans.com", "/series/ shape"),
    ("platinumlilyscan.com", "/series/ shape"),
    ("webtoonlib.to", "/series/ shape"),
    ("razure.org", "/series/ shape"),
    ("shirodoujin.com", "/series/ shape, cloudflare+foolslide+mangathemesia markers"),
    ("toon-hub.com", "/comics/ shape"),
]


def load_markers():
    mark = {}
    for name in ("lead-sweep", "sweep-probe-a", "sweep-probe-b"):
        p = os.path.join(ROOT, "docs", "mvp2", "agents", name, "results.jsonl")
        if not os.path.exists(p):
            continue
        for line in open(p, encoding="utf-8"):
            try:
                d = json.loads(line)
            except Exception:
                continue
            mark.setdefault(d.get("domain"), d)
    return mark


def load_profiles():
    p = os.path.join(ROOT, "profile", "data", "profiles-v1.json.gz")
    byd = {}
    with gzip.open(p, "rt", encoding="utf-8") as fh:
        for prof in json.load(fh)["profiles"]:
            for dom in prof.get("domains", []):
                byd.setdefault(dom, prof)
    return byd


def shape(u):
    m = re.search(r"https?://[^/]+(/[^/?#]+)/", u or "")
    return m.group(1) if m else ""


def main():
    rows = {r["domain"]: r for r in csv.DictReader(open(os.path.join(ROOT, "docs", "mvp2", "remaining-ledger.csv"), encoding="utf-8"))}
    un = {d: r for d, r in rows.items() if "UNRECOGNISED" in (r.get("closure", "") + r.get("status", ""))}
    mark = load_markers()
    prof = load_profiles()

    out = []
    missing = []
    for dom, why in CURATED:
        r = un.get(dom)
        if not r:
            missing.append(dom)
            continue
        m = mark.get(dom, {})
        p = prof.get(dom)
        out.append({
            "domain": dom,
            "series_url": r["series_url"],
            "ledger_notes": r["notes"],
            "sweep_markers": m.get("markers", ""),
            "sweep_status": m.get("status", ""),
            "profile_bundle": ({"family": p["family"], "enabled": p["enabled"],
                                "verification": p["verification_status"]} if p else None),
            "url_shape": shape(r["series_url"]),
            "why_selected": why,
        })

    # Sanity: every row really is UNRECOGNISED in the pool.
    assert all("UNRECOGNISED" in (un[x["domain"]].get("closure", "") + un[x["domain"]].get("status", "")) for x in out)
    json.dump(out, open(os.path.join(HERE, "candidates.json"), "w"), indent=1, ensure_ascii=False)
    print(f"pool={len(un)} selected={len(out)} missing={missing}")
    print("shapes:", Counter(x["url_shape"] for x in out).most_common())


if __name__ == "__main__":
    main()
