#!/usr/bin/env python3
"""Refresh the mvp2 reports after the restarted subtasks produced 7 sources.

Every replacement asserts its anchor: if a sentence has moved, this script
fails instead of silently writing a stale number. Run it after
`tools/site-matrix/gen_matrix.py`, `tools/mvp2/ledger.py` and
`tools/mvp2/report_numbers.py`, then re-read the diff.
"""
import sys

REPO = "."


def patch(path, pairs):
    full = f"{REPO}/{path}"
    with open(full, encoding="utf-8") as fh:
        text = fh.read()
    for old, new in pairs:
        if old not in text:
            sys.exit(f"{path}: anchor not found:\n{old[:200]}")
        if text.count(old) != 1:
            sys.exit(f"{path}: anchor appears {text.count(old)} times:\n{old[:120]}")
        text = text.replace(old, new)
    with open(full, "w", encoding="utf-8") as fh:
        fh.write(text)
    print(f"patched {path} ({len(pairs)} anchors)")


patch(
    "docs/mvp2/site-results.md",
    [
        (
"""| canonical matrix rows | 270 |
| LIVE_DOWNLOAD_VERIFIED (all rounds) | 203 |
| ... GENERAL / ADULT / UNKNOWN | 161 / 38 / 4 |
| L8 (two independent runs, identical archives) | 196 |
| distinct CBZ sha256 among LIVE rows | 197 |
| BLOCKED / HISTORICAL / UNREACHABLE / ALIAS | 24 / 22 / 20 / 1 |
| **new independent sources this round** | **27** |
| pages / bytes across those sources | 924 / 432,284,813 |
| archives written this round | 27 |

The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
270 / 203 / 196. Of the 37 new LIVE rows, 12 are the MVP round finally being
published in the matrix (it had never been merged) and 27 are this round's own
downloads.""",
"""| canonical matrix rows | 277 |
| LIVE_DOWNLOAD_VERIFIED (all rounds) | 210 |
| ... GENERAL / ADULT / UNKNOWN | 168 / 38 / 4 |
| L8 (two independent runs, identical archives) | 203 |
| distinct CBZ sha256 among LIVE rows | 204 |
| BLOCKED / HISTORICAL / UNREACHABLE / ALIAS | 24 / 22 / 20 / 1 |
| **new independent sources, `mvp2-20261203`** | **27** |
| pages / bytes across those sources | 924 / 432,284,813 |
| **new independent sources, `mvp2b-20261203`** | **7** |
| pages / bytes across those 7 | 279 / 54,459,713 |
| archives written across both rounds | 34 |

The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
277 / 210 / 203. Of the 44 new LIVE rows, 12 are the MVP round finally being
published in the matrix (it had never been merged), 27 are the `mvp2` round's
own downloads, and 7 come from the restarted subtasks (`mvp2b`), which closed
the two "parser gap" clusters the earlier sweep had only described.""",
        ),
        (
"""| CLOSED_UNRECOGNISED | 210 | a series URL exists, no adapter identifies it |""",
"""| CLOSED_UNRECOGNISED | 203 | a series URL exists, no adapter identifies it |""",
        ),
        (
"""| CLOSED_LIVE_L8 | 51 | verified twice, byte-identical archives |""",
"""| CLOSED_LIVE_L8 | 58 | verified twice, byte-identical archives |""",
        ),
        (
"""## 3. The 27 new independent sources""",
"""## 3. The 27 new independent sources (`mvp2-20261203`)""",
        ),
    ],
)

