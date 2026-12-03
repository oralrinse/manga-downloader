#!/usr/bin/env python3
"""Sweep the remaining C2 rows: probe a homepage, test one chapter, prove L8.

This is the batch half of the MVP2 site work. It exists because the agent
sweeps died with the fleet: the queue still holds rows whose homepage was never
fetched, and re-running that by hand does not scale.

For every domain it writes exactly one row to ``results.jsonl`` (the schema
``tools/mvp2/ledger.py`` reads and ``tools/mvp2/promote_sweep.py`` promotes):

* ``probe``    – the homepage was fetched and a series link was found.
* ``test``     – the CLI was run on chapter 1 of that series.
* ``second``   – a second, independent CLI run, then a byte comparison (L8).

A site is never marked failed because the sweep was interrupted: rows are
flushed after every domain, and a domain without a row simply stays
UNPROCESSED in the ledger.

Usage:
    python3 tools/mvp2/sweep2.py --binary /tmp/md2 --out /tmp/c2a --limit 40
"""
import argparse
import concurrent.futures
import hashlib
import json
import os
import re
import subprocess
import sys
import time
import urllib.error
import urllib.request
import zipfile

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

SERIES_KINDS = "manga|webtoon|manhwa|comic|comics|series|doujin|truyen|seri|book|mangas"
# A series link is exactly "<kind>/<slug>" with nothing after it: chapter links
# ("/manga/x/chapter-1") sit one level deeper and are not series. The trailing
# slash is optional because several sites link "/comic/94789" and "/book/1070".
SERIES_RE = re.compile(
    r'href="(?:https?://[^"]+)?(/(' + SERIES_KINDS + r')/[^/"?#]+/?)["#?]'
)

MARKERS = {
    "wp_manga": ("wp-manga", "wp-manga-chapter"),
    "madara_theme": ("wp-theme-madara",),
    "mangastream": ("mangastream",),
    "mangathemesia": ("chapterlist",),
    "foolslide": ("foolslide",),
    "next": ("__NEXT_DATA__", "self.__next_f"),
    "cloudflare": ("cf-ray", "Just a moment", "Attention Required"),
}


def fetch(url, proxy, timeout):
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "text/html,*/*"})
    if proxy:
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({"http": proxy, "https": proxy}))
    else:
        opener = urllib.request.build_opener()
    with opener.open(req, timeout=timeout) as resp:
        body = resp.read(400_000)
        return resp.status, resp.geturl(), body.decode("utf-8", "replace")


def probe(domain, proxy, timeout):
    row = {"domain": domain, "final_host": domain, "home_status": 0, "markers": [], "series_url": ""}
    for scheme in ("https", "http"):
        try:
            status, final, html = fetch(f"{scheme}://{domain}/", proxy, timeout)
        except urllib.error.HTTPError as exc:
            row["home_status"] = exc.code
            continue
        except Exception as exc:  # noqa: BLE001 - every network failure is a probe result
            row["probe_error"] = str(exc)[:160]
            continue
        row["home_status"] = status
        host = re.sub(r"^https?://", "", final).split("/")[0]
        row["final_host"] = host
        row["title"] = (re.search(r"<title[^>]*>(.*?)</title>", html, re.S) or [None, ""])[1].strip()[:120]
        low = html.lower()
        row["markers"] = [name for name, needles in MARKERS.items() if any(n.lower() in low for n in needles)]
        hits = SERIES_RE.findall(html)
        if hits:
            rel, kind = hits[0]
            if not rel.endswith("/"):
                rel += "/"
            row["series_url"] = f"https://{host}{rel}"
            row["series_pattern"] = kind
            row["series_count"] = len(hits)
        return row
    return row


def run_cli(binary, url, out_dir, proxy, log_path, opts, chapter="1"):
    os.makedirs(out_dir, exist_ok=True)
    cmd = [binary, url, chapter, "-f", "cbz", "-o", out_dir, "-r", "1", "--timeout", "90s"]
    if proxy:
        cmd += ["-x", proxy]
    cmd += opts
    with open(log_path, "w", encoding="utf-8") as log:
        proc = subprocess.run(cmd, capture_output=True, text=True, timeout=900)
        log.write("== " + " ".join(cmd) + "\n")
        log.write(proc.stdout[-4000:])
        log.write(proc.stderr[-8000:])
    return proc.returncode, (proc.stdout + proc.stderr)


