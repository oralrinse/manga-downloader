#!/usr/bin/env python3
import json
import sys

path = sys.argv[1]
for line in open(path, encoding="utf-8"):
    r = json.loads(line)
    print("==", r.get("domain"), r.get("error", ""))
    for k in ("series_links", "chapters", "mid_chapter", "img_tags", "js_page_tags",
              "page_images", "has_nextpage", "load_more", "urls_stable_across_fetches",
              "referer_required"):
        if k in r:
            print(f"  {k}: {r[k]}")
    for d in r.get("downloads", []):
        print("  img", d["url"].rsplit("/", 1)[-1])
        for key in ("no_referer", "series_referer", "origin_referer"):
            v = d.get(key)
            if v:
                print(f"    {key}: {v.get('status')} {v.get('ctype')} {v.get('bytes')}B {v.get('dims')} {v.get('error','')}")
