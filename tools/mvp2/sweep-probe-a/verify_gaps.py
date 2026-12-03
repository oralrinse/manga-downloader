#!/usr/bin/env python3
"""Verify chapter-1 image pages for the three parser-gap candidates and
print the binary's exact stderr for them from results.jsonl."""

import json
import re
import sys
import urllib.request

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
PROXY = "http://127.0.0.1:10808"


def get(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    op = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    with op.open(req, timeout=25) as r:
        return r.status, r.geturl(), r.read(900_000).decode("utf-8", "replace")


TARGETS = [
    ("mangakakalot.fun", "https://mangakakalot.fun/chapter/unordinary_102/chapter-1"),
    ("readfairytail", "https://ww9.readfairytail.com/chapter/edens-zero-chapter-1/"),
    ("tbate", "https://w22.thebeginningaftertheendmanga.com/manga/the-beginning-after-the-end-chapter-1/"),
    ("readopm", "https://readopm.com/"),
]

for name, url in TARGETS:
    print("====", name, url)
    try:
        st, final, body = get(url)
        print("status", st, "final", final, "bytes", len(body))
        t = re.search(r"<title[^>]*>(.*?)</title>", body, re.S | re.I)
        print("title", re.sub(r"\s+", " ", t.group(1)).strip()[:100] if t else "")
        imgs = re.findall(r"<img\b[^>]*>", body, re.I)
        real = [i for i in imgs if re.search(r"(mghcdn|cdn\.readfairytail|thebeginningaftertheendmanga\.com/wp-content/uploads/Manga)", i, re.I)]
        print("img_tags", len(imgs), "real_pages", len(real))
        for tag in real[:4]:
            print("  ", re.sub(r"\s+", " ", tag)[:240])
    except Exception as exc:  # noqa: BLE001
        print("ERROR", type(exc).__name__, exc)

print("#### results notes")
path = "docs/mvp2/agents/sweep-probe-a/results.jsonl"
try:
    for line in open(path):
        r = json.loads(line)
        if r["domain"] in {"mangakakalot.fun", "readopm.com", "read7deadlysins.com",
                           "readjujutsukaisen.com", "thebeginningaftertheendmanga.com",
                           "maid-sama.com", "thetowerofgod.com"}:
            print(r["domain"], "|", r["status"], "| exit", r.get("exit_code"), "|", (r.get("notes") or "")[:500])
except FileNotFoundError:
    print("no results file")
