import pathlib
import re
import sys

ROOT = pathlib.Path(".")

# ---------------------------------------------------------------- install.md
p = ROOT / "docs/mvp2/install/install.md"
t = p.read_text(encoding="utf-8")
before = t

t = t.replace(
    "| verify-cbz Linux x86-64 | `verify-cbz-linux-amd64` | 12959993 |",
    "| verify-cbz Linux x86-64 | `verify-cbz` | 12959993 |",
)
t = t.replace(
    "| verify-cbz Windows x86-64 | `verify-cbz-windows-amd64.exe` | 13419520 |",
    "| verify-cbz Windows x86-64 | `verify-cbz.exe` | 13419520 |",
)
t = t.replace(
    "`verify-cbz-linux-amd64` (`8dcda62c69a958a11843378f42fc0d3c6c84ac04e156bad22bfa14d2c0b6cc9e`)\nand `verify-cbz-windows-amd64.exe`",
    "`verify-cbz` (`8dcda62c69a958a11843378f42fc0d3c6c84ac04e156bad22bfa14d2c0b6cc9e`)\nand `verify-cbz.exe`",
)
t = t.replace(
    "and `verify-cbz-windows-amd64.exe` (`0fbbd58a41c04c87a5a3913286b8c69396952bdef616465382cf1c63fb823507`).",
    "and `verify-cbz.exe` (`0fbbd58a41c04c87a5a3913286b8c69396952bdef616465382cf1c63fb823507`).",
)
t = t.replace(
    "| `Site not recognised` and exit 1 | The URL does not match any of the 62 adapters. Check `sites`. |",
    "| `Site not recognised` and exit 1 | The URL does not match any adapter in this build (`status` prints how many it carries). Check `sites`. |",
)
t = t.replace("| `sites` | 0 | 62 adapters |", "| `sites` | 0 | site rows, not adapters |")

# ---------------------------------------------------------------- README.md
r = ROOT / "README.md"
rt = r.read_text(encoding="utf-8")
rt = rt.replace(
    "Manga Downloader ships **62 adapters** today: 55 site-specific ones, plus",
    "Manga Downloader ships **63 adapters** today: 56 site-specific ones, plus",
)
rt = rt.replace(
    "manga-downloader sites                  # 292 catalog rows, 62 adapters",
    "manga-downloader sites                  # catalog rows (no adapter count)",
)

if t == before:
    sys.exit("install.md unchanged — anchors stale")
p.write_text(t, encoding="utf-8")
r.write_text(rt, encoding="utf-8")

# ---------------------------------------------- install-verification.md note
v = ROOT / "docs/mvp2/install/install-verification.md"
vt = v.read_text(encoding="utf-8")
anchor = "## 16. Release candidate `119734f`\n"
note = (
    "> Sections 1–15 are transcripts of earlier candidates and keep the names and\n"
    "> directories those candidates shipped (`mvp2-dist/`, `verify-cbz-windows-amd64.exe`,\n"
    "> `clean-run/`). The artefacts published from section 16 on use the plain names\n"
    "> `verify-cbz` and `verify-cbz.exe`; use the table at the top of `install.md`.\n\n"
)
if anchor not in vt:
    sys.exit("install-verification anchor missing")
vt = vt.replace(anchor, note + anchor, 1)
v.write_text(vt, encoding="utf-8")
print("install.md, README.md, install-verification.md updated")
