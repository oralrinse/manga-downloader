# P22 — Verification record

Everything below was executed, not inferred. Runs happened on 2026-12-02 from
the repository at the commit named in each section; the binary for every run was
built from a clean clone of `HEAD` by `two-runs.py` (build cache keyed by the
commit), so a run can never exercise uncommitted code.

## 1. End-to-end downloads (L7) and two-run reproducibility (L8)

`two-runs.py --round p22-2026-12-02 <host> <series url> <chapter>`, one clean
clone, one build, two runs into separate directories, each CBZ verified with
`tools/verify-cbz -min-pages 1`, then whole-archive SHA-256 and every-entry
comparison.

| site | network | run1 | run2 | page hashes differing | verify | archive |
|---|---|---|---|---|---|---|
| utoon.us | direct | 29 pages / 7,180,828 B / `c7f1f8464dba…` | same | 0 | 0 / 0 | `utoon-us-c7f1f8464dba.cbz` |
| s2read.com | proxy (`127.0.0.1:10808`) | 7 pages / 2,410,824 B / `dfb1a7e88644…` | same | 0 | 0 / 0 | `s2read-com-dfb1a7e88644.cbz` |
| omegascans.org | proxy | 9 pages / 32,739,882 B / `db7d3b7e2c72…` | same | 0 | 0 / 0 | `omegascans-org-db7d3b7e2c72.cbz` |

Full hashes:

- utoon.us `c7f1f8464dba6356a882bd068b248f62b0e43937f017ce0c04f3fe4a569d6087`
- s2read.com `dfb1a7e88644b1aa06388dc1daedbf0fdeadff807cf79da6602d0c674cb2ebcd`
- omegascans.org `db7d3b7e2c722edd4ed542fbaada0755bed2c1ab28ff681549ac74503972ceb8`

Independent confirmation of the omegascans adapter: a manual single download
(`/tmp/p22/md-os -x http://127.0.0.1:10808 "https://omegascans.org/series/get-out" 20`)
produced a CBZ with the identical 32,739,882 bytes and SHA-256 `db7d3b7e2c72…`,
verified OK, 9 entries (`000.jpg` … `008.jpg`).

Row records: `docs/site-integration/raw/downloads-p22-2026-12-02.jsonl`,
`cbz-archive-p22-2026-12-02.csv`, `regression-p22-2026-12-02.jsonl`.
Archives: `artifacts/manga-downloader-cbz/p22-20261202/`.

## 2. Fixture tests

`grabber/omegascans_test.go` (5 tests, all pass, run with `-count=1`):

| test | pins |
|---|---|
| `TestOmegascansFlightImages` | 14 ordered, unique page URLs from the real chapter-1 HTML; first page `/01-`, last `/14-`, chapter dir `/1786465945658-an6ldr/` |
| `TestOmegascansPaywalledChapterIsAnError` | the paywalled chapter-21 payload has no images ⇒ `FlightImages` returns an error (never an empty chapter) |
| `TestFlightImagesInlineArray` | inline `"images":[…]` shape; empty array is an error |
| `TestOmegascansSeriesPage` | `series_id` recovered from the escaped flight payload; title `Get Out!` |
| `TestOmegascansChaptersFromAPI` | 21 API rows ⇒ 20 free chapters (newest first, `chapter-20` first), 1 paid skipped; after `free_at` all 21 |

`profile/store_test.go` gained two tests for the regression found during the
spot checks:

- `TestOverlayAcceptsBundleEnabledProfileWithoutStoreEvidence` — a curated,
  bundle-enabled record must not make a store without an entry for it fail;
- `TestOverlayStillRequiresEvidenceForStoreEnabled` — a store that enables a
  profile without evidence must still fail with `no evidence trail`.

`grabber/registry_test.go` golden order and `grabber/regression_matrix_test.go`
native count were bumped deliberately (54 → 55 entries, 50 → 51 native).

## 3. Full regression

From `HEAD` after the fixes:

```
gofmt -l grabber profile cmd     -> (empty)
go vet ./...                     -> clean
go test ./... -count=1           -> ok: catalog, cmd, downloader, grabber, http,
                                    internal/integration, packer, packer/imgfmt,
                                    profile, ranges, tools/verify-cbz
go test -race ./grabber ./profile ./http ./packer ./downloader ./cmd -count=1
                                 -> all ok (grabber 8.0 s, downloader 51.2 s, …)
```

Cross-platform builds (`CGO_ENABLED=0 go build -tags nodynamic`):
`linux/amd64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`,
`windows/arm64` — all ok.

## 4. Old-site spot checks (regression on live sites)

One chapter per pre-existing adapter family, binary built from `HEAD`, each CBZ
verified with `-min-pages 1`.

