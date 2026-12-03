#!/usr/bin/env python3
"""Offline signature extraction for the 31 recovered pages (meta2)."""
import json, os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from analyze import sig

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"
META = ROOT + "/_work/meta2.jsonl"


def main():
    meta = [json.loads(l) for l in open(META)]
    out = []
    for r in meta:
        name = r["domain"].replace("/", "_") + "_b.html"
        p = os.path.join(OUT, name)
        if not os.path.exists(p):
            continue
        html = open(p, "rb").read().decode("utf-8", "replace")
        s = sig(html, r["url"])
        s.update({k: r[k] for k in ("domain", "url", "status", "final_url", "content_type", "bytes")})
        s["url_trailing_slash"] = r["url"].endswith("/")
        s["path_has_manga"] = "/manga/" in r["url"]
        out.append(s)
    with open(ROOT + "/_work/signals2.jsonl", "w") as f:
        for s in out:
            f.write(json.dumps(s, ensure_ascii=False) + "\n")
    print("%-30s %-3s %-16s %-22s %5s %5s %4s %3s %3s %4s %s" % (
        "domain", "st", "theme", "generator", "wpCh", "clist", "cnum", "cf", "js", "links", "h1"))
    for s in out:
        print("%-30s %-3s %-16s %-22s %5d %5d %4d %3d %3d %4d %s" % (
            s["domain"][:30], s["status"], s["theme"][:16], s["generator"][:22],
            s["li_wp_manga_chapter"], s["chapterlist"], s["chapternum"],
            s["cf"], s["js_required"], s["chapter_links"],
            (s["h1"][0][:40] if s["h1"] else "")))


if __name__ == "__main__":
    main()
