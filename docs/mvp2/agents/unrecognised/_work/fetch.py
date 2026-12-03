#!/usr/bin/env python3
"""Fetch each UNRECOGNISED series page once (3 workers, per-host delay)."""
import json, os, subprocess, sys, threading, time
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = ROOT + "/_work/html"
META = ROOT + "/_work/meta.jsonl"
PROXY = "http://127.0.0.1:10808"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
DELAY = 2.5

host_lock = {}
host_last = {}
lock_guard = threading.Lock()


def host_delay(host):
    with lock_guard:
        lk = host_lock.setdefault(host, threading.Lock())
        last = host_last.get(host, 0.0)
    lk.acquire()
    wait = DELAY - (time.time() - last)
    if wait > 0:
        time.sleep(wait)
    host_last[host] = time.time()
    return lk


def fetch(domain, url, tag=""):
    os.makedirs(OUT, exist_ok=True)
    name = domain.replace("/", "_") + tag
    body_path = os.path.join(OUT, name + ".html")
    host = url.split("/")[2]
    lk = host_delay(host)
    try:
        cmd = ["curl", "-sS", "-L", "--compressed", "--max-time", "45",
               "--max-redirs", "6", "-A", UA,
               "-H", "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
               "-H", "Accept-Language: en-US,en;q=0.9",
               "-x", PROXY,
               "-o", body_path,
               "-w", "%{http_code}\t%{url_effective}\t%{content_type}\t%{size_download}",
               url]
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=60)
        out = p.stdout.strip().split("\t")
        rec = {"domain": domain, "url": url, "tag": tag,
               "status": int(out[0]) if out and out[0].isdigit() else 0,
               "final_url": out[1] if len(out) > 1 else "",
               "content_type": out[2] if len(out) > 2 else "",
               "bytes": int(out[3]) if len(out) > 3 and out[3].isdigit() else 0,
               "curl_exit": p.returncode, "stderr": p.stderr.strip()[:300]}
    except Exception as e:
        rec = {"domain": domain, "url": url, "tag": tag, "status": 0,
               "final_url": "", "content_type": "", "bytes": 0,
               "curl_exit": -1, "stderr": str(e)[:300]}
    finally:
        lk.release()
    return rec


def main():
    targets = [json.loads(l) for l in open(ROOT + "/_work/targets.jsonl")]
    jobs = []
    for t in targets:
        u = t.get("series_url", "")
        if not u or "href=" in u or '"' in u:
            continue
        jobs.append((t["domain"], u))
    print("fetching", len(jobs), "valid series urls")
    results = []
    with ThreadPoolExecutor(max_workers=3) as ex:
        futs = [ex.submit(fetch, d, u) for d, u in jobs]
        for i, f in enumerate(futs):
            r = f.result()
            results.append(r)
            print("%-3d %-32s %s %s %s" % (i + 1, r["domain"], r["status"],
                                           r["bytes"], r["final_url"][:70]), flush=True)
    with open(META, "w") as f:
        for r in results:
            f.write(json.dumps(r, ensure_ascii=False) + "\n")
    print("done ->", META)


if __name__ == "__main__":
    main()