def pick_cbz(directory):
    found = []
    for root, _dirs, files in os.walk(directory):
        for name in files:
            if name.lower().endswith(".cbz"):
                found.append(os.path.join(root, name))
    found.sort(key=lambda p: os.path.getmtime(p))
    return found[-1] if found else ""


def sha256(path):
    digest = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def verify(binary_cbz, cbz):
    cmd = ["go", "run", "./tools/verify-cbz", cbz]
    proc = subprocess.run(cmd, cwd=REPO_ROOT, capture_output=True, text=True)
    return proc.returncode, (proc.stdout + proc.stderr).strip().splitlines()[-1] if (proc.stdout or proc.stderr) else ""


LISTED_RE = re.compile(r"lists (\d+) chapter\(s\), (\d+)\.\.(\d+)")


def first_listed_chapter(text):
    """Return the first chapter the site actually lists.

    A series whose archive starts later than chapter 1 (a licensed run that
    drops the opening volumes, a migrated site, a long weekly) answers
    'No chapters found for the specified ranges "1"' while being perfectly
    downloadable. Probing chapter 1 alone would record it as NO_CHAPTERS and
    blame the parser for a range mismatch, so the sweep retries at the first
    chapter the site reports.
    """
    match = LISTED_RE.search(text)
    if not match:
        return ""
    return match.group(2)


def classify(exit_code, text):
    low = text.lower()
    if "site not recognised" in low or "site not recognized" in low:
        return "UNRECOGNISED"
    if "no chapters found" in low or "no chapter could be downloaded" in low:
        return "NO_CHAPTERS"
    if "403" in low or "cloudflare" in low or "attention required" in low or "captcha" in low:
        return "BLOCKED"
    if "404" in low and "chapter" in low:
        return "CHAPTER_404"
    if exit_code != 0:
        return "CHAPTER_FAIL"
    return "LIVE"


