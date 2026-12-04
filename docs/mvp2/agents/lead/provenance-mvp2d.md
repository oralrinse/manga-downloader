# `mvp2d-20261204` evidence provenance

The six downloads promoted in round `mvp2d-20261204` were produced by an
evidence binary that cannot be named by the commit it was built from, because
the code it exercised was still uncommitted when the runs were made. This page
records the exact chain so the claim stays checkable.

- **Base commit:** `db2e784` (`docs(mvp2): account for the sites left after the
  strike-off list`). That is what the six raw ledger rows carry in `git_head`.
- **Working-tree delta on top of it:** the changes described in
  [engineering.md](../../engineering.md) §11 — `grabber/flight.go`
  (`FlightChapters`), `grabber/nextflight.go`, `grabber/tcb.go`
  (`window.getChaptersUrl` paging), `grabber/registry.go` plus its two golden
  tests, `grabber/plainhtml.go` (two selector entries), `grabber/site.go`, and
  `tools/site-matrix/gen_matrix.py` / `tools/mvp2/make_sums.py`.
- **Evidence binary:** `/tmp/md-codex`, sha256
  `6990d55013103b69e9ffe68ee54b1e3a67c793d758601e4166c31c5ef3a10e15`,
  built with `CGO_ENABLED=0 go build -tags nodynamic`.
- **What those changes became:** the same commit that ships this page. The Go
  diff of that commit against `db2e784` is exactly the delta above; nothing in
  it was edited after the six runs, and the six archives were re-hashed from
  disk by `tools/mvp2/promote_pair.py` (which refuses unless run1 == run2 and
  both `verify-cbz` runs exit 0).

Verify with:

```bash
git log --oneline -1
git diff --stat db2e784 HEAD -- '*.go'
sha256sum artifacts/manga-downloader-cbz/mvp2d-20261204/*.cbz
```
