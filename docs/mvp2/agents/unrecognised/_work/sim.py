#!/usr/bin/env python3
"""Parse the Go siteSelectors table and replay matchSite() against saved pages.

Reads grabber/plainhtml.go (read-only), parses the ordered table, and for each
saved page reports the first entry whose rowsYieldChapters() is true. This is a
faithful port of Test()/matchSite()/rowChapter()/chapterNumberFromRow() so new
entries can be evaluated without touching the repository.
"""
import json, os, re, sys
from urllib.parse import urljoin
from bs4 import BeautifulSoup

ROOT = "docs/mvp2/agents/unrecognised"
HTML = ROOT + "/_work/html"
GO = "grabber/plainhtml.go"

chapterNumberRe = re.compile(r"(?i)\b(?:chapter|chapitre|cap[ií]tulo|ch|c)\.?\s*(\d+\.?\d*)")
volumeNumberRe = re.compile(r"(?i)\bvol(?:ume|umen)?\.?\s*(\d+\.?\d*)")
urlChapterNumberRe = re.compile(r"(?i)chapter[-_](\d+\.?\d*)")
chineseChapterRe = re.compile(r"第\s*(\d+(?:\.\d+)?)\s*[话話章集回]")
thaiChapterRe = re.compile(r"ตอนที่\s*(\d+(?:\.\d+)?)")
bareNumberRe = re.compile(r"^\s*(\d+(?:\.\d+)?)\s*$")
trailingNumberRe = re.compile(r"(?:[-_/])(\d+(?:\.\d+)?)/?(?:\.html?)?$")


def parse_chapter_number(text):
    for rx in (chineseChapterRe, thaiChapterRe):
        m = rx.search(text)
        if m:
            return float(m.group(1)), True
    m = chapterNumberRe.search(text) or volumeNumberRe.search(text)
    if m:
        return float(m.group(1)), True
    return 0.0, False


def chapter_number_from_row(text, url):
    n, ok = parse_chapter_number(text)
    if ok:
        return n, True
    m = bareNumberRe.search(text)
    if m:
        return float(m.group(1)), True
    m = urlChapterNumberRe.search(url)
    if m:
        return float(m.group(1)), True
    m = trailingNumberRe.search(url)
    if m:
        return float(m.group(1)), True
    return 0.0, False


def parse_table(path=GO):
    src = open(path, encoding="utf-8").read()
    i = src.index("var siteSelectors = []SiteSelector{")
    j = src.index("\n}\n", i)
    body = src[i:j]
    entries = []
    depth, start = 0, None
    # entry literals start with "{" at depth 0 of the table body
    k = body.index("\n\t{") + 1
    i = k
    while i < len(body):
        c = body[i]
        if c == "{":
            if depth == 0:
                start = i
            depth += 1
        elif c == "}":
            depth -= 1
            if depth == 0:
                entries.append(body[start:i + 1])
        i += 1
    out = []
    for e in entries:
        fields = {}
        for m in re.finditer(r'(\w+):\s*(`[^`]*`|"(?:[^"\\]|\\.)*")', e):
            raw = m.group(2)
            if raw.startswith("`"):
                fields[m.group(1)] = raw[1:-1]
            else:
                fields[m.group(1)] = raw[1:-1].replace('\\"', '"').replace("\\\\", "\\")
        if fields.get("Rows"):
            out.append(fields)
    return out


def row_text(el, site):
    target = el
    if site.get("Chapter"):
        try:
            sub = el.select_one(site["Chapter"])
        except Exception:
            sub = None
        if sub is not None:
            target = sub
    clone = BeautifulSoup(str(target), "lxml")
    for t in clone.select("small, .manga-label"):
        t.decompose()
    return clone.get_text(" ", strip=True)


def row_chapter(el, site, page_url):
    u = ""
    if site.get("Link"):
        try:
            sub = el.select_one(site["Link"])
        except Exception:
            sub = None
        if sub is not None:
            u = sub.get("href", "") or ""
    if not u:
        u = el.get("href", "") or ""
    if not u:
        a = el.select_one("a[href]")
        if a is not None:
            u = a.get("href", "") or ""
    if not u:
        return None
    u = urljoin(page_url, u)
    n, ok = chapter_number_from_row(row_text(el, site), u)
    return (u, n) if ok else None


def yields_chapters(rows, site, page_url):
    for el in rows[:80]:
        if row_chapter(el, site, page_url):
            return True
    return False


def match(soup, url, entries):
    for site in entries:
        try:
            rows = soup.select(site["Rows"])
        except Exception as ex:
            continue
        if not rows:
            continue
        if yields_chapters(rows, site, url):
            return site, len(rows)
    return None, 0


def pages():
    meta = {}
    for f in ("meta.jsonl", "meta2.jsonl"):
        for line in open(ROOT + "/_work/" + f):
            r = json.loads(line)
            meta[r["domain"] + r.get("tag", "")] = r
    out = []
    for name, r in meta.items():
        p = os.path.join(HTML, name + ".html")
        if os.path.exists(p):
            out.append((r, p))
    return out


if __name__ == "__main__":
    entries = parse_table()
    print("parsed %d selector entries" % len(entries))
    for site, n in [(e, 0) for e in entries[:1]]:
        pass
    rows = pages()
    print("%-30s %-5s %s" % ("domain", "rows", "matched-entry"))
    for r, p in sorted(rows, key=lambda x: x[0]["domain"]):
        html = open(p, "rb").read().decode("utf-8", "replace")
        soup = BeautifulSoup(html, "lxml")
        site, n = match(soup, r["url"], entries)
        label = site["Rows"] if site else "-"
        print("%-30s %-5d %s" % (r["domain"][:30], n, label[:70]))