def sweep_one(domain, args, out_root):
    row = probe(domain, args.proxy, args.probe_timeout)
    out_dir = os.path.join(out_root, domain)
    log_path = os.path.join(out_root, domain + ".log")
    if not row.get("series_url"):
        # A homepage that answers 403/429 or ships a challenge page is blocked,
        # not a site without series: saying "no series link" there would hide an
        # access wall behind a content judgement.
        if "cloudflare" in row["markers"] or row["home_status"] in (401, 403, 429, 451):
            row["status"] = "BLOCKED"
        elif row["home_status"] == 0:
            row["status"] = "UNREACHABLE"
        else:
            row["status"] = "NO_SERIES_LINK"
        row["pages"] = 0
        row["bytes"] = 0
        row["l7"] = False
        row["l8"] = False
        return row

    exit_code, text = run_cli(args.binary, row["series_url"], os.path.join(out_dir, "run1"), args.proxy, log_path, args.opts)
    retry_chapter = first_listed_chapter(text) if exit_code != 0 else ""
    if retry_chapter:
        # Retry at a chapter that exists before calling this a parser failure;
        # the evidence then describes the chapter actually fetched.
        exit_code, text = run_cli(
            args.binary, row["series_url"], os.path.join(out_dir, "run1"),
            args.proxy, log_path, args.opts, chapter=retry_chapter,
        )
        row["chapter_retry"] = "first listed chapter"
    row["chapter"] = retry_chapter or "1"
    row["exit_code"] = exit_code
    cbz1 = pick_cbz(os.path.join(out_dir, "run1"))
    if exit_code != 0 or not cbz1:
        row["status"] = classify(exit_code, text)
        row["pages"] = 0
        row["bytes"] = 0
        row["l7"] = False
        row["l8"] = False
        row["notes"] = " ".join(text.split())[-300:]
        return row

    sha1 = sha256(cbz1)
    size1 = os.path.getsize(cbz1)
    with zipfile.ZipFile(cbz1) as archive:
        pages1 = len([n for n in archive.namelist() if not n.endswith("/")])
    verify_exit, verify_tail = verify(args.binary, cbz1)
    row.update({"pages": pages1, "bytes": size1, "cbz_sha256": sha1, "verify_exit": verify_exit, "verify_tail": verify_tail})
    if verify_exit != 0:
        row["status"] = "VERIFY_FAIL"
        row["l7"] = False
        row["l8"] = False
        return row

    exit_code2, text2 = run_cli(args.binary, row["series_url"], os.path.join(out_dir, "run2"), args.proxy, log_path + ".run2", args.opts)
    cbz2 = pick_cbz(os.path.join(out_dir, "run2"))
    if exit_code2 == 0 and cbz2 and sha256(cbz2) == sha1:
        row["status"] = "LIVE"
        row["l7"] = True
        row["l8"] = True
        row["notes"] = f"L8: run2 identical (pages+sha256) {pages1} pages"
    elif exit_code2 == 0 and cbz2:
        row["status"] = "LIVE_PARTIAL"
        row["l7"] = True
        row["l8"] = False
        row["notes"] = f"run2 differs: {sha256(cbz2)[:16]} != {sha1[:16]}"
    else:
        row["status"] = "LIVE"
        row["l7"] = True
        row["l8"] = False
        row["notes"] = "run2 failed: " + " ".join(text2.split())[-200:]
    return row


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--binary", required=True)
    ap.add_argument("--queue", default=os.path.join(REPO_ROOT, "docs/mvp2/queue.csv"))
    ap.add_argument("--tier", default="C2_RULES")
    ap.add_argument("--out", required=True)
    ap.add_argument("--results", default=os.path.join(REPO_ROOT, "docs/mvp2/agents/lead-sweep/results.jsonl"))
    ap.add_argument("--proxy", default="http://127.0.0.1:10808")
    ap.add_argument("--workers", type=int, default=6)
    ap.add_argument("--limit", type=int, default=0)
    ap.add_argument("--probe-timeout", type=float, default=25.0)
    ap.add_argument("--opts", nargs="*", default=[])
    args = ap.parse_args()

    done = set()
    if os.path.exists(args.results):
        for line in open(args.results, encoding="utf-8"):
            line = line.strip()
            if line:
                done.add(json.loads(line)["domain"])
    for path in os.listdir(os.path.join(REPO_ROOT, "docs/mvp2/agents")):
        other = os.path.join(REPO_ROOT, "docs/mvp2/agents", path, "results.jsonl")
        if os.path.exists(other):
            for line in open(other, encoding="utf-8"):
                line = line.strip()
                if line:
                    try:
                        done.add(json.loads(line)["domain"])
                    except json.JSONDecodeError:
                        pass

    import csv
    todo = []
    for row in csv.DictReader(open(args.queue, encoding="utf-8")):
        if row["state"] != "QUEUED_ELIGIBLE" or (args.tier and row["tier"] != args.tier):
            continue
        if row["domain"] in done:
            continue
        todo.append(row["domain"])
    if args.limit:
        todo = todo[: args.limit]
    print(f"queue={len(todo)} already_done={len(done)}", file=sys.stderr, flush=True)

    os.makedirs(os.path.dirname(args.results), exist_ok=True)
    os.makedirs(args.out, exist_ok=True)
    with open(args.results, "a", encoding="utf-8") as sink:
        with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
            futures = {pool.submit(sweep_one, d, args, args.out): d for d in todo}
            for future in concurrent.futures.as_completed(futures):
                domain = futures[future]
                try:
                    row = future.result()
                except Exception as exc:  # noqa: BLE001 - a crashed site must not stop the batch
                    row = {"domain": domain, "status": "SWEEP_ERROR", "pages": 0, "bytes": 0, "l7": False, "l8": False,
                           "notes": f"{type(exc).__name__}: {exc}"[:300]}
                row["swept_at"] = time.strftime("%Y-%m-%dT%H:%M:%S%z")
                sink.write(json.dumps(row, ensure_ascii=False) + "\n")
                sink.flush()
                print(f"{domain}\t{row.get('status')}\t{row.get('pages')}p\t{row.get('bytes')}B", file=sys.stderr, flush=True)


if __name__ == "__main__":
    main()
