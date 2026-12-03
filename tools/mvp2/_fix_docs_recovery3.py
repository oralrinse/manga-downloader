"""Third recovery-round doc refresh: remaining-issues counts and three new items."""
import io
import sys

path = "docs/mvp2/remaining-issues.md"
src = io.open(path, encoding="utf-8").read()

EDITS = [
    (
        """1. **203 sites are recognised by a series URL but not by any adapter.** This is""",
        """1. **202 sites are recognised by a series URL but not by any adapter.** This is""",
    ),
    (
        """   LIVE sites from 203 rows.""",
        """   LIVE sites from 212 rows.""",
    ),
]

for old, new in EDITS:
    if old not in src:
        sys.exit("anchor not found: %r" % old[:60])
    src = src.replace(old, new, 1)

ADDITION = """
21. **One `zazamanga.com` series serves its images from a CDN that refuses us.**
    `https://cdn.zinmanga1.com//zin/<slug>/1/0.webp` answers 403 `text/html`
    through the proxy with and without `Referer`, with and without the Fetch
    Metadata headers, and with either one or two slashes. The *site* downloads
    fine on another series (`confessional-sex`, 152 pages, L8), so this is a
    per-CDN block, not an adapter defect: the site's own page embeds those URLs
    and a browser would load them. Recorded as an external block; no header
    change is justified by one host.
22. **`oremanga.net` downloads but loses its chapter title.** The series page
    lists fewer chapters than the Next.js payload carries, and the reader yields
    the attribute words `width`/`height`/`blurhash`/`src`/`saver`/`puzzle` as
    image candidates (now dropped, and the 120 real pages download). The output
    is named `… - untitled.cbz` because no `SiteSelector` entry supplies a
    chapter-title selector for this host. Cosmetic, and cheaper to fix with the
    generic entry than to guess.
23. **`grabber/flight.go` has no chapter-list decoder.** It exports
    `nextFlightStream`, `extractBalancedJSON` and `FlightImages` only, so the
    Next.js cluster reports "site not recognised" even where the payload is
    plainly decodable: 20 of 40 sampled hosts carry `chapters` /
    `initialChapters` / `episodes` / `capitulos` / `hasPart` in a Flight stream.
    Two of them (`asuratoons.info`, `yaoiflix.fit`) were proved downloadable by a
    static harness, which is what makes a decoder worth writing — as one shared
    capability, not as per-site adapters. See
    `docs/mvp2/agents/nextflight/report.md`.
"""

if "21. **One `zazamanga.com` series" not in src:
    src = src.rstrip("\n") + "\n" + ADDITION
    print("appended items 21-23")

io.open(path, "w", encoding="utf-8", newline="").write(src)
print("patched", path)
