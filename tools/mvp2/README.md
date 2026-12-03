# tools/mvp2 — what each tool is for, and which ones are safe to rerun

The round started with a small fleet of agents; several died mid-task and the
Lead finished their work. That left a trail of one-off scripts. This file is the
index the audit asked for (`remaining-issues.md` #20): a one-off is either a
**reporter**, a **documented patch** that refuses to run when its anchor moved,
or a **state mutator** that must not be run casually.

The permanent tools are the first group. Everything under "one-off" is kept
because it is the reproduction trail for a specific commit — not because it is
part of the product.

Agent scratch that contains `.go` files must live in a directory whose name
starts with `_` (or outside the module). Go ignores `_`-prefixed directories, so
a partial `tcb.go` snapshot kept as a `-overlay` input cannot be compiled as a
package: `docs/mvp2/agents/madara2/_patched/` is the example, and
`tools/mvp2/_quarantine_overlays.py` is the move that fixed the `undefined:
Grabber` build break it caused.

## Permanent tools

| tool | what it does | safe to rerun |
|---|---|---|
| `build_queue.py` | builds `docs/mvp2/queue.csv` from inventory + matrix + raw ledgers | yes, deterministic |
| `ledger.py` | folds queue + every `agents/*/results.jsonl` into `remaining-ledger.csv`; canonical raw rows outrank agent rows | yes, deterministic |
| `report_numbers.py` | prints every number the reports quote; round comes from `gen_matrix.py` | yes, read-only |
| `sweep2.py` | probes a homepage, runs one chapter, proves L8, streams `results.jsonl` | yes, skips finished domains |
| `promote_sweep.py` | promotes sweep rows to the raw ledgers after re-hashing and verifying | yes, idempotent per host |
| `promote_pair.py` | promotes one site from two run directories (refuses mismatched or unverified pairs) | yes, refuses duplicates |
| `promote_matrix.py` | re-publishes the MVP evidence as a matrix round | yes, re-hashes first |
| `dedupe.py` | flags ALIAS / DUPLICATE / MULTI_AGENT candidates | yes, read-only |
| `regress.sh` | re-downloads recorded sources and compares whole-archive sha256 | yes, reads the raw ledgers |
| `make_sums.py` | writes and verifies `docs/mvp2/SHA256SUMS.txt` (`--check`) | yes |
| `update_install.py` | rewrites the install hash table, manifest and a numbered acceptance section for a candidate | yes, re-hashes the artifacts |
| `backfill_ledger.py` | fills missing `adapter`/`timestamp` in raw ledgers by re-identifying the series URL | mutates raw ledgers, refuses to guess |
| `identify/main.go` | prints which adapter claims a URL | yes, read-only |
| `data/` | catalogue/identity/stats builders plus `verify_claims.py` | yes, deterministic since `data_stamp()` |

## One-off: reporters (read-only)

- `_aliases.py`, `_lives.py` — print the sites that an agent recorded as ALIAS
  or LIVE. Kept because they were used to audit those claims.

## One-off: documented patches (assert their anchors, fail loudly)

These rewrite documents and refuse to run when the anchor text is gone, which is
what makes them safe to keep. They are historical: re-running one now is a no-op
or an error, never a silent edit.

`_fix_counts_restart.py`, `_fix_docs_audit.py`, `_fix_docs_audit2.py`,
`_fix_docs_audit3.py`, `_fix_docs_restart.py`, `_fix_jjmhw_provenance.py`,
`_fix_provenance.py`, `_fix_rc_provenance.py`, `_fix_readme.py`,
`_fix_readme2.py`, `_fix_readme_ledger.py`, `_fix_supported.py`,
`_note_flags.py`, `_note_readfairytail.py`, `_patch_claims.py`,
`_patch_ledger.py`, `_patch_numbers.py`, `_patch_sweep.py`,
`_rebuild_build_matrix.py`, `_rewrite_install_section12.py`,
`_update_numbers.py`, `_update_numbers_final.py`.

## One-off: state mutators (do not run without reading)

| script | what it changes |
|---|---|
| `_drop_mirrors.py` | removes promoted rows from `docs/site-integration/raw/*` and moves their CBZ under `mirrors/` — it was used to demote `natsu.id` and `hentai20.ink` |
| `_manwa_promote.py` | appends the MANWA download/regression/archive rows (superseded by `promote_pair.py`) |
| `_fix_archive_csv.py` | rewrites the `cbz-archive-*.csv` column layout |
| `_revert_flatcard.py` | removes the rejected flat-card placeholder rule from `downloader/` (already applied; it would fail today) |
| `_mw_check.sh` | runs `verify-cbz` over a directory of archives |
| `_tcb_regress.sh` | re-downloads the recorded Tcb sites and prints pages/bytes/sha |

## Superseded installers

`_update_install.py`, `_update_install_final.py`, `_update_install_rc3.py` and
`_update_install_rc5.py` were replaced by `update_install.py`, which derives the
hashes instead of embedding them. They were removed in the round that added the
permanent tool; the git history still carries them.
