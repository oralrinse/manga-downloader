#!/usr/bin/env python3
"""Add a -proxy flag to tools/site-probe (diagnostic tool only, not business code)."""
from pathlib import Path

p = Path("tools/site-probe/main.go")
s = p.read_text(encoding="utf-8")

if "mangahttp" not in s:
    s = s.replace(
        '\t"github.com/elboletaire/manga-downloader/grabber"',
        '\t"github.com/elboletaire/manga-downloader/grabber"\n\tmangahttp "github.com/elboletaire/manga-downloader/http"',
        1,
    )

if '-proxy' not in s:
    s = s.replace(
        '\t\tlimitN  = flag.Int("limit", 5, "max candidates per page in -discover mode")',
        '\t\tlimitN  = flag.Int("limit", 5, "max candidates per page in -discover mode")\n'
        '\t\tproxy   = flag.String("proxy", "", "route every probe through this proxy (http://host:port or socks5h://host:port)")',
        1,
    )
    s = s.replace(
        "\tflag.Parse()",
        '\tflag.Parse()\n\n'
        '\tif *proxy != "" {\n'
        '\t\tif err := mangahttp.SetProxy(*proxy); err != nil {\n'
        '\t\t\tfmt.Fprintln(os.Stderr, "invalid -proxy:", err)\n'
        '\t\t\tos.Exit(2)\n'
        '\t\t}\n'
        '\t}',
        1,
    )

p.write_text(s, encoding="utf-8")
print("patched", p)
