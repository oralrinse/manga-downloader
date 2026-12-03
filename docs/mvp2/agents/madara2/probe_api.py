#!/usr/bin/env python3
"""Probe the non-standard Madara-fork JSON chapter API.

The 7 hosts of the `getChaptersUrl` family declare in inline JS:

    window.getChaptersUrl = 'https://<host>/api/comics/<slug>/chapters'

Standard Madara serves `POST /manga/<slug>/ajax/chapters`; these hosts do not.
This script fetches the declared endpoint (plus the rating endpoint) and records
the raw facts: HTTP status, bytes, JSON shape, chapter count, the first chapter
entry, and whether a chapter page is server-rendered or JS-only.

It never claims a download works; it only records what the endpoint returns.
Writes `api-probe.jsonl` next to this script.
"""
import json
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import requests

HERE = Path(__file__).resolve().parent
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36")
TIMEOUT = 40

# domain -> (series_url, chapters_api_url) taken from the raw HTML of each series page
TARGETS = {
    "clanmanhwa.com": (
        "https://www.clanmanhwa.com/manga/this-man-is-really-a-dog/",
        "https://www.clanmanhwa.com/api/comics/this-man-is-really-a-dog/chapters",
    ),
    "diamondfansub.com": (
        "https://diamondfansub.com/manga/my-contractually-married-husband-wants-me/",
        "https://www.zinmanga.art/api/comics/my-contractually-married-husband-wants-me/chapters",
    ),
    "harimanga.co.uk": (
        "https://www.harimanga.co.uk/manga/that-time-i-got-reincarnated-as-an-evil-general-in-a-hack-and-slash-game-destroy-the-bad-ending",
        "https://www.harimanga.co.uk/api/comics/that-time-i-got-reincarnated-as-an-evil-general-in-a-hack-and-slash-game-destroy-the-bad-ending/chapters",
    ),
    "kunmanga.co.uk": (
        "https://www.kunmanga.co.uk/manga/this-man-is-really-a-dog",
        "https://www.kunmanga.co.uk/api/comics/this-man-is-really-a-dog/chapters",
    ),
    "kunmanga.online": (
        "https://www.kunmanga.online/manga/that-time-i-got-reincarnated-as-an-evil-general-in-a-hack-and-slash-game-destroy-the-bad-ending/",
        "https://www.kunmanga.online/api/comics/that-time-i-got-reincarnated-as-an-evil-general-in-a-hack-and-slash-game-destroy-the-bad-ending/chapters",
    ),
    "zinmanga.art": (
        "https://www.zinmanga.art/manga/my-maid-cant-keep-her-mouth-shut/",
        "https://www.zinmanga.art/api/comics/my-maid-cant-keep-her-mouth-shut/chapters",
    ),
    "zinmanga.net": (
        "https://www.zinmanga.net/manga/that-time-i-got-reincarnated-as-an-evil-general-in-a-hack-and-slash-game-destroy-the-bad-ending/",
        "https://www.zinmanga.net/api/comics/that-time-i-got-reincarnated-as-an-evil-general-in-a-hack-and-slash-game-destroy-the-bad-ending/chapters",
    ),
}


def probe(domain, series_url, api_url, use_proxy):
    s = requests.Session()
    s.trust_env = False
    proxies = {"http": PROXY, "https": PROXY} if use_proxy else None
    headers = {
        "User-Agent": UA,
        "Accept": "application/json, text/javascript, */*; q=0.01",
        "Accept-Language": "en-US,en;q=0.9",
        "X-Requested-With": "XMLHttpRequest",
        "Referer": series_url,
    }
    row = {"domain": domain, "series_url": series_url, "api_url": api_url,
           "proxy": use_proxy}
    try:
        r = s.get(api_url, headers=headers, proxies=proxies, timeout=TIMEOUT)
        row.update(status=r.status_code, content_type=r.headers.get("content-type", ""),
                   bytes=len(r.content), final_url=r.url)
    except Exception as e:  # noqa: BLE001 - record the failure verbatim
        row.update(status=None, error=f"{type(e).__name__}: {e}")
        return row
    body = r.text
    try:
        data = r.json()
        row["json"] = True
    except Exception:
        data = None
        row["json"] = False
    row["body_head"] = body[:400]
    if isinstance(data, dict):
        row["json_keys"] = sorted(data.keys())[:20]
        chapters = None
        for k in ("chapters", "data", "chapter", "list"):
            v = data.get(k)
            if isinstance(v, list) and v:
                chapters = v
                row["list_key"] = k
                break
        if chapters:
            row["chapter_count"] = len(chapters)
            row["chapter0"] = chapters[0]
            row["chapter1"] = chapters[1] if len(chapters) > 1 else None
            # try to fetch the first chapter page to see how images are served
            first = chapters[0]
            curl = first.get("url") or first.get("link") or first.get("chapter_url") or ""
            if isinstance(curl, str) and curl.startswith("http"):
                row["first_chapter_url"] = curl
                try:
                    cr = s.get(curl, headers={**headers, "Accept": "text/html,*/*"},
                               proxies=proxies, timeout=TIMEOUT)
                    row["chapter_status"] = cr.status_code
                    row["chapter_bytes"] = len(cr.content)
                    html = cr.text
                    row["chapter_has_reading_content"] = "reading-content" in html
                    row["chapter_img_count"] = html.count("<img")
                    row["chapter_has_ts_reader"] = "ts_reader" in html
                    row["chapter_loader_urls"] = [
                        line.strip()[:300] for line in html.splitlines()
                        if "getImagesUrl" in line or "chapterImages" in line
                    ][:3]
                except Exception as e:  # noqa: BLE001
                    row["chapter_error"] = f"{type(e).__name__}: {e}"
    return row


def main():
    use_proxy = "--direct" not in sys.argv
    with ThreadPoolExecutor(max_workers=5) as ex:
        rows = list(ex.map(lambda kv: probe(kv[0], kv[1][0], kv[1][1], use_proxy),
                           TARGETS.items()))
    out = HERE / "api-probe.jsonl"
    with out.open("w", encoding="utf-8") as f:
        for r in rows:
            f.write(json.dumps(r, ensure_ascii=False) + "\n")
    for r in rows:
        print(f"{r['domain']:22} status={r.get('status')} json={r.get('json')} "
              f"count={r.get('chapter_count')} chap={r.get('chapter_status')} "
              f"imgs={r.get('chapter_img_count')}")
    print(f"\nwrote {out}")


if __name__ == "__main__":
    main()
