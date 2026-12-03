#!/usr/bin/env python3
"""MVP candidate probe: fetch a homepage and record the structural signals the
selection score needs.

Read-only. Writes JSONL, one object per host. Every field is evidence gathered
from the live site; nothing is inferred from the database label.

Usage:
  python3 tools/mvp/probe.py --hosts hosts.txt --out docs/mvp/probe-homes.jsonl \
      --proxy http://127.0.0.1:10808 --workers 16
"""

import argparse
import concurrent.futures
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
    "cloudflare": ("cf-challenge", "Just a moment...", "_cf_chl_opt"),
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
        body = resp.read(400_000).decode("utf-8", "replace")
        return resp.status, resp.geturl(), body


def probe(host, proxy, timeout):
    rec = {"host": host, "home_status": 0, "final_url": "", "bytes": 0,
           "title": "", "series_pattern": "", "series_url": "", "series_count": 0,
           "markers": [], "home_error": ""}
    for scheme in ("https", "http"):
        url = f"{scheme}://{host}/"
        try:
            status, final, body = fetch(url, proxy, timeout)
        except urllib.error.HTTPError as exc:
            rec["home_status"] = exc.code
            rec["final_url"] = exc.geturl() if hasattr(exc, "geturl") else url
            rec["home_error"] = f"HTTP {exc.code}"
            continue
        except Exception as exc:  # noqa: BLE001 - recorded, not swallowed
            rec["home_error"] = f"{type(exc).__name__}: {exc}"[:200]
            continue
        rec.update(home_status=status, final_url=final, bytes=len(body), home_error="")
        title = re.search(r"<title[^>]*>(.*?)</title>", body, re.S | re.I)
        if title:
            rec["title"] = re.sub(r"\s+", " ", title.group(1)).strip()[:120]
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
        break
    return rec


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--hosts", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default="")
    ap.add_argument("--workers", type=int, default=16)
    ap.add_argument("--timeout", type=float, default=10.0)
    args = ap.parse_args()

    hosts = [h.strip() for h in open(args.hosts, encoding="utf-8") if h.strip()]
    hosts = [h for h in dict.fromkeys(hosts)]
    print(f"probing {len(hosts)} hosts, {args.workers} workers", file=sys.stderr)

    done = 0
    with open(args.out, "w", encoding="utf-8") as out, \
            concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures = {pool.submit(probe, h, args.proxy, args.timeout): h for h in hosts}
        for fut in concurrent.futures.as_completed(futures):
            rec = fut.result()
            out.write(json.dumps(rec, ensure_ascii=False) + "\n")
            out.flush()
            done += 1
            if done % 25 == 0:
                print(f"  {done}/{len(hosts)}", file=sys.stderr)
    print(f"wrote {args.out}", file=sys.stderr)


if __name__ == "__main__":
    main()
