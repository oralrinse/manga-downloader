"""Refresh the documents after the recovery round's two new sources.

Every replacement is anchored on an exact string and the script aborts when an
anchor is missing, so a stale document fails loudly instead of silently keeping
old numbers.
"""
import io
import sys

EDITS = []


def patch(path, old, new):
    EDITS.append((path, old, new))


# --- site-results.md: headline, growth paragraph, new section ----------------
patch(
    "docs/mvp2/site-results.md",
    """| canonical matrix rows | 277 |
| LIVE_DOWNLOAD_VERIFIED (all rounds) | 210 |
| ... GENERAL / ADULT / UNKNOWN | 168 / 38 / 4 |
| L8 (two independent runs, identical archives) | 203 |
| distinct CBZ sha256 among LIVE rows | 204 |""",
    """| canonical matrix rows | 279 |
| LIVE_DOWNLOAD_VERIFIED (all rounds) | 212 |
| ... GENERAL / ADULT / UNKNOWN | 170 / 38 / 4 |
| L8 (two independent runs, identical archives) | 204 |
| distinct CBZ sha256 among LIVE rows | 205 |""",
)
patch(
    "docs/mvp2/site-results.md",
    """| **new independent sources, `mvp2b-20261203`** | **7** |
| pages / bytes across those 7 | 279 / 54,459,713 |
| archives written across both rounds | 34 |""",
    """| **new independent sources, `mvp2b-20261203`** | **7** |
| pages / bytes across those 7 | 279 / 54,459,713 |
| **new independent sources, `mvp2c-20261203`** | **2** |
| pages / bytes across those 2 | 272 / 35,509,382 |
| archives written across the three rounds | 36 |""",
)
patch(
    "docs/mvp2/site-results.md",
    """The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
277 / 210 / 203. Of the 44 new LIVE rows, 12 are the MVP round finally being
published in the matrix (it had never been merged), 27 are the `mvp2` round's
own downloads, and 7 come from the restarted subtasks (`mvp2b`), which closed
the two "parser gap" clusters the earlier sweep had only described.""",
    """The matrix grew from 233 rows / 166 LIVE / 159 L8 (end of the MVP round) to
279 / 212 / 204. Of the 46 new LIVE rows, 12 are the MVP round finally being
published in the matrix (it had never been merged), 27 are the `mvp2` round's
own downloads, 7 come from the restarted subtasks (`mvp2b`), which closed the
two "parser gap" clusters the earlier sweep had only described, and 2 (`mvp2c`)
are sites the recovery round's parser fixes unlocked.""",
)

# --- README.md: headline numbers -------------------------------------------
patch(
    "docs/mvp2/README.md",
    "| canonical matrix | 277 rows: 210 LIVE (168 general / 38 adult / 4 unknown), 203 at L8, 204 distinct archives |",
    "| canonical matrix | 279 rows: 212 LIVE (170 general / 38 adult / 4 unknown), 204 at L8, 205 distinct archives |",
)

# --- remaining-issues.md: item 1 count and the new residuals ----------------
patch(
    "docs/mvp2/remaining-issues.md",
    "203 unrecognised",
    "202 unrecognised",
)

# --- engineering.md: the recovery round section -----------------------------
patch(
    "docs/mvp2/engineering.md",
    "## 9. The restarted subtasks",
    """## 9b. Recovery round: two generic parser fixes and two new sources

The restarted site lines exposed two defects in shared code rather than in the
sites.

`Tcb.Test()` matched `manga\\/(.*)\\/$`, which requires a trailing slash, so a Madara
host that serves `/manga/<slug>` and 308-redirects to the slash-less form never
identified — `zazamanga.com` answered "site not recognised" while an
`-overlay` patched build downloaded the same series. The slug is now
`([^/?#]+)` with an optional trailing slash, which also stops
`/manga/<slug>/chapter-1/` from being read as a series called "chapter-1". The
chapter-row lookup accepts `div.wp-manga-chapter` as well as
`li.wp-manga-chapter`, because some skins wrap rows in a div.

`PlainHTML.appendPageImages` concatenated `Grabber.BaseUrl()` with a
reader-relative candidate, and `BaseUrl()` is `scheme://host` with no trailing
slash. `oremanga.net`'s Next.js reader hands back the attribute words `width`,
`height`, `blurhash`, `src`, `saver` and `puzzle` as image candidates, so the
old code requested `https://www.oremanga.netwidth`. Candidates carrying neither
a path separator nor an extension are now dropped with a warning, and real
paths go through `joinImageURL()`.

Both were proven by rebuilding from the commit (`1534841`) and downloading
twice into separate directories: `zazamanga.com` 152 pages / 10,726,030 B
(`4419cfeb7456e594…`, the same sha as the squad's overlay-patched proof) and
`oremanga.net` 120 pages / 24,783,352 B (`6ea731861158f825…`), both
`verify-cbz` exit 0. A nine-site regression over the recorded evidence
(flash-manga, hentai1, jjmhw, mangadrama, manwauu, readfairytail, tonarinoyj,
webtoonoku, zazamanga) reproduced every archive byte for byte.

## 9. The restarted subtasks""",
)

# --- agent-worklog.md: the two squads --------------------------------------
patch(
    "docs/mvp2/agent-worklog.md",
    "## Recovery round",
    """## Recovery round

Two read-only squads finished the clusters the sweep had only described.

`madara-squad` (`docs/mvp2/agents/madara2/`) sampled 25 of the 202
"site not recognised" hosts and found the stock `tcb` adapter identifies 0 of
them: 1 was stock Madara the predicate rejected on a technicality
(`zazamanga.com`), 7 are Madara whose chapter list only exists behind
`window.getChaptersUrl` + `data.last_page`, 6 are WordPress but not a stock
Madara series page, 10 are not WordPress or not live, 1 is behind Cloudflare.
It proved three downloads with `-overlay` patched builds (no shared file
edited) — those proofs are what made the slug-regex fix worth applying.

`nextflight-squad` (`docs/mvp2/agents/nextflight/`) found the opposite of its
brief in two ways: the cluster is 40 hosts, not 31, and `grabber/flight.go`
ships **no chapter-list decoder** — only `nextFlightStream`,
`extractBalancedJSON` and `FlightImages`. 0 of 40 work today; 20 are
Flight-decodable once a decoder exists, 14 need `__NEXT_DATA__.pageProps` or
anchor-derived lists, 6 are JS-only or walled. It proved `asuratoons.info` and
`yaoiflix.fit` downloadable through its own static harness, which is why they
are the adapt-first pair for a future Flight decoder — not a claim that the
binary can download them.
""",
)

for path, old, new in EDITS:
    src = io.open(path, encoding="utf-8").read()
    if old not in src:
        sys.exit("anchor not found in %s: %r" % (path, old[:70]))
    io.open(path, "w", encoding="utf-8", newline="").write(src.replace(old, new, 1))
    print("patched", path)
