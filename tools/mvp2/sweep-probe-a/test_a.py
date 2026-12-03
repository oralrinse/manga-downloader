#!/usr/bin/env python3
"""sweep-probe-a STEP 3: test ranked candidates with the pinned binary.

One chapter (1) per site. LIVE results get a second, fully independent run in a
separate directory; page names+count and whole-archive sha256 decide L8 (all
identical) vs L7 (diff recorded). Never copies run1 into run2.

Streams one JSON row per tested site to results.jsonl (append + resume).
"""

import argparse
import concurrent.futures
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import threading
import time
import zipfile

BIN = "/tmp/md-mvp2"
REPO = "/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader"
PROXY = "http://127.0.0.1:10808"
BASE = "/tmp/mvp2/sweep-probe-a"

BLOCK_RE = re.compile(
    r"(403 forbidden|received 40[13] response|40[13] response code|status(?: code)? 40[13]|"
    r"http 40[13]|429|too many requests|rate.?limit|"
    r"cloudflare|just a moment|cf-chl|captcha|attention required|"
    r"login required|sign in to|age verification|access denied|forbidden)", re.I)
TIMEOUT_RE = re.compile(r"(timeout|timed out|deadline exceeded|context deadline)", re.I)
NOCHAP_RE = re.compile(r"(no chapters found|no chapters in|returned no chapters|"
                       r"no chapters available|chapter list is empty)", re.I)
UNREC_RE = re.compile(r"(site not recognised|site not recognized|no adapter matched|"
                      r"unsupported url|not a supported)", re.I)


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def zip_pages(path):
    try:
        with zipfile.ZipFile(path) as z:
            names = [n for n in z.namelist()
                     if not n.endswith("/") and not n.startswith("__MACOSX")]
        return sorted(os.path.basename(n) for n in names)
    except Exception:
        return []


def fmt_bytes(n):
    for unit in ("B", "KB", "MB", "GB"):
        if n < 1024 or unit == "GB":
            return f"{n:.1f}{unit}" if unit != "B" else f"{n}B"
        n /= 1024.0
    return str(n)


def run_download(series_url, outdir, proxy, c_pages=10, sub_timeout=170):
    os.makedirs(outdir, exist_ok=True)
    cmd = [BIN, series_url, "1", "-f", "cbz", "-o", outdir, "-c", "5",
           "-C", str(c_pages), "-r", "1", "--timeout", "45s", "-x", proxy]
    t0 = time.time()
    try:
        proc = subprocess.run(cmd, capture_output=True, text=True,
                              timeout=sub_timeout, cwd="/tmp")
        out, err, code = proc.stdout or "", proc.stderr or "", proc.returncode
    except subprocess.TimeoutExpired as exc:
        out = (exc.stdout or b"").decode("utf-8", "replace") if isinstance(exc.stdout, bytes) else (exc.stdout or "")
        err = (exc.stderr or b"").decode("utf-8", "replace") if isinstance(exc.stderr, bytes) else (exc.stderr or "")
        code = -9
    dur = time.time() - t0
    cbzs = []
    for root, _dirs, files in os.walk(outdir):
        for f in files:
            if f.lower().endswith(".cbz"):
                cbzs.append(os.path.join(root, f))
    cbzs.sort()
    return {"exit_code": code, "stdout": out[-6000:], "stderr": err[-6000:],
            "duration_s": round(dur, 1), "cbz": cbzs}


def verify(cbz):
    cmd = ["/home/larva/.local/go/bin/go", "run", "./tools/verify-cbz", cbz]
    try:
        proc = subprocess.run(cmd, capture_output=True, text=True,
                              timeout=180, cwd=REPO)
        return proc.returncode, (proc.stdout or "")[-2000:], (proc.stderr or "")[-2000:]
    except subprocess.TimeoutExpired:
        return -9, "", "verify timeout"


def classify(rec_res, pages, verify_exit):
    text = (rec_res["stdout"] + "\n" + rec_res["stderr"])
    low = text.lower()
    if NOCHAP_RE.search(text):
        return "NO_CHAPTERS"
    if "short chapter" in low:
        return "SHORT_CHAPTER"
    if TIMEOUT_RE.search(text):
        return "TIMEOUT"
    if BLOCK_RE.search(text):
        return "BLOCKED"
    if UNREC_RE.search(text):
        return "UNRECOGNISED"
    return "CHAPTER_FAIL"


