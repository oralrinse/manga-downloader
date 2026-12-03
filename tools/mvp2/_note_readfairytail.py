#!/usr/bin/env python3
"""One-off: record what the readfairytail network really looks like."""
import pathlib

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
path = REPO / "docs/mvp2/remaining-issues.md"
text = path.read_text(encoding="utf-8")

anchor = """15. **`lectovela.com` apex is `DEAD`, `leer.lectovela.com` serves content.**"""
assert anchor in text, "anchor item 15 not found"

item = """16. **The readfairytail network is a client-rendered site, not a missing
    selector.** The sweep agent reported 588 chapter anchors and 159 static
    `cdn.readfairytail.com` images, implying a cheap fix. Checked by hand on
    2026-12-03: the homepage's "chapter anchors" are direct
    `/chapter/<slug>-chapter-N/` links to *chapters*, not a series listing;
    the real series page is `https://ww9.readfairytail.com/manga/<slug>/` (200,
    232 KB) and it contains the title (`h1`) but **no chapter list** — the payload
    is loaded by a Vite bundle (`/build/assets/site-*.js`), and the two obvious
    endpoints (`/manga/<slug>/chapters/`, `/api/manga/<slug>/chapters`) both 404.
    Chapter pages themselves are cheap (`img.js-page` with plain `src`), so this
    is one JSON endpoint away from being a thin adapter; without it the site needs
    a JS runtime for the chapter list, which is more than one source is worth
    today. Recorded so the next round does not re-derive it.
"""
text = text.replace(anchor, item + anchor, 1)
path.write_text(text, encoding="utf-8")
print("readfairytail finding recorded")
