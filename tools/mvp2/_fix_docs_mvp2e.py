#!/usr/bin/env python3
"""One-off: refresh the site-results headline and closure table for mvp2e.

Numbers come from: docs/site-integration/inventory/matrix-summary.txt,
docs/mvp2/remaining-ledger.csv, docs/mvp2/report_numbers.py --json.
"""
import pathlib
import re

p = pathlib.Path("docs/mvp2/site-results.md")
s = p.read_text(encoding="utf-8")

start = s.index("## 1. Headline")
end = s.index("## 3. The 27 new independent sources")
new = """## 1. Headline

The `mvp2e-20261204` round added **3** new independent sources, all L8, and two
generic fixes rather than three per-site hacks. `silentquill.net` was being
refused by the placeholder guard: its page 3 is a pure-white lossy WebP, which
`golang.org/x/image/webp` decodes as 235 (it does not expand the 16..235 video
range), so the whites-page floor had to become format-aware. `revivalscans.com`
and `punkrecordz.com` decode but their readers live outside the series path
(`/read/<series>/<n>` and `/<series>/<n>`), and both return their page list
under `pages`. Together the three fixes are one decoder rule and three reader
routes; the diagnosis behind them is
[agents/flight2/diag.md](agents/flight2/diag.md).

| metric | value |
|---|---:|
| canonical matrix rows | 289 |
| LIVE_DOWNLOAD_VERIFIED (all rounds) | 222 |
| ... GENERAL / ADULT / UNKNOWN | 178 / 40 / 4 |
| L8 (two independent runs, identical archives) | 215 |
| distinct CBZ sha256 among LIVE rows | 216 |
| BLOCKED / HISTORICAL / UNREACHABLE / ALIAS | 24 / 22 / 20 / 1 |
| **new independent sources, `mvp2-20261203`** | **27** |
| pages / bytes across those sources | 924 / 432,284,813 |
| **new independent sources, `mvp2b-20261203`** | **7** |
| pages / bytes across those 7 | 279 / 54,459,713 |
| **new independent sources, `mvp2c-20261203`** | **2** |
| pages / bytes across those 2 | 272 / 35,509,382 |
| **new independent sources, `mvp2d-20261204`** | **7** |
| pages / bytes across those 7 | 260 / 75,147,964 |
| **new independent sources, `mvp2e-20261204`** | **3** |
| pages / bytes across those 3 | 66 / 55,901,355 |
| archives written across the five rounds | 46 |

The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
289 / 222 / 215. Of the 56 new LIVE rows, 12 are the MVP round being published
in the matrix, 27 are the `mvp2` round's own downloads, 7 come from the
restarted subtasks (`mvp2b`) that closed two parser-gap clusters, 2 (`mvp2c`)
are sites the recovery round's parser fixes unlocked, 7 (`mvp2d`) came from the
shared Flight decoder, Madara chapter-API paging and two T2 checks, and 3
(`mvp2e`) from the WebP blank-page rule plus three reader routes.

## 2. Every site has a closure state

| closure | sites | meaning |
|---|---:|---|
| DEAD | 1237 | research-DB check says parked/gone; not re-probed |
| CLOSED_NO_SERIES | 1057 | homepage answered, no series link found |
| CLOSED_BLOCKED | 252 | 401/403/429/451 or Cloudflare/WAF; **not bypassed** |
| BROKEN | 213 | inventory marks the adapter/rule broken |
| CLOSED_UNRECOGNISED | 194 | a series URL exists, no adapter identifies it |
| CLOSED_LIVE | 42 | verified download recorded, L7 not claimed |
| CLOSED_LIVE_L7 | 119 | one verified download recorded this round |
| CLOSED_UNREACHABLE | 81 | DNS/TLS/connect failure |
| CLOSED_LIVE_L8 | 70 | verified twice, byte-identical archives |
| CLOSED_NO_CHAPTERS | 25 | series page parsed, chapter list empty |
| CLOSED_FAILED | 28 | chapter listed, download failed |
| HISTORICAL | 22 | was LIVE in 2026-11-29, no current record |
| NOT_REACHABLE | 21 | pre-check rejected the host |
| CLOSED_ALIAS | 11 | mirror or redirect of a counted source |
| CLOSED_SHORT_CHAPTER | 5 | chapter is genuinely <3 pages |
| CLOSED_OTHER | 2 | not a site (shared hosting suffix) |
| **UNPROCESSED** | **0** | — |

Live total: 231 rows (42 + 119 at L7 + 70 at L8). The distinction that matters:
`CLOSED_UNRECOGNISED` (194) is a *parser* gap, `CLOSED_BLOCKED` (252) is an
*access* wall, and `CLOSED_NO_SERIES` (1057) is a *content-shape* problem.
Mixing them is how a round convinces itself it is done when it is not.

"""
s = s[:start] + new + s[end:]

s = s.rstrip("\n") + """

## 3e. The 3 new independent sources (`mvp2e-20261204`)

Two independent CLI runs each, separate directories, identical whole-archive
sha256, both `verify-cbz` clean. Archives live in
`artifacts/manga-downloader-cbz/mvp2e-20261204/`.

| site | adapter | chapter | pages | bytes | sha256 |
|---|---|---|---:|---:|---|
| silentquill.net | nextflight | 1 | 37 | 11,407,272 | `4066eff0f49ee05b` |
| revivalscans.com | nextflight | 29 | 11 | 32,920,438 | `6a52541a8ccae6fd` |
| punkrecordz.com | nextflight | 1176 | 18 | 11,573,645 | `a8cbf4f38c4d6c47` |

Six further hosts in the same cluster were diagnosed and are still blocked, each
for a stated reason: `yurinekoz.com`, `renascans.net`, `philiascans.org`,
`nuviatoon.org`, `kawaiimanga.org` and `platinumlilyscan.com` all serve a
client-rendered reader whose image list is fetched after hydration (no
`images`/`pages` array and no page `<img>` in the SSR body), and
`toongrab.com` refuses because its payload is truncated to the newest 20 of 373
chapters. Those are recorded in
[remaining-issues.md](remaining-issues.md) rather than forced.
"""
p.write_text(s, encoding="utf-8")
print("patched docs/mvp2/site-results.md")

r = pathlib.Path("docs/mvp2/README.md")
t = r.read_text(encoding="utf-8")
before = t
t = re.sub(r"286 rows?", "289 rows", t, count=1)
t = t.replace("219 LIVE", "222 LIVE", 1)
t = t.replace("212 L8", "215 L8", 1)
t = t.replace("213 distinct", "216 distinct", 1)
t = t.replace("43 new independent sources", "46 new independent sources", 1)
t = t.replace("228 LIVE (42 + 119 at L7 + 67 at L8)", "231 LIVE (42 + 119 at L7 + 70 at L8)", 1)
t = t.replace("202 unrecognised", "194 unrecognised", 1)
if t == before:
    print("README unchanged (anchors already up to date?)")
else:
    r.write_text(t, encoding="utf-8")
    print("patched docs/mvp2/README.md")
