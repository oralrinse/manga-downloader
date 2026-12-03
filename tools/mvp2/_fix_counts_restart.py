#!/usr/bin/env python3
"""Update the adapter/site counts after the three restarted adapters landed.

Asserts every anchor; fails rather than writing a stale count.
"""
import sys


def patch(path, pairs):
    with open(path, encoding="utf-8") as fh:
        text = fh.read()
    for old, new in pairs:
        n = text.count(old)
        if n == 0:
            sys.exit(f"{path}: anchor not found: {old[:120]}")
        text = text.replace(old, new)
    with open(path, "w", encoding="utf-8") as fh:
        fh.write(text)
    print(f"patched {path}")


patch(
    "README.md",
    [
        ("- **[59 adapters](#supported-sites)**: 52 site-specific implementations, three",
         "- **[62 adapters](#supported-sites)**: 55 site-specific implementations, three"),
        ("Manga Downloader ships **59 adapters** today: 52 site-specific ones, plus",
         "Manga Downloader ships **62 adapters** today: 55 site-specific ones, plus"),
        ("manga-downloader sites                  # 284 catalog rows, 59 adapters",
         "manga-downloader sites                  # 292 catalog rows, 62 adapters"),
    ],
)

patch(
    "docs/mvp2/install/install.md",
    [
        ("static index of 3627 known sites, while `sites` lists the 59 adapters this",
         "static index of 3627 known sites, while `sites` lists the 62 adapters this"),
        ("| `Site not recognised` and exit 1 | The URL does not match any of the 59 adapters. Check `sites`. |",
         "| `Site not recognised` and exit 1 | The URL does not match any of the 62 adapters. Check `sites`. |"),
        ("| `sites` | 0 | 59 adapters |", "| `sites` | 0 | 62 adapters |"),
    ],
)

patch(
    "docs/mvp2/product-results.md",
    [
        ("- **284 sites** with the repository's evidence file present, **105** in an",
         "- **292 sites** with the repository's evidence file present, **105** in an"),
    ],
)

print("done")
