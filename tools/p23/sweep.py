#!/usr/bin/env python3
"""P23 sweep driver: one candidate domain -> real download -> verified CBZ -> ledger.

This is orchestration around the real CLI, not a parallel toolchain: it uses
``manga-downloader`` (built from a clean clone of HEAD) for the download and
``tools/verify-cbz`` for the independent archive check.

Per domain it does:
  1. preflight  GET https://<domain>/ (follow redirects, proxy honoured)
  2. discovery  take the first plausible series link off the home page
  3. download   <binary> <series_url> <chapter> -o <dir> -f cbz
  4. verify     verify-cbz <produced.cbz>
  5. ledger     append one JSON record per outcome (never rewritten)

Usage:
  sweep.py --domains a.com,b.com   [--ledger L] [--outdir D] [--round R]
           [--family madara] [--binary B] [--proxy P] [--workers 1]
           [--max-seconds 480] [--dry-run]

Exit status is 0 when the driver itself ran; per-site outcomes live in the ledger.
"""
from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import zipfile
from datetime import datetime, timezone, timedelta
from pathlib import Path

UA = ("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 "
      "(KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")

TZ = timezone(timedelta(hours=8))

# The CLI paints a live progress line with cursor-up escapes; left in place they
# make every recorded tail start with "\x1b[1A\x1b[J" and defeat text matching.
ansi_re = re.compile(r"\x1b\[[0-9;]*[A-Za-z]")

