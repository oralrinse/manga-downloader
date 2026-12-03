#!/usr/bin/env python3
"""One-off: fix the README wording introduced by the count update."""
import pathlib

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
readme = REPO / "README.md"
text = readme.read_text(encoding="utf-8")

old = (
    "The list below is the adapter list; `manga-downloader sites` is the\n"
    "authoritative catalog of what was actually verified:\n\n"
    "from big aggregators like MangaDex, MangaFire or MangaPark to individual\n"
    "scanlation groups:"
)
new = (
    "The list below is the upstream site list this client grew from, kept because\n"
    "it documents the sites people actually use; `manga-downloader sites` is the\n"
    "authoritative catalog for this build, because it is generated from the\n"
    "verification matrix rather than maintained by hand."
)
assert old in text, "README supported-sites preamble not found"
readme.write_text(text.replace(old, new, 1), encoding="utf-8")
print("README wording fixed")
