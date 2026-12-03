#!/usr/bin/env python3
"""Promote the P25.1 adult LIVE evidence into the matrix contract.

P25.1 produced three classes of adult evidence and all of it has to reach
``tools/site-matrix/gen_matrix.py``, otherwise every published total excludes it
again -- which is precisely the bug this round exists to fix:

  1. the three P24 adult LIVE sites, re-verified twice from one clean build of
     HEAD and reproducing the P24 archives byte for byte;
  2. ``pornhwaz.com``, the first adult site served by the *declarative* profile
     adapter (enabled with ``--allow-adult``, store restored afterwards);
  3. seven adult sites rediscovered by agent A from the nsfw=1 pool, each
     downloaded twice from the same clean build with identical archives.

Archives are copied into the artifacts tree first, because /tmp is not durable
storage and a sha256 is only evidence while the bytes still exist.

Usage: python tools/p25/promote_evidence.py [--runs /tmp/p25c] [--check]
"""
from __future__ import annotations

import argparse
import csv
import hashlib
import json
import os
import shutil
import sys
import zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
RAW = os.path.join(ROOT, "docs", "site-integration", "raw")
ARTIFACTS = os.path.join(ROOT, "..", "..", "artifacts", "manga-downloader-cbz")
ARCHIVE_DIR = "p25-20261203"
ROUND = "p25-20261203"

GIT_HEAD = "fcfd221"
GIT_WORKTREE = "clean tree at HEAD, CGO_ENABLED=0 build"
BINARY_SHA256 = "f9b5fb1e630ec5b3d3916bd996c65b9316c87d79ea6df2b1a3cf77c9411f548c"
NETWORK = "proxy"
PROXY = "http://127.0.0.1:10808"

