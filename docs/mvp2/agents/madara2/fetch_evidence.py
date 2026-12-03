#!/usr/bin/env python3
"""Fetch raw evidence for the Madara candidate sample.

For every candidate: GET the series page through the required proxy with a
browser User-Agent and record what the page actually contains, then probe the
Madara AJAX chapter endpoint (POST <series>/ajax/chapters) separately, because
that is the first thing grabber/tcb.go tries.

Output: evidence.jsonl (one JSON object per host, raw observations only --
classification happens in classify.py).

Usage: python3 fetch_evidence.py [--fresh]
"""
import json, os, re, sys, time
from concurrent.futures import ThreadPoolExecutor, as_completed
from urllib.parse import urljoin

import requests
from bs4 import BeautifulSoup

HERE = os.path.dirname(os.path.abspath(__file__))
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
TIMEOUT = 40
DUMP = "--dump" in sys.argv
CHAP_RE = re.compile(r"(?:/chapter[-_/]|/chap[-_/]|chapter-\d|\?chapter=|/c/\d)", re.I)


def soup(html):
    try:
        return BeautifulSoup(html, "lxml")
    except Exception:
        return BeautifulSoup(html, "html.parser")


def chapter_hrefs(s, base, limit=5):
    out = []
    for a in s.find_all("a", href=True):
        h = a["href"].strip()
        if not h or h.startswith("#") or h.lower().startswith("javascript:"):
            continue
        if CHAP_RE.search(h):
            u = urljoin(base, h)
            if u not in out:
                out.append(u)
            if len(out) >= limit:
                break
    return out


def page_facts(status, final_url, body_bytes, content_type, elapsed):
    html = body_bytes.decode("utf-8", "replace") if body_bytes else ""
    s = soup(html) if html else None
    low = html.lower()
    rows = s.select("li.wp-manga-chapter") if s else []
    li_hrefs = []
    for li in rows:
        a = li.find("a", href=True)
        if a:
            li_hrefs.append(urljoin(final_url, a["href"].strip()))
        if len(li_hrefs) >= 5:
            break
    theme = None
    m = re.search(r"/wp-content/themes/([A-Za-z0-9_.-]+)/", html)
    if m:
        theme = m.group(1)
    generator = None
    if s:
        g = s.find("meta", attrs={"name": "generator"})
        if g and g.get("content"):
            generator = g["content"]
    title = (s.title.get_text(strip=True) if s and s.title else "")
    facts = {
        "http_status": status,
        "final_url": final_url,
        "bytes": len(body_bytes or b""),
        "content_type": content_type,
        "elapsed_s": round(elapsed, 2),
        "title": title,
        "theme": theme,
        "generator": generator,
        "has_wp_content": "/wp-content/" in low,
        "has_wp_manga": "wp-manga" in low,
        "has_li_wp_manga_chapter": len(rows) > 0,
        "li_wp_manga_chapter_count": len(rows),
        "has_chapterlist_id": ('id="chapterlist"' in low or "id='chapterlist'" in low),
        "has_listing_chapters_wrapper": "listing-chapters_wrapper" in low,
        "has_manga_title": "manga-title" in low,
        "has_admin_ajax": "admin-ajax.php" in low,
        "has_cloudflare": ("cf-ray" in low or "just a moment" in low
                           or "attention required" in low or "__cf_chl" in low),
        "first_chapter_hrefs": chapter_hrefs(s, final_url) if s else [],
        "first_li_chapter_hrefs": li_hrefs,
    }
    return facts


def fetch(session, url):
    t0 = time.time()
    try:
        r = session.get(url, timeout=TIMEOUT, allow_redirects=True)
        return page_facts(r.status_code, r.url, r.content, r.headers.get("content-type", ""), time.time() - t0)
    except Exception as e:
        return {"error": f"{type(e).__name__}: {e}", "elapsed_s": round(time.time() - t0, 2)}


def probe_ajax(session, series_url):
    """POST/GET <series>/ajax/chapters, the endpoint tcb.Test() calls first."""
    base = series_url.split("#")[0].split("?")[0].rstrip("/")
    ajax = base + "/ajax/chapters"
    out = {"ajax_url": ajax}
    for method in ("POST", "GET"):
        t0 = time.time()
        try:
            r = session.request(method, ajax, timeout=TIMEOUT, allow_redirects=True,
                                headers={"Referer": series_url, "X-Requested-With": "XMLHttpRequest"})
            f = page_facts(r.status_code, r.url, r.content, r.headers.get("content-type", ""), time.time() - t0)
            out[method.lower() + "_status"] = f["http_status"]
            out[method.lower() + "_bytes"] = f["bytes"]
            out[method.lower() + "_rows"] = f.get("li_wp_manga_chapter_count", 0)
            out[method.lower() + "_hrefs"] = f.get("first_li_chapter_hrefs") or f.get("first_chapter_hrefs", [])
            out[method.lower() + "_error"] = None
        except Exception as e:
            out[method.lower() + "_status"] = None
            out[method.lower() + "_error"] = f"{type(e).__name__}: {e}"
    return out


def one(cand):
    s = requests.Session()
    s.headers.update({"User-Agent": UA, "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
                      "Accept-Language": "en-US,en;q=0.9"})
    s.proxies = {"http": PROXY, "https": PROXY}
    row = dict(cand)
    row["tcb_url_gate_match"] = bool(re.search(r"manga/(.*)/$", cand["series_url"]))
    row["page"] = fetch(s, cand["series_url"])
    if DUMP:
        # Second GET of the same URL; used only to keep the observed body for
        # later inspection. The facts above are from the first GET.
        try:
            r = s.get(cand["series_url"], timeout=TIMEOUT)
            rawdir = os.path.join(HERE, "raw")
            os.makedirs(rawdir, exist_ok=True)
            open(os.path.join(rawdir, cand["domain"] + ".html"), "wb").write(r.content)
        except Exception as e:
            row["dump_error"] = f"{type(e).__name__}: {e}"
    row["ajax"] = probe_ajax(s, cand["series_url"])
    row["fetched_at"] = time.strftime("%Y-%m-%dT%H:%M:%S%z")
    return row


def main():
    cands = json.load(open(os.path.join(HERE, "candidates.json")))
    out = os.path.join(HERE, "evidence.jsonl")
    if not sys.argv[1:] or "--fresh" not in sys.argv:
        if os.path.exists(out):
            print("evidence.jsonl exists; pass --fresh to overwrite")
            return
    rows = []
    with ThreadPoolExecutor(max_workers=5) as ex:
        futs = {ex.submit(one, c): c for c in cands}
        for f in as_completed(futs):
            c = futs[f]
            try:
                rows.append(f.result())
                print("done", c["domain"])
            except Exception as e:
                rows.append(dict(c, fatal=f"{type(e).__name__}: {e}"))
                print("FAIL", c["domain"], e)
    order = {c["domain"]: i for i, c in enumerate(cands)}
    rows.sort(key=lambda r: order[r["domain"]])
    with open(out, "w", encoding="utf-8") as fh:
        for r in rows:
            fh.write(json.dumps(r, ensure_ascii=False) + "\n")
    print("wrote", out, len(rows))


if __name__ == "__main__":
    main()
