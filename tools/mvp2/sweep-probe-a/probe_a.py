#!/usr/bin/env python3
"""sweep-probe-a: homepage probe for the C2_RULES half-slice.

Adapted from tools/mvp/probe.py (read-only copy; that file is not modified).
Adds: redirect-alias / parked / blog / marketplace classification, chapter-link
shapes, meta generator, and an append-only JSONL with resume.

Usage:
  python3 tools/mvp2/sweep-probe-a/probe_a.py \
      --queue docs/mvp2/queue.csv \
      --out docs/mvp2/agents/sweep-probe-a/probe.jsonl \
      --proxy http://127.0.0.1:10808 --workers 20 --timeout 20
"""

import argparse
import concurrent.futures
import csv
import hashlib
import json
import os
import re
import sys
import threading
import urllib.error
import urllib.parse
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

# Same order/spelling as tools/mvp/probe.py, plus a couple of shapes the
# chapter-list side needs.
SERIES_PATTERNS = [
    ("tcb", re.compile(r'href="(https?://[^"/]+/manga/[^"/?#]+/?)"')),
    ("webtoon", re.compile(r'href="(https?://[^"/]+/webtoon/[^"/?#]+/?)"')),
    ("manhwa", re.compile(r'href="(https?://[^"/]+/manhwa/[^"/?#]+/?)"')),
    ("manga", re.compile(r'href="(https?://[^"/]+/manga/[^"/?#]+/?)"')),
    ("comic", re.compile(r'href="(?:https?://[^"/]+)?/(?:comic|comics)/[^"/?#]+/?"')),
    ("series", re.compile(r'href="(https?://[^"/]+/series/[^"/?#]+/?)"')),
    ("book", re.compile(r'href="(https?://[^"/]+/book/[^"/?#]+/?)"')),
    ("mangas", re.compile(r'href="(https?://[^"/]+/mangas?/[^"/?#]+/?)"')),
]

MARKERS = {
    "wp_manga": ("wp-manga", "wp-manga-chapter"),
    "madara_theme": ("wp-theme-madara", "madara"),
    "mangastream": ("mangastream", "page-break"),
    "mangathemesia": ("mangathemesia", "chapterlist"),
    "foolslide": ("foolslide", "slide"),
    "nuxt": ("__NUXT__",),
    "next": ("__NEXT_DATA__", "self.__next_f"),
    "astro": ("astro-island", "astro-slot"),
    "svelte": ("svelte-", "__sveltekit"),
    "cloudflare": ("cf-challenge", "Just a moment...", "_cf_chl_opt",
                   "challenge-platform", "cf-browser-verification"),
}

CHAPTER_PATS = {
    "chapter_word": re.compile(r'href="[^"]*?/(?:chapter|ch)[-_/][^"/?#]{1,20}/?"', re.I),
    "read_path": re.compile(r'href="[^"]*?/(?:read|view|watch)[-_/][^"/?#]+', re.I),
    "chapter_num": re.compile(r'href="[^"]*?/c(?:hapter)?[-_]?\d{1,5}/?"', re.I),
    "episode": re.compile(r'href="[^"]*?/(?:episode|ep)[-_/]?\d{1,5}', re.I),
}

PARKED_RE = re.compile(
    r"(domain (?:name )?(?:is|may be) for sale|buy this domain|this domain is parked|"
    r"parked (?:free|domain)|sedo|hugedomains|afternic|dan\.com|"
    r"domain has expired|expired domain|website is for sale|"
    r"under construction|coming soon|default web ?page|"
    r"welcome to nginx|apache2 (?:ubuntu|debian) default page|"
    r"index of /|it works!|future home of)", re.I)

BLOG_RE = re.compile(
    r"\b(blog|news|press release|magazine|forum|community|wiki|"
    r"shop|store|marketplace|auction|classifieds|directory)\b", re.I)

# Hosts whose final URL we should never treat as a manga source even if it
# matches a series regex.
NOT_MANGA_HOSTS = (
    "webtoons.com", "shinigami.mx", "baozimh.com", "youtube.com", "facebook.com",
    "instagram.com", "twitter.com", "x.com", "tiktok.com", "amazon.", "ebay.",
    "godaddy.com", "sedo.com", "hugedomains.com", "afternic.com", "dan.com",
    "wordpress.com", "blogspot.com", "tumblr.com", "pinterest.com",
)


def registrable(host):
    host = (host or "").lower().strip(".")
    if host.startswith("www."):
        host = host[4:]
    parts = host.split(".")
    if len(parts) <= 2:
        return host
    # good enough for the two-part TLDs that show up in this data
    two = {"co", "com", "net", "org", "gov", "edu", "ac", "or", "ne", "go"}
    if parts[-2] in two and len(parts[-1]) == 2:
        return ".".join(parts[-3:])
    return ".".join(parts[-2:])


def fetch(url, proxy, timeout):
    req = urllib.request.Request(url, headers={
        "User-Agent": UA,
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
        "Accept-Language": "en-US,en;q=0.9,zh-CN;q=0.8",
        "Cache-Control": "no-cache",
    })
    if proxy:
        opener = urllib.request.build_opener(
            urllib.request.ProxyHandler({"http": proxy, "https": proxy}))
    else:
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    with opener.open(req, timeout=timeout) as resp:
        raw = resp.read(600_000)
        body = raw.decode("utf-8", "replace")
        return resp.status, resp.geturl(), body