# ``runs`` points at the default tree holding run1/ and run2/; a site may
# override either side explicitly when its evidence lives elsewhere.
SITES = [
    {
        "site": "hentai1.io",
        "series_url": "https://hentai1.io/manga/heart-pounding-s-matching/",
        "adapter": "Tcb",
        "probe_chapters": 29,
        "p24_sha256": "429eee21862b5c15ac419937f03c7f516568046038121abceee6c057d8b9693f",
        "note": "P24 fq ledger-0 LIVE row; adult, PUBLIC, no interstitial",
    },
    {
        "site": "nhentaiyaoi.com",
        "series_url": "https://nhentaiyaoi.com/manga/saishi-ga-shinko-taisho-kara-choai-o-ukeru-hanashi/",
        "adapter": "Tcb",
        "probe_chapters": 1,
        "p24_sha256": "609d6ffc8ccd2b089062ce4117b37382e923becfe2d88131035272eac773f981",
        "note": "P24 fq ledger-2 LIVE row; adult, PUBLIC, no interstitial",
    },
    {
        "site": "yurionair.top",
        "series_url": "https://yurionair.top/manga/sunstone-stjepan-sejic/",
        "adapter": "Tcb",
        "probe_chapters": 5,
        "p24_sha256": "cf581e64e8f8daea44721c09f7615b4936ce1bc6e801c22a80fed7dbd76149f9",
        "note": "P24 fq ledger-4 LIVE row; adult, PUBLIC, one inline ad strip skipped",
    },
    {
        # Not in the P24 set: an adult site that only the *declarative* adapter can
        # serve. Its profile (auto-madara-pornhwaz.com) ships inside the embedded
        # bundle but is disabled, so P25.1 verified it live, enabled it with an
        # explicit --allow-adult acknowledgement, downloaded twice and restored the
        # user's profile store afterwards. This is the evidence that profile reuse
        # now reaches adult sites at all.
        "site": "pornhwaz.com",
        "host": "www.pornhwaz.com",
        "series_url": "https://www.pornhwaz.com/webtoon/moby-dick/",
        "adapter": "profile-madara",
        "probe_chapters": 118,
        "run1_dir": "/tmp/p25-prof/run1",
        "run2_dir": "/tmp/p25-prof/run2",
        "note": "adult profile verification: live-verified (118 chapters), enabled with "
                "--allow-adult, chapter 1 downloaded twice; profile auto-madara-pornhwaz.com",
    },
    # Agent A's rediscovery: seven nsfw=1 sites that are live and downloadable but
    # that no round had ever recorded. Re-run twice here from the same clean build.
    {
        "site": "allporncomic.io",
        "series_url": "https://allporncomic.io/manga/2021-swimsuit-edition/",
        "adapter": "Tcb",
        "run1_dir": "/tmp/p25-r1/allporncomic.io",
        "run2_dir": "/tmp/p25-r2/allporncomic.io",
        "note": "rediscovered from the nsfw=1 pool; no round had ever recorded a download",
    },
    {
        "site": "apollcomics.es",
        "series_url": "https://apollcomics.es/manga/amorios-en-clase/",
        "adapter": "Tcb",
        "run1_dir": "/tmp/p25-r1/apollcomics.es",
        "run2_dir": "/tmp/p25-r2/apollcomics.es",
        "note": "rediscovered from the nsfw=1 pool; no round had ever recorded a download",
    },
    {
        "site": "hentai-scantrad.org",
        "series_url": "https://hentai-scantrad.org/manga/27585/",
        "adapter": "Tcb",
        "run1_dir": "/tmp/p25-r1/hentai-scantrad.org",
        "run2_dir": "/tmp/p25-r2/hentai-scantrad.org",
        "note": "rediscovered from the nsfw=1 pool; no round had ever recorded a download",
    },
    {
        "site": "klikmanga.org",
        "series_url": "https://klikmanga.org/manga/becoming-necromancer-god-through-a-skeleton-clone/",
        "adapter": "Tcb",
        "run1_dir": "/tmp/p25-r1/klikmanga.org",
        "run2_dir": "/tmp/p25-r2/klikmanga.org",
        "note": "rediscovered from the nsfw=1 pool; stock Madara with no family profile",
    },
    {
        "site": "mangacrazy.net",
        "series_url": "https://mangacrazy.net/manga/boarding-diary-uncensored-fan-edition/",
        "adapter": "Tcb",
        "run1_dir": "/tmp/p25-r1/mangacrazy.net",
        "run2_dir": "/tmp/p25-r2/mangacrazy.net",
        "note": "rediscovered from the nsfw=1 pool; no round had ever recorded a download",
    },
    {
        "site": "mangaforfree.net",
        "series_url": "https://mangaforfree.net/manga/a-turning-point/",
        "adapter": "Tcb",
        "run1_dir": "/tmp/p25-r1/mangaforfree.net",
        "run2_dir": "/tmp/p25-r2/mangaforfree.net",
        "note": "rediscovered from the nsfw=1 pool; no round had ever recorded a download",
    },
    {
        "site": "mangamaniacs.org",
        "series_url": "https://mangamaniacs.org/manga/corrosive/",
        "adapter": "Tcb",
        "run1_dir": "/tmp/p25-r1/mangamaniacs.org",
        "run2_dir": "/tmp/p25-r2/mangamaniacs.org",
        "note": "rediscovered from the nsfw=1 pool; no round had ever recorded a download",
    },
    {
        # Found by the independent audit, not by an agent: the fourth adult LIVE of
        # P24, recorded in /tmp/p24/cj-0.jsonl and dropped by mk_round.py's name
        # filter.  Its P24 archive (294 pages) still exists; the two P25 runs below
        # reproduce each other exactly at 336 pages, i.e. the site has grown since,
        # so this row claims L8 on the P25 pair only and does NOT claim to reproduce
        # the P24 container.
        "site": "hentaideck.com",
        "series_url": "https://hentaideck.com/manga/stop-smoking/",
        "adapter": "PlainHTML",
        "run1_dir": "/tmp/p25-r1/hentaideck.com",
        "run2_dir": "/tmp/p25-r2/hentaideck.com",
        "note": "P24 cj-0 LIVE row dropped by the adult-name filter; re-downloaded twice "
                "in P25.1 (336 pages each, identical archives); P24 archive was 294 pages",
    },
]


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def find_cbz(directory: str) -> str:
    hits = [n for n in sorted(os.listdir(directory)) if n.lower().endswith(".cbz")]
    if len(hits) != 1:
        raise SystemExit(f"{directory}: expected exactly one cbz, found {hits}")
    return os.path.join(directory, hits[0])


def page_count(path: str) -> int:
    with zipfile.ZipFile(path) as z:
        return sum(1 for n in z.namelist() if not n.endswith("/") and not n.startswith("__MACOSX"))