def test_one(cand, args, out_lock, out_fh):
    domain = cand["domain"]
    series_url = cand["series_url"]
    site_dir = os.path.join(BASE, domain.replace("/", "_").replace(":", "_"))
    run1 = os.path.join(site_dir, "run1")
    run2 = os.path.join(site_dir, "run2")
    for d in (run1, run2):
        if os.path.isdir(d):
            shutil.rmtree(d)
    row = {
        "domain": domain,
        "final_host": cand.get("final_host", ""),
        "home_status": cand.get("home_status", 0),
        "markers": cand.get("markers", []),
        "series_url": series_url,
        "probe_chapters": cand.get("probe_chapters", 0),
        "tier_rank": cand.get("rank", 0),
        "exit_code": None, "pages": 0, "bytes": 0, "cbz_sha256": "",
        "verify_exit": None, "l7": False, "l8": False, "status": "",
        "notes": "",
    }
    notes = []
    r1 = run_download(series_url, run1, args.proxy)
    row["exit_code"] = r1["exit_code"]
    cbz1 = r1["cbz"][0] if r1["cbz"] else ""
    pages1 = zip_pages(cbz1) if cbz1 else []
    if cbz1:
        row["bytes"] = os.path.getsize(cbz1)
        row["cbz_sha256"] = sha256_file(cbz1)
    row["pages"] = len(pages1)

    # A 429 is retried once for that host with a gentler page concurrency.
    if "429" in (r1["stdout"] + r1["stderr"]) or "too many requests" in (r1["stdout"] + r1["stderr"]).lower():
        notes.append("429: retried with -C 2")
        time.sleep(8)
        shutil.rmtree(run1, ignore_errors=True)
        r1 = run_download(series_url, run1, args.proxy, c_pages=2)
        row["exit_code"] = r1["exit_code"]
        cbz1 = r1["cbz"][0] if r1["cbz"] else ""
        pages1 = zip_pages(cbz1) if cbz1 else []
        row["bytes"] = os.path.getsize(cbz1) if cbz1 else 0
        row["cbz_sha256"] = sha256_file(cbz1) if cbz1 else ""
        row["pages"] = len(pages1)

    if r1["exit_code"] == 0 and cbz1:
        if len(pages1) < 3:
            # A real short chapter: verify-cbz exists to reject these, but the
            # archive still proves what the site served, so report the count.
            ver_exit, ver_out, ver_err = verify(cbz1)
            row["verify_exit"] = ver_exit
            row["status"] = "SHORT_CHAPTER"
            notes.append(f"only {len(pages1)} pages")
            row["notes"] = "; ".join(notes)
            return row
        ver_exit, ver_out, ver_err = verify(cbz1)
        row["verify_exit"] = ver_exit
        if ver_exit != 0:
            row["status"] = "CHAPTER_FAIL"
            notes.append("verify failed: " + (ver_err or ver_out)[-300:])
            row["notes"] = "; ".join(notes)
            return row
        # LIVE: independent second run
        r2 = run_download(series_url, run2, args.proxy)
        cbz2 = r2["cbz"][0] if r2["cbz"] else ""
        pages2 = zip_pages(cbz2) if cbz2 else []
        sha2 = sha256_file(cbz2) if cbz2 else ""
        same_pages = pages1 == pages2
        same_sha = bool(sha2) and sha2 == row["cbz_sha256"]
        row["run2_exit_code"] = r2["exit_code"]
        row["run2_pages"] = len(pages2)
        row["run2_bytes"] = os.path.getsize(cbz2) if cbz2 else 0
        row["run2_cbz_sha256"] = sha2
        if same_pages and same_sha:
            row["l8"] = True
            row["status"] = "LIVE"
            notes.append("L8: run2 identical (pages+sha256)")
        else:
            row["l7"] = True
            row["status"] = "LIVE"
            diff = []
            if not same_pages:
                diff.append(f"pages {len(pages1)} vs {len(pages2)}")
                only1 = sorted(set(pages1) - set(pages2))[:5]
                only2 = sorted(set(pages2) - set(pages1))[:5]
                if only1:
                    diff.append("only_run1=" + ",".join(only1))
                if only2:
                    diff.append("only_run2=" + ",".join(only2))
            if not same_sha:
                diff.append("sha " + row["cbz_sha256"][:12] + " vs " + (sha2[:12] or "none"))
            notes.append("L7: " + "; ".join(diff))
        row["notes"] = "; ".join(notes)
        return row

    row["status"] = classify(r1, len(pages1), row["verify_exit"])
    # A failed run can still leave a usable archive (e.g. one duplicate chapter
    # number failed while the other downloaded). Record that separately rather
    # than calling the site LIVE.
    if cbz1 and len(pages1) >= 3:
        ver_exit, ver_out, ver_err = verify(cbz1)
        row["verify_exit"] = ver_exit
        if ver_exit == 0:
            row["archive_ok"] = True
            notes.append("usable archive despite failed run")
    tail = re.sub(r"\s+", " ", (r1["stderr"] or r1["stdout"]).strip())[-400:]
    if tail:
        notes.append(tail)
    row["notes"] = "; ".join(notes)
    return row


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--candidates", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--proxy", default=PROXY)
    ap.add_argument("--workers", type=int, default=4)
    ap.add_argument("--limit", type=int, default=0)
    args = ap.parse_args()

    cands = []
    with open(args.candidates, encoding="utf-8") as fh:
        for line in fh:
            line = line.strip()
            if line:
                cands.append(json.loads(line))
    if args.limit:
        cands = cands[:args.limit]

    done = set()
    if os.path.exists(args.out):
        with open(args.out, encoding="utf-8") as fh:
            for line in fh:
                try:
                    done.add(json.loads(line)["domain"])
                except Exception:
                    pass
    todo = [c for c in cands if c["domain"] not in done]
    print(f"candidates={len(cands)} done={len(done)} todo={len(todo)} "
          f"workers={args.workers}", file=sys.stderr)

    lock = threading.Lock()
    fh = open(args.out, "a", encoding="utf-8")
    total = len(todo)
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as pool:
        futs = {pool.submit(test_one, c, args, lock, fh): c for c in todo}
        n = 0
        for fut in concurrent.futures.as_completed(futs):
            c = futs[fut]
            try:
                row = fut.result()
            except Exception as exc:  # noqa: BLE001
                row = {"domain": c["domain"], "status": "CHAPTER_FAIL",
                       "notes": f"runner exception: {exc!r}"[:400], "pages": 0,
                       "exit_code": None, "series_url": c.get("series_url", ""),
                       "markers": c.get("markers", []), "l7": False, "l8": False}
            with lock:
                fh.write(json.dumps(row, ensure_ascii=False) + "\n")
                fh.flush()
                n += 1
                print(f"  [{n}/{total}] {row['domain']} -> {row['status']} "
                      f"pages={row.get('pages')} l7={row.get('l7')} l8={row.get('l8')}",
                      file=sys.stderr)
    fh.close()


if __name__ == "__main__":
    main()
