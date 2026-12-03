#!/usr/bin/env python3
"""C1_FAMILY_PROFILE sweep driver (MVP-2, agent sweep-family).

For every queue row with state=QUEUED_ELIGIBLE and tier=C1_FAMILY_PROFILE:
  1. fetch the homepage through the proxy (https, then http), follow redirects,
     record the final host;
  2. extract a series URL with the same heuristics as tools/mvp/probe.py;
  3. run the pinned binary (/tmp/md-mvp2) for chapter 1 into
     /tmp/mvp2/sweep-family/<domain>/ ;
  4. verify the archive with tools/verify-cbz;
  5. for LIVE sites, run a fully independent second download and compare page
     names, page count and whole-archive sha256 (L8) or record the difference
     (L7);
  6. append one flushed JSON object per domain to
     docs/mvp2/agents/sweep-family/results.jsonl .

Never copies run1 into run2. Never bypasses a block: a site that answers with
403/429/Cloudflare/challenge is recorded as BLOCKED and skipped.

Usage:
  python3 sweep.py --start 0 --limit 10            # first batch of 10
  python3 sweep.py --only a.com,b.com              # ad-hoc
  python3 sweep.py --all                            # everything left
"""
from __future__ import annotations

import argparse
import csv
import fcntl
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
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.parse import urljoin, urlsplit, urlunsplit

import requests
import urllib3

urllib3.disable_warnings()

ROOT = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
QUEUE = ROOT / "docs" / "mvp2" / "queue.csv"
OUT = ROOT / "docs" / "mvp2" / "agents" / "sweep-family"
RESULTS = OUT / "results.jsonl"
WORK = Path("/tmp/mvp2/sweep-family")
MATRIX = ROOT / "docs" / "site-integration" / "inventory" / "site-test-matrix.csv"

BIN = "/tmp/md-mvp2"
GO = "/home/larva/.local/go/bin/go"
PROXY = "http://127.0.0.1:10808"
FORCE_SCHEME = "auto"  # "auto" | "http", see --scheme
UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
TZ = timezone(timedelta(hours=8))

# Same priority order as tools/mvp/probe.py SERIES_PATTERNS.
SERIES_KINDS = [
    ("manga", re.compile(r"^/manga/[^/?#]+/?$", re.I)),
    ("webtoon", re.compile(r"^/webtoon/[^/?#]+/?$", re.I)),
    ("manhwa", re.compile(r"^/manhwa/[^/?#]+/?$", re.I)),
    ("comic", re.compile(r"^/comics?/[^/?#]+/?$", re.I)),
    ("series", re.compile(r"^/series/[^/?#]+/?$", re.I)),
    ("book", re.compile(r"^/book/[^/?#]+/?$", re.I)),
    ("mangas", re.compile(r"^/mangas?/[^/?#]+/?$", re.I)),
]

BLOCK_MARKERS = [
    "just a moment", "cf-chl", "challenge-platform", "attention required",
    "checking your browser", "captcha", "ddos-guard", "cf_chl_opt",
    "enable javascript and cookies to continue", "access denied",
]

PLACEHOLDER_MARKERS = [
    "waybackmachinedownloader", "demo version only includes", "buy this domain",
    "this domain is for sale", "domain is parked", "sedo domain parking",
    "future home of something quite cool", "account has been suspended",
]

CHAPTER_HREF = re.compile(
    r"""href=["']([^"']*(?:chapter|/ch/|/ch-|/read/|episode|/ep-)[^"']*)["']""",
    re.I)

_write_lock = threading.Lock()


def now() -> str:
    return datetime.now(TZ).strftime("%Y-%m-%dT%H:%M:%S%z")


def tail(text: str, n: int = 200) -> str:
    """Last n characters of tool output with newlines collapsed - notes only."""
    flat = " / ".join(line.strip() for line in (text or "").splitlines() if line.strip())
    return flat[-n:]


def norm_host(h: str) -> str:
    h = (h or "").strip().lower().rstrip(".")
    if h.startswith("www."):
        h = h[4:]
    return h.split(":")[0]


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def zip_info(path: Path):
    with zipfile.ZipFile(path) as z:
        names = [n for n in z.namelist() if not n.endswith("/")]
        return names, len(names), path.stat().st_size


