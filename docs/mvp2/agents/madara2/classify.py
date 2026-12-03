#!/usr/bin/env python3
"""Dump the discriminating facts that decide a host's taxonomy bucket.

Reads the archived raw HTML (raw/<domain>.html, written by fetch_evidence.py)
and prints one block per host:

  generator / theme path / WordPress markers (wp-content, wp-includes, wp-json)
  Madara markers (wp-manga, manga-title, listing-chapters_wrap, #chapterlist)
  chapter-row markup that is present even when it is not li.wp-manga-chapter
  first chapter anchors and their parent tag/class
  Cloudflare / challenge indicators

Nothing is fetched here: this is a pure re-read of the evidence already on disk.
"""
import html
import re
from pathlib import Path

HERE = Path(__file__).resolve().parent
RAW = HERE / "raw"


def facts(domain, text):
    low = text.lower()
    theme = re.search(r"/wp-content/themes/([a-zA-Z0-9_-]+)/", text)
    gen = re.search(r'<meta[^>]+name=["\']generator["\'][^>]+content=["\']([^"\']+)', text, re.I)
    # chapter-ish anchors
    anchors = re.findall(r'<a\b[^>]*href=["\']([^"\']*(?:chapter|/read/|/episode)[^"\']*)["\'][^>]*>(.*?)</a>',
                         text, re.I | re.S)
    # row containers carrying a "chapter" class
    rows = re.findall(r'<(li|div)\b[^>]*class=["\']([^"\']*chapter[^"\']*)["\']', text, re.I)
    row_tags = {}
    for tag, cls in rows:
        row_tags.setdefault(f"{tag}.{cls.split()[0]}", 0)
        row_tags[f"{tag}.{cls.split()[0]}"] += 1
    # parent of the first chapter anchor
    first_parent = None
    m = re.search(r'<(li|div|tr)\b[^>]*class=["\']([^"\']*)["\'][^>]*>\s*(?:<[^>]+>\s*)*<a\b[^>]*href=["\'][^"\']*chapter', text, re.I)
    if m:
        first_parent = f"{m.group(1)}.{m.group(2)}"
    title = re.search(r"<title[^>]*>(.*?)</title>", text, re.I | re.S)
    return {
        "domain": domain,
        "bytes": len(text),
        "title": html.unescape(title.group(1)).strip()[:90] if title else None,
        "generator": gen.group(1)[:120] if gen else None,
        "theme": theme.group(1) if theme else None,
        "wp_content": low.count("/wp-content/"),
        "wp_includes": low.count("/wp-includes/"),
        "wp_json": low.count("/wp-json"),
        "admin_ajax": low.count("admin-ajax.php"),
        "wp_manga": low.count("wp-manga"),
        "manga_title": low.count("manga-title"),
        "listing_wrap": low.count("listing-chapters_wrap"),
        "chapterlist_id": low.count('id="chapterlist"'),
        "li_wp_manga_chapter": len(re.findall(r'<li[^>]*class="[^"]*wp-manga-chapter', text, re.I)),
        "div_wp_manga_chapter": len(re.findall(r'<div[^>]*class="[^"]*wp-manga-chapter', text, re.I)),
        "chapter_rows": row_tags,
        "chapter_anchors": len(anchors),
        "first_parent": first_parent,
        "first_hrefs": [html.unescape(a[0]) for a in anchors[:3]],
        "cloudflare": any(s in low for s in ("cf-browser-verification", "attention required", "challenge-platform", "cf_chl_opt")),
        "getchaptersurl": ("getchaptersurl" in low),
        "next_data": ("__next_data__" in low or "__nuxt" in low),
        "woocommerce": ("woocommerce" in low),
        "elementor": ("elementor" in low),
    }


def main():
    for path in sorted(RAW.glob("*.html")):
        text = path.read_text(encoding="utf-8", errors="ignore")
        f = facts(path.stem, text)
        print(f"== {f['domain']}  bytes={f['bytes']}")
        for k in ("title", "generator", "theme", "wp_content", "wp_includes", "wp_json",
                  "admin_ajax", "wp_manga", "manga_title", "listing_wrap", "chapterlist_id",
                  "li_wp_manga_chapter", "div_wp_manga_chapter", "chapter_anchors",
                  "first_parent", "cloudflare", "getchaptersurl", "next_data",
                  "woocommerce", "elementor"):
            print(f"   {k:24} {f[k]}")
        print(f"   {'chapter_rows':24} {f['chapter_rows']}")
        print(f"   {'first_hrefs':24} {f['first_hrefs']}")
        print()


if __name__ == "__main__":
    main()
