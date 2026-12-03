#!/usr/bin/env python3
"""Fetch one series page per Next-marked host and record static evidence.

No JS execution: only the raw HTML response is inspected. Saves a gzipped
snapshot under pages/ so the flight parser can be re-run offline.
"""
import csv
import gzip
import json
import os
import re
import sys
import time
import zlib

import requests
from requests.adapters import HTTPAdapter
from urllib3.util.retry import Retry

HERE = os.path.dirname(os.path.abspath(__file__))
PAGES = os.path.join(HERE, "pages")
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")

# Chapter-ish anchors: explicit chapter path segment, or a numbering in the text.
# A segment like /chapter/<x>, /bolum-12 (Türkçe), /read/<x> etc. counts; the
# separator may be "/" or "-" so slug-style readers (/manga/s/bolum-1) match too.
CHAPTER_HREF_RE = re.compile(
    r"""(?ix)
    /(?:chapter|chapters|chap|bolum|bölüm|episode|episodes|ep|read|reader|view|
    comic|comics|manga|manhwa|webtoon|series|seri|truyen|truyện|leer|ler|
    capitulo|capítulo|cap|obra|title|book|band|tome|kapitel|ch)
    (?:/|[-_])[^"'#?\s]*
    """)
NUMBER_TEXT_RE = re.compile(
    r"(?i)^\s*(?:chapter|ch\.?|episode|ep\.?|bölüm|bolum|cap(?:ítulo|itulo)?\.?|"
    r"kapitel|tome|vol(?:ume)?\.?)?\s*\d+(?:\.\d+)?\s*$")

BUILD_ID_RE = re.compile(r'"buildId"\s*:\s*"([^"]{4,80})"')
NEXT_DATA_RE = re.compile(r'__NEXT_DATA__')
NEXT_F_RE = re.compile(r'self\.__next_f\.push')
NEXT_DATA_API_RE = re.compile(r'/_next/data/([A-Za-z0-9_\-]+)/')
API_RE = re.compile(r'["\'(](/api/[A-Za-z0-9_\-./\[\]{}%?=&,:]+)')
NEXT_STATIC_RE = re.compile(r'/_next/static/(?:chunks|css|media)/[^"\'\s<>]+')
NUXT_RE = re.compile(r'__NUXT__|window\.__NUXT')
OTHER_MARKERS = {
    "nuxt": re.compile(r'__NUXT__'),
    "sveltekit": re.compile(r'_app/immutable|__sveltekit'),
    "astro": re.compile(r'astro-island'),
    "nuxt_payload": re.compile(r'__NUXT_DATA__'),
    "cloudflare": re.compile(r'Just a moment\.\.\.|cf-chl|challenges\.cloudflare\.com'),
    "age_gate": re.compile(r'(?i)age.?verif|are you 18|18\+|age gate'),
    "login_wall": re.compile(r'(?i)sign in to (read|continue)|login to read|log in to read'),
}


def load_targets():
    rows = []
    with open(os.path.join(HERE, "targets.csv"), encoding="utf-8") as fh:
        for row in csv.DictReader(fh):
            rows.append(row)
    return rows


def normalize(url):
    """Repair the sweep's href="..." garbage rows; return (url, note)."""
    if 'href="' in url:
        m = re.search(r'href="+"?([^"]+)"', url)
        if m:
            path = m.group(1).strip('"')
            if not path.startswith("/"):
                path = "/" + path
            base = re.match(r"(https?://[^/]+)", url).group(1)
            return base + path, "repaired-from-href-artifact"
    return url, ""


def chapter_anchor_stats(html):
    """Count anchors; a chapter anchor has a chapter-ish href or numbered text."""
    anchors = re.findall(r"<a\b([^>]*)>(.*?)</a>", html, re.S | re.I)
    total = 0
    chapterish = 0
    numbered_text = 0
    samples = []
    for attrs, text in anchors:
        # NOTE: pulling href out of the attribute blob separately.  The old
        # single-regex form `<a\b[^>]*?(?:href="...")?[^>]*>` let the leading
        # `[^>]*?` swallow the href, so every anchor looked href-less and the
        # chapter count came back 0 for every host (fixed 2026-12-03).
        hm = re.search(r"href=\"([^\"]*)\"", attrs)
        href = hm.group(1) if hm else None
        total += 1
        plain = re.sub(r"<[^>]+>", " ", text)
        plain = re.sub(r"\s+", " ", plain).strip()
        is_ch = bool(href and CHAPTER_HREF_RE.search(href))
        is_num = bool(NUMBER_TEXT_RE.match(plain))
        if is_ch:
            chapterish += 1
            if len(samples) < 5:
                samples.append(href)
        if is_num:
            numbered_text += 1
    return total, chapterish, numbered_text, samples


