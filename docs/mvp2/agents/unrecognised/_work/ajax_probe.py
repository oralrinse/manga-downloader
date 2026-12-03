#!/usr/bin/env python3
"""Probe the Madara /ajax/chapters endpoint for every fetched series URL."""
import json, os, re, subprocess, threading, time
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/ajax"
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
DELAY = 1.5
lock_guard = threading.Lock()
host_lock = {}
host_last = {}


def host_delay(host):
    with lock_guard:
        lk = host_lock.setdefault(host, threading.Lock())
        last = host_last.get(host, 0.0)
    lk.acquire()
    w = DELAY - (time.time() - last)
    if w > 0:
        time.sleep(w)
    host_last[host] = time.time()
    return lk


def probe(url):
    host = url.split("/")[2]
    lk = host_delay(host)
    name = re.sub(r"[^A-Za-z0-9._-]+", "_", url)[-100:] + ".html"
    p = os.path.join(OUT, name)
    try:
        cmd = ["curl", "-sS", "-L", "--compressed", "--max-time", "35",
               "-A", UA, "-x", PROXY,
               "-H", "X-Requested-With: XMLHttpRequest",
               "-H", "Referer: " + url,
               "-X", "POST", "-o", p,
               "-w", "%{http_code}\t%{url_effective}\t%{size_download}",
               url.rstrip("/") + "/ajax/chapters"]
        r = subprocess.run(cmd, capture_output=True, text=True, timeout=50)
        o = r.stdout.strip().split("\t")
        body = open(p, "rb").read().decode("utf-8", "replace") if os.path.exists(p) else ""
        return {"url": url, "status": int(o[0]) if o[0].isdigit() else 0,
                "final_url": o[1] if len(o) > 1 else "",
                "bytes": int(o[2]) if len(o) > 2 and o[2].isdigit() else 0,
                "rows_li": len(re.findall(r"<li[^>]*wp-manga-chapter", body)),
                "rows_div": len(re.findall(r"<div[^>]*wp-manga-chapter", body)),
                "rows_any": body.count("wp-manga-chapter"),
                "has_chapter_a": body.count("chapter"),
                "err": r.stderr.strip()[:120]}
    finally:
        lk.release()


def main():
    os.makedirs(OUT, exist_ok=True)
    meta = [json.loads(l) for l in open(ROOT + "/_work/meta.jsonl")]
    jobs = [r["url"] for r in meta if re.search(r"/(manga|series|comic|manhwa|book|comics)/", r["url"])]
    print("probing", len(jobs))
    res = []
    with ThreadPoolExecutor(max_workers=3) as ex:
        for r in ex.map(probe, jobs):
            res.append(r)
            print("%-70s %3s %6d li=%-3d div=%-3d any=%d" % (
                r["url"][:70], r["status"], r["bytes"], r["rows_li"], r["rows_div"], r["rows_any"]), flush=True)
    with open(ROOT + "/_work/ajax.jsonl", "w") as f:
        for r in res:
            f.write(json.dumps(r) + "\n")


if __name__ == "__main__":
    main()
