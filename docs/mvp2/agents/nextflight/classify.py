#!/usr/bin/env python3
"""Merge static-decode evidence into the final bucket table.

Bucket definitions used in report.md:
  a  works with the shipped RC binary as-is
  b  chapter list decodable with the shipped Flight primitive
     (nextFlightStream + extractBalancedJSON); only an adapter is missing
  c  chapter list exists on the page but decoding needs a step flight.go lacks
     (__NEXT_DATA__ pageProps, RSC "$id:path" refs, truncated list, anchors-only)
  d  JS-only or walled (Cloudflare 403, login, paywall, age gate, SPA)

Reads: evidence.jsonl, flight.jsonl, cli-exits.txt, readers.jsonl, nextdata.jsonl
Writes: classification.jsonl, table.md
"""
import json
import os
import sys

sys.stdout.reconfigure(encoding="utf-8", errors="replace")

HERE = os.path.dirname(os.path.abspath(__file__))

# domain -> (bucket, payload key, reader verification, note)
# reader: "ok:N" = reader page fetched and N page images decoded;
#         "shell" = reader returned 200/404 but no page list found;
#         "template-gap" = no working reader URL found;
#         "n/a" = not applicable (walled).
DECISIONS = {
    # ---- bucket b: Flight chapter list decoded, adapter missing ----
    "asuratoons.info": ("b", "chapters", "ok:14",
        "chapterNumber+slug, 52 chapters incl. ch1; reader /chapter/<series>-chapter-<n>; "
        "pages in reader 'images' array"),
    "yaoiflix.fit": ("b", "chapters", "ok:30",
        "number+slug bolum-<n>; reader /manga/<slug>/bolum-<n>; 'images' = 30 objects with position/url"),
    "toon-hub.com": ("b", "episodes", "ok:11",
        "episodeNumber+slug episode-<n>; reader /comics/<slug>/episode-<n>; 'panels' array"),
    "silentquill.net": ("b", "chapters", "ok:37",
        "chapter_no+full slug; reader /<chapter-slug>/; 'pages' 37 entries"),
    "toongrab.com": ("b", "chapters", "ok:17",
        "chapterNumber+id (no slug); reader /manga/<slug>/chapter-<n>; signed CDN 'images'"),
    "mangamori.dev": ("b", "chapters", "ok:66",
        "chapters+rawChapters, chapterNumber+id; reader /truyen/<slug>/<n>; 'pages' with imageUrl"),
    "monomanga.com.tr": ("b", "initialChapters", "ok:2",
        "the p25 sample shape: chapterNumber+slug bolum-128.2, 24 chapters + volumes; reader "
        "/manga/<slug>/bolum-<n> is 200 but its page list is not one JSON array (only 2 cdn urls in HTML)"),
    "astramanga.org": ("b", "chapters", "template-gap",
        "168 chapters (id,number,volume_number,no slug); reader URL template not found "
        "(/chapter-1/ and /1 both 404); Madara-shaped per grabber/tcb.go:50 comment"),
    "katamanga.com": ("b", "hasPart", "template-gap",
        "schema.org hasPart inside payload: 10 absolute /manga/<slug>/chapter-<n> URLs"),
    "kawaiimanga.org": ("b", "hasPart", "template-gap",
        "schema.org hasPart: 12 ComicIssue URLs /reader/<slug>/<n>"),
    "nexusscanlation.com": ("b", "capitulos", "template-gap",
        "Spanish keys (capitulos/numero/slug capitulo-<n>) — English-only key lists miss it"),
    "nuviatoon.org": ("b", "chapters", "template-gap",
        "40 chapters id/number/title; chapter URLs are id-based and were not resolved"),
    "punkrecordz.com": ("b", "chapters", "template-gap",
        "25 chapters number+slug+pageCount+firstPageUrl(/api/media/thumbnail...)"),
    "platinumlilyscan.com": ("b", "chapters", "template-gap",
        "1 live chapter only (downloadable=false, previewUrl) — not worth an adapter"),
    "renascans.net": ("b", "chapters", "template-gap", "9 chapters chapter_number+is_locked/coins"),
    "revivalscans.com": ("b", "chapters", "template-gap",
        "74 chapters id/number/title/accessRoles (newest are role-gated)"),
    "rocksmanga.com": ("b", "chapters", "template-gap", "45 chapters number+title+id"),
    "yurinekoz.com": ("b", "chapters", "template-gap", "5 chapters, number strings incl. 'Bonus 58'"),
    "oremanga.net": ("b", "chapters", "template-gap",
        "60 chapters in payload but a PlainHTML-style adapter already claims the domain and lists "
        "only 2; it also joins image URLs without '/' -> blocked host www.oremanga.netpuzzle"),
    "philiascans.org": ("b", "chapters", "shell",
        "9 chapters + 'rows' with slug chapter-9-1; the claiming adapter reports 'No chapters found'; "
        "reader /series/<slug>/chapter-1 is 200 but shows only cover art, page list likely via /api/media"),

    # ---- bucket c: needs a step the Flight primitive does not have ----
    "hyakuro.net": ("c", "__NEXT_DATA__.props.pageProps.chapters", "template-gap",
        "pages-router: 10 chapters {name,number,date} in __NEXT_DATA__ and in "
        "/_next/data/k_5Vt9HFZDEbkqTdIlUhJ/manga/<slug>.json; chapter links /manga/<slug>/download/<n>"),
    "kairatoon.net": ("c", "__NEXT_DATA__.props.pageProps.ssrChapters", "ok:0",
        "73 chapters {id,number,title,is_premium_only}; reader /webtoon/<slug>/<n> is 200 but no page array"),
    "keikomik.net": ("c", "anchors", "template-gap",
        "105 server-rendered /chapter/<slug>-chapter-<n> anchors; __NEXT_DATA__ has only item/komikList"),
    "komiwa.net": ("c", "chapters+chaptersTruncated", "template-gap",
        "payload carries 3 chapters of numChapters=12 with chaptersTruncated, but 129 /chapter/<uuid> anchors"),
    "manhwashot.lat": ("c", "chapters+anchors", "template-gap",
        "payload chapters = 957 bare integers; URLs only as 974 anchors /manga/<slug>/capitulo-<n>/"),
    "9grid.cc": ("c", "issues+anchors", "ok:33",
        "'issues' holds 3 entries (partial); real list is 32 /read/17610/<n> anchors; "
        "reader /read/17610/1 gives 'pages' 33 entries"),
    "webnex.cc": ("c", "anchors", "shell",
        "payload has only 'choices' (scanlation group); 59 /read/<id> anchors are the chapter list; "
        "the claiming adapter says 'No chapters found'"),
    "toonx.to": ("c", "initialChapters($refs)", "template-gap",
        "initialChapters alternates RSC refs like \"$1a:props:firstChapter\" with the real objects"),
    "webtoonclub.com": ("c", "initialChapters($refs)", "template-gap",
        "same RSC ref pattern; 30 entries ref+{id,chapterNumber,title,slug,pageCount}"),
    "readhindimanga.app": ("c", "initialChapters($refs)", "template-gap",
        "84 entries alternating \"$1a:props:firstChapter\" refs and chapter objects"),
    "to-corona-ex.com": ("c", "__NEXT_DATA__.props.pageProps.fallbackData", "template-gap",
        "pages-router, buildId DS4b1QnX3qhtY7L277q35; no chapter arrays in pageProps; 1 /episodes/<id> anchor"),
    "ichicomi.com": ("c", "api", "template-gap",
        "177 'chapterish' anchors are other /series/<slug> links, not chapters; per-episode list must come from an XHR"),
    "jumptoon.com": ("c", "api", "template-gap",
        "no chapter array in 143KB stream; anchors are nav only"),
    "leituramanga.net": ("c", "api", "template-gap",
        "67 pushes but no chapter array; only 3 anchors"),

    # ---- bucket d: JS-only or walled ----
    "emaqi.com": ("d", "chapters", "n/a",
        "329 chapters but VIZ-licensed, price/subscriptionAvailable/unlockWaiting -> paywall"),
    "toontaku.com": ("d", "chapterWindow", "n/a",
        "20 entries all isLocked/isAccessible=false, accessType coin_required"),
    "lezhin.jp": ("d", "none", "n/a", "adult/age gate; no chapter data server-side"),
    "simply-hentai.com": ("d", "none", "n/a",
        "URL is a listing page (series/sort-commented), not a series page; NSFW"),
    "tapas.io": ("d", "none", "n/a", "SPA, 0 __next_f pushes, no payload"),
    "webtoonlib.to": ("d", "none", "n/a", "HTTP 403 (Cloudflare-ish challenge) -> wall"),
}


