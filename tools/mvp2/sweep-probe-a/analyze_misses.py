#!/usr/bin/env python3
"""Post-hoc miss analysis for sweep-probe-a.

For tested rows whose status is UNRECOGNISED / NO_CHAPTERS / CHAPTER_FAIL,
re-fetch the series page (and one chapter page when found) and record whether
chapter anchors / page images are actually present in the server HTML. A page
that ships chapters+images but is not recognised is a concrete parser gap, not
a JS-only site.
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

CHAP_ANCHOR = re.compile(
    r'<a[^>]+href="([^"]*?(?:/chapter[-_/]|/ch[-_]\d|/read[-_/]|/view[-_/]|\d{1,4}[^"/]*/?)[^"]*)"[^>]*>',
    re.I)
IMG_TAG = re.compile(r'<img[^>]+(?:data-src|src)="(https?://[^"]+\.(?:jpg|jpeg|png|webp|avif)[^"]*)"', re.I)
TS_READER = "ts_reader.run("
NEXT_IMG = re.compile(r'"image"\s*:\s*"(https?:[^"]+)"')


def fetch(url, proxy, timeout=20):
    req = urllib.request.Request(url, headers={
        "User-Agent": UA,
        "Accept": "text/html,application/xhtml+xml,*/*;q=0.8",
        "Accept-Language": "en-US,en;q=0.9",
    })
    opener = urllib.request.build_opener(
        urllib.request.ProxyHandler({"http": proxy, "https": proxy}))
    with opener.open(req, timeout=timeout) as resp:
        return resp.status, resp.geturl(), resp.read(500_000).decode("utf-8", "replace")


def analyse(row, proxy):
    url = row["series_url"]
    out = {"domain": row["domain"], "status": row["status"], "series_url": url,
           "fetch_status": 0, "final_url": "", "chap_anchors": 0, "chap_examples": [],
           "chap_container": "", "has_ts_reader": False, "chap_status": 0,
           "img_tags": 0, "next_images": 0, "error": ""}
    try:
        st, final, body = fetch(url, proxy)
    except urllib.error.HTTPError as exc:
        out["fetch_status"] = exc.code
        out["error"] = f"HTTP {exc.code}"
        return out
    except Exception as exc:  # noqa: BLE001
        out["error"] = f"{type(exc).__name__}: {exc}"[:200]
        return out
    out.update(fetch_status=st, final_url=final)
    out["has_ts_reader"] = TS_READER in body
    anchors = []
    for m in CHAP_ANCHOR.finditer(body):
        href = m.group(1)
        if href.startswith("#") or href.startswith("javascript"):
            continue
        anchors.append(href)
        if len(anchors) >= 40:
            break
    uniq = list(dict.fromkeys(anchors))
    out["chap_anchors"] = len(uniq)
    out["chap_examples"] = uniq[:3]
    if uniq:
        idx = body.find(uniq[0])
        pre = body[max(0, idx - 600):idx]
        cls = re.findall(r'class="([^"]{1,80})"', pre)
        out["chap_container"] = " > ".join(cls[-3:]) if cls else re.sub(r"\s+", " ", pre[-160:])
    # Chapter page: first anchor that looks like a chapter (not the series itself)
    chap = ""
    for u in uniq:
        au = urllib.parse.urljoin(final, u)
        if re.search(r"(chapter|/ch[-_]?\d|/read/|/view/)", au, re.I):
            chap = au
            break
    if chap:
        try:
            st2, _f2, body2 = fetch(chap, proxy)
            out["chap_status"] = st2
            out["img_tags"] = len(IMG_TAG.findall(body2))
            out["next_images"] = len(NEXT_IMG.findall(body2))
        except urllib.error.HTTPError as exc:
            out["chap_status"] = exc.code
        except Exception as exc:  # noqa: BLE001
            out["error"] = (out["error"] + f" chap:{type(exc).__name__}")[:200]
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--results", required=True)
    ap.add_argument("--candidates", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default="http://127.0.0.1:10808")
    ap.add_argument("--workers", type=int, default=8)
    args = ap.parse_args()

    cand = {}
    with open(args.candidates, encoding="utf-8") as fh:
        for line in fh:
            if line.strip():
                r = json.loads(line)
                cand[r["domain"]] = r
    rows = []
    with open(args.results, encoding="utf-8") as fh:
        for line in fh:
            if not line.strip():
                continue
            r = json.loads(line)
            if r.get("status") in ("UNRECOGNISED", "NO_CHAPTERS", "CHAPTER_FAIL"):
                rows.append(r)

    out_fh = open(args.out, "w", encoding="utf-8")
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futs = {pool.submit(analyse, r, args.proxy): r for r in rows}
        for fut in concurrent.futures.as_completed(futs):
            r = futs[fut]
            try:
                rec = fut.result()
            except Exception as exc:  # noqa: BLE001
                rec = {"domain": r["domain"], "error": repr(exc)[:200]}
            rec["markers"] = cand.get(r["domain"], {}).get("markers", r.get("markers", []))
            rec["tier"] = cand.get(r["domain"], {}).get("tier", "")
            out_fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
            out_fh.flush()
            print(f"{rec['domain']:30s} {r['status']:13s} anchors={rec.get('chap_anchors')} "
                  f"imgs={rec.get('img_tags')} nextimg={rec.get('next_images')} "
                  f"ts={rec.get('has_ts_reader')}", file=sys.stderr)
    out_fh.close()


if __name__ == "__main__":
    main()