def fetch(url: str, timeout: float = 25.0):
    """Return (status, final_url, text, error). One request, redirects followed."""
    try:
        r = requests.get(url, headers={"User-Agent": UA,
                                       "Accept": "text/html,application/xhtml+xml",
                                       "Accept-Language": "en-US,en;q=0.9"},
                         proxies={"http": PROXY, "https": PROXY},
                         timeout=timeout, verify=False, allow_redirects=True)
        return r.status_code, r.url, r.text[:800_000], ""
    except Exception as exc:  # noqa: BLE001 - recorded as evidence
        return 0, url, "", f"{type(exc).__name__}: {exc}"[:200]


def looks_blocked(status: int, text: str) -> bool:
    low = (text or "").lower()
    return status in (403, 429, 451, 503) and any(m in low for m in BLOCK_MARKERS)


def series_links(html: str, base: str, home_host: str):
    """Return [(url, source)] in MVP priority order, same-host first."""
    hrefs = re.findall(r"""href=["']([^"']+)["']""", html, re.I)
    same, other = [], []
    for kind, pat in SERIES_KINDS:
        for h in hrefs:
            u = urljoin(base, h)
            p = urlsplit(u)
            if not p.scheme.startswith("http") or not p.netloc:
                continue
            if not pat.match(p.path):
                continue
            if norm_host(p.netloc) == home_host:
                same.append((u, f"homepage:/{kind}/"))
            else:
                other.append((u, f"homepage:/{kind}/ (cross-host {norm_host(p.netloc)})"))
        if same:
            return same
        if other:
            return other
    return []


def chapter_link_count(html: str) -> int:
    seen = set()
    for m in CHAPTER_HREF.finditer(html or ""):
        seen.add(m.group(1))
    return len(seen)


def run_download(series_url: str, outdir: Path, cpages: int = 10):
    shutil.rmtree(outdir, ignore_errors=True)
    outdir.mkdir(parents=True, exist_ok=True)
    cmd = [BIN, series_url, "1", "-f", "cbz", "-o", str(outdir),
           "-c", "5", "-C", str(cpages), "-r", "1", "--timeout", "45s", "-x", PROXY]
    t0 = time.time()
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=360)
        rc = p.returncode
        txt = (p.stdout or "") + (p.stderr or "")
    except subprocess.TimeoutExpired as exc:
        rc = 124
        txt = ((exc.stdout or b"").decode("utf-8", "replace") if isinstance(exc.stdout, bytes) else (exc.stdout or "")) + \
              ((exc.stderr or b"").decode("utf-8", "replace") if isinstance(exc.stderr, bytes) else (exc.stderr or ""))
    return rc, txt, round(time.time() - t0, 1)


def verify_cbz(path: Path):
    try:
        p = subprocess.run([GO, "run", "./tools/verify-cbz", str(path)],
                           cwd=str(ROOT), capture_output=True, text=True, timeout=300)
        return p.returncode, ((p.stdout or "") + (p.stderr or "")).strip()[:400]
    except subprocess.TimeoutExpired:
        return 124, "verify-cbz timeout"


def pick_cbz(d: Path):
    files = sorted(d.rglob("*.cbz"))
    return files[0] if files else None


def append_result(rec: dict) -> None:
    line = json.dumps(rec, ensure_ascii=False)
    with _write_lock:
        OUT.mkdir(parents=True, exist_ok=True)
        with RESULTS.open("a", encoding="utf-8") as f:
            fcntl.flock(f, fcntl.LOCK_EX)
            f.write(line + "\n")
            f.flush()
            os.fsync(f.fileno())
            fcntl.flock(f, fcntl.LOCK_UN)


def load_done() -> set[str]:
    done = set()
    if RESULTS.exists():
        for line in RESULTS.read_text(encoding="utf-8").splitlines():
            line = line.strip()
            if not line:
                continue
            try:
                done.add(json.loads(line)["domain"])
            except Exception:  # noqa: BLE001 - a torn last line must not stop the sweep
                continue
    return done


def load_queue():
    rows = []
    with QUEUE.open(encoding="utf-8", newline="") as f:
        for r in csv.DictReader(f):
            if r["state"] == "QUEUED_ELIGIBLE" and r["tier"] == "C1_FAMILY_PROFILE":
                rows.append(r)
    return rows


def load_matrix_live() -> set[str]:
    live = set()
    if not MATRIX.exists():
        return live
    with MATRIX.open(encoding="utf-8", newline="") as f:
        for r in csv.DictReader(f):
            if (r.get("status") or "").startswith("LIVE"):
                live.add(norm_host(r.get("domain", "")))
                live.add(norm_host(r.get("adapter", "")))  # not a host; harmless
    live.discard("")
    return live