# Chapter count actually decoded per host.  The auto-scan in flight.jsonl only
# sees English keys (chapters/initialChapters/episodes), so Spanish `capitulos`,
# __NEXT_DATA__ blobs and anchor-derived lists are recorded here by hand.
CHAP_COUNT = {
    "mangamori.dev": 266, "astramanga.org": 168, "revivalscans.com": 74,
    "oremanga.net": 60, "asuratoons.info": 52, "rocksmanga.com": 45,
    "nuviatoon.org": 40, "punkrecordz.com": 25, "monomanga.com.tr": 24,
    "toongrab.com": 20, "yaoiflix.fit": 17, "silentquill.net": 13,
    "kawaiimanga.org": 12, "katamanga.com": 10, "philiascans.org": 9,
    "renascans.net": 9, "toon-hub.com": 8, "yurinekoz.com": 5,
    "platinumlilyscan.com": 1, "nexusscanlation.com": 124,
    "9grid.cc": 32, "komiwa.net": 129, "webnex.cc": 59, "hyakuro.net": 10,
    "ichicomi.com": 0, "jumptoon.com": 0, "kairatoon.net": 73,
    "keikomik.net": 105, "leituramanga.net": 0, "manhwashot.lat": 974,
    "readhindimanga.app": 42, "to-corona-ex.com": 0, "toonx.to": 15,
    "webtoonclub.com": 15, "emaqi.com": 329, "toontaku.com": 20,
    "lezhin.jp": 0, "simply-hentai.com": 0, "tapas.io": 0, "webtoonlib.to": 0,
}


