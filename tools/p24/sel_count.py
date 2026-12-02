"""Count how many nodes the PlainHTML candidate selectors match on a live page.

Uses httplib2-free plain curl + a small regex-free DOM walk through goquery is
not available here, so this leans on lxml's html parser and XPath conversions
for the handful of selectors we care about. cssselect is not installed, so each
selector is expressed twice: once as CSS (documented) and once as XPath used for
counting.
"""

import subprocess
import sys

UA = (
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
    "(KHTML, like Gecko) Chrome/126.0 Safari/537.36"
)
PROXY = "http://127.0.0.1:10808"

# (label, css, xpath)
CHECKS = {
    "wamanga": [
        ("rows", "div.title-info-chapters swiper-slide",
         "//div[contains(@class,'title-info-chapters')]//swiper-slide"),
        ("rows2", "div.title-info-chapters .swiper-slide",
         "//div[contains(@class,'title-info-chapters')]//*[contains(@class,'swiper-slide')]"),
        ("link", 'a[href*="glava-"]', "//a[contains(@href,'glava-')]"),
        ("num", "div.chapters-minimal-preview-number",
         "//div[contains(@class,'chapters-minimal-preview-number')]"),
    ],
    "karikari": [
        ("rows", 'section#sec-capitulos a[href^="/ler/"]',
         "//section[@id='sec-capitulos']//a[starts-with(@href,'/ler/')]"),
        ("num", "p.kk-body-strong", "//p[contains(@class,'kk-body-strong')]"),
        ("imgs", 'img[alt^="Page "]', "//img[starts-with(@alt,'Page ')]"),
    ],
    "upmanga": [
        ("rows", "#chapterlist li", "//*[@id='chapterlist']//li"),
        ("link", "#chapterlist li a", "//*[@id='chapterlist']//li//a"),
        ("num", "span.chapternum", "//span[contains(@class,'chapternum')]"),
        ("tsreader", "script", "//script[contains(.,'ts_reader')]"),
    ],
}


def fetch(url: str) -> str:
    out = subprocess.run(
        ["curl", "-sS", "-x", PROXY, "--compressed", "-A", UA, "-L",
         "--max-time", "90", url],
        capture_output=True,
    )
    return (out.stdout or b"").decode("utf-8", "replace")


def main() -> int:
    which = sys.argv[1]
    url = sys.argv[2]
    html = fetch(url)
    print(f"{which} bytes={len(html)}")
    from lxml import html as LH

    doc = LH.fromstring(html)
    for label, css, xpath in CHECKS[which]:
        try:
            hits = doc.xpath(xpath)
        except Exception as exc:  # pragma: no cover - diagnostic path
            print(f"  {label:<9} {css!r}: xpath failed: {exc}")
            continue
        text = ""
        if hits and label in {"num"}:
            text = (hits[0].text_content() or "").strip()[:40]
        print(f"  {label:<9} {css!r}: {len(hits)} {text}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
