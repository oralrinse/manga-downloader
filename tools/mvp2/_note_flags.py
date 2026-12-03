#!/usr/bin/env python3
"""One-off: record the flag behaviour verified on the release candidate."""
import pathlib

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
path = REPO / "docs/mvp2/product-results.md"
text = path.read_text(encoding="utf-8")

anchor = """- Ranges support `1,3-5,7`, reversed `4-2`, decimals (`24.3`), and a whole-series
  run with confirmation (`-y`).
"""
assert anchor in text, "range paragraph not found"

addition = anchor + """
Verified on the release candidate against a live source (`manwauu.cc`,
`https://manwauu.cc/comic/94789`, 25 chapters):

| command | result |
|---|---|
| `<series> 1-2 -f cbz` | exit 0, `Selected 2 of 25 listed chapter(s): 1-2`, two archives |
| `<series> 1-2 -f cbz -b` | exit 0, one `… 1-2 - bundle.cbz`, `verify-cbz OK` |
| `<series> 1 -f cbz --convert-images none` | exit 0, archive keeps the site's 60 `webp` entries |
| `<series> 1 -f cbz --convert-images webp` | exit 0, the same 60 pages become `jpg` |
| `<series> 1 -f cbz --convert-images jpeg` | exit 1, `valid formats are "avif", "webp" or "none"` |

The last row is worth reading twice: `--convert-images` names the **source**
formats to convert, not the output format. With the default `avif` an AVIF
chapter is turned into JPEG for e-readers; `webp` does the same for WebP pages;
`none` keeps the originals. It is not a target-format switch, and the error
message says so.
"""
text = text.replace(anchor, addition, 1)
path.write_text(text, encoding="utf-8")
print("flag behaviour recorded")