def main():
    ev = {json.loads(l)["domain"]: json.loads(l)
          for l in open(os.path.join(HERE, "evidence.jsonl"), encoding="utf-8")}
    fl = {}
    for l in open(os.path.join(HERE, "flight.jsonl"), encoding="utf-8"):
        o = json.loads(l)
        fl[o["domain"]] = o
    cli = {}
    for l in open(os.path.join(HERE, "cli-exits.txt"), encoding="utf-8"):
        if "exit=" in l:
            d, e = l.rsplit("exit=", 1)
            cli[d.strip()] = e.strip()
    first = {}
    for d in cli:
        p = os.path.join(HERE, "runs", d, "cli.log")
        if os.path.exists(p):
            with open(p, encoding="utf-8", errors="replace") as fh:
                first[d] = fh.readline().strip()

    missing = set(ev) - set(DECISIONS)
    extra = set(DECISIONS) - set(ev)
    if missing or extra:
        print("DECISIONS mismatch: missing", sorted(missing), "extra", sorted(extra), file=sys.stderr)
        sys.exit(1)

    rows = []
    for d in sorted(ev):
        bucket, key, reader, note = DECISIONS[d]
        best = (fl.get(d) or {}).get("best") or {}
        decoded = CHAP_COUNT[d]
        auto_decoded = best.get("decoded_chapters") or 0
        # keep the payload key manual where the auto-scan picked a wrong array
        auto_key = best.get("key") or ""
        cli_first = first.get(d, "")
        if cli_first.startswith("Error: site not recognised"):
            cli_state = "unrecognised"
        elif "No chapters found" in cli_first:
            cli_state = "claims-but-empty"
        elif cli_first.startswith("Selected"):
            cli_state = "claims-partial-broken"
        else:
            cli_state = cli_first[:40]
        rows.append({
            "domain": d,
            "bucket": bucket,
            "payload_key": key,
            "auto_key": auto_key,
            "decoded_chapters": decoded,
            "auto_decoded_chapters": auto_decoded,
            "visible_anchors": ev[d]["anchors_chapterish"],
            "http_status": ev[d]["http_status"],
            "bytes": ev[d]["bytes"],
            "next_f_pushes": ev[d]["next_f_pushes"],
            "has_next_data": ev[d]["has_next_data"],
            "build_id": ev[d].get("build_id") or "",
            "reader": reader,
            "cli": cli_state,
            "note": note,
        })

    with open(os.path.join(HERE, "classification.jsonl"), "w", encoding="utf-8") as fh:
        for r in rows:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")

    order = {"a": 0, "b": 1, "c": 2, "d": 3}
    rows.sort(key=lambda r: (order[r["bucket"]], -r["decoded_chapters"], r["domain"]))
    lines = ["| # | domain | bucket | payload key | chapters | reader | CLI today | note |",
             "|---|--------|--------|-------------|----------|--------|-----------|------|"]
    for i, r in enumerate(rows, 1):
        note = r["note"].replace("|", "\\|")
        lines.append(f"| {i} | {r['domain']} | {r['bucket']} | `{r['payload_key']}` | "
                     f"{r['decoded_chapters']} | {r['reader']} | {r['cli']} | {note} |")
    with open(os.path.join(HERE, "table.md"), "w", encoding="utf-8") as fh:
        fh.write("\n".join(lines) + "\n")

    from collections import Counter
    print("bucket counts:", dict(Counter(r["bucket"] for r in rows)))
    print("total rows:", len(rows))
    for r in rows:
        if r["bucket"] != "b" and r["payload_key"] not in ("none",):
            pass
    bkeys = sorted({r["payload_key"] for r in rows if r["bucket"] == "b"})
    print("bucket-b payload keys:", bkeys)
    ckeys = sorted({r["payload_key"] for r in rows if r["bucket"] == "c"})
    print("bucket-c payload keys:", ckeys)


if __name__ == "__main__":
    main()
