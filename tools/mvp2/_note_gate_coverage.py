#!/usr/bin/env python3
"""Record the gate's extended family coverage in engineering.md and the baseline."""
import pathlib

eng = pathlib.Path("docs/mvp2/engineering.md")
s = eng.read_text(encoding="utf-8")
assert "## 12." in s, "engineering.md has no section 12"
section = """
### 14. Regression gate now covers the two declarative profile families

The gate's default set was one site per native/generic adapter family, which left
`profile-mangareader` and the declarative Madara profile uncovered even though
they are the adapters behind several LIVE rows. Two rows were added, both
re-verified this session against the archives the matrix cites:

| host | adapter family | pages | bytes | sha256 |
|---|---|---:|---:|---|
| `komiku.org` | `profile-mangareader` | 56 | 3,535,850 | `f1c8e8198f9e7861` |
| `mangaread.org` | declarative Madara profile | 33 | 19,232,957 | `24343f730877aa2c` |

Both are pinned in `tools/mvp2/regress.sh` (`PINNED`) rather than looked up by
host, because `komiku.org` has four archived series and the p14..p18 rows for
`mangaread.org` predate the `chapter` field — a newest-wins lookup would pair a
series URL with another series' hash. The gate is now 14 sites and still runs in
about four minutes with `--jobs 4`.

Keyoapp stays outside the gate on purpose: its only archived series
(`kewnscans.org`, `Bitter Side Cranberries`) is 80 pages / 240 MB in one chapter,
which would dominate the gate's bandwidth for one adapter. It remains covered by
`grabber/registry_test.go`, and a manual run is recorded here: with
`-C 6 -r 3 --timeout 10m` it produced 80 pages / 239,789,431 B /
`d0034fe5a3599f9d`, i.e. the site grew since its p18 archive (31 pages), so its
matrix hash is historical rather than a regression baseline.
"""
eng.write_text(s.rstrip("\n") + "\n" + section, encoding="utf-8")
print("appended engineering.md section 14")

base = pathlib.Path("docs/mvp2/plan-repair-baseline.md")
b = base.read_text(encoding="utf-8")
assert "## " in b
add = """
## Gate coverage after the first repair round

The default set is 14 sites: one per native/generic adapter family plus the two
declarative profile families (`komiku.org` for `profile-mangareader`,
`mangaread.org` for declarative Madara). Every expected hash is pinned in
`tools/mvp2/regress.sh`; a missing evidence row or a `SKIP` fails the gate.

Not covered, with reasons instead of silence:

- **Keyoapp** — its only archived series is 80 pages / 240 MB in a single
  chapter; too heavy for a gate. `grabber/registry_test.go` keeps the wiring and
  the manual run is recorded in `engineering.md` §14.
- **Profile families that need user state** (`pornhwaz.com` via an enabled
  `profile-madara`) — enabling a profile mutates `~/.config/manga-downloader/
  profiles.json`, so it is not something a gate should do implicitly. The
  command is in `product-results.md`.
"""
base.write_text(b.rstrip("\n") + "\n" + add, encoding="utf-8")
print("appended plan-repair-baseline.md coverage note")