patch(
    "docs/mvp2/README.md",
    [
        (
"""- **270** rows in the canonical matrix, **203 LIVE**, **196 at L8**, **197
  distinct archives** among LIVE rows.
- **27 new independent sources** this round, all L8: two independent CLI runs,
  separate output directories, identical page names/counts and identical
  whole-archive sha256, both `verify-cbz` clean.
- **3,379 sites closed**, **0 unprocessed**: 1,237 dead, 1,057 no series link,
  252 blocked, 210 unrecognised, 213 broken rule/adapter,
  212 LIVE (42 earlier rounds, 119 at L7, 51 at L8), 81 unreachable,
  28 no chapters, 28 failed, 22 historical, 21 not reachable,
  11 alias, 5 short chapter, 2 not a site.
- The 203 LIVE rows are not one round's work: the matrix carries a per-round
  split (`p18 … p25`, `mvp`, `mvp2`) so an older download can never be
  presented as new work. This round contributed 27 of them.""",
"""- **277** rows in the canonical matrix, **210 LIVE**, **203 at L8**, **204
  distinct archives** among LIVE rows.
- **34 new independent sources** across the two evidence rounds of this task,
  all L8: 27 in `mvp2-20261203` and 7 in `mvp2b-20261203`, each proved by two
  independent CLI runs into separate directories with identical page
  names/counts and identical whole-archive sha256, both `verify-cbz` clean.
- **3,379 sites closed**, **0 unprocessed**: 1,237 dead, 1,057 no series link,
  252 blocked, 203 unrecognised, 213 broken rule/adapter,
  219 LIVE (42 earlier rounds, 119 at L7, 58 at L8), 81 unreachable,
  28 no chapters, 28 failed, 22 historical, 21 not reachable,
  11 alias, 5 short chapter, 2 not a site.
- The 210 LIVE rows are not one round's work: the matrix carries a per-round
  split (`p18 … p25`, `mvp`, `mvp2`, `mvp2b`) so an older download can never be
  presented as new work. This task contributed 34 of them.
- Three more native adapters (`webtoonoku`, `tonarinoyj`, `readfairy`) and one
  shared PlainHTML selector entry (`w-number`) came out of the restarted
  subtasks; the registry now carries **62 adapters**.""",
        ),
    ],
)

patch(
    "docs/mvp2/remaining-issues.md",
    [
        (
"""1. **210 sites are recognised by a series URL but not by any adapter.** This is
   the honest parser backlog, not a filter artefact. Three clusters have
   evidence attached (`docs/mvp2/agents/sweep-probe-a/`):
   - the `readfairytail` network (`readfairytail`, `read7deadlysins`,
     `readjujutsukaisen`, `readkingdom`): 588 chapter anchors and static
     `cdn.readfairytail.com` images exist, so a PlainHTML selector entry would
     probably cover all four;
   - the `w-number` single-series WordPress network (`w85.thetowerofgod.com`,
     `w14.maid-sama`, `w22.thebeginningaftertheendmanga`,
     `w5.theexiledheavyknight`): homepage *is* the series page, chapters under
     `#Chapters_List`, images on `googleusercontent`;
   - `hentaireader.org`: `#chapterlist .eplister`, `div.readerarea`, gallery
     pagination ("Imagenes 1/10").
   A later round should add those as shared selectors with fixtures, then re-run
   the 210.""",
"""1. **203 sites are recognised by a series URL but not by any adapter.** This is
   the honest parser backlog, not a filter artefact. The three clusters with
   evidence are now **closed**, and the restarted subtasks are what closed them
   (`docs/mvp2/agents/{readfairy,plainhtml2,heavy}/`):
   - the `readfairytail` network — **closed**: a new `readfairy` adapter serves
     all four hosts (551 chapters on Fairy Tail, 47 pages downloaded, L8);
   - the `w-number` single-series WordPress network — **partly closed**: one
     appended PlainHTML selector entry covers `w85.thetowerofgod.com` (113
     pages) and `w14.maid-sama.com` (30 pages), both L8. `w22…` lists only 102
     of 259 chapters and `w5…` uses a different template, so neither was
     claimed rather than silently truncating a catalogue;
   - `hentaireader.org` — **classified blocked-by-runtime**: `#readerarea` is
     empty in the 200 response and the gallery is built by an obfuscated
     `reader-blob.js`; the server-derivable CSS-background path would need a
     capability no `SiteSelector` has, so no code was written.
   Also closed in the same pass: `webtoonoku.org` (3,839 chapters, new
   `webtoonoku` adapter) and `tonarinoyj.jp` (static episode JSON, prev-chain
   walk, new `tonarinoyj` adapter). Classified rather than adapted:
   `dashumanhua.com` and `manhuagui.com` (packed `eval(...)` readers, zero
   `<img>` in the response), `pie.co.jp` (its "chapters" link out to
   `yondemill.jp`/Amazon), `matogrosso.jp` (site says it stopped updating).""",
        ),
    ],
)

print("done")