# Series-link shapes seen across the declarative families. Ordered by how
# specific they are, so a site exposing /manga/<slug>/ never loses to a loose
# /comic/ match from a sidebar.
# (path prefix, slug regex). The prefix is kept verbatim so a chapter link such
# as /manga/foo/chapter-12/ still yields the series /manga/foo/.
SERIES_PATTERNS = [
    ("/manga/", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
    ("/series/", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
    ("/comic/", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
    ("/comics/", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
    ("/manhua/", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
    ("/manhwa/", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
    ("/mangas/", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
    ("/manga-", r"[A-Za-z0-9][A-Za-z0-9._-]{1,80}"),
]

# Paths that look like series links but never are.
NOT_SERIES = {
    "manga", "mangas", "series", "comic", "comics", "manhua", "manhwa",
    "page", "genre", "genres", "tag", "tags", "author", "artist", "list",
    "all", "latest", "popular", "trending", "new", "search", "filter",
    "bookmark", "bookmarks", "login", "register", "profile", "user", "wp-admin",
    "feed", "sitemap", "rss", "ajax", "api", "static", "assets", "uploads",
}


def now_iso() -> str:
    return datetime.now(TZ).strftime("%Y-%m-%dT%H:%M:%S%z")


def fetch(url: str, proxy: str | None, timeout: int = 25) -> tuple[int, str, str]:
    """Return (status, final_url, body_text). status 0 means transport failure.

    Shells out to curl on purpose: several of these sites still negotiate TLS in
    a way this box's Go/openssl clients reject with
    ``[SSL: UNEXPECTED_EOF_WHILE_READING]``, while curl's schannel/openssl path
    completes the handshake. The preflight only has to keep discovery honest; the
    download itself always runs through the real binary.
    """
    with tempfile.NamedTemporaryFile(delete=False) as tmp:
        body_path = tmp.name
    cmd = ["curl", "-sS", "-L", "-m", str(timeout), "-A", UA, "--compressed",
           "-o", body_path, "-w", "%{http_code} %{url_effective}", url]
    if proxy:
        cmd += ["-x", proxy]
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout + 10)
        meta = (p.stdout or "").strip().split()
        code = int(meta[0]) if meta and meta[0].isdigit() else 0
        final = meta[1] if len(meta) > 1 else url
        body = Path(body_path).read_text(encoding="utf-8", errors="replace")[:3_000_000]
        return code, final, body
    except Exception:  # noqa: BLE001 - transport failures are an outcome, not a crash
        return 0, url, ""
    finally:
        Path(body_path).unlink(missing_ok=True)


def discover_series(html: str, base: str) -> str | None:
    hrefs = re.findall(r'''href=["']([^"'#]{2,300})["']''', html)
    origin = re.match(r"^https?://[^/]+", base).group(0)
    for prefix, slug_rx in SERIES_PATTERNS:
        rx = re.compile(re.escape(prefix) + "(" + slug_rx + ")")
        for h in hrefs:
            path = re.sub(r"^https?://[^/]+", "", h.strip())
            if not path.startswith(prefix):
                continue
            m = rx.search(path)
            if not m:
                continue
            slug = m.group(1).lower()
            if slug in NOT_SERIES or slug.isdigit():
                continue
            # Some sites enumerate pagination as /manga/<slug>/page/2/ — that is
            # the series, not a different route.
            return origin + prefix + m.group(1) + "/"
    return None


def fmt_num(v) -> str:
    """Render a chapter number the CLI accepts: 12.0 -> '12', 12.5 -> '12.5'."""
    try:
        f = float(v)
    except (TypeError, ValueError):
        return str(v)
    return str(int(f)) if f.is_integer() else str(f)


def probe_series(series: str, args) -> dict:
    """Ask site-probe which adapter claims the series and what chapters exist."""
    cmd = [args.probe, "-url", series, "-timeout", "90s"]
    if args.proxy:
        cmd += ["-proxy", args.proxy]
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=180)
    except (subprocess.TimeoutExpired, OSError):
        return {"failed_step": "probe"}
    for line in (p.stdout or "").splitlines():
        line = line.strip()
        if line.startswith("{") and '"url"' in line:
            try:
                return json.loads(line)
            except json.JSONDecodeError:
                continue
    return {"failed_step": "probe", "error": (p.stderr or p.stdout or "").strip()[-200:]}


def verify(cbz: Path, verifier: str) -> tuple[int, str]:
    p = subprocess.run([verifier, str(cbz)], capture_output=True, text=True)
    return p.returncode, (p.stdout or "") + (p.stderr or "")


def run_one(domain: str, args, ledger: Path, series_override: str = "", chapter_override: str = "") -> dict:
    outdir = Path(args.outdir) / domain
    rec = {
        "kind": "download",
        "site": domain,
        "host": domain,
        "round": args.round,
        "family": args.family,
        "timestamp": now_iso(),
        "git_head": args.git_head,
        "binary_sha256": args.binary_sha256,
        "network": "proxy" if args.proxy else "direct",
    }
    if args.proxy:
        rec["proxy"] = args.proxy
        rec["proxy_source"] = "--proxy-url"

    if series_override:
        series = series_override
        rec["series_url"] = series
        rec["series_source"] = "preflight"
    else:
        status, final_url, html = fetch(f"https://{domain}/", args.proxy)
        rec["preflight_status"] = status
        rec["final_url"] = final_url
        if status != 200:
            rec["status"] = "UNREACHABLE"
            rec["notes"] = f"home page HTTP {status}"
            return rec

        series = discover_series(html, final_url)
        if not series:
            rec["status"] = "NO_SERIES_LINK"
            rec["notes"] = "no series-shaped link on the home page"
            return rec
        rec["series_url"] = series
        rec["series_source"] = "home-page"

    # Chapter numbering is not universal: TCB sites often start above 1, some
    # scanlators publish only the latest chapter. Ask the probe for the first
    # real number instead of guessing chapter 1 and blaming the adapter.
    info = probe_series(series, args)
    rec["adapter"] = info.get("adapter", "")
    rec["probe_chapters"] = info.get("chapters", 0)
    if info.get("failed_step"):
        rec["probe_failed_step"] = info["failed_step"]
        rec["probe_error"] = (info.get("error") or "")[:300]
    # An explicit per-job chapter wins over the probe: the probe reports the
    # first listed chapter, which is not always the one the caller wants to
    # compare against another mirror.
    chapter = str(chapter_override or args.chapter)
    if not chapter_override and info.get("first_num") is not None:
        chapter = fmt_num(info["first_num"])
    retry_chapter = ""
    if info.get("last_num") is not None:
        last = fmt_num(info["last_num"])
        if last != chapter:
            retry_chapter = last

    attempts = [chapter] + ([retry_chapter] if retry_chapter else [])
    for attempt_no, chap in enumerate(attempts, start=1):
        result = download_once(series, chap, outdir, args, rec)
        if result["status"] == "LIVE" or attempt_no == len(attempts):
            return result
        # A failed first number is often a numbering mismatch, not a broken
        # adapter: retry once with the newest number the probe reported.
        rec["retried_from"] = chap
        shutil.rmtree(outdir, ignore_errors=True)
        outdir.mkdir(parents=True, exist_ok=True)
    return rec


def download_once(series: str, chapter: str, outdir: Path, args, rec: dict) -> dict:
    cmd = [args.binary, series, chapter, "-o", str(outdir), "-f", "cbz",
           "-r", "1", "-c", "2", "-C", "6", "--timeout", f"{args.max_seconds}s"]
    if args.proxy:
        cmd += ["-x", args.proxy]
    started = time.time()
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=args.max_seconds + 90)
        rc, out, err = p.returncode, p.stdout, p.stderr
    except subprocess.TimeoutExpired:
        rc, out, err = 124, "", "driver timeout"
    rec["elapsed_s"] = round(time.time() - started, 1)
    rec["exit_code"] = rc
    rec["chapter"] = chapter
    clean = ansi_re.sub("", out + err).strip()
    tail = clean.splitlines()[-6:]
    rec["cli_tail"] = tail

    cbzs = sorted(outdir.glob("*.cbz"), key=lambda f: f.stat().st_mtime, reverse=True)
    if not cbzs:
        rec["status"] = "FAILED"
        # "no cbz produced" alone is useless when triaging: keep the first line
        # the downloader printed that actually states the failure.
        reason = ""
        for line in clean.splitlines():
            text = line.strip()
            if text.lower().startswith(("error", "no chapter", "panic", "could not")):
                reason = text
                break
        rec["notes"] = reason or (tail[-1].strip() if tail else "no cbz produced")
        return rec
    cbz = cbzs[0]
    vrc, vout = verify(cbz, args.verifier)
    rec.update({
        "cbz": cbz.name,
        "cbz_bytes": cbz.stat().st_size,
        "verify_exit": vrc,
        "verify_tail": vout.strip().splitlines()[-3:] if vout.strip() else [],
    })
    rec["cbz_sha256"] = sha256(cbz)
    pages = page_count(cbz)
    if pages:
        rec["pages_downloaded"] = pages
        rec["images_ok"] = pages
    rec["status"] = "LIVE" if (vrc == 0 and rc == 0 and pages > 0) else (
        "VERIFY_FAILED" if rc == 0 else "FAILED")
    if rc == 0 and pages == 0:
        rec["notes"] = "cbz verified but carries no image page"
    return rec


def page_count(cbz: Path) -> int:
    """Number of image pages inside the archive: the honest page count for L7."""
    n = 0
    try:
        with zipfile.ZipFile(cbz) as z:
            for name in z.namelist():
                if name.lower().endswith((".jpg", ".jpeg", ".png", ".webp", ".gif", ".avif")):
                    n += 1
    except zipfile.BadZipFile:
        return 0
    return n


def sha256(path: Path) -> str:
    import hashlib
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--domains", default="", help="comma-separated domains")
    ap.add_argument("--domains-file", default="")
    ap.add_argument("--ledger", required=True)
    ap.add_argument("--outdir", required=True)
    ap.add_argument("--round", required=True)
    ap.add_argument("--family", default="")
    ap.add_argument("--chapter", default="1")
    ap.add_argument("--binary", default="/tmp/p20-scripts/bin/7149d71/manga-downloader")
    ap.add_argument("--verifier", default="/tmp/p20-scripts/bin/7149d71/verify-cbz")
    ap.add_argument("--probe", default="/tmp/p20-scripts/bin/7149d71/site-probe")
    ap.add_argument("--proxy", default="")
    ap.add_argument("--max-seconds", type=int, default=480)
    ap.add_argument("--git-head", default="")
    ap.add_argument("--binary-sha256", default="")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--jobs-file", default="",
                    help='JSON list of {"site":..., "series_url":..., "chapter":...}; skips home-page discovery')
    args = ap.parse_args()

    jobs: list[tuple[str, str, str]] = []
    if args.jobs_file:
        for j in json.loads(Path(args.jobs_file).read_text(encoding="utf-8")):
            jobs.append((j["site"], j.get("series_url", ""), str(j.get("chapter", ""))))
    domains = [d.strip() for d in args.domains.split(",") if d.strip()]
    if args.domains_file:
        domains += [l.strip() for l in Path(args.domains_file).read_text(encoding="utf-8").splitlines()
                    if l.strip() and not l.startswith("#")]
    jobs += [(d, "", "") for d in domains]
    if not jobs:
        print("no domains given", file=sys.stderr)
        return 2

    if not args.git_head:
        args.git_head = subprocess.run(["git", "-C", str(Path(args.binary).parents[0]), "rev-parse", "HEAD"],
                                       capture_output=True, text=True).stdout.strip()
    if not args.binary_sha256:
        args.binary_sha256 = sha256(Path(args.binary))

    ledger = Path(args.ledger)
    ledger.parent.mkdir(parents=True, exist_ok=True)
    Path(args.outdir).mkdir(parents=True, exist_ok=True)

    for d, series, chapter in jobs:
        if args.dry_run:
            print(f"[dry-run] {d} {series}")
            continue
        rec = run_one(d, args, ledger, series, chapter)
        with ledger.open("a", encoding="utf-8") as f:
            f.write(json.dumps(rec, ensure_ascii=False) + "\n")
        print(f"{rec['status']:14s} {d:34s} {rec.get('notes','')}", flush=True)
    return 0


if __name__ == "__main__":
    sys.exit(main())
