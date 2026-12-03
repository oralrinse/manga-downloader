#!/usr/bin/env python3
"""Gap 1 — the readfairytail / readopm network.

For each of the four domains: count series links on the homepage, pick a series
with a real chapter list, count chapters, take a MID-series chapter (not
chapter 1), extract its page images by hand, download a few with and without a
Referer, and fetch the same chapter page twice to see whether the image URLs are
stable across requests (the L8 question).
"""

import json
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify_gap_lib import (FIX, emit, fetch_image, get_html, norm, save_fixture,
                            snippet, unique)

DOMAINS = [
    "https://readfairytail.com/",
    "https://read7deadlysins.com/",
    "https://readjujutsukaisen.com/",
    "https://readkingdom.com/",
]


def chapter_number(url):
    m = re.search(r"chapter-(\d+(?:\.\d+)?)", url)
    return float(m.group(1)) if m else None


def main():
    rows = []
    for home in DOMAINS:
        label = home.rstrip("/").split("//")[1].replace("www.", "")
        row = {"domain": label, "home": home}
        try:
            st, final_home, html = get_html(home)
            row["home_status"] = st
            row["final_home"] = final_home
            series = unique(norm(h, final_home) for h in
                            re.findall(r'href="([^"]*/manga/[^"]+)"', html))
            series = [s for s in series if not re.search(r"/manga/(genre|tag|page|author)", s)]
            row["series_links"] = len(series)

            # pick the first series page that exposes a real chapter list
            chosen = None
            for s in series[:8]:
                sst, sfinal, shtml = get_html(s)
                chapters = unique(norm(h, sfinal) for h in
                                  re.findall(r'href="([^"]*/chapter/[^"]+)"', shtml))
                if len(chapters) >= 5:
                    chosen = (s, sfinal, shtml, chapters)
                    break
            if not chosen:
                row["error"] = "no series page with >=5 chapters"
                rows.append(row)
                continue

            _, sfinal, shtml, chapters = chosen
            row["series_url"] = sfinal
            row["chapters"] = len(chapters)
            row["chapter_pagination"] = bool(re.search(
                r'(class="[^"]*pagination|page-numbers|load\s*more|show\s*all chapters)', shtml, re.I))

            nums = [chapter_number(c) for c in chapters]
            nums = [n for n in nums if n is not None]
            mid = sorted(nums)[len(nums) // 2] if nums else None
            mid_url = next((c for c in chapters if chapter_number(c) == mid), chapters[len(chapters) // 2])
            row["mid_chapter"] = mid_url
            row["mid_chapter_number"] = mid

            cst, cfinal, chtml = get_html(mid_url, referer=sfinal)
            row["chapter_status"] = cst
            row["chapter_final"] = cfinal
            all_imgs = re.findall(r"<img\b[^>]*>", chtml, re.I)
            js_pages = [t for t in all_imgs if "js-page" in t]
            urls = []
            for t in js_pages:
                m = re.search(r'data-src="([^"]+)"', t) or re.search(r'src="([^"]+)"', t)
                if m and not m.group(1).startswith("data:"):
                    urls.append(m.group(1).strip())
            urls = unique(urls)
            row["img_tags"] = len(all_imgs)
            row["js_page_tags"] = len(js_pages)
            row["page_images"] = len(urls)
            row["first_image"] = urls[0] if urls else None
            row["last_image"] = urls[-1] if urls else None
            row["has_nextpage"] = bool(re.search(r'id="nextPage"', chtml))
            row["load_more"] = bool(re.search(r"(load more|load-more|show more images)", chtml, re.I))
            row["image_pagination_hint"] = bool(re.search(r"(page \d+ of \d+|\\d+ / \\d+ pages)", chtml, re.I))

            # second fetch of the same chapter: are the URLs (host + token) stable?
            _, _, chtml2 = get_html(mid_url, referer=sfinal)
            urls2 = []
            for t in re.findall(r"<img\b[^>]*>", chtml2, re.I):
                if "js-page" not in t:
                    continue
                m = re.search(r'data-src="([^"]+)"', t) or re.search(r'src="([^"]+)"', t)
                if m and not m.group(1).startswith("data:"):
                    urls2.append(m.group(1).strip())
            urls2 = unique(urls2)
            row["urls_stable_across_fetches"] = urls == urls2
            row["urls_diff_sample"] = [u for u in urls2 if u not in urls][:2]

            # download three pages: bare (browser-blocked request), with the
            # series-page Referer, and with the origin Referer that the Go
            # downloader actually sends (`site.BaseUrl()` -> downloader/fetch.go:109)
            row["downloads"] = []
            origin = final_home.rstrip("/") + "/"
            for u in urls[:3]:
                rec = {"url": u}
                try:
                    plain = fetch_image(u)
                    rec["no_referer"] = {k: plain[k] for k in ("status", "ctype", "bytes", "dims", "sha256")}
                    rec["no_referer_ok"] = plain["status"] == 200
                except Exception as exc:  # noqa: BLE001
                    rec["no_referer"] = {"error": f"{type(exc).__name__}: {exc}"}
                    rec["no_referer_ok"] = False
                for key, ref in (("series_referer", sfinal), ("origin_referer", origin)):
                    try:
                        got = fetch_image(u, referer=ref)
                        rec[key] = {k: got[k] for k in ("status", "ctype", "bytes", "dims", "sha256")}
                    except Exception as exc:  # noqa: BLE001
                        rec[key] = {"error": f"{type(exc).__name__}: {exc}"}
                row["downloads"].append(rec)
            row["referer_required"] = not row["downloads"][0].get("no_referer_ok", False)

            # fixtures: the chapter-list region and the reader image region
            m = re.search(r'href="[^"]*/chapter/', shtml)
            if m:
                save_fixture(f"{label}-series-chapter-rows.html",
                             "<div>…" + shtml[max(0, m.start() - 400):m.start() + 2500] + "…</div>")
            m = re.search(r'<img[^>]*js-page', chtml)
            if m:
                save_fixture(f"{label}-chapter-{int(mid) if mid else 0}-reader.html",
                             "<div>…" + chtml[max(0, m.start() - 300):m.start() + 3000] + "…</div>")
        except Exception as exc:  # noqa: BLE001
            row["error"] = f"{type(exc).__name__}: {exc}"
        rows.append(row)
        print(json.dumps(row, ensure_ascii=False)[:600])

    emit(rows, os.path.join(FIX, "..", "verify-gap-readfairytail.jsonl"))


if __name__ == "__main__":
    main()
