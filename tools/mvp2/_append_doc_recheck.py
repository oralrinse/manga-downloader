import pathlib
import sys

p = pathlib.Path("docs/mvp2/install/install-verification.md")
t = p.read_text(encoding="utf-8")

anchor = "## Not exercised on this candidate\n"
if anchor not in t:
    sys.exit("anchor missing")

section = """## Documentation re-check (Lead, after the docs audit)

`docs/mvp2/agents/codex/docs-audit/report.md` executed the install and quick-start
pages verbatim and found 7 wrong statements. The pages were corrected; these are
the corrected commands, re-run on Windows/amd64 against this candidate from a
fresh folder holding only the two shipped executables, with a throwaway
`USERPROFILE`:

| documented command | result |
|---|---|
| `& $exe --version` | exit 0, `Version: 119734f (v1.9.8-mvp2)` |
| `& $exe sites` (no evidence matrix present) | exit 0, `131 site(s) · identified 131` — rows are identified, not verified, exactly as the page now says |
| `& $exe search '女友是触手怪' --site zaimanhua -n 2 -x http://127.0.0.1:10808` | exit 0, one hit with its series URL |
| `.\\manga-downloader-windows-amd64.exe <mangadex one-piece> 1-10` (README quick start) | exit 0, ten CBZ files in the current folder, 7,317,072 + 3,501,922 + … bytes |
| `& $exe <zaimanhua series> 1 -f cbz -o (Join-Path $env:TEMP 'mvp2-out')` | exit 0, `Selected 1 of 19 listed chapter(s): 1`, one CBZ saved |
| `$cbz = (Get-ChildItem -LiteralPath $out -Filter *.cbz | Select-Object -First 1).FullName; & .\\verify-cbz.exe $cbz` | exit 0, `OK …` |

Two remaining wording corrections came out of that run: the README's example file
name is `One Piece 1 - Chapter 0001 Romance dawn.cbz` (the number is not
zero-padded in that position), and a download-only installation cannot claim the
`verified` column without an evidence matrix.

"""

t = t.replace(anchor, section + anchor, 1)
p.write_text(t, encoding="utf-8")
print("install-verification.md updated")
