import pathlib
import sys

p = pathlib.Path("README.md")
t = p.read_text(encoding="utf-8")

old = """~~~bash
manga-downloader https://mangadex.org/title/a1c7c817-4e59-43b7-9365-09675a149a6f/one-piece 1-10
~~~

That's it — you get `One Piece 0001 - Romance Dawn.cbz` and nine more files in
the current folder. Everything below is optional refinement."""

new = """~~~bash
# Linux / macOS
manga-downloader https://mangadex.org/title/a1c7c817-4e59-43b7-9365-09675a149a6f/one-piece 1-10
~~~

~~~powershell
# Windows (PowerShell): the shipped file name, and `.\` because it is not on PATH
.\\manga-downloader-windows-amd64.exe https://mangadex.org/title/a1c7c817-4e59-43b7-9365-09675a149a6f/one-piece 1-10
~~~

That's it — the CBZ files land in the current folder (use `-o` to pick another
directory). Everything below is optional refinement."""

if old not in t:
    sys.exit("README quick-start anchor missing")
t = t.replace(old, new, 1)

old2 = """- **[63 adapters](#supported-sites)**: 55 site-specific implementations, three
  generic runtimes and four declarative profile families, from big aggregators
  to small scanlation groups."""
new2 = """- **[63 adapters](#supported-sites)**: 56 site-specific implementations, three
  generic runtimes and four declarative profile families, from big aggregators
  to small scanlation groups (`status` prints the exact split for a build)."""
if old2 not in t:
    sys.exit("README adapter bullet anchor missing")
t = t.replace(old2, new2, 1)

p.write_text(t, encoding="utf-8")
print("README quick start and adapter bullet updated")
