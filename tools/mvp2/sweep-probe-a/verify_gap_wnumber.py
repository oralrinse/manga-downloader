#!/usr/bin/env python3
"""Gap 2 — the w-number WordPress network (homepage == series page).

Per host this script records: whether the chapter list is fully server-rendered,
the real page-image host, which src/data-src path the Go reader would follow
(and whether that path works or hits the a3-lazy-load placeholder), the real
page count of a mid chapter, three downloaded pages with and without a Referer,
and whether the image URLs are stable across two fetches.
"""

import json
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify_gap_lib import (FIX, emit, fetch_image, get_html, save_fixture, unique)

SITES = [
    "https://w85.thetowerofgod.com/",
    "https://w14.maid-sama.com/",
    "https://w22.thebeginningaftertheendmanga.com/",
    "https://w5.theexiledheavyknight.com/",
]

IMAGE_HOSTS = ("googleusercontent.com", "bp.blogspot.com", "pic.readkakegurui.com",
               "wp-content/uploads", "blogspot.com")


def chap_num(url):
    m = re.search(r"chapter-(\d+(?:\.\d+)?)", url)
    return float(m.group(1)) if m else None


def attr(tag, name):
    m = re.search(r'\b' + name + r'="([^"]*)"', tag)
    return m.group(1) if m else ""


def page_images(html, num):
    """Resolve the chapter's real page URLs and say which attribute won.

    * lazy_placeholder src + data-src  -> data-src is the page (a3-lazy-load)
    * data: src + data-src             -> data-src is the page
    * plain src on an image host       -> src is the page
    """
    out, modes = [], {}
    for t in re.findall(r"<img\b[^>]*>", html, re.I):
        src, dsrc, alt = attr(t, "src"), attr(t, "data-src"), attr(t, "alt")
        width = attr(t, "width")
        width = int(width) if width.isdigit() else 0
        if dsrc and "lazy_placeholder" in src:
            url, mode = dsrc, "lazy-placeholder->data-src"
        elif dsrc and src.startswith("data:image"):
            url, mode = dsrc, "data-uri->data-src"
        elif src.startswith("http") and any(h in src for h in IMAGE_HOSTS):
            url, mode = src, "plain-src"
        else:
            continue
        pageish = (width >= 600 or re.search(r"chapter[\s-]*\d+\s*-\s*\d+", alt, re.I)
                   or re.search(r"/chapter-%s/" % re.escape(str(int(num))), url))
        if not pageish:
            continue
        out.append(url)
        modes[mode] = modes.get(mode, 0) + 1
    return unique(out), modes


def main():
    rows = []
    for home in SITES:
        label = home.split("//")[1].split("/")[0]
        row = {"domain": label, "home": home}
        try:
            st, final, html = get_html(home)
            row["home_status"] = st
            row["final_home"] = final
            row["title"] = (re.search(r"<title>(.*?)</title>", html, re.S | re.I).group(1).strip()
                            if re.search(r"<title>(.*?)</title>", html, re.S | re.I) else "")
            row["has_chapters_list_div"] = "Chapters_List" in html
            anchors = re.findall(r'<a[^>]+href="([^"]*chapter-\d[^"]*)"[^>]*>(.*?)</a>', html, re.S)
            urls = unique(u for u, _ in anchors)
            nums = sorted(n for n in (chap_num(u) for u in urls) if n is not None)
            row["chapter_links"] = len(urls)
            row["chapter_min"], row["chapter_max"] = (nums[0], nums[-1]) if nums else (None, None)
            row["chapter_list_complete"] = bool(nums) and nums[-1] - nums[0] + 1 <= len(nums) * 1.02
            row["chapter_pagination"] = bool(re.search(r'(page/\d+|load\s*more|pagination)', html, re.I))

            mid = nums[len(nums) // 2] if nums else None
            mid_url = next((u for u in urls if chap_num(u) == mid), urls[len(urls) // 2] if urls else None)
            row["mid_chapter"] = mid_url
            row["mid_chapter_number"] = mid

            cst, cfinal, chtml = get_html(mid_url, referer=final)
            row["chapter_status"] = cst
            row["chapter_final"] = cfinal
            pages, modes = page_images(chtml, mid)
            row["page_images"] = len(pages)
            row["attr_modes"] = modes
            row["first_image"] = pages[0] if pages else None
            row["has_nextpage"] = 'id="nextPage"' in chtml

            # which path would the current Go reader take for the first page?
            # (a3-lazy-load placeholder src is non-empty and not a data: URI, so
            # getPlainHTMLReaderImages keeps the placeholder instead of data-src)
            first_tag = next((t for t in re.findall(r"<img\b[^>]*>", chtml, re.I)
                              if attr(t, "data-src") and ("lazy_placeholder" in attr(t, "src")
                                                          or attr(t, "src").startswith("data:image"))), "")
            if first_tag:
                fsrc = attr(first_tag, "src")
                if "lazy_placeholder" in fsrc:
                    row["go_reader_path"] = "takes placeholder gif (src non-empty, not data:) -> broken"
                elif fsrc.startswith("data:image"):
                    row["go_reader_path"] = "falls back to data-src -> works"
                elif any(h in fsrc for h in IMAGE_HOSTS):
                    row["go_reader_path"] = "takes plain src -> works"
                else:
                    row["go_reader_path"] = "unknown: " + fsrc[:80]

            _, _, chtml2 = get_html(mid_url, referer=final)
            pages2, _ = page_images(chtml2, mid)
            row["urls_stable_across_fetches"] = pages == pages2
            row["urls_diff_sample"] = [u for u in pages2 if u not in pages][:2]

            row["downloads"] = []
            for u in pages[:3]:
                rec = {"url": u[:150]}
                for key, ref in (("no_referer", None), ("origin_referer", final)):
                    try:
                        got = fetch_image(u, referer=ref)
                        rec[key] = {k: got[k] for k in ("status", "ctype", "bytes", "dims", "sha256")}
                    except Exception as exc:  # noqa: BLE001
                        rec[key] = {"error": f"{type(exc).__name__}: {exc}"}
                row["downloads"].append(rec)

            m = re.search(r"Chapters_List", html)
            if m:
                save_fixture(f"{label}-chapter-list.html",
                             "<div>…" + html[max(0, m.start() - 300):m.start() + 2200] + "…</div>")
            if first_tag:
                idx = chtml.find(first_tag)
                save_fixture(f"{label}-chapter-{int(mid) if mid else 0}-imgs.html",
                             "<div>…" + chtml[max(0, idx - 300):idx + 2500] + "…</div>")
        except Exception as exc:  # noqa: BLE001
            row["error"] = f"{type(exc).__name__}: {exc}"
        rows.append(row)
        print(json.dumps(row, ensure_ascii=False)[:520])

    emit(rows, os.path.join(FIX, "..", "verify-gap-wnumber.jsonl"))


if __name__ == "__main__":
    main()
