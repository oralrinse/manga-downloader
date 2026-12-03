#!/usr/bin/env python3
"""Test ranked sweep-probe-b candidates with the pinned CLI binary.

One chapter per site, chapter 1, into /tmp/mvp2/sweep-probe-b/<domain>/.
LIVE sites get an independent second run in a separate directory; page
names/count and whole-archive sha256 are compared (L8 = identical, L7 = not).

Read-only against public pages; never bypasses login/paywall/captcha/age gates.

Usage:
  python3 tools/mvp2/sweep-probe-b/test_b.py \
      --candidates docs/mvp2/agents/sweep-probe-b/candidates.csv \
      --out docs/mvp2/agents/sweep-probe-b/results.jsonl \
      --limit 90
"""

import argparse
import csv
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import zipfile

REPO = "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"
BIN = "/tmp/md-mvp2"
GO = "/home/larva/.local/go/bin/go"
BASE = "/tmp/mvp2/sweep-probe-b"
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
ANSI = re.compile(r"\x1b\[[0-9;?]*[a-zA-Z]")
VERIFY = [GO, "run", "./tools/verify-cbz"]

CHAP_LINK = re.compile(
    r"(chapter|chap[-_]?\d|ch[-_]?\d|/c/\d|/read/[^\"']*\d)", re.I)


def clean(text):
    text = ANSI.sub("", text).replace("\r", "\n")
    lines = [ln for ln in text.split("\n") if ln.strip()]
    # progress redraw lines all start with the same task; keep the tail
    return "\n".join(lines)[-4000:]


def fetch_series(url, proxy, timeout=12):
    req = urllib.request.Request(url, headers={
        "User-Agent": UA,
        "Accept": "text/html,application/xhtml+xml",
        "Accept-Language": "en-US,en;q=0.9,zh-CN;q=0.8",
    })
    handlers = [urllib.request.ProxyHandler(
        {"http": proxy, "https": proxy} if proxy else {})]
    opener = urllib.request.build_opener(*handlers)
    with opener.open(req, timeout=timeout) as resp:
        return resp.geturl(), resp.read(600_000).decode("utf-8", "replace")


def series_probe(url, proxy):
    rec = {"probe_chapters": 0, "series_page_error": "",
           "age_gate": False, "series_markers": []}
    try:
        final, body = fetch_series(url, proxy)
    except Exception as exc:  # noqa: BLE001 - recorded
        rec["series_page_error"] = f"{type(exc).__name__}: {exc}"[:200]
        return rec
    hrefs = re.findall(r'href="([^"]+)"', body)
    uniq = []
    for h in hrefs:
        if CHAP_LINK.search(h) and h not in uniq:
            uniq.append(h)
    rec["probe_chapters"] = len(uniq)
    low = body.lower()
    rec["age_gate"] = any(s in low for s in (
        "age verification", "are you 18", "adults only", "18+ only",
        "you must be 18", "age gate", "verify your age"))
    rec["series_markers"] = sorted({
        k for k, needles in {
            "wp_manga": ("wp-manga",), "madara": ("wp-theme-madara",),
            "mangastream": ("mangastream",), "mangathemesia": ("chapterlist",),
            "next": ("__NEXT_DATA__", "self.__next_f"), "nuxt": ("__NUXT__",),
            "cloudflare": ("cf-challenge", "Just a moment...", "_cf_chl_opt"),
        }.items() if any(n in body for n in needles)})
    return rec


def run_cli(url, outdir, proxy, pages_conc=10):
    os.makedirs(outdir, exist_ok=True)
    cmd = [BIN, url, "1", "-f", "cbz", "-o", outdir,
           "-c", "5", "-C", str(pages_conc), "-r", "1",
           "--timeout", "45s", "-x", proxy]
    t0 = time.time()
    timed_out = False
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=100,
                           encoding="utf-8", errors="replace")
        code, out = p.returncode, clean((p.stdout or "") + "\n" + (p.stderr or ""))
    except subprocess.TimeoutExpired as exc:
        timed_out = True
        code = -1
        out = clean((exc.stdout or "") if isinstance(exc.stdout, str)
                    else (exc.stdout or b"").decode("utf-8", "replace"))
    return {"exit": code, "out": out, "secs": round(time.time() - t0, 1),
            "outdir": outdir, "timed_out": timed_out}


def archives(outdir):
    found = []
    for root, _dirs, files in os.walk(outdir):
        for name in files:
            if name.lower().endswith(".cbz"):
                found.append(os.path.join(root, name))
    return sorted(found)


def cbz_info(path):
    pages, names = 0, []
    with zipfile.ZipFile(path) as zf:
        for info in zf.infolist():
            if info.is_dir():
                continue
            names.append(info.filename)
            if re.search(r"\.(jpe?g|png|gif|webp|avif)$", info.filename, re.I):
                pages += 1
    return {"pages": pages, "page_names": sorted(names),
            "bytes": os.path.getsize(path),
            "sha256": hashlib.sha256(open(path, "rb").read()).hexdigest()}


def verify_cbz(path):
    try:
        p = subprocess.run(VERIFY + [path], cwd=REPO, capture_output=True,
                           text=True, timeout=180, encoding="utf-8",
                           errors="replace")
        return p.returncode, clean((p.stdout or "") + (p.stderr or ""))[-800:]
    except subprocess.TimeoutExpired:
        return -1, "verify timeout"


