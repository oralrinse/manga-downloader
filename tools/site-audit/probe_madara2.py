import re
import subprocess
import sys

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0 Safari/537.36")
CANDIDATES = ["gdscans.com", "manga1st.online", "coloredmanga.net", "mangahot.org",
              "ksgroupscans.com", "mangaeclipse.com", "mangaonlineteam.com",
              "freemangatop.com", "mangapark.tv"]

NSFW_HINTS = re.compile(r"(?i)\b(18\+|r18|smut|hentai|adult|nsfw|mature)\b")


def get(url, limit=400000):
    out = subprocess.run(["curl", "-sS", "-L", "-A", UA, "-m", "25", "--compressed", url],
                         capture_output=True, timeout=40)
    body = out.stdout[:limit].decode("utf-8", "replace")
    return body


def main():
    rows = []
    for dom in CANDIDATES:
        home = get(f"https://{dom}/")
        if not home:
            rows.append((dom, "DEAD", 0, "-", 0, 0, "no body"))
            continue
        markers = len(re.findall(r"wp-manga|listing-chapters_wrap|wp-manga-chapter", home))
        series = sorted(set(re.findall(rf"https://{re.escape(dom)}/manga/[a-z0-9-]+/", home)))
        if not series:
            rows.append((dom, "NO_MANGA_PATHS", markers, "-", 0, 0, "-"))
            continue
        s = series[0]
        page = get(s)
        chapters = len(re.findall(r'class="[^"]*wp-manga-chapter', page))
        nsfw = bool(NSFW_HINTS.search(page))
        has_holder = "listing-chapters_wrap" in page
        rows.append((dom, "OK", markers, s, chapters, int(has_holder), f"nsfw_hint={int(nsfw)}"))
    for r in rows:
        print("\t".join(str(x) for x in r), file=sys.stderr)
    print("done")


main()
