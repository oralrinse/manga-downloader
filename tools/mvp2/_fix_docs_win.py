#!/usr/bin/env python3
"""Fold the two Windows-acceptance defects and their fixes into the docs."""
import pathlib
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def patch(rel, pairs):
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    for old, new in pairs:
        if old not in t:
            sys.exit("anchor missing in %s: %r" % (rel, old[:80]))
        t = t.replace(old, new, 1)
    p.write_text(t, encoding="utf-8")
    print("patched", rel)


patch(
    "docs/mvp2/product-results.md",
    [
        (
            "- No universal search.",
            """- Output names are sanitised for every platform, including the user's
  template **literal** text: `-t '{{.Series}}: {{.Title}}'` no longer puts a
  colon (or `* ? < > | "`) into a file name and fail at creation time. A
  Windows-native acceptance run found that only the substituted parts used to be
  sanitised, so a literal in the template could reach the filesystem and leave a
  zero-byte residue; the rendered path is now sanitised segment by segment, with
  `..` refused so a template cannot escape the output directory.
- `-x/--proxy` is a persistent flag: `search` accepts and applies it, instead of
  rejecting it with `unknown shorthand flag: 'x' in -x` while the root help
  promised it was "used for all requests". The config-file proxy remains
  download-scoped; on `search` the flag is the only source.
- No universal search.""",
        ),
    ],
)

patch(
    "docs/mvp2/engineering.md",
    [
        (
            "### A packaging defect this round found and fixed",
            """### The Windows acceptance run's two defects

`docs/mvp2/agents/codex/win/` records a Windows-native walk of the shipped
candidate (41 PASS / 3 FAIL / 1 NOT-TESTED). Two of the failures were code
defects and are fixed:

- `cmd/root.go:910` registered `-x/--proxy` with `rootCmd.Flags()`, a *local*
  flag, so `search` rejected it (`unknown shorthand flag: 'x' in -x`) even
  though the root help calls it "used for all requests", and `cmd/search.go`
  never applied a proxy at all. The flag is now persistent, and the apply path
  is a single `applyProxy()` helper called by both `runRoot` and `search`.
  Tests: `cmd/search_proxy_test.go` (flag binds from a subcommand, an
  unsupported scheme is refused, no flag is a no-op).
- `packer/filename.go` sanitised only the substituted template *parts*, so a
  literal `:*?` typed into `-t` reached file creation, failed with Windows'
  `The parameter is incorrect` and left a zero-byte residue. `NewFilenameFromTemplate`
  now sanitises the rendered path segment by segment (`SanitizeFilenamePath`,
  which also drops `.`/`..`). Tests: `packer/filename_path_test.go` (literal
  text sanitised, subdirectories preserved, escapes refused, all-illegal
  fallback). Verified on Windows: `-t '{{.Series}} 😀 :*? {{.Number}}'` now
  writes `女友是触手怪 😀 ;_¿ 1.cbz`, exit 0, one real file.

The third FAIL was input drift in the acceptance brief (it quoted 285/218/211
while the tree had advanced to 286/219/212), not a product defect; exit code 3
remains NOT-TESTED because no safe mixed-success range was available.

### A packaging defect this round found and fixed""",
        ),
    ],
)

patch(
    "docs/mvp2/README.md",
    [
        (
            "- Independent audit: [`audit/final-audit.md`](audit/final-audit.md)",
            "- Windows-native acceptance: [`agents/codex/win/report.md`](agents/codex/win/report.md)\n- Independent audit: [`audit/final-audit.md`](audit/final-audit.md)",
        ),
    ],
)
print("done")