def classify(run, arts, cinfo, series, verify_exit):
    out = run["out"].lower()
    if run["timed_out"] or "context deadline exceeded" in out:
        return "TIMEOUT"
    if series["age_gate"]:
        return "BLOCKED"
    if any(s in out for s in ("not recognised", "not recognized", "no adapter",
                              "unsupported", "could not identify",
                              "site not supported")):
        return "UNRECOGNISED"
    if any(s in out for s in ("cloudflare", "just a moment", "captcha",
                              "challenge-platform", "cf-chl", "access denied",
                              "403 forbidden", "too many requests", "http 429")):
        return "BLOCKED"
    if any(s in out for s in ("no chapters", "no chapter", "chapter not found",
                              "couldn't find", "could not find chapter",
                              "no downloadable chapters")):
        return "NO_CHAPTERS"
    if cinfo:
        if cinfo["pages"] < 3:
            return "SHORT_CHAPTER"
        if verify_exit == 0:
            return "LIVE"
        return "CHAPTER_FAIL"
    if run["exit"] == 0 and not arts:
        return "NO_CHAPTERS"
    return "CHAPTER_FAIL"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--candidates", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--limit", type=int, default=90)
    ap.add_argument("--proxy", default="http://127.0.0.1:10808")
    args = ap.parse_args()

    rows = list(csv.DictReader(open(args.candidates, encoding="utf-8")))
    rows = [r for r in rows if r["reason"][0] in "ABCDE" and r["series_url"]]
    rows.sort(key=lambda r: int(r["rank"]))
    seen_urls, cand = set(), []
    for r in rows:
        if r["series_url"] in seen_urls:
            continue
        seen_urls.add(r["series_url"])
        cand.append(r)
    cand = cand[:args.limit]

    done = set()
    if os.path.exists(args.out):
        for line in open(args.out, encoding="utf-8"):
            try:
                done.add(json.loads(line)["domain"])
            except Exception:
                pass
    print(f"candidates={len(cand)} already_done={len(done)}", file=sys.stderr)

    with open(args.out, "a", encoding="utf-8") as out:
        for i, r in enumerate(cand, 1):
            domain = r["domain"]
            if domain in done:
                continue
            url = r["series_url"]
            d = os.path.join(BASE, domain)
            if os.path.isdir(d):
                shutil.rmtree(d)
            series = series_probe(url, args.proxy)
            run1 = run_cli(url, os.path.join(d, "run1"), args.proxy)
            note_extra = ""
            if "429" in run1["out"] or "too many requests" in run1["out"].lower():
                run1 = run_cli(url, os.path.join(d, "run1_c2"),
                               args.proxy, pages_conc=2)
                note_extra = "429 backoff -C 2; "
            arts = archives(run1["outdir"])
            cinfo = cbz_info(arts[0]) if arts else None
            verify_exit, verify_out = (verify_cbz(arts[0]) if arts else (-1, ""))
            status = classify(run1, arts, cinfo, series, verify_exit)

            row = {
                "domain": domain,
                "final_host": r["final_host"],
                "home_status": int(r["home_status"]),
                "markers": r["markers"].split("|") if r["markers"] else [],
                "series_url": url,
                "probe_chapters": series["probe_chapters"],
                "exit_code": run1["exit"],
                "pages": cinfo["pages"] if cinfo else 0,
                "bytes": cinfo["bytes"] if cinfo else 0,
                "cbz_sha256": cinfo["sha256"] if cinfo else "",
                "verify_exit": verify_exit,
                "l7": False, "l8": False,
                "status": status,
                "notes": (note_extra + (series["series_page_error"] and
                          f"series_page={series['series_page_error']}; ") +
                          ("" if status == "LIVE" else run1["out"][-500:])),
                "rank": int(r["rank"]),
                "rank_reason": r["reason"],
                "series_markers": series["series_markers"],
                "age_gate": series["age_gate"],
                "duration_s": run1["secs"],
            }

            if status == "LIVE":
                run2 = run_cli(url, os.path.join(d, "run2"), args.proxy)
                arts2 = archives(run2["outdir"])
                c2 = cbz_info(arts2[0]) if arts2 else None
                if c2:
                    same_names = (c2["page_names"] == cinfo["page_names"])
                    same_sha = (c2["sha256"] == cinfo["sha256"])
                    row["l8"] = bool(same_names and same_sha)
                    row["l7"] = not row["l8"]
                    row["run2_pages"] = c2["pages"]
                    row["run2_sha256"] = c2["sha256"]
                    row["run2_exit"] = run2["exit"]
                    if not row["l8"]:
                        diff = []
                        if not same_names:
                            diff.append(f"page names differ ({cinfo['pages']} vs {c2['pages']})")
                        if not same_sha:
                            diff.append("sha256 differs")
                        row["notes"] = (row["notes"] + " | L7: " + "; ".join(diff)).strip(" |")
                    else:
                        row["notes"] = (row["notes"] + " | L8 identical rerun").strip(" |")
                else:
                    row["l7"] = True
                    row["run2_exit"] = run2["exit"]
                    row["notes"] = (row["notes"] +
                                    f" | L7: run2 produced no cbz (exit {run2['exit']})").strip(" |")

            out.write(json.dumps(row, ensure_ascii=False) + "\n")
            out.flush()
            print(f"{i:3}/{len(cand)} {domain:32} {status:13} pages={row['pages']:4} "
                  f"exit={row['exit_code']} {run1['secs']}s", file=sys.stderr)

    print("done", file=sys.stderr)


if __name__ == "__main__":
    main()
