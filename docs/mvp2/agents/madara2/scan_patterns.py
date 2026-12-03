#!/usr/bin/env python3
"""Scan the dumped series pages for the markers that matter to grabber/tcb.go.

Prints a compact table plus, for every host, the concrete chapter-list loader
(if any) found in inline JS. Read-only analysis of raw/*.html.
"""
import os, re, json

HERE = os.path.dirname(os.path.abspath(__file__))
RAW = os.path.join(HERE, "raw")

PATTERNS = {
    "li_wp_manga_chapter": r"<li[^>]*class=[\"'][^\"']*wp-manga-chapter",
    "any_wp_manga_chapter": r"class=[\"'][^\"']*wp-manga-chapter",
    "chapterlist_id": r"id=[\"']chapterlist",
    "listing_wrap": r"listing-chapters_wrap",
    "listing_wrapper": r"listing-chapters_wrapper",
    "manga_title": r"manga-title",
    "admin_ajax": r"admin-ajax\.php",
    "ajax_chapters_path": r"/ajax/chapters",
    "getChaptersUrl": r"getChaptersUrl",
    "wp_json": r"wp-json",
    "ts_reader": r"ts_reader\.run",
    "single_pager": r"id=[\"']single-pager",
    "wp_manga": r"wp-manga",
}

LOADER = re.compile(r"(?:getChaptersUrl|chapterUrl|chaptersUrl|apiUrl|endpoint)\s*[:=]\s*['\"]([^'\"]+)['\"]", re.I)


def main():
    hosts = sorted(f[:-5] for f in os.listdir(RAW) if f.endswith(".html"))
    for h in hosts:
        s = open(os.path.join(RAW, h + ".html"), encoding="utf-8", errors="replace").read()
        hits = {}
        for k, p in PATTERNS.items():
            hits[k] = len(re.findall(p, s, re.I))
        loaders = []
        for m in LOADER.finditer(s):
            u = m.group(1)
            if u not in loaders:
                loaders.append(u)
        print("%-24s %s loaders=%s" % (h, " ".join("%s=%d" % (k, v) for k, v in hits.items() if v), loaders[:4]))
    print()
    # Dump the JS variable block of the clanmanhwa-like family once.
    for h in hosts:
        s = open(os.path.join(RAW, h + ".html"), encoding="utf-8", errors="replace").read()
        m = re.search(r"getChaptersUrl\s*=\s*['\"]([^'\"]+)", s)
        if m:
            print("getChaptersUrl", h, "->", m.group(1))


if __name__ == "__main__":
    main()