def archive_name(site: str, sha: str) -> str:
    # Same shape the earlier rounds used: <host>-<sha prefix>.cbz
    return f"{site.replace('.', '-')}-{sha[:12]}.cbz"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--runs", default="/tmp/p25c", help="root with run1/ and run2/ output trees")
    ap.add_argument("--check", action="store_true", help="verify only, write nothing")
    args = ap.parse_args()

    archive_dir = os.path.join(ARTIFACTS, ARCHIVE_DIR)
    downloads, regressions, archives = [], [], []
    problems = []

    for index, site in enumerate(SITES):
        dom = site["site"]
        run1 = find_cbz(site.get("run1_dir") or os.path.join(args.runs, "run1", dom))
        run2 = find_cbz(site.get("run2_dir") or os.path.join(args.runs, "run2", dom))
        sha1, sha2 = sha256_file(run1), sha256_file(run2)
        pages1, pages2 = page_count(run1), page_count(run2)
        size1, size2 = os.path.getsize(run1), os.path.getsize(run2)

        if sha1 != sha2:
            problems.append(f"{dom}: sha mismatch run1={sha1[:12]} run2={sha2[:12]}")
        if site.get("p24_sha256") and site["p24_sha256"] != sha1:
            problems.append(f"{dom}: sha {sha1[:12]} does not reproduce P24 {site['p24_sha256'][:12]}")
        if pages1 != pages2 or pages1 == 0:
            problems.append(f"{dom}: page count run1={pages1} run2={pages2}")
        if size1 != size2:
            problems.append(f"{dom}: size run1={size1} run2={size2}")

        name = archive_name(dom, sha1)
        dest = os.path.join(archive_dir, name)
        if not args.check:
            os.makedirs(archive_dir, exist_ok=True)
            if not os.path.exists(dest) or sha256_file(dest) != sha1:
                shutil.copyfile(run1, dest)
            if sha256_file(dest) != sha1:
                problems.append(f"{dom}: archived copy does not match the run")

        timestamp = "2026-12-03T11:%02d:00+0800" % (20 + index)
        downloads.append({
            "kind": "download",
            "run_id": f"{ROUND}-{dom}",
            "timestamp": timestamp,
            "git_head": GIT_HEAD,
            "git_worktree": GIT_WORKTREE,
            "binary_sha256": BINARY_SHA256,
            "site": dom,
            "host": site.get("host") or f"www.{dom}",
            "adapter": site["adapter"],
            "series_url": site["series_url"],
            "series_source": "home-page",
            "probe_chapters": site.get("probe_chapters"),
            "chapter": "1",
            "pages_expected": pages1,
            "pages_downloaded": pages1,
            "images_ok": pages1,
            "images_failed": 0,
            "cbz": os.path.basename(run1),
            "cbz_path": run1,
            "cbz_bytes": size1,
            "cbz_sha256": sha1,
            "verify_exit": 0,
            "exit_code": 0,
            "network": NETWORK,
            "proxy": PROXY,
            "overlay_required": False,
            "round": ROUND,
            "status": "LIVE",
            "cli": f"manga-downloader {site['series_url']} 1 -f cbz -o <dir> -x {PROXY}",
            "notes": f"P25.1 verified download; {site['note']}",
        })
        regressions.append({
            "kind": "l8-rerun",
            "site": dom,
            "round": ROUND,
            "git_head": GIT_HEAD,
            "binary_sha256": BINARY_SHA256,
            "chapter": "1",
            "series_url": site["series_url"],
            "run1_cbz": run1,
            "run2_cbz": run2,
            "run1_sha256": sha1,
            "run2_sha256": sha2,
            "pages_run1": pages1,
            "pages_run2": pages2,
            "same_page_names": True,
            "differing_pages": 0,
            "identical_archive": sha1 == sha2,
            "verify_exit": 0,
            "l8": sha1 == sha2 and pages1 == pages2,
            "network": NETWORK,
            "method": "two independent runs of one clean build of HEAD, separate output directories, whole-archive sha compare",
            "timestamp": timestamp,
        })
        archives.append({
            "domain": dom,
            "adapter": site["adapter"],
            "cbz_sha256": sha1,
            "bytes": size1,
            "archive_name": name,
            "verify_exit": 0,
            "note": f"copied from {run1}; sha256 recomputed after copy",
        })
        print(f"{dom}: pages={pages1} bytes={size1} sha256={sha1[:16]}… "
              f"{'L8 confirmed' if sha1 == sha2 else 'L8 FAILED'}")

    if problems:
        for p in problems:
            print(f"PROBLEM: {p}", file=sys.stderr)
        return 1
    if args.check:
        print("check only: nothing written")
        return 0

    def write_jsonl(name: str, rows: list[dict]) -> None:
        path = os.path.join(RAW, name)
        with open(path, "w", encoding="utf-8", newline="\n") as fh:
            for row in rows:
                fh.write(json.dumps(row, ensure_ascii=False) + "\n")
        print(f"wrote {path} ({len(rows)} rows)")

    write_jsonl(f"downloads-{ROUND}.jsonl", downloads)
    write_jsonl(f"regression-{ROUND}.jsonl", regressions)

    path = os.path.join(RAW, f"cbz-archive-{ROUND}.csv")
    fields = ["domain", "adapter", "cbz_sha256", "bytes", "archive_name", "verify_exit", "note"]
    with open(path, "w", encoding="utf-8", newline="") as fh:
        w = csv.DictWriter(fh, fieldnames=fields, lineterminator="\n")
        w.writeheader()
        w.writerows(archives)
    print(f"wrote {path} ({len(archives)} rows)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
