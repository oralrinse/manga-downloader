"""Append the P24 fingerprint rows to docs/p22/fingerprints.csv.

Rows are written through csv so quoting of selectors with commas and quotes stays
valid; the file must keep one header and LF endings.
"""

import csv
import os

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
PATH = os.path.join(REPO, "docs", "p22", "fingerprints.csv")

HEADER = [
    "domain",
    "platform",
    "series_selector",
    "chapter_selector",
    "chapter_link_selector",
    "reader_selector",
    "image_selector",
    "image_attributes",
    "pagination_type",
    "lazy_loading_type",
    "rendering_mode",
    "adapter_family",
    "fixture_path",
    "last_verified",
    "evidence_level",
]

ROWS = [
    [
        "toongod.cc",
        "custom php webtoon theme",
        "h1.main-info-title",
        "ul.chapter-list li",
        "ul.chapter-list li > a",
        "div.reading-content",
        "div.reading-content img",
        "src",
        "one chapter per page",
        "none",
        "http",
        "plain-html curated table (appended)",
        "",
        "2026-12-03",
        "L8",
    ],
    [
        "wamanga.ru",
        "sveltekit webtoon theme (russian)",
        "h1.title-info-name",
        "div.title-info-chapters.swiper-slide",
        'a[href*="glava-"]',
        "div.chapters-minimal-preview-number",
        "img.reader-page",
        "data-source only (no src attribute at all)",
        "one chapter per page",
        "data-source",
        "http",
        "plain-html curated table (appended)",
        "",
        "2026-12-03",
        "L8",
    ],
    [
        "karikari.app",
        "next.js reader (french)",
        "h1",
        'section#sec-capitulos a[href^="/ler/"]',
        "the row is the anchor itself (Rows == Link)",
        "p.kk-body-strong",
        'img[alt^="Page "]',
        "src",
        "one chapter per page",
        "none",
        "http",
        "plain-html curated table (appended)",
        "",
        "2026-12-03",
        "L8",
    ],
    [
        "up-manga.com",
        "custom wordpress theme (NOT madara: no .wp-manga-chapter / .chapter-item)",
        "h1.entry-title",
        "#chapterlist li",
        "span.chapternum",
        "#readerarea is empty on the reader page",
        "ts_reader.run manifest (no page <img> in the DOM)",
        "n/a",
        "page URLs inside ts_reader.run payload",
        "none",
        "http",
        "plain-html existing #chapterlist entry + ts_reader fallback (no new entry)",
        "",
        "2026-12-03",
        "L8",
    ],
    [
        "hxy4.com",
        "chinese qTcms-like theme",
        "h1",
        "ul#detail-list-select li",
        "a",
        "img.lazy",
        "img.lazy",
        "data-original (src is a 1x1 base64 gif)",
        "chapter split over <a id=nextPage?page=N>: 25 pages in 5 reader pages",
        "data-original",
        "http",
        "plain-html curated table (appended) + appendPaginatedPages",
        "grabber/plainhtml_pagination_test.go",
        "2026-12-03",
        "L8",
    ],
    [
        "yaoiscan.me",
        "webtoon reader",
        "unknown (matched an entry that already existed before this round)",
        "unknown",
        "unknown",
        "unknown",
        "unknown",
        "src",
        "one chapter per page",
        "none",
        "http",
        "plain-html (unchanged entry)",
        "",
        "2026-12-03",
        "L8",
    ],
    [
        "readcomicsonline.lol",
        "next.js app router reader, pages keyed by url",
        "h1",
        "a[href] matching ^/comic/<slug>/<n>/$",
        "the anchor itself",
        "n/a (DOM has 6 imgs, the payload has 42-48 pages)",
        'flight/reader payload "pages":[{pageNumber,url:"https://cdn.readcomicsonline.lol/..."}]',
        "url key, absolute CDN (imageUrl is empty on this tenant)",
        "full list in the payload",
        "none",
        "http",
        "native Readcomics (grabber/readcomics.go, rscComic embedder + URL fallback in rsccomic.go)",
        "grabber/readcomics_test.go",
        "2026-12-03",
        "L8",
    ],
    [
        "plainhtml-reader-pagination",
        "GENERIC PRIMITIVE EVIDENCE (not a site row)",
        "chapter pages follow <a id=nextPage> links on the same host",
        "cap readerPaginationLimit = 60 pages, de-duplicated, loop-safe",
        "pages collected so far are kept if a later page fails",
        "numbering stays continuous across the reader pages",
        "hxy4.com ch40: 25 pages over 5 reader pages, 7,124,251 B, sha256 ef736c047ea77e3f...",
        "without this an archive silently holds only the first 5 pages",
        "",
        "",
        "http",
        "grabber/plainhtml.go appendPaginatedPages",
        "grabber/plainhtml_pagination_test.go",
        "2026-12-03",
        "L8",
    ],
]


def main() -> int:
    with open(PATH, encoding="utf-8", newline="") as fh:
        rows = list(csv.reader(fh))
    assert rows[0] == HEADER, rows[0]
    have = {r[0] for r in rows[1:] if r}
    added = 0
    for row in ROWS:
        if row[0] in have:
            print(f"skip (already present): {row[0]}")
            continue
        rows.append(row)
        added += 1
    with open(PATH, "w", encoding="utf-8", newline="\n") as fh:
        csv.writer(fh, lineterminator="\n").writerows(rows)
    print(f"appended {added} rows, total {len(rows) - 1}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
