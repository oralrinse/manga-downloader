# Repair round baseline (P0)

Recorded before touching `grabber/flight.go` or `grabber/nextflight.go`, so that a
later regression has a fixed point to compare against.

## Tree

| item | value |
|---|---|
| commit | see `git log -1 --format=%H` at the time of the run (round start: `8eb1596`) |
| branch | `ai/rework`, not pushed |
| worktree | clean at round start |

## Shared-surface gate (the reason this baseline exists)

`Flight` and `Tcb` share `nextFlightStream` and `extractBalancedJSON`, and the
`tcb` labels account for 49 of the 219 LIVE rows. The gate below re-downloads one
representative per adapter family and compares the whole-archive sha256 against
the archive the matrix cites.

```
bash tools/mvp2/regress.sh --jobs 4 /tmp/md18 /tmp/gate-p0
```

Result, 2026-12-04, binary `/tmp/md18` built from `8eb1596`:

| site | adapter family | result | sha16 |
|---|---|---|---|
| manwauu.cc | manwa | SAME | `73bb582783d22e6f` |
| jjmhw.cc | jjmhw | SAME | `0c0f369b28845361` |
| flash-manga.net | tcb | SAME | `b302db802826ede3` |
| inu-manga.net | tcb | SAME | `5e58896860e50754` |
| mangadrama.com | plain-html (curated) | SAME | `087a79c1c0a2d882` |
| hentaimanga.me | plain-html (curated) | SAME | `c0d173c4e31bb578` |
| manhwabuddy.com | tcb | SAME | `d1a535b82df0ab92` |
| zazamanga.com | tcb (slash-less slug) | SAME | `4419cfeb7456e594` |
| asuratoons.info | nextflight | SAME | `0f025824e115d66a` |
| readfairytail.com | readfairy | SAME | `a045528de5ec0dcd` |
| webtoonoku.org | webtoonoku | SAME | `97c5e5b2c0aa3289` |
| tonarinoyj.jp | tonarinoyj | SAME | `e5c29cbe155e8bd3` |

`regression: 12 checked, 0 failure(s), 0 skipped` — exit 0. This is now the
default set of the gate, so the families are covered by construction rather than
by whoever remembers to name them.

## Numbers at round start

| metric | value |
|---|---|
| matrix rows | 286 |
| LIVE rows | 219 (GENERAL 176 / ADULT 39 / UNKNOWN 4) |
| L8 | 212 |
| distinct LIVE CBZ | 213 |
| distinct CBZ, all rows | 235 |
| ledger rows | 3,379 |
| ledger unprocessed | 0 |
| ledger LIVE | 228 (L7 119, L8 67, other 42) |

## What this baseline does not cover

- `profile-madara` / `keyoapp` / other native families have no row in the default
  set yet; they are listed in `docs/mvp2/remaining-issues.md` as gate gaps rather
  than silently assumed healthy.
- The gate proves byte stability, not site liveness: a `DIFF` needs a human
  verdict (site changed content vs product defect).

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