| site | family exercised | pages | bytes | sha256 (12) | verify |
|---|---|---|---|---|---|
| drakecomic.net | `rscComic` + shared flight helpers | 35 | 8,756,955 | `1fd10402e374` | 0 |
| kaynscan.org | `rscComic` + shared flight helpers | 8 | 9,745,627 | `d5c0a8a50c03` | 0 |
| madarascans.net | Madara family (profile) | 24 | 27,637,749 | `fb4db50bdb3e` | 0 |
| komiku.org | MangaReader family + override (store) | 56 | 3,535,850 | `f1c8e8198f9e` | 0 |
| guya.moe | TCB (native) | 19 | 6,145,626 | `c3c4a65a368a` | 0 |

Notes: `drakecomic` and `madarascans` reproduce their earlier P21 archives
byte-for-byte (`1fd10402e374…`, `fb4db50bdb3e…`), which is the strongest form of
"nothing broke". `komiku` reproduces P21's `f1c8e8198f9e…`. `guya` chapter 1 was
refused by image validation (page 5 is a uniform-colour placeholder served with
HTTP 200) — the validator working as designed; chapter 2 downloaded and verified
cleanly, which is why the table lists chapter 2.

## 5. Defect found and fixed during P22

**Symptom:** after enabling a curated record in `sites-v1.json`, `komiku.org`
(activated through the local profile store) became `Site not recognised`, i.e.
the whole store failed to load.

**Cause:** `profile/store.go` required an evidence trail for *every* enabled
profile in the merged bundle, including profiles enabled by the shipped bundle.
A curated record has its provenance in the bundle, not in the local store, so the
store was rejected and all store decisions (including komiku's override) were
dropped.

**Fix:** evidence is now required only for a profile the store itself enables
(`d.Enabled != nil && *d.Enabled`), `profile/store.go:200` region; two tests pin
both halves. After the fix, komiku downloads again and reproduces its P21 hash.

**Symptom 2:** `TestAdapterRegistryGoldenOrder` failed because the registry
gained an adapter (54 → 55). That test exists to force a deliberate update; the
golden list now contains `omegascans` in its real position.

**Probe-level finding, not a product defect:** `utoon.us` had been classified
UNREACHABLE in an earlier round because the probe did not follow
`301 / → /en/ → www.` — the adapter and the site were fine all along.

## 6. Matrix gate

`python3 tools/site-matrix/gen_matrix.py --check` → exit 0, `matrix is up to
date`. Generated summary:

```
rows: 155
LIVE_DOWNLOAD_VERIFIED (any recorded round): 88
  by round: p15=1, p16=2, p18=22, p19=20, p20=19, p21=21, p22=3
LIVE_HISTORICAL_2026-11-29: 22
BLOCKED: 24  PARTIAL: 0  IDENTIFIED: 0  UNREACHABLE: 20
L8: 86   distinct CBZ hashes among L7 rows: 85
```

`p22-2026-12-02` added `utoon.us` (was LIVE_HISTORICAL → current), `s2read.com`
(was IDENTIFIED) and `omegascans.org` (new row); `IDENTIFIED` went 1 → 0 because
`s2read.com` was the last one.

## 7. What was *not* verified

- `procomic.net`: every public payload observed carries 3 pages per chapter —
  preview only, so no full-chapter download exists to verify.
- `linkmanga.com`, `taiyo.moe`: blocked by Cloudflare challenge / login wall
  (external), no download attempted beyond the documented probes.
- `omegascans.org` paywall boundary: the newest chapter is paid; the adapter
  skips it and the test pins the skip, but no "paid chapter becomes free later"
  re-download was executed (only the pure-function clock test).

## 8. Corrections after the independent audit

The read-only audit (`audits/manga-downloader-p22-20261202/audit/final-audit.md`,
verdict: substantiated) raised five P3 metadata/labelling defects. Disposition:

| finding | disposition |
|---|---|
| `regression-p22…jsonl` said "two clean-clone builds" while the tool does one clean-clone build per HEAD and two runs | corrected in all three p22 rows; `two-runs.py` now emits the accurate method string, and `adapter` is an explicit `--adapter` argument instead of a hardcoded "plain-html (theme family)" |
| `sites-v1.json` provenance pointed at a non-existent `docs/p22/s2read.md` | corrected to `docs/p22/site-reports/s2read-com.md` and `docs/p22/verification.md` |
| `final-report.md` labelled procomic "BLOCKED (preview)" and taiyo "BLOCKED (login)" although their own reports call them downloadable/technically-feasible | relabelled "NOT VERIFIED (preview-limited)" and "NOT VERIFIED (login wall, API open)" |
| `matrix-summary.txt` category counts summed to 154 of 155 rows (one ALIAS row uncounted) | the summary now prints `ALIAS: 1`, so the categories sum to `rows` |
| p22 download records carried the boilerplate adapter "plain-html (theme family)" for sites that use a native adapter or a Madara profile | corrected to `native (utoon)`, `madara (profile)`, `native (omegascans)`; matrix regenerated and `--check` green |

Measurements (page counts, byte sizes, archives, hashes) were not touched — only
record metadata. `gen_matrix.py --check` exits 0 after the correction.

