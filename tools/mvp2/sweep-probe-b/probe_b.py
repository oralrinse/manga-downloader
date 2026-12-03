#!/usr/bin/env python3
"""Sweep probe B: fetch homepages for the odd-sha1 half of the C2_RULES slice.

Adapted from tools/mvp/probe.py (read-only copy; the original is untouched).
Records the structural signals needed to rank candidates and test them with the
pinned CLI binary. Read-only against public pages.

Usage:
  python3 tools/mvp2/sweep-probe-b/probe_b.py --queue docs/mvp2/queue.csv \
      --out docs/mvp2/agents/sweep-probe-b/probe.jsonl \
      --proxy http://127.0.0.1:10808 --workers 20 --timeout 15
"""

import argparse
import concurrent.futures
import csv
import hashlib
import json
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

# Series-link shapes, most specific first. Each pattern captures one path
# segment, which is all the CLI needs to start from a series URL.
SERIES_PATTERNS = [
    ("tcb", re.compile(r'href="(https?://[^"/]+/manga/[^"/?#]+/?)"')),
    ("webtoon", re.compile(r'href="(https?://[^"/]+/webtoon/[^"/?#]+/?)"')),
    ("manhwa", re.compile(r'href="(https?://[^"/]+/manhwa/[^"/?#]+/?)"')),
    ("manga", re.compile(r'href="(https?://[^"/]+/manga/[^"/?#]+/?)"')),
    ("comic", re.compile(r'href="((?:https?://[^"/]+)?/(?:comic|comics)/[^"/?#]+/?)"')),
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
                   "cf-browser-verification", "challenge-platform"),
}


def fetch(url, proxy, timeout):
    req = urllib.request.Request(url, headers={
        "User-Agent": UA,
        "Accept": "text/html,application/xhtml+xml",
        "Accept-Language": "en-US,en;q=0.9,zh-CN;q=0.8",
    })
    handlers = []
    if proxy:
        handlers.append(urllib.request.ProxyHandler({"http": proxy, "https": proxy}))
    else:
        handlers.append(urllib.request.ProxyHandler({}))
    opener = urllib.request.build_opener(*handlers)
    with opener.open(req, timeout=timeout) as resp:
        body = resp.read(500_000).decode("utf-8", "replace")
        return resp.status, resp.geturl(), body


def classify(body):
    return sorted({k for k, needles in MARKERS.items()
                   if any(n in body for n in needles)})


def probe(host, proxy, timeout):
    rec = {"domain": host, "home_status": 0, "final_url": "", "bytes": 0,
           "title": "", "series_pattern": "", "series_url": "", "series_count": 0,
           "markers": [], "home_error": "", "scheme": ""}
    for scheme in ("https", "http"):
        url = f"{scheme}://{host}/"
        try:
            status, final, body = fetch(url, proxy, timeout)
        except urllib.error.HTTPError as exc:
            body = ""
            try:
                body = exc.read(500_000).decode("utf-8", "replace")
            except Exception:
                pass
            rec["home_status"] = exc.code
            rec["final_url"] = exc.geturl() if hasattr(exc, "geturl") else url
            rec["home_error"] = f"HTTP {exc.code}"
            rec["bytes"] = len(body)
            rec["scheme"] = scheme
            if body:
                title = re.search(r"<title[^>]*>(.*?)</title>", body, re.S | re.I)
                if title:
                    rec["title"] = re.sub(r"\s+", " ", title.group(1)).strip()[:120]
                rec["markers"] = classify(body)
                rec["home_error"] = ""
            continue
        except Exception as exc:  # noqa: BLE001 - recorded, not swallowed
            rec["home_error"] = f"{type(exc).__name__}: {exc}"[:200]
            rec["scheme"] = scheme
            continue
        rec.update(home_status=status, final_url=final, bytes=len(body),
                   home_error="", scheme=scheme)
        title = re.search(r"<title[^>]*>(.*?)</title>", body, re.S | re.I)
        if title:
            rec["title"] = re.sub(r"\s+", " ", title.group(1)).strip()[:120]
        rec["markers"] = classify(body)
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
        break
    return rec


def load_slice(queue_path):
    rows = []
    with open(queue_path, encoding="utf-8", newline="") as fh:
        for row in csv.DictReader(fh):
            if row["state"] != "QUEUED_ELIGIBLE" or row["tier"] != "C2_RULES":
                continue
            if int(hashlib.sha1(row["domain"].encode()).hexdigest(), 16) % 2 != 1:
                continue
            rows.append(row)
    return rows


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--queue", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default="")
    ap.add_argument("--workers", type=int, default=20)
    ap.add_argument("--timeout", type=float, default=15.0)
    args = ap.parse_args()

    rows = load_slice(args.queue)
    hosts = list(dict.fromkeys(r["domain"].strip() for r in rows if r["domain"].strip()))
    print(f"slice rows={len(rows)} unique hosts={len(hosts)}, "
          f"{args.workers} workers", file=sys.stderr)

    done = 0
    with open(args.out, "w", encoding="utf-8") as out, \
            concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = {pool.submit(probe, h, args.proxy, args.timeout): h for h in hosts}
        for fut in concurrent.futures.as_completed(futures):
            rec = fut.result()
            out.write(json.dumps(rec, ensure_ascii=False) + "\n")
            out.flush()
            done += 1
            if done % 50 == 0:
                print(f"  {done}/{len(hosts)}", file=sys.stderr)
    print(f"wrote {args.out}", file=sys.stderr)


if __name__ == "__main__":
    main()