def probe(row, session):
    domain = row["domain"]
    url = row["series_url"]
    out = {
        "domain": domain,
        "series_url": url,
        "status_sweep": row["status"],
        "markers_sweep": row["markers"],
    }
    try:
        r = session.get(url, timeout=40, allow_redirects=True)
    except Exception as exc:  # noqa: BLE001 - recorded verbatim
        out.update({"error": f"{type(exc).__name__}: {exc}", "http_status": None})
        return out, None
    body = r.content
    html = body.decode(r.encoding or "utf-8", "replace")
    total, ch, numbered, samples = chapter_anchor_stats(html)
    apis = sorted(set(m.group(1) for m in API_RE.finditer(html)))[:20]
    build_ids = sorted(set(BUILD_ID_RE.findall(html)))[:3]
    nextdata_ids = sorted(set(NEXT_DATA_API_RE.findall(html)))[:3]
    markers = [k for k, rx in OTHER_MARKERS.items() if rx.search(html)]
    out.update({
        "http_status": r.status_code,
        "final_url": r.url,
        "bytes": len(body),
        "content_type": r.headers.get("content-type", ""),
        "has_next_f": bool(NEXT_F_RE.search(html)),
        "next_f_pushes": len(NEXT_F_RE.findall(html)),
        "has_next_data": bool(NEXT_DATA_RE.search(html)),
        "build_id": build_ids[0] if build_ids else "",
        "next_data_build_ids": nextdata_ids,
        "anchors_total": total,
        "anchors_chapterish": ch,
        "anchors_numbered_text": numbered,
        "chapter_href_samples": samples,
        "api_paths": apis,
        "page_markers": markers,
    })
    # gz snapshot (cap 12 MB raw)
    if len(body) <= 12 * 1024 * 1024:
        slug = re.sub(r"[^A-Za-z0-9._-]+", "_", domain)
        path = os.path.join(PAGES, slug + ".html.gz")
        with gzip.open(path, "wb", compresslevel=6) as fh:
            fh.write(body)
        out["page_snapshot"] = "pages/" + slug + ".html.gz"
    else:
        out["page_snapshot"] = ""
        out["snapshot_skipped"] = "over 12MB"
    return out, html


def main():
    os.makedirs(PAGES, exist_ok=True)
    only = set(sys.argv[1:])
    retry = Retry(total=1, backoff_factor=1.0,
                  status_forcelist=[429, 500, 502, 503, 504], allowed_methods=["GET"])
    s = requests.Session()
    s.mount("https://", HTTPAdapter(max_retries=retry))
    s.mount("http://", HTTPAdapter(max_retries=retry))
    s.headers.update({"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9",
                      "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"})
    s.proxies = {"http": PROXY, "https": PROXY}

    rows = load_targets()
    with open(os.path.join(HERE, "evidence.jsonl"), "w", encoding="utf-8") as out:
        for i, row in enumerate(rows, 1):
            if only and row["domain"] not in only:
                continue
            url, note = normalize(row["series_url"])
            if note:
                row = dict(row, series_url=url, url_note=note)
            started = time.time()
            ev, _ = probe(row, s)
            ev["elapsed_s"] = round(time.time() - started, 2)
            out.write(json.dumps(ev, ensure_ascii=False) + "\n")
            out.flush()
            print(f"[{i}/{len(rows)}] {row['domain']:<28} {ev.get('http_status')} "
                  f"{ev.get('bytes', 0):>8}B next_f={ev.get('has_next_f')} "
                  f"{ev.get('error', '')[:70]}", flush=True)
            time.sleep(0.6)


if __name__ == "__main__":
    main()