def probe(host, proxy, timeout):
    rec = {"domain": host, "home_status": 0, "final_url": "", "final_host": "",
           "bytes": 0, "title": "", "generator": "", "markers": [],
           "series_pattern": "", "series_url": "", "series_count": 0,
           "chapter_links": 0, "chapter_pattern": "", "home_error": "",
           "site_kind": ""}
    for scheme in ("https", "http"):
        url = f"{scheme}://{host}/"
        try:
            status, final, body = fetch(url, proxy, timeout)
        except urllib.error.HTTPError as exc:
            rec["home_status"] = exc.code
            rec["final_url"] = url
            rec["home_error"] = f"HTTP {exc.code}"
            continue
        except Exception as exc:  # noqa: BLE001 - recorded, not swallowed
            rec["home_error"] = f"{type(exc).__name__}: {exc}"[:200]
            continue
        rec.update(home_status=status, final_url=final,
                   final_host=registrable(urllib.parse.urlparse(final).hostname or ""),
                   bytes=len(body), home_error="")
        title = re.search(r"<title[^>]*>(.*?)</title>", body, re.S | re.I)
        if title:
            rec["title"] = re.sub(r"\s+", " ", title.group(1)).strip()[:160]
        gen = re.search(r'<meta[^>]+name=["\']generator["\'][^>]+content=["\']([^"\']+)', body, re.I)
        if gen:
            rec["generator"] = gen.group(1)[:80]
        rec["markers"] = sorted({k for k, needles in MARKERS.items()
                                 if any(n in body for n in needles)})

        for name, pat in SERIES_PATTERNS:
            found = pat.findall(body)
            if not found:
                continue
            norm = []
            for hit in found:
                if hit.startswith("http"):
                    norm.append(hit)
                else:
                    norm.append(urllib.parse.urljoin(final, hit))
            uniq = []
            for u in norm:
                if u not in uniq:
                    uniq.append(u)
            rec["series_pattern"] = name
            rec["series_count"] = len(uniq)
            rec["series_url"] = uniq[0]
            break

        for name, pat in CHAPTER_PATS.items():
            n = len(pat.findall(body))
            if n > rec["chapter_links"]:
                rec["chapter_links"] = n
                rec["chapter_pattern"] = name

        fh = rec["final_host"]
        if any(d in fh for d in NOT_MANGA_HOSTS):
            rec["site_kind"] = "redirect-other"
        elif PARKED_RE.search(rec["title"]) or PARKED_RE.search(body[:20000]) or len(body) < 600:
            rec["site_kind"] = "parked"
        elif BLOG_RE.search(rec["title"]) and rec["series_count"] == 0:
            rec["site_kind"] = "blog"
        elif rec["series_count"] >= 1:
            rec["site_kind"] = "series"
        elif rec["chapter_links"] >= 5:
            rec["site_kind"] = "chapters"
        else:
            rec["site_kind"] = "other"
        break
    if not rec["site_kind"]:
        rec["site_kind"] = "http-error" if rec["home_status"] else "unreachable"
    return rec


def load_slice(queue_path):
    with open(queue_path, newline="", encoding="utf-8") as fh:
        rows = list(csv.DictReader(fh))
    out = []
    for row in rows:
        if row["state"] != "QUEUED_ELIGIBLE" or row["tier"] != "C2_RULES":
            continue
        dom = row["domain"].strip()
        if int(hashlib.sha1(dom.encode()).hexdigest(), 16) % 2 != 0:
            continue
        out.append(row)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--queue", default="docs/mvp2/queue.csv")
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default="")
    ap.add_argument("--workers", type=int, default=20)
    ap.add_argument("--timeout", type=float, default=20.0)
    ap.add_argument("--limit", type=int, default=0)
    args = ap.parse_args()

    rows = load_slice(args.queue)
    if args.limit:
        rows = rows[:args.limit]
    seen = set()
    hosts = []
    for r in rows:
        d = r["domain"].strip()
        if d and d not in seen:
            seen.add(d)
            hosts.append(d)

    done = set()
    if os.path.exists(args.out):
        with open(args.out, encoding="utf-8") as fh:
            for line in fh:
                try:
                    done.add(json.loads(line)["domain"])
                except Exception:
                    pass
    todo = [h for h in hosts if h not in done]
    print(f"slice hosts={len(hosts)} already={len(done)} todo={len(todo)} "
          f"workers={args.workers}", file=sys.stderr)

    lock = threading.Lock()
    out = open(args.out, "a", encoding="utf-8")
    n = 0
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = {pool.submit(probe, h, args.proxy, args.timeout): h for h in todo}
        for fut in concurrent.futures.as_completed(futures):
            try:
                rec = fut.result()
            except Exception as exc:  # noqa: BLE001
                h = futures[fut]
                rec = {"domain": h, "home_status": 0, "home_error": repr(exc)[:200],
                       "markers": [], "series_count": 0, "chapter_links": 0,
                       "site_kind": "error", "final_url": "", "final_host": "",
                       "bytes": 0, "title": "", "series_pattern": "", "series_url": "",
                       "generator": "", "chapter_pattern": ""}
            with lock:
                out.write(json.dumps(rec, ensure_ascii=False) + "\n")
                out.flush()
                n += 1
                if n % 25 == 0:
                    print(f"  {n}/{len(todo)}", file=sys.stderr)
    out.close()
    print(f"wrote {args.out}", file=sys.stderr)


if __name__ == "__main__":
    main()
