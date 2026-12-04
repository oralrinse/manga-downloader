#!/usr/bin/env python3
"""Append the explicit stop list to remaining-issues.md.

Nine hosts were investigated this round and are closed as external blocks or
payload truncation. Writing them down once replaces re-investigating them every
round; nothing here is a defect we can fix without a different data source.
"""
import pathlib

p = pathlib.Path("docs/mvp2/remaining-issues.md")
s = p.read_text(encoding="utf-8")

anchor = "24. **A white empty page was treated as a placeholder**"
assert anchor in s, "anchor 24 missing"

section = """
25. **Explicit stop list: nine hosts that were investigated and are not worth
    another round.** Each one was probed with the current binary, the reason is
    the same class the earlier sweeps recorded, and closing them is a decision
    rather than a missing capability. Re-open one only if its site changes.

    | host | what happens | why we stop |
    |---|---|---|
    | `yurinekoz.com` | lists chapters, reader yields 0 pages | image list is fetched after hydration; no `images`/`pages` array in SSR |
    | `renascans.net` | lists 56..64, 0 reader pages | same client-rendered reader |
    | `philiascans.org` | 0 pages | same, plus 403 on burst |
    | `nuviatoon.org` | 40 chapters via DOM anchors, 0 reader pages | `/comics/<slug>/chapter/<n>` works but the image API is unknown |
    | `kawaiimanga.org` | `hasPart` gives absolute reader URLs, 0 images | reader calls `POST /api/ad-attempt` on an external host; needs a runtime |
    | `platinumlilyscan.com` | 1 chapter, `pageCount 49`, `pages: []` | payload declares pages it does not carry |
    | `toongrab.com` | refuses: "20 payload entries, 32 visible anchors" | payload truncated to the newest 20 of 373; completeness cannot be proven |
    | `astramanga.org` | "no chapters with a usable URL and number" | series page has no chapter array at all |
    | `nuviatoon.org`-class `nexusscanlation.com` | connection reset on burst | transport-level block; single fetch succeeds, batch does not |

    Yield context, so this list is not mistaken for laziness: the last full sweep
    probed 1,312 remaining domains and produced 8 LIVE (0.6 %). Continuing the
    tail costs hours per source while the matrix already carries 222 LIVE sites
    and 215 at L8. The recommendation is to spend the next round on the first-use
    path instead, and that is what the Windows re-check below covers.

26. **Windows first-use path re-checked against the shipped candidate.** The
    docs audit found the quick start was the most likely place for a Windows
    user to give up; after the corrections, the README block and the install
    page were executed verbatim from a fresh directory with the published
    binary (not a repo build), and the transcript is recorded in
    `docs/mvp2/install/install-verification.md`. `--version`, `sites`,
    `search -x`, a chapter download into a path with a space, and
    `verify-cbz.exe` all run from the page's own commands.
"""

s = s.rstrip("\n") + "\n" + section
p.write_text(s, encoding="utf-8")
print("appended stop list to docs/mvp2/remaining-issues.md")