def process(row: dict, candidates: set[str], matrix_live: set[str]) -> dict:
    dom = row["domain"].strip().lower()
    host = norm_host(row.get("primary_host") or dom)
    rec = {
        "domain": dom,
        "family_label": row.get("family", ""),
        "content_rating": row.get("content_rating", ""),
        "final_host": "",
        "home_status": 0,
        "home_url": "",
        "series_url": "",
        "series_source": "",
        "series_status": 0,
        "probe_chapters": 0,
        "exit_code": None,
        "pages": 0,
        "bytes": 0,
        "cbz_sha256": "",
        "verify_exit": None,
        "l7": False,
        "l8": False,
        "status": "",
        "notes": "",
        "run1": "",
        "run2": "",
        "run1_seconds": None,
        "run2_seconds": None,
        "alias_of": "",
        "ts": now(),
    }

    # ---- 1. homepage ------------------------------------------------------
    text, final, status = "", "", 0
    home_err = ""
    for scheme in (("http",) if FORCE_SCHEME == "http" else ("https", "http")):
        status, final, text, home_err = fetch(f"{scheme}://{dom}/")
        rec["home_status"] = status
        rec["home_url"] = final
        if status and status < 400 and text:
            break
        if status == 429:
            time.sleep(15)
            status, final, text, home_err = fetch(f"{scheme}://{dom}/")
            rec["home_status"] = status
            rec["home_url"] = final
            rec["notes"] = "home 429; retried once after 15s"
    # A bare 5xx is often transient (origin restart, CF 503 without a challenge
    # marker). Retry once, politely, before calling the host unreachable.
    if 500 <= status < 600 and not looks_blocked(status, text):
        time.sleep(8)
        s2, f2, t2, e2 = fetch(final or f"https://{dom}/")
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"home {status}; retried -> {s2}"
        status, final, text = s2, (f2 or final), (t2 or text)
        rec["home_status"] = status
        rec["home_url"] = final or rec["home_url"]

    if not final:
        final = f"https://{dom}/"
    fh = norm_host(urlsplit(final).netloc) or host
    rec["final_host"] = fh
    home_err = home_err if status == 0 else ""

    if status == 0:
        rec["status"] = "UNREACHABLE"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"home error: {home_err}"
        return rec
    if looks_blocked(status, text):
        rec["status"] = "BLOCKED"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"home HTTP {status}, challenge/block text"
        return rec
    if status >= 400:
        rec["status"] = "BLOCKED" if status in (403, 429) else "UNREACHABLE"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"home HTTP {status}"
        return rec

    # ---- alias folding ----------------------------------------------------
    if fh != host:
        if fh in candidates and fh != dom:
            rec["alias_of"] = fh
            rec["status"] = "ALIAS"
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                f"redirects to queued domain {fh}; folded, one row per source"
            return rec
        if fh in matrix_live:
            rec["alias_of"] = fh
            rec["status"] = "ALIAS"
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                f"redirects to {fh}, already LIVE_DOWNLOAD_VERIFIED in matrix; not a new source"
            return rec
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"host moved {host}->{fh}"

    # ---- 2. series link ---------------------------------------------------
    links = series_links(text, final, fh)
    if links and FORCE_SCHEME == "http":
        # For hosts whose certificate the pinned Go binary rejects, the whole
        # evidence run has to happen over plain http; rewrite the candidates so
        # the sanity fetch and the binary see the same URL.
        links = [(urlunsplit(("http",) + urlsplit(u)[1:]), s) for u, s in links]
    if not links:
        rec["status"] = "NO_SERIES_LINK"
        low = (text or "").lower()
        if any(m in low for m in BLOCK_MARKERS):
            rec["status"] = "BLOCKED"
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + "home served a challenge page"
        elif any(m in low for m in PLACEHOLDER_MARKERS):
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                "home is a parked/template placeholder page (no real content)"
        elif len(text) < 1200:
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                f"home 200 but tiny ({len(text)} bytes), no series link"
        else:
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                f"home 200 ({len(text)} bytes) but no /manga|/series|/comic|/webtoon link"
        return rec

    # ---- 3. series page sanity (first 3 candidate links, first 200 wins) ---
    surl, src = links[0], links[0][1]
    stext, sstatus, serr = "", 0, ""
    tried = []
    for cand_url, cand_src in links[:3]:
        sstatus, sfinal, stext, serr = fetch(cand_url)
        if 500 <= sstatus < 600 and not looks_blocked(sstatus, stext):
            time.sleep(4)
            sstatus, sfinal, stext, serr = fetch(cand_url)
        tried.append(f"{urlsplit(cand_url).path}->{sstatus}")
        if sstatus == 200 and stext and not looks_blocked(sstatus, stext):
            surl, src = cand_url, cand_src
            break
    rec["series_url"] = surl
    rec["series_source"] = src + (f" (candidate {len(tried)}/{len(links)})" if len(links) > 1 else "")
    rec["series_status"] = sstatus
    if len(tried) > 1:
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + "series candidates: " + ", ".join(tried)

    if sstatus == 0:
        rec["status"] = "UNREACHABLE"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"series error: {serr}"
        return rec
    if looks_blocked(sstatus, stext):
        rec["status"] = "BLOCKED"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"series HTTP {sstatus}, challenge/block text"
        return rec
    if sstatus != 200:
        rec["status"] = "CHAPTER_FAIL"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"series pages HTTP {sstatus}"
        return rec
    rec["probe_chapters"] = chapter_link_count(stext)

    # ---- 4. download run 1 ------------------------------------------------
    outdir = WORK / dom
    rc, txt, secs = run_download(surl, outdir)
    rec["run1"] = str(outdir)
    rec["exit_code"] = rc
    rec["run1_seconds"] = secs
    low = txt.lower()

    if "429" in low and rc != 0:
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + "run1 hit 429; retried once with -C 2 after 20s"
        time.sleep(20)
        rc, txt, secs = run_download(surl, outdir, cpages=2)
        rec["exit_code"] = rc
        rec["run1_seconds"] = secs
        low = txt.lower()

    cbz = pick_cbz(outdir)
    if cbz is not None:
        try:
            names, pages, size = zip_info(cbz)
            rec["pages"] = pages
            rec["bytes"] = size
            rec["cbz_sha256"] = sha256_file(cbz)
        except Exception as exc:  # noqa: BLE001
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"zip error: {exc}"
    else:
        names = []

    def blocked_text() -> bool:
        return any(m in low for m in BLOCK_MARKERS) or "403 forbidden" in low or "too many requests" in low

    if rc == 0 and cbz is not None:
        vrc, vtxt = verify_cbz(cbz)
        rec["verify_exit"] = vrc
        if vrc == 0:
            rec["status"] = "LIVE"
            rec["l7"] = True
        else:
            m = re.search(r"only (\d+) image entries", vtxt)
            if m:
                rec["status"] = "SHORT_CHAPTER"
                rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                    f"verify-cbz: only {m.group(1)} image entries (min 3); real page count {rec['pages']}"
            else:
                rec["status"] = "CHAPTER_FAIL"
                rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"verify-cbz failed: {vtxt[:200]}"
    elif "not recognised" in low or "not recognized" in low:
        rec["status"] = "UNRECOGNISED"
        tail = re.sub(r"\x1b\[[0-9;]*[A-Za-z]", "", txt).strip().splitlines()
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
            "binary: Site not recognised" + (f"; out={tail[-1][:120]}" if tail else "")
    elif "no chapters" in low or "chapter not found" in low or "could not find" in low:
        rec["status"] = "NO_CHAPTERS"
    elif rc == 124:
        rec["status"] = "TIMEOUT"
    elif blocked_text():
        rec["status"] = "BLOCKED"
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + "download output matched block/challenge text"
    elif cbz is not None and rec["pages"] >= 3:
        # exit != 0 but an archive exists: verify it. Chapter selection can match
        # more than one entry ("1 of 2 chapters failed") while chapter 1 is fine.
        vrc, vtxt = verify_cbz(cbz)
        rec["verify_exit"] = vrc
        tail = re.sub(r"\x1b\[[0-9;]*[A-Za-z]", "", txt).strip().splitlines()
        if vrc == 0:
            rec["status"] = "LIVE_PARTIAL"
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
                f"archive verified ({rec['pages']} pages) but exit {rc}: {' / '.join(tail[-2:])[:180]}"
        else:
            rec["status"] = "CHAPTER_FAIL"
            rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"exit {rc}, verify-cbz failed: {vtxt[:180]}"
    else:
        rec["status"] = "CHAPTER_FAIL"
        tail = re.sub(r"\x1b\[[0-9;]*[A-Za-z]", "", txt).strip().splitlines()
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
            f"exit {rc}: {' / '.join(tail[-2:])[:220]}"

    if rec["status"] != "LIVE":
        return rec

    # ---- 5. independent second run ---------------------------------------
    outdir2 = WORK / (dom + "-run2")
    rc2, txt2, secs2 = run_download(surl, outdir2)
    rec["run2"] = str(outdir2)
    rec["run2_seconds"] = secs2
    cbz2 = pick_cbz(outdir2)
    if cbz2 is None:
        rec["l7"] = True
        rec["l8"] = False
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"run2 exit {rc2}, no archive"
        return rec
    vrc2, vtxt2 = verify_cbz(cbz2)
    if vrc2 != 0:
        rec["l7"] = True
        rec["l8"] = False
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + f"run2 verify failed: {vtxt2[:160]}"
        return rec
    names2, pages2, size2 = zip_info(cbz2)
    sha2 = sha256_file(cbz2)
    if pages2 == rec["pages"] and names2 == names and sha2 == rec["cbz_sha256"]:
        rec["l8"] = True
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + \
            f"two independent runs identical: {pages2} pages, sha256 {sha2}"
    else:
        rec["l7"] = True
        rec["l8"] = False
        diff = []
        if pages2 != rec["pages"]:
            diff.append(f"pages {rec['pages']} vs {pages2}")
        if names2 != names:
            diff.append(f"names differ ({len(names)} vs {len(names2)})")
        if sha2 != rec["cbz_sha256"]:
            diff.append(f"sha256 {rec['cbz_sha256'][:12]} vs {sha2[:12]}")
        rec["notes"] = (rec["notes"] + " | " if rec["notes"] else "") + "L7: " + ", ".join(diff)
    return rec


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--start", type=int, default=0)
    ap.add_argument("--limit", type=int, default=10)
    ap.add_argument("--all", action="store_true")
    ap.add_argument("--only", default="")
    ap.add_argument("--workers", type=int, default=3)
    ap.add_argument("--scheme", choices=("auto", "http"), default="auto",
                    help="auto = https then http; http = force plain http "
                         "(for hosts whose certificate the pinned Go binary rejects)")
    ap.add_argument("--out", default="", help="override results file")
    args = ap.parse_args()
    global FORCE_SCHEME, RESULTS
    FORCE_SCHEME = args.scheme
    if args.out:
        RESULTS = Path(args.out)

    rows = load_queue()
    candidates = {norm_host(r["domain"]) for r in rows} | \
                 {norm_host(r.get("primary_host", "")) for r in rows}
    candidates.discard("")
    matrix_live = load_matrix_live()
    done = load_done()

    if args.only:
        wanted = [d.strip().lower() for d in args.only.split(",") if d.strip()]
        todo = [r for r in rows if r["domain"].strip().lower() in wanted]
    else:
        todo = rows[args.start:] if args.all else rows[args.start:args.start + args.limit]
    todo = [r for r in todo if r["domain"].strip().lower() not in done]
    print(f"queue={len(rows)} todo={len(todo)} done={len(done)} workers={args.workers}", file=sys.stderr)

    WORK.mkdir(parents=True, exist_ok=True)
    OUT.mkdir(parents=True, exist_ok=True)

    def work(row):
        try:
            rec = process(row, candidates, matrix_live)
        except Exception as exc:  # noqa: BLE001 - one bad site must not stop the batch
            dom = row["domain"]
            rec = {"domain": dom, "status": "CHAPTER_FAIL",
                   "notes": f"driver exception: {type(exc).__name__}: {exc}"[:300],
                   "ts": now(), "family_label": row.get("family", "")}
        append_result(rec)
        return rec

    counts = {}
    with ThreadPoolExecutor(max_workers=max(1, args.workers)) as pool:
        for i, rec in enumerate(pool.map(work, todo), 1):
            counts[rec["status"]] = counts.get(rec["status"], 0) + 1
            print(f"[{i}/{len(todo)}] {rec['domain']:28s} {rec['status']:14s} "
                  f"pages={rec.get('pages')} l8={rec.get('l8')}", file=sys.stderr)
    print("batch counts:", json.dumps(counts, sort_keys=True), file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
