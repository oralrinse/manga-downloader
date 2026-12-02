"""P23 family signature probe: which declarative family does this series page match?

The four supported families are pure DOM contracts (grabber/generic.go
genericSpecs). This script reads those contracts off a live series page instead
of guessing from an upstream rule name, so a candidate is only ever assigned to
a family whose real selectors are present.

Per URL it reports the counts that the family adapters actually rely on:
  madara        li.wp-manga-chapter, div.reading-content img, ajax/chapters POST
  mangareader   #chapterlist > ul > li, .chapter-item, div#readerarea img
  mangathemesia #chapterlist li, #readerarea img, ts_reader.run(...)
  foolslide     div.list div.element, .title a, var pages =

Usage: sig.py <series_url> [chapter_url]
Exit 0 always; the JSON on stdout is the result.
"""
import json
import re
import subprocess
import sys

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")


def get(url, method="GET"):
    cmd = ["curl", "-sS", "-L", "-x", PROXY, "-A", UA, "-m", "45",
           "-w", "\n__STATUS__%{http_code}__"]
    if method == "POST":
        cmd += ["-X", "POST"]
    p = subprocess.run(cmd + [url], capture_output=True, text=True)
    body = p.stdout or ""
    m = re.search(r"__STATUS__(\d+)__$", body)
    status = int(m.group(1)) if m else 0
    return status, body[: (m.start() if m else len(body))]


def count(html, pattern):
    return len(re.findall(pattern, html, re.I))


def main():
    series = sys.argv[1]
    status, html = get(series)
    out = {"series_url": series, "status": status, "bytes": len(html)}
    out["madara_chapter_li"] = count(html, r'<li[^>]*class="[^"]*wp-manga-chapter')
    out["mangareader_chapter_li"] = count(html, r'id="chapterlist"') + count(html, r'class="[^"]*chapter-item')
    out["mangathemesia_chapter_li"] = count(html, r'id="chapterlist"')
    out["ts_reader"] = "ts_reader" in html
    out["foolslide_element"] = count(html, r'class="[^"]*(?:element|group)[^"]*"')
    out["var_pages"] = "var pages =" in html
    out["reading_content"] = count(html, r'class="[^"]*reading-content')
    out["readerarea"] = count(html, r'id="readerarea"')
    out["wp_manga_theme"] = "wp-manga" in html or "/themes/madara" in html
    out["admin_ajax"] = "admin-ajax.php" in html
    out["nextjs"] = "self.__next_f" in html or "__NEXT_DATA__" in html
    out["cloudflare"] = "cf-browser-verification" in html or "challenge-platform" in html
    # Chapter links: whatever shape the page uses, list the distinct prefixes.
    links = re.findall(r'href="([^"#]{3,200})"', html)
    pref = {}
    for h in links:
        m = re.match(r"(?:\w+://[^/]+)?(/[a-z0-9-]+/)", h.lower())
        if m:
            pref[m.group(1)] = pref.get(m.group(1), 0) + 1
    out["top_prefixes"] = sorted(pref.items(), key=lambda kv: -kv[1])[:6]
    if len(sys.argv) > 2:
        cstatus, chtml = get(sys.argv[2])
        out["chapter_status"] = cstatus
        out["chapter_imgs"] = count(chtml, r'<img[^>]+(?:data-src|data-lazy-src|src)="[^"]+\.(?:jpg|jpeg|png|webp)')
        out["chapter_readerarea_imgs"] = count(chtml, r'<div[^>]+id="readerarea"[^>]*>.*?</div>')
        out["chapter_ts_reader"] = "ts_reader" in chtml
    print(json.dumps(out, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
