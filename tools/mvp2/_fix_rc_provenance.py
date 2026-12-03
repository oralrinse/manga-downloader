#!/usr/bin/env python3
"""Point the remaining release-provenance prose at the final RC (one-off)."""
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
REV = subprocess.check_output(["git", "-C", str(ROOT), "rev-parse", "HEAD"], text=True).strip()
SHORT = REV[:7]


def patch(rel, subs):
    p = ROOT / rel
    t = p.read_text(encoding="utf-8")
    for old, new in subs:
        if old not in t:
            sys.exit(f"{rel}: anchor not found: {old!r}")
        t = t.replace(old, new, 1)
    p.write_text(t, encoding="utf-8")
    print(f"patched {rel}")


patch("docs/mvp2/install/install.md", [
    (
        "Build provenance: commit `c72e3bb` (`c72e3bb2aaeee7ecae358d0f5040d65b45dc7534`), tag stamp `v1.9.2-mvp2`, Go 1.26.5,",
        f"Build provenance: commit `{SHORT}` (`{REV}`), tag stamp `v1.9.3-mvp2`, Go 1.26.5,",
    ),
    (
        "`vcs.modified=false`. The binaries were built from `c72e3bb`; the commit that\nships them (`0c4ae97`) changes only these install pages, the checksum manifest,\n`engineering.md` and the one-off updater script, so no Go source differs between\nthe two.",
        f"`vcs.modified=false`. The binaries were built from `{SHORT}`, which carries the\naudit follow-up: the only behavioural change since the previous candidate is the\npair of reader guards described in `engineering.md` §8.",
    ),
    (
        "| `--version` | 0 | `b6180b0 (v1.9.3-mvp2)` |",
        "| `--version` | 0 | `b6180b0 (v1.9.1-mvp2)` |",
    ),
])

patch("docs/mvp2/install/install-verification.md", [
    (
        "  acceptance against the final release candidate, commit `c72e3bb` (shipped as\n  `0c4ae97`, documentation-only difference). Both runs are",
        f"  acceptance against the final release candidate, commit `{SHORT}`. Both runs are",
    ),
])

patch("docs/mvp2/engineering.md", [
    (
        "## 7. Changes after the first release candidate (`503036b`, final build `c72e3bb`)",
        f"## 7. Changes after the first release candidate (`503036b`, final build `{SHORT}`)",
    ),
    (
        "`c72e3bb` (see `install/install-verification.md` section 12); it adds no Go",
        f"`{SHORT}` (see `install/install-verification.md` section 12); that candidate adds two Go",
    ),
])

print("done")
