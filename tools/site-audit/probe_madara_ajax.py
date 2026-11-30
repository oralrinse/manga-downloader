#!/usr/bin/env python3
"""Probe Madara sites for the AJAX chapter-list endpoint.

For each domain: open the homepage, find the first series link, open the series
page, count DOM chapter rows, then POST <series>/ajax/chapters/ and count
`li.wp-manga-chapter` items in the response. A site that returns chapters from
the AJAX endpoint but has none in the DOM is the evidence we need for the
family AJAX fallback; a site where both are empty is JS-rendered and out of
scope for that fix.
"""
import json
import re
import sys
import urllib.request
import urllib.error

UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"

DOMAINS = [
    "coloredmanga.net", "freemangatop.com", "gdscans.com", "ksgroupscans.com",
    "manga1st.online", "mangaeclipse.com", "mangahot.org",
    "mangaonlineteam.com", "mangapark.tv",
]


def get(url, data=None, referer=None, timeout=25):
    req = urllib.request.Request(url, data=data, headers={"User-Agent": UA})
    if referer:
        req.add_header("Referer", referer)
    if data is not None:
        req.add_header("X-Requested-With", "XMLHttpRequest")
        req.add_header("Content-Type", "application/x-www-form-urlencoded")
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return r.status, r.read().decode("utf-8", "replace")


def main():
    out = []
    for d in DOMAINS:
        rec = {"domain": d}
        try:
            st, html = get(f"https://{d}/")
            rec["home"] = st
        except Exception as e:  # noqa: BLE001
            rec["error"] = f"home: {e}"
            out.append(rec)
            print(json.dumps(rec), flush=True)
            continue
        links = re.findall(r'href="(https?://[^"]*/manga/[^"#?]+/?)"', html)
        if not links:
            links = [f"https://{d}/manga/" + m for m in re.findall(r'href="/manga/([^"/]+)/?"', html)[:5]]
        rec["series_found"] = len(links)
        if not links:
            rec["error"] = "no series link"
            out.append(rec)
            print(json.dumps(rec), flush=True)
            continue
        series = links[0]
        rec["series"] = series
        try:
            st, page = get(series)
            rec["series_status"] = st
        except Exception as e:  # noqa: BLE001
            rec["error"] = f"series: {e}"
            out.append(rec)
            print(json.dumps(rec), flush=True)
            continue
        rec["dom_chapters"] = len(re.findall(r'class="[^"]*wp-manga-chapter', page))
        rec["has_wrap"] = "listing-chapters_wrap" in page
        ajax = series.rstrip("/") + "/ajax/chapters/"
        try:
            st, body = get(ajax, data=b"", referer=series)
            rec["ajax_status"] = st
            rec["ajax_chapters"] = len(re.findall(r'class="[^"]*wp-manga-chapter', body))
            rec["ajax_bytes"] = len(body)
        except urllib.error.HTTPError as e:
            rec["ajax_status"] = e.code
            rec["ajax_chapters"] = 0
        except Exception as e:  # noqa: BLE001
            rec["error"] = f"ajax: {e}"
        out.append(rec)
        print(json.dumps(rec), flush=True)
    with open("docs/site-integration/raw/madara-ajax-probe.jsonl", "w", encoding="utf-8") as f:
        for rec in out:
            f.write(json.dumps(rec, ensure_ascii=False) + "\n")


if __name__ == "__main__":
    sys.exit(main())
