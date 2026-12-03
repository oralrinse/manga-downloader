#!/usr/bin/env python3
"""Offline signature extraction for each fetched series page."""
import json, os, re, sys
from bs4 import BeautifulSoup

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"
META = ROOT + "/_work/meta.jsonl"


def sig(html, url):
    s = {}
    low = html.lower()
    s["bytes"] = len(html)
    soup = BeautifulSoup(html, "lxml")
    t = soup.find("title")
    s["title"] = (t.get_text(" ", strip=True)[:120] if t else "")
    g = soup.find("meta", attrs={"name": "generator"})
    s["generator"] = (g.get("content", "")[:100] if g else "")
    m = re.search(r"/wp-content/themes/([A-Za-z0-9_.-]+)", html)
    s["theme"] = m.group(1) if m else ""
    m = re.search(r'wp-content/plugins/([A-Za-z0-9_.-]+)', html)
    s["plugin"] = m.group(1) if m else ""
    s["is_wp"] = ("wp-content" in low) or ("wp-json" in low)
    s["madara_body"] = bool(re.search(r'class="[^"]*\bwp-manga\b', html))
    s["li_wp_manga_chapter"] = low.count("wp-manga-chapter")
    s["chapterlist"] = low.count('id="chapterlist"')
    s["chapternum"] = low.count("chapternum")
    s["reading_content"] = low.count("reading-content")
    s["ch_item"] = low.count("ch-item")
    s["foolslide"] = ("fs-chapter" in low) or ("div class=\"list\"" in low and "element" in low)
    s["ts_reader"] = low.count("ts_reader")
    s["var_pages"] = low.count("var pages")
    s["next_data"] = low.count("__next_data__")
    s["nuxt"] = low.count("__nuxt__")
    s["qwik"] = low.count("qwik/state")
    s["cf"] = ("cf-chl" in low) or ("just a moment" in low) or ("challenge-platform" in low) or ("cf_clearance" in low)
    s["cloudflare"] = "cloudflare" in low
    s["js_required"] = ("enable javascript" in low) or ("javascript is required" in low) or ("please enable js" in low)
    s["manga_holder"] = bool(re.search(r'wp-manga-has-chapters|wp-manga-chapter-list|manga-chapters', low))
    # chapter-ish anchors
    anchors = soup.find_all("a", href=True)
    chap = [a["href"] for a in anchors if re.search(
        r"(chapter|chap[_-]?|capitulo|capítulo|/read/|第\d+|/c/|/ch/|episode|ep-)",
        (a.get("href", "") + " " + a.get_text(" ", strip=True)).lower())]
    s["chapter_links"] = len(chap)
    s["chapter_sample"] = chap[:4]
    s["a_total"] = len(anchors)
    s["h1"] = [h.get_text(" ", strip=True)[:60] for h in soup.find_all("h1")][:4]
    # visible-ish text length
    s["text_len"] = len(soup.get_text(" ", strip=True))
    return s


def main():
    meta = [json.loads(l) for l in open(META)]
    out = []
    for r in meta:
        name = r["domain"].replace("/", "_") + r.get("tag", "") + ".html"
        p = os.path.join(OUT, name)
        if not os.path.exists(p):
            continue
        html = open(p, "rb").read().decode("utf-8", "replace")
        s = sig(html, r["url"])
        s.update({k: r[k] for k in ("domain", "url", "status", "final_url", "content_type", "bytes")})
        s["url_trailing_slash"] = r["url"].endswith("/")
        s["path_has_manga"] = "/manga/" in r["url"]
        out.append(s)
    with open(ROOT + "/_work/signals.jsonl", "w") as f:
        for s in out:
            f.write(json.dumps(s, ensure_ascii=False) + "\n")
    print("%-30s %-3s %-14s %-24s %5s %5s %5s %4s %4s %3s %3s %4s" % (
        "domain", "st", "theme", "generator", "wpCh", "clist", "cnum", "rc", "tsr", "cf", "js", "links"))
    for s in out:
        print("%-30s %-3s %-14s %-24s %5d %5d %5d %4d %4d %3d %3d %4d" % (
            s["domain"][:30], s["status"], s["theme"][:14], s["generator"][:24],
            s["li_wp_manga_chapter"], s["chapterlist"], s["chapternum"],
            s["reading_content"], s["ts_reader"], s["cf"], s["js_required"],
            s["chapter_links"]))


if __name__ == "__main__":
    main()
