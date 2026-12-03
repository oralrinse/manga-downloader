"""Fourth recovery-round doc refresh: engineering section and the squad worklog."""
import io
import sys

ENGINEERING = """## 9b. Recovery round: two generic parser fixes and two new sources

The restarted site lines exposed two defects in shared code rather than in the
sites.

`Tcb.Test()` matched `manga\\/(.*)\\/$`, which requires a trailing slash, so a
Madara host that serves `/manga/<slug>` and 308-redirects to the slash-less form
never identified — `zazamanga.com` answered "site not recognised" while an
`-overlay` patched build downloaded the same series. The slug is now
`([^/?#]+)` with an optional trailing slash, which also stops
`/manga/<slug>/chapter-1/` from being read as a series called "chapter-1". The
chapter-row lookup accepts `div.wp-manga-chapter` as well as
`li.wp-manga-chapter`, because some skins wrap rows in a div.

`PlainHTML.appendPageImages` concatenated `Grabber.BaseUrl()` with a
reader-relative candidate, and `BaseUrl()` is `scheme://host` with no trailing
slash. `oremanga.net`'s Next.js reader hands back the attribute words `width`,
`height`, `blurhash`, `src`, `saver` and `puzzle` as image candidates, so the old
code requested `https://www.oremanga.netwidth`. Candidates carrying neither a
path separator nor an extension are now dropped with a warning, and real paths go
through `joinImageURL()`.

Both were proved by rebuilding from the commit (`1534841`) and downloading twice
into separate directories: `zazamanga.com` 152 pages / 10,726,030 B
(`4419cfeb7456e594…`, the same sha as the squad's overlay-patched proof) and
`oremanga.net` 120 pages / 24,783,352 B (`6ea731861158f825…`), both `verify-cbz`
exit 0. A nine-site regression over the recorded evidence (flash-manga, hentai1,
jjmhw, mangadrama, manwauu, readfairytail, tonarinoyj, webtoonoku, zazamanga)
reproduced every archive byte for byte.

## 9. The restarted subtasks"""

WORKLOG = """## Recovery round

Two read-only squads finished the clusters the sweep had only described.

`madara-squad` (`docs/mvp2/agents/madara2/`) sampled 25 of the "site not
recognised" hosts and found the stock `tcb` adapter identifies 0 of them: 1 was
stock Madara the predicate rejected on a technicality (`zazamanga.com`), 7 are
Madara whose chapter list only exists behind `window.getChaptersUrl` +
`data.last_page`, 6 are WordPress but not a stock Madara series page, 10 are not
WordPress or not live, 1 sits behind Cloudflare. It proved three downloads with
`-overlay` patched builds (no shared file edited) — those proofs are what made
the slug-regex fix worth applying rather than speculative.

`nextflight-squad` (`docs/mvp2/agents/nextflight/`) found the opposite of its
brief in two ways: the cluster is 40 hosts, not 31, and `grabber/flight.go` ships
**no chapter-list decoder** — only `nextFlightStream`, `extractBalancedJSON` and
`FlightImages`. 0 of 40 work today; 20 are Flight-decodable once a decoder
exists, 14 need `__NEXT_DATA__.pageProps` or anchor-derived lists, 6 are JS-only
or walled. It proved `asuratoons.info` and `yaoiflix.fit` downloadable through its
own static harness, which is why they are the adapt-first pair for a future
decoder — not a claim that the binary can download them.

## Recovery round"""

EDITS = [
    ("docs/mvp2/engineering.md", "## 9. The restarted subtasks", ENGINEERING),
    ("docs/mvp2/agent-worklog.md", "## Recovery round", WORKLOG),
]

for path, anchor, replacement in EDITS:
    src = io.open(path, encoding="utf-8").read()
    if anchor not in src:
        sys.exit("anchor not found in %s: %r" % (path, anchor))
    if replacement.split("\n")[0] in src.replace(anchor, ""):
        print("already patched", path)
        continue
    io.open(path, "w", encoding="utf-8", newline="").write(src.replace(anchor, replacement, 1))
    print("patched", path)
