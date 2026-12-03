#!/usr/bin/env python3
"""Emit the per-site markdown table for report.md from the recorded evidence.

Structure facts are re-read from the saved raw HTML (raw/<domain>.html) rather
than trusted from the first fetch pass, because the first pass used the
directory-name class `listing-chapters_wrapper` and missed Madara's real
`listing-chapters_wrap`. Bucket assignment and the one-line note are curated
here (a human judgement on top of raw facts), so table and evidence cannot
drift.

Run: python3 table.py > report-table.md
"""
import json
import os
import re

HERE = os.path.dirname(os.path.abspath(__file__))

BUCKET = {
    "zazamanga.com": "a",
    "clanmanhwa.com": "b",
    "harimanga.co.uk": "b",
    "kunmanga.co.uk": "b",
    "kunmanga.online": "b",
    "zinmanga.art": "b",
    "zinmanga.net": "b",
    "diamondfansub.com": "b",
    "bacakomik.pics": "c",
    "razure.org": "c",
    "scantrad-union.com": "c",
    "shirodoujin.com": "c",
    "woopread.com": "c",
    "heavenmanga.com": "c",
    "9grid.cc": "d",
    "eternalmangas.org": "d",
    "luxmanhwa.com": "d",
    "nexcomic.com": "d",
    "platinumlilyscan.com": "d",
    "revivalscans.com": "d",
    "rocksmanga.com": "d",
    "toon-hub.com": "d",
    "freemangatop.com": "d",
    "ycscan.com": "d",
    "webtoonlib.to": "e",
}

NOTE = {
    "zazamanga.com": "Madara markup, chapters are `div.wp-manga-chapter`; URL has no trailing slash",
    "clanmanhwa.com": "Madara fork; server-rendered rows removed, list comes from `window.getChaptersUrl` JSON",
    "harimanga.co.uk": "same fork/backend",
    "kunmanga.co.uk": "same fork; `/manga/.+` without trailing slash",
    "kunmanga.online": "same fork",
    "zinmanga.art": "same fork",
    "zinmanga.net": "same fork",
    "diamondfansub.com": "alias: `getChaptersUrl` points at zinmanga.art, same comic ids",
    "bacakomik.pics": "WP 7.1.5 / hello-elementor; `div.chapter-list` but 0 chapter anchors",
    "razure.org": "WP / webnovel-theme; list is `div.cn-chapter` rows, not Madara",
    "scantrad-union.com": "WP 7.1.5 / theme REM; `/read/<slug>/chapter-0.00/page-1/` routes",
    "shirodoujin.com": "WP 7.1.5 / theme Mangazp; flat `/<slug>-chapter-95-...` routes",
    "woopread.com": "WP, Tailwind grid, `/series/<slug>/chapter-N`; not Madara selectors",
    "heavenmanga.com": "Madara post type, but this URL serves an archive template with 0 chapters (One Piece licensed -> viz.com)",
    "9grid.cc": "Next.js, no WP markers",
    "eternalmangas.org": "custom `div.em-chapter-row`, no WP markers",
    "luxmanhwa.com": "19 KB client-rendered shell, no WP markers",
    "nexcomic.com": "Vite SPA, `div.sp-chapters`, no WP markers",
    "platinumlilyscan.com": "Next.js, no WP markers",
    "revivalscans.com": "Next.js, `/read/<slug>/<n>`",
    "rocksmanga.com": "Next.js front-end; only WP trace is a legacy `post_type=wp-manga` form field",
    "toon-hub.com": "Next.js, `/en/comics/<slug>/episode-1/`",
    "freemangatop.com": "serves a 662-byte \"Wayback Machine Downloader DEMO\" placeholder",
    "ycscan.com": "nginx 404; the series URL is dead",
    "webtoonlib.to": "403 Cloudflare interstitial — wall recorded, not bypassed",
}

RX_DIV = re.compile(r'<div[^>]*class="[^"]*wp-manga-chapter(?![-\w])')
RX_LI = re.compile(r'<li[^>]*class="[^"]*wp-manga-chapter(?![-\w])')


def raw(domain):
    path = os.path.join(HERE, "raw", domain + ".html")
    html = open(path, encoding="utf-8", errors="ignore").read()
    return {
        "wrap": html.count("listing-chapters_wrap"),
        "divrows": len(RX_DIV.findall(html)),
        "lirows": len(RX_LI.findall(html)),
        "manga_title": html.count("manga-title"),
        "wp_manga": html.count("wp-manga"),
    }


def cell(v):
    return (v or "").replace("|", "\\|")


rows = []
for line in open(os.path.join(HERE, "evidence.jsonl"), encoding="utf-8"):
    r = json.loads(line)
    d = r["domain"]
    p, a, f = r["page"], r["ajax"], raw(d)
    first = (p.get("first_chapter_hrefs") or [""])[0]
    first = cell(first.replace("https://", "").replace("http://", ""))[:60]
    rows.append((
        BUCKET[d], d, r["url_shape"], p["http_status"], p["bytes"],
        f"{f['divrows']}/{f['lirows']}", f["wrap"], f["wp_manga"],
        f"{a.get('post_status')}/{a.get('post_rows')}",
        first, NOTE[d],
    ))

rows.sort(key=lambda x: (x[0], x[1]))
print("| bucket | host | shape | HTTP | bytes | chapter rows `div`/`li` | `listing-chapters_wrap` | `wp-manga` | ajax POST status/rows | first chapter href | why this bucket |")
print("|---|---|---|---|---|---|---|---|---|---|---|")
for b, d, shape, st, by, rows_, wrap, wpm, aj, first, note in rows:
    print(f"| {b} | `{d}` | {shape} | {st} | {by} | {rows_} | {wrap} | {wpm} | {aj} | `{first}` | {note} |")
