#!/usr/bin/env python3
"""Second pass of MVP-2 audit corrections: adapter attribution, count bases,
the two new Tcb guards, and the residual risks the audit left open (one-off)."""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def patch(rel, subs):
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    for item in subs:
        old, new = item[0], item[1]
        if old not in t:
            sys.exit(f"{rel}: anchor not found: {old!r}")
        t = t.replace(old, new, 1)
    p.write_text(t, encoding="utf-8")
    print(f"patched {rel} ({len(subs)} anchors)")


patch("docs/mvp2/site-results.md", [
    (
        "All at L8: two independent CLI runs, separate output directories, identical\n"
        "page names/counts and identical whole-archive sha256, both `verify-cbz` clean.\n"
        "Archives live in `artifacts/manga-downloader-cbz/mvp2-20261203/`.",
        "All at L8: two independent CLI runs, separate output directories, identical\n"
        "page names/counts and identical whole-archive sha256, both `verify-cbz` clean.\n"
        "Archives live in `artifacts/manga-downloader-cbz/mvp2-20261203/`.\n"
        "\n"
        "Where the adapter column reads `–`, the host stopped answering between the\n"
        "download and the promotion step (Cloudflare resets the connection), so the\n"
        "adapter could not be re-identified; the row carries `adapter_error` in the raw\n"
        "ledger instead of a guess. The adapter totals in this table therefore describe\n"
        "the identified subset, not all 27 rows. `tools/mvp2/identify` reproduces any\n"
        "individual verdict.",
    ),
    (
        "  de-duplicated count is what the reports quote (203 rows → 197 distinct\n"
        "  archives; alias grouping gives 196 grouped sites in `docs/mvp2/data/stats.json`).",
        "  de-duplicated count is what the reports quote (203 rows → 197 distinct\n"
        "  archives; alias grouping gives 196 grouped sites in `docs/mvp2/data/stats.json`).\n"
        "  `stats.json` reports 198 distinct LIVE hashes because it counts identity\n"
        "*groups* rather than matrix rows; the two bases differ by one group that holds\n"
        "  two hashes. Both derivations are printed in `stats.json` next to the number,\n"
        "  so the difference is auditable rather than mysterious.",
    ),
])

eng = ROOT / "docs/mvp2/engineering.md"
eng_text = eng.read_text(encoding="utf-8")
assert "## 8. Reader guards added after the independent audit" not in eng_text
eng_text += (
    "\n## 8. Reader guards added after the independent audit\n"
        "\n"
        "The MVP-2 audit found two ways a truncated chapter could still be archived, both\n"
        "in the Tcb reader:\n"
        "\n"
        "- `grabber/tcb.go` used to fall back to the chapter URL as the only page when\n"
        "  `#single-pager option` produced no URLs. A multi-page reader whose selector we\n"
        "  failed to parse therefore became a one-page archive with `lostPages == 0`.\n"
        "  Now the fallback applies only when the page carries no pager element at all;\n"
        "  a pager that yields no URL is an error (`the reader has a page selector but no\n"
        "  page URL could be parsed; refusing to archive it as a single page`).\n"
        "- `manhvaReaderPages` returned `PagesCount = len(apiPages)`, so a truncated API\n"
        "  response was self-consistent. It now also decodes `pagination.total_pages` and\n"
        "  refuses when the declared total differs from the number of URLs returned.\n"
        "\n"
        "Tests: `TestTcbFetchChapterRefusesUnparsedPager` and\n"
        "`TestManhvaReaderRefusesTruncatedPageList` in `grabber/tcb_manhva_test.go`.\n"
        "Regression with the rebuilt binary reproduced eight Tcb archives byte for byte\n"
        "(flash-manga, hotcabaretscan, inu-manga, kanzenin, manhwaddict, hentai1,\n"
        "nhentaiyaoi, yurionair) and mangarama's manhva path (`ac3dbe7a…`), so the guards\n"
        "reject only chapters that really lost pages.\n"
        "\n"
        "`tools/mvp2/regress.sh` also normalises a leading `www.` when it matches evidence\n"
        "rows, because three P25 rows record `www.hentai1.io` while the operator types the\n"
        "bare domain; without that the tool printed `SKIP (no recorded series_url)` for\n"
        "sites that do have archives.\n"
        "\n"
)
eng.write_text(eng_text, encoding="utf-8")
print("appended engineering.md section 8")

patch("docs/mvp2/remaining-issues.md", [
    (
        "## 2. Unresolvable external blocks (do not re-invest)",
        "17. **The short-chapter marker is self-declared.** `packer/short.go` mints\n"
        "    `mangadl-short:v1 pages=N declared=N` from `chapter.PagesCount`, and the Tcb\n"
        "    reader derives that number from the same page list it downloaded. A 1–2 page\n"
        "    truncation that survives the two guards above would therefore describe itself\n"
        "    as a complete short chapter. Only `verify-cbz -min-pages 4` proves otherwise.\n"
        "    The marker is honest for reader-declared short chapters (toonhunter) and is\n"
        "    not, by itself, proof of completeness — treat a short archive as L7 evidence\n"
        "    plus a note, never as a complete chapter.\n"
        "18. **Two archives carry a marker from an earlier build.** `azorafly.com` (16\n"
        "    pages) and one other row were downloaded before `ShortChapterMinimum = 3`\n"
        "    landed, so their zip comment says `pages=16 declared=16`. The bytes are the\n"
        "    real evidence; re-running them today produces no comment. Re-download before\n"
        "    quoting their comments.\n"
        "19. **A progress-bar write sits outside the new mutex.** `cmd/root.go` still\n"
        "    renders the mpb bar to `barOutput` (the same writer as `progressOutput` on a\n"
        "    terminal) outside `progressMu`. The race detector accepted it because mpb owns\n"
        "    its own synchronisation, but the two writers are not serialised against each\n"
        "    other; a future refactor should route the bar through one owner.\n"
        "20. **Twenty-two one-off `tools/mvp2/_*.py` scripts are still in the tree.** They\n"
        "    can rewrite docs, ledgers or sources if run blindly. Only `_revert_flatcard`\n"
        "    is documented. They are kept because they are the reproduction trail for this\n"
        "    round; a later hygiene pass should either document or delete them.\n"
        "\n"
        "## 2. Unresolvable external blocks (do not re-invest)",
    ),
])

print("done")
