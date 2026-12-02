"""P23 probe: is the page-image 403 a missing Referer header?

Several Madara-family sites pass chapter extraction (chapter list fetched over
the ajax endpoint) but every image request returns 403. Before touching the
shared HTTP layer, prove the cause: fetch one real image URL from a real
chapter page, then request it twice, once bare and once with the chapter page
as Referer, and compare the status codes.
"""
import re
import subprocess
import sys

PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")


def curl(url, referer="", out=""):
    cmd = ["curl", "-sS", "-x", PROXY, "-A", UA, "-m", "45",
           "-w", "%{http_code} %{size_download} %{content_type}"]
    if referer:
        cmd += ["-e", referer]
    if out:
        cmd += ["-o", out]
    else:
        cmd += ["-o", "/dev/null"]
    p = subprocess.run(cmd + [url], capture_output=True, text=True)
    return (p.stdout or "").strip() + " " + (p.stderr or "").strip()


def main():
    site = sys.argv[1]
    series = sys.argv[2]
    html = subprocess.run(["curl", "-sS", "-x", PROXY, "-A", UA, "-m", "45", series],
                          capture_output=True, text=True).stdout
    links = re.findall(r'href="([^"]*chapter[^"]*)"', html)
    if not links:
        print("no chapter link on series page")
        return 1
    chapter = links[0] if links[0].startswith("http") else series.rstrip("/") + "/" + links[0].lstrip("/")
    page = subprocess.run(["curl", "-sS", "-x", PROXY, "-A", UA, "-m", "45", chapter],
                          capture_output=True, text=True).stdout
    imgs = re.findall(r'(?:src|data-src|data-lazy-src)="(https?://[^"]+\.(?:jpg|jpeg|png|webp)[^"]*)"', page)
    imgs = [u for u in imgs if not re.search(r"logo|avatar|banner|icon|placeholder", u, re.I)]
    print(f"site={site} chapter={chapter} images={len(imgs)}")
    if not imgs:
        print("no image url found")
        return 1
    for u in imgs[:3]:
        bare = curl(u)
        ref = curl(u, referer=chapter)
        print(f"  img {u[:100]}")
        print(f"    bare     : {bare}")
        print(f"    +referer : {ref}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
