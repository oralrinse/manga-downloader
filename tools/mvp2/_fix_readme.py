#!/usr/bin/env python3
"""One-off: bring the repository README's counts in line with the real binary."""
import pathlib

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
readme = REPO / "README.md"
text = readme.read_text(encoding="utf-8")

edits = [
    (
        "- **[88 supported sites](#supported-sites)**, from big aggregators to small\n  scanlation groups.",
        "- **[59 adapters](#supported-sites)**: 52 site-specific implementations, three\n"
        "  generic runtimes and four declarative profile families, from big aggregators\n"
        "  to small scanlation groups.",
    ),
    (
        "Manga Downloader currently supports **88 sites**, from big aggregators like\nMangaDex, MangaFire or MangaPark to individual scanlation groups:",
        "Manga Downloader ships **59 adapters** today: 52 site-specific ones, plus\n"
        "`plain-html` (CSS-selector table), `tcb` (domain-agnostic Madara) and four\n"
        "declarative profile families (madara, mangareader, mangathemesia, foolslide).\n"
        "The list below is the adapter list; `manga-downloader sites` is the\n"
        "authoritative catalog of what was actually verified:\n\n"
        "from big aggregators like MangaDex, MangaFire or MangaPark to individual\n"
        "scanlation groups:",
    ),
    (
        "manga-downloader sites                  # 49 native + 4 declarative families",
        "manga-downloader sites                  # 284 catalog rows, 59 adapters\n"
        "manga-downloader sites --content-rating all --status verified\n"
        "                                        # filters: rating, status, language, adapter",
    ),
]

missing = []
for old, new in edits:
    if old not in text:
        missing.append(old.splitlines()[0][:60])
        continue
    text = text.replace(old, new, 1)

if missing:
    raise SystemExit("anchor not found: " + "; ".join(missing))
readme.write_text(text, encoding="utf-8")
print("README counts updated")
