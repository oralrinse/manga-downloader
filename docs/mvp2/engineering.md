# mvp2 — engineering results

Production changes, tests, builds and agent results for this round. Everything
below was executed; nothing is quoted from an earlier round without saying so.

## 1. Commits (all local, none pushed)

```
763c72c fix(mvp2): serialise progress writes, accept --content-rating all and show L8 evidence
e132ff1 chore(mvp2): publish the mvp2 round in the matrix generator
345acd2 feat(mvp2): record the MANWA and sweep sources, retry sweeps at real chapters, show L8 evidence
5bf1eec feat(mvp2): identify adapters, backfill evidence metadata and sweep the remaining C2 rows
5abce79 fix(mvp2): fail a Tcb chapter that lost reader pages, and only mark genuinely short archives
96220d1 feat(mvp2): add the jjmhw and MANWA native adapters
a19d84e feat(mvp2): site directory, config precedence, typed exit codes and clearer identification errors
04f8756 fix(mvp2): validate transform output, refuse page loss, and let verify-cbz accept reader-declared short chapters
d8e52de feat(mvp2): queue the remaining candidates and publish the MVP round
```

31 Go files changed, +4,610 / −99 against `b6180b0` (the MVP commit), plus the
Python tooling under `tools/mvp2/` and the `docs/mvp2/` evidence set.

## 2. Production changes and why

### Flight series and Madara pagination (mvp2d)

- `FlightChapters` reads the first usable list in key order
  (`chapters`, `initialChapters`, `episodes`, `capitulos`, `hasPart`).
  It preserves numeric spelling, ignores RSC reference entries, and resolves
  ID-only entries with templates from the object that supplies the list.
- `NextFlight` is limited to the 20 bucket-b hosts. It checks chapter lists
  against deduplicated series links and stops on explicit truncation or a
  substantial gap. Reader extraction supports ordered page arrays and
  selected reader images. The older, more specific adapters keep priority
  and NextFlight runs before the generic PlainHTML fallback. Oremanga
  gives priority to its verified PlainHTML route.
- `Tcb` still uses AJAX HTML and series DOM rows first. A Madara series with
  an empty DOM list and a declared `window.getChaptersUrl` uses the public
  JSON endpoint, passing the series URL as Referer. It walks `data.last_page`
  and fails the entire listing if a page or its rows are missing.
- Go and live CLI verification are pending. See the
  [mvp2d report](agents/codex/t1/report.md).

### Download engine (`downloader/`)

- **Validate after the transform, not before** (`fetch.go`). A page whose bytes
  are produced by a `Transform` (MANWA's AES-256 decryption) was being checked
  as ciphertext, so it was always rejected. `fetchFileOnce(params, validate
  bool)` now lets the caller skip validation when a transform follows, and the
  transformed output is validated where it is produced: empty → permanent
  `page transform produced an empty body`; unusable → retryable
  `page transform produced an unusable image: %w`.
- **Fetch Metadata headers for page images** (`fetch.go`). `media.mangarama.com.ua`
  answered 403 to every request that lacked `Sec-Fetch-Site: same-site`,
  `Sec-Fetch-Dest: image`, `Sec-Fetch-Mode: no-cors`; with them it served the
  page. These are browser request metadata, not a challenge: no cookie, token,
  JavaScript or captcha is involved. Test: `fetch_accept_test.go`
  `TestFetchChapterSendsFetchMetadataHeaders`.
- **A page that cannot be read now fails the chapter** (`grabber/tcb.go`). The
  Tcb adapter printed a warning and `continue`d on a per-page failure, then
  reported `PagesCount = len(pages)` — a silently short archive that verified
  clean. It now counts lost pages and refuses:
  `chapter %q: %d of %d reader page(s) could not be read; refusing to archive a chapter with missing pages`.
  Tests: `TestTcbFetchChapterRefusesMissingPages`, `TestTcbFetchChapterReadsEveryPage`.
- **Flat-card rejection was reverted.** The integrity agent proposed rejecting
  images that are ≥90 % one colour with a small centred inset. `ErrPlaceholder`
  means "skip this page and still succeed", so a legitimate white page with a
  centred "To be continued" would have been deleted from the chapter while the
  download reported success. That is a false kill, which the brief forbids, so
  the rule and its test were removed (`tools/mvp2/_revert_flatcard.py`). The
  P24 note about placeholder cards remains a documented hole, not a "fix".

### Packing and verification (`packer/`, `tools/verify-cbz/`)

- **Reader-declared short chapters** (`packer/short.go`, `packer/cbz.go`,
  `tools/verify-cbz/main.go`). A genuinely 2-page chapter is now accepted via a
  zip comment `mangadl-short:v1 pages=N declared=N`, minted only when the reader
  declared that exact page count, and honoured by `verify-cbz` only at the
  default `-min-pages` and only when `N` equals the real image-entry count. The
  global 3-page minimum is unchanged; raising `-min-pages` disables the
  exception. `ShortChapterMinimum = 3` keeps ordinary archives from carrying the
  marker at all (it used to add 37 bytes to every archive for no reason).
- **Zero-length entries are refused**, and the archive comment is verified by
  reopening the finished file.

### CLI (`cmd/`)

- **Site directory `sites`** (`cmd/sites.go`, 745 lines): merges the adapter
  registry, the embedded catalogue and the matrix into one row per canonical
  domain, with `--adapter`, `--content-rating` (incl. `all`), `--language`,
  `--status`, `--json`, `--evidence-csv`. Verification state distinguishes
  `verified` / `historical` / `blocked` / `unreachable` / `alias` / `identified`,
  and a site with `l8=yes` shows `L8` rather than the matrix's older `L7`.
- **Config file with one precedence rule** (`cmd/config.go`): flag > env
  (`MANGA_DOWNLOADER_*`) > file > default; unknown keys rejected by name; a
  proxy URL carrying credentials is refused from the file.
- **Typed failures** (`cmd/errors.go`): access denied / not found / rate limited
  / server error / timeout / cancellation, each with its own message; exit codes
  0 / 3 / 1 / 130 are a documented contract.
- **Concurrent progress writes serialised** (`cmd/root.go`). Chapter workers each
  print a "saved file" line; `fmt.Fprintf` on a shared writer is not atomic, so
  `-race` caught interleaved writes (and corruption for any non-file writer).
  `printProgress` now holds a mutex. Found by the race suite, fixed, re-verified.

### Adapters (`grabber/`)

- **MANWA** (`manwa.go`, 388 lines): public chapter API, 168 chapters, AES-256-CBC
  → WebP, five hostnames. 60-page chapter verified twice.
- **久久 / jjmhw** (`jjmhw.go`, 293 lines): five hostnames, `/book/<id>` series,
  inline ad-strip skipping. 220-page chapter verified twice.
- Both registered in `registry.go` with tests; the native-adapter count in
  `regression_matrix_test.go` moved 54 → 55.

## 3. Tests

`gofmt -l content catalog cmd downloader grabber packer profile tools/verify-cbz`
→ empty; `go vet ./...` → clean;
`CGO_ENABLED=0 go test ./... -count=1` → all packages ok;
`CGO_ENABLED=1 go test -race ./... -count=1` → all packages ok.

The race suite is what found the progress-writer defect above; before the fix
`cmd` reported

```
WARNING: DATA RACE
Write at … cmd.runRoot.func6() … cmd/root.go:688
```

and after the fix `go test -race ./cmd/ -count=1` is `ok 7.574s`. One other
timing-sensitive test (`TestFetchChapterCancelsSiblingsOnPageError`) was
investigated in the MVP round and shown to fail under full-package load with and
without the changes; it is pre-existing and is not papered over.

New test files this round: `cmd/config_test.go`, `cmd/errors_test.go`,
`cmd/selection_test.go`, `cmd/sites_test.go`, `downloader/fetch_transform_test.go`,
`grabber/jjmhw_test.go`, `grabber/manwa_test.go`, `grabber/tcb_manhva_test.go`,
`packer/short_test.go`, `tools/verify-cbz/main_test.go`.

## 4. Builds and clean-environment acceptance

Built twice from independent `git archive` clones, `-trimpath -tags nodynamic
CGO_ENABLED=0`, so the worktree can never leak into a release binary.

| target | size | sha256 (RC at `e132ff1`) |
|---|---:|---|
| linux/amd64 | 27,635,631 | `bf38c878467d57e3ec30084d437fa1c60bdd802aa24064cb5f6661c1e3b53a6a` |
| linux/arm64 | 26,178,169 | `b2eb8d95b6a283539f7febff4f42b122f3f17deb07e7ee162c7fa39a6b1120ac` |
| windows/amd64 | 28,333,056 | `9919fe3a3f28af0b36cf098a9f9cd0bed6e07dd2f550f1e6443e775b1d4dd877` |
| verify-cbz linux | 9,845,013 | `2bd2f98d23cb0d30dd0ae5edead81d53f39b3ee7ee1cbdab16e25357e3ddf0db` |
| verify-cbz windows | 10,246,656 | `ab6d5e103b2490923999b94acf9fb486e2a12f8c5c02da99e8fe78469c1a8a1a` |

Final RC hashes are regenerated at the delivery commit; `docs/mvp2/install/`
holds the authoritative manifest and `SHA256SUMS.txt` covers it.

Clean-environment run (empty `HOME`, `env -i`, cwd outside the repo, no profile
store, no matrix file):

```
$ manga-downloader --version
Version: e132ff1 (v1.9.2-mvp2)
$ manga-downloader sites | tail -1
105 site(s) · identified 105
$ manga-downloader "https://manwauu.cc/comic/94789" 1 -f cbz -o /tmp/clean2/out -x http://127.0.0.1:10808
Selected 1 of 25 listed chapter(s): 1
- saved file Mr. A's Farm (台版) 1 - 第1话.cbz
$ verify-cbz /tmp/clean2/out/*.cbz
OK   …/Mr. A's Farm (台版) 1 - 第1话.cbz
$ sha256sum …            # 73bb582783d22e6f… — identical to the repo-build evidence
$ manga-downloader <same> 1 --resume
1 of 1 chapters were already archived and were skipped (--resume)
```

`HOME` stayed empty (no config invented itself), and the clean-env archive is
byte-identical to the one certified in the raw ledgers. Windows native run of
the `.exe` passed the same smoke set in the MVP round and produced a CBZ
byte-identical to Linux. **Linux arm64 is build-only: this machine has no
aarch64 emulation, so it was not executed** — stated plainly rather than
implied by a successful cross-build.

## 5. Agent results

| agent | owned files | outcome |
|---|---|---|
| `sweep-family` | `docs/mvp2/agents/sweep-family/` | 200/200 C1 rows classified, 8 archives, 8/8 L8, 2 new independent sources |
| `sweep-probe-a` | `docs/mvp2/agents/sweep-probe-a/` | 733 probed, 90 tested, 8 LIVE (all L8), 64 unrecognised; three parser gaps with evidence |
| `sweep-probe-b` | `docs/mvp2/agents/sweep-probe-b/` | died at 59 results; rows kept, remainder re-run by the Lead |
| `hard-sites` | `grabber/registry.go`, new adapters | jjmhw + MANWA implemented and tested; manhuagui documented blocked; MANWA E2E unblocked by the engine fix |
| `integrity-qa` | `downloader/`, `packer/` | transform validation, short-chapter comment, resume/quarantine proofs; flat-card rule rejected by review |
| `product-cli` | `cmd/` | site directory, config, exit codes, chapter-selection output |
| `data-identity` | `tools/mvp2/data/`, `docs/mvp2/data/` | 3,425 real sources, catalogue reconciliation, mis-join permutation proof, `stats.json` |
| `packaging` | `tools/mvp2/package/`, `docs/mvp2/install/` | reproducible builds, clean-env acceptance, honest arm64 note |
| `verify-l8-c0` (MVP round) | `docs/mvp/verify-l8-final.md` | 12/12 independent verification |
| `auditor-mvp` (MVP round) | `docs/mvp/audit/` | 11 defects, all dispositioned |

Nine agents failed mid-round in one burst (`data-identity`, `unrecognised-triage`,
`sweep-probe-b`, `hard-sites`, `integrity-qa`, `product-cli`, `sweep-probe-a`
among them). Their partial work stayed on disk and was triaged rather than
discarded: the compile error they left (`fetchFileOnce` call/definition
mismatch) was completed, one unsafe change was reverted, and the site sweep was
re-run by the Lead with the chapter-retry fix. The round did not block on any of
them, which is what the brief asked for.

## 6. Tooling added (`tools/mvp2/`)

`build_queue.py` (queue construction), `ledger.py` (closure states),
`promote_sweep.py` (evidence promotion with sha/verify refusal),
`dedupe.py` (alias/duplicate decisions), `sweep2.py` (probe → one chapter →
verify → second run), `backfill_ledger.py` (adapter/timestamp backfill),
`identify/main.go` (adapter identification), `report_numbers.py` (all quoted
numbers), `package/build.sh` (reproducible builds), `data/` (catalogue and
identity reconciliation, with `verify_claims.py` pinning every claim).

None of these write outside `docs/`, `tools/` and the artifacts directory, and
none modify `MangaResources`.

## 7. Changes after the first release candidate (`503036b`, final build `b3d5541`)

The RC was built once the reports were written; the following work landed after
it, in the same branch. The final binaries are built from the closure commit
`b3d5541` (see `install/install-verification.md` section 12); that candidate adds two Go
change, so behaviour is identical to the build that was regression-tested.

- `tools/mvp2/make_sums.py` — the checksum manifest is derived, never
  hand-maintained, and has a `--check` mode that fails on a changed or missing
  file.
- `tools/mvp2/promote_pair.py` — one promotion path for a single site (jjmhw,
  leemiau, doujinx): refuses unless both run directories hold exactly one CBZ,
  the two hashes match, `verify-cbz` exits 0 on both, and the archive slot is
  either empty or already identical.
- `tools/mvp2/regress.sh` — representative regression: it reads each domain's
  series URL, chapter and recorded sha256 out of the raw ledgers, downloads it
  again with the given binary and compares the whole archive.
- `tools/mvp2/data/common.py` — `data_stamp()` replaces `utcnow()` in the
  generated JSON, so `build_all.py` produces byte-identical output on every run
  (a wall-clock `generated_at` had made the checksum manifest unverifiable).
  `build_all.py` now reports `DETERMINISTIC` when run twice.
- `tools/mvp2/ledger.py` — a canonical row in the raw ledgers outranks an agent
  sweep row for the same host, because the archived bytes are the stronger
  claim. `jjmhw.cc` moved from `CLOSED_NO_CHAPTERS` to `CLOSED_LIVE_L8` that way.
- `tools/mvp2/report_numbers.py` — a domain is folded into another only when the
  counterpart also has an archived row; otherwise an entry point whose canonical
  host has no row of its own would silently remove a real source from the count.
- `tools/mvp2/identify/main.go`, `sweep2.py`, `backfill_ledger.py`,
  `build_queue.py` round out the sweep path (queue then probe, chapter,
  independent second run, promotion).

Final gates on the closure commit: `gofmt` clean (except the pre-existing
`docs/site-integration/squads/.../selcheck.go` artifact), `go vet ./...` clean,
`go test ./... -count=1` and `CGO_ENABLED=1 go test -race ./... -count=1` green
on all 17 packages, `python3 -m py_compile` on every tracked tool, `verify-cbz`
38/38 on the archived round CBZ, six representative sites re-downloaded to the
recorded sha256, and `make_sums.py --check` clean.

## 7b. Rebuilding the candidate after the audit

The audit fixes change behaviour, so the release candidate was rebuilt at the
closure commit rather than re-labelled: `2ee697e` differs from the built revision
only in documentation and the checksum manifest. The five artifacts of that
build are listed in `install/install-verification.md` §12, verify in place from
`artifacts/manga-downloader-cbz/mvp2-dist-b3d5541/` (both `sha256sums.txt` and
`build.log` check 5/5), and the shipped binary reproduced seven archived sources
byte for byte plus the MANWA archive on Windows natively.

## 8. Reader guards added after the independent audit

The MVP-2 audit found two ways a truncated chapter could still be archived, both
in the Tcb reader:

- `grabber/tcb.go` used to fall back to the chapter URL as the only page when
  `#single-pager option` produced no URLs. A multi-page reader whose selector we
  failed to parse therefore became a one-page archive with `lostPages == 0`.
  Now the fallback applies only when the page carries no pager element at all;
  a pager that yields no URL is an error (`the reader has a page selector but no
  page URL could be parsed; refusing to archive it as a single page`).
- `manhvaReaderPages` returned `PagesCount = len(apiPages)`, so a truncated API
  response was self-consistent. It now also decodes `pagination.total_pages` and
  refuses when the declared total differs from the number of URLs returned.

Tests: `TestTcbFetchChapterRefusesUnparsedPager` and
`TestManhvaReaderRefusesTruncatedPageList` in `grabber/tcb_manhva_test.go`.
Regression with the rebuilt binary reproduced eight Tcb archives byte for byte
(flash-manga, hotcabaretscan, inu-manga, kanzenin, manhwaddict, hentai1,
nhentaiyaoi, yurionair) and mangarama's manhva path (`ac3dbe7a…`), so the guards
reject only chapters that really lost pages.

`tools/mvp2/regress.sh` also normalises a leading `www.` when it matches evidence
rows, because three P25 rows record `www.hentai1.io` while the operator types the
bare domain; without that the tool printed `SKIP (no recorded series_url)` for
sites that do have archives.

## 9. Restarted subtasks: three adapters and one shared selector

The nine concurrent agents of this round died together at 17:32. Their remaining
work was re-dispatched with disjoint ownership; the Lead kept
`grabber/registry.go` and the golden-order tests. Three tasks finished:

- **`webtoonoku`** (`grabber/webtoonoku.go`, +tests, fixtures in
  `grabber/testdata/webtoonoku/`) — static catalogue: 3,839 `a.chapter-box`
  anchors on one series page, reader pages on two CDNs (JPEG + WebP), no
  referer/cookie challenge.
- **`tonarinoyj`** (`grabber/tonarinoyj.go`, +tests) — there is no series HTML
  page (every `/series/{id}` 404s), so the catalogue is a prev-chain walk over
  static `/episode/{id}.json` documents seeded from `/rss/series/{id}`. Cost is
  one JSON per chapter: a 318-episode series was measured at 285 s, a one-shot
  at 1–2 requests. Only `type:"main"` entries are pages.
- **`readfairy`** (`grabber/readfairy.go`, +tests) — one adapter for
  `readfairytail.com`, `read7deadlysins.com`, `readjujutsukaisen.com`,
  `readkingdom.com`. `Test()` keys on the **requested** host because the apex
  301s to a `ww*` host; the chapter list is scoped to `div.bg-bg-secondary` rows
  (Kingdom has 938 links, one of which is a "History Spoilers" nav item); the
  title comes from `h1.my-3` because the first `<h1>` is the banner; decimal
  slugs (`chapter-082-5`) parse as 82.5.
- **`w-number` selector entry** (`grabber/plainhtml.go`, appended last) plus
  `isLazyPlaceholderSrc`: w85's reader ships 113 `lazy_placeholder.gif` nodes
  whose real URL is in `data-src`, while w14 uses plain `src` with zero
  `data-src`, so the image assignment stays unconditional and only the
  placeholder *preference* is new. Existing entries were proven field-identical
  by `tools/mvp/sel_compare.py`.

Registration is deliberately centralised: the three adapters are declared in
`grabber/registry.go`, mirrored in the `wantAdapterOrder` golden test, and the
native-count assertion moved 55 to 58. Evidence round `mvp2b-20261203` carries
the 7 promoted sources (279 pages, 54,459,713 bytes, all L8), each promoted by
`tools/mvp2/promote_pair.py` after re-hashing both run directories and running
`verify-cbz` on both.

`tools/mvp2/report_numbers.py` now reads `CURRENT_ROUND` from
`tools/site-matrix/gen_matrix.py` instead of carrying its own copy, so a new
evidence round cannot leave the reports quoting the previous round's counts.


## 9b. Recovery round: two generic parser fixes and two new sources

The restarted site lines exposed two defects in shared code rather than in the
sites.

`Tcb.Test()` matched `manga\/(.*)\/$`, which requires a trailing slash, so a
Madara host that serves `/manga/<slug>` and 308-redirects to the slash-less form
never identified — `zazamanga.com` answered "site not recognised" while an
`-overlay` patched build downloaded the same series. The slug is now
`([^/?#]+)` with an optional trailing slash, which also stops
`/manga/<slug>/chapter-1/` from being read as a series called "chapter-1". The
chapter-row lookup accepts `div.wp-manga-chapter` as well as
`li.wp-manga-chapter`, because some skins wrap rows in a div.

`PlainHTML.appendPageImages` concatenated `Grabber.BaseUrl()` with a
reader-relative candidate, and `BaseUrl()` is `scheme://host` with no trailing
slash. `oremanga.net`'s Next.js reader hands back the attribute words `width`,
`height`, `blurhash`, `src`, `saver` and `puzzle` as image candidates, so the old
code requested `https://www.oremanga.netwidth`. Candidates carrying neither a
path separator nor an extension are now dropped with a warning, and real paths go
through `joinImageURL()`.

Both were proved by rebuilding from the commit (`1534841`) and downloading twice
into separate directories: `zazamanga.com` 152 pages / 10,726,030 B
(`4419cfeb7456e594…`, the same sha as the squad's overlay-patched proof) and
`oremanga.net` 120 pages / 24,783,352 B (`6ea731861158f825…`), both `verify-cbz`
exit 0. A nine-site regression over the recorded evidence (flash-manga, hentai1,
jjmhw, mangadrama, manwauu, readfairytail, tonarinoyj, webtoonoku, zazamanga)
reproduced every archive byte for byte.

## 10. Final gate at the shipped tree

Everything below was run on the committed tree, not on a worktree with pending
edits, after the release candidate was published.

- `gofmt -l cmd downloader grabber packer profile catalog content tools` — empty.
- `CGO_ENABLED=0 go vet ./...` — clean; `CGO_ENABLED=0 go test ./... -count=1` —
  every package with tests passes; `CGO_ENABLED=1 go test -race ./... -count=1` —
  exit 0, 15 packages `ok`, no `DATA RACE`.
- `tools/mvp2/regress.sh` with the shipped `linux-amd64` binary re-downloaded
  nine recorded sources and compared whole-archive sha256: 9 checked, 0
  differences (arbxcomix.com, flash-manga.net, hentai1.io, jjmhw.cc,
  manwauu.cc, readfairytail.com, tonarinoyj.jp, w85.thetowerofgod.com,
  webtoonoku.org).
- `tools/verify-cbz` over the round `mvp2b-20261203` archives: 7/7 `OK`.
- `tools/mvp2/data/verify_claims.py` — `all checks passed`; `gen_matrix.py` —
  no changes; `ledger.py` — 219 live, 58 at L8; `report_numbers.py` — round
  `mvp2b-20261203`, matrix 277 / 210 / 203.
- `tools/mvp2/make_sums.py --check` — 532 entries, 0 problems.
- `git diff --stat af36414 d7db486 -- '*.go'` — empty: the candidate's binaries
  and the shipped tree contain the same Go code.

## 11. Handover round (`mvp2d-20261204`): shared Flight decoder, Madara paging, six sources

The implementation session for this round had no WSL (`wsl.exe` returned
`Wsl/Service/CreateInstance/E_ACCESSDENIED`), so it could write code and probe
HTTP but could not run `go`, the downloader or `verify-cbz`. The code was
reviewed and finished here, and every acceptance step below was executed by the
Lead on a build of that commit.

**Code.** `grabber/flight.go` gained `FlightChapters` — a chapter-list decoder over
the Flight payload already joined by `nextFlightStream`, understanding the five
keys the census found (`chapters`, `initialChapters`, `episodes`, `capitulos`,
`hasPart`), numeric strings and decimals (`"29.00"`, `128.2`), id templates, and
RSC references (skipped rather than resolved); an explicit truncation marker
(`chaptersTruncated`) is an error, not a shorter list. `grabber/nextflight.go` is
one adapter over the 20 bucket-b hosts: `Test()` requires a known host plus a
Flight payload plus at least one decodable chapter, `FetchChapter` refuses a
chapter whose reader returned no pages or fewer pages than the entry declares,
and `nextFlightReaderPath` holds per-host route cases. `grabber/tcb.go` gained
`window.getChaptersUrl` paging: when both DOM paths find no rows on a page that
identifies itself as Madara, it walks the declared JSON endpoint page by page,
refuses inconsistent pagination (`last_page` bounds, page-number mismatch, row
counts, duplicate slugs) and rewrites the request host for the
`diamondfansub.com -> zinmanga.art` alias. Native adapter count 55 -> 59
(`nextflight` plus the three from section 9). Two PlainHTML selector entries were
added from the T2 batch (`hentaimanga.me`, `fliptru.com.br`).

**Acceptance actually run here** (binary `/tmp/md-codex`, sha256
`6990d55013103b69e9ffe68ee54b1e3a67c793d758601e4166c31c5ef3a10e15`, built from
`db2e784` plus this round of changes):

- `gofmt -l` — only `grabber/nextflight.go`, then formatted; `go vet ./...` —
  clean; `go build ./...` — OK.
- `go test ./grabber/ -count=1` — ok 25.081s; `go test ./... -count=1` — all
  packages ok; `CGO_ENABLED=1 go test -race ./... -count=1` — exit 0.
- `tools/mvp2/identify` over 23 candidate hosts — the eight planned `nextflight`
  targets identify as `nextflight` except `yaoflix.fit` (no DNS: the working host
  is `yaoflix.nl`); `clanmanhwa.com`, `kunmanga.co.uk` and `zinmanga.net` answered
  403 when probed at the apex and work at `www.`, so that fix is a URL, not code.
- Six sites double-run into separate directories with separate processes; every
  pair has identical page names, identical page count and identical whole-archive
  sha256, and both archives `verify-cbz` exit 0: `asuratoons.info` 14p,
  `mangamori.dev` 66p, `toon-hub.com` 11p, `monomanga.com.tr` 3p,
  `clanmanhwa.com` 95p, `hentaimanga.me` 10p. 199 pages / 63,316,530 bytes.
- Two candidates refused rather than forced: `rocksmanga.com` (a genuinely
  2-page chapter, below the 3-page floor) and `toongrab.com` (`Flight chapter list
  is incomplete: 20 payload entries, 32 visible chapter anchors, 12 unmatched`).
- `gen_matrix.py` — 286 rows / 219 LIVE / 212 L8 / 213 distinct CBZ; `ledger.py` —
  3,379 rows, 0 unprocessed, 228 live, 67 at L8; `data/build_all.py` plus
  `verify_claims.py` — `all checks passed`; `report_numbers.py` — round
  `mvp2d-20261204`, 7 downloads, 7 L8, 260 pages, 75,147,964 bytes.

### The Windows acceptance run's two defects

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

A second run (`docs/mvp2/agents/codex/win2/`, 23 PASS / 1 FAIL / 0 NOT-TESTED)
re-checked both fixes on `43417d4` and closed the one item the first run could
not test: exit code 3 was verified on a real public series (`mundomanhwa.com`,
range `1-2`: two chapters saved, one failed, exit 3). Its single FAIL exposed
the last piece: `-t '{{.Series}}/{{.Number}}'` produced a path whose parent
directory was never created. Both packers now `MkdirAll` it
(`packer/cbz.go`, `packer/raw.go`), covered by `packer/subdir_test.go`, and
`../../` in a template is proven to stay inside the output directory.

The third FAIL was input drift in the acceptance brief (it quoted 285/218/211
while the tree had advanced to 286/219/212), not a product defect; exit code 3
remains NOT-TESTED because no safe mixed-success range was available.

### A packaging defect this round found and fixed

The published candidate directory used WSL symlinks for the friendly file names
(`manga-downloader-windows-amd64.exe` → `windows-amd64/manga-downloader.exe`).
Windows sees such a link as a **0-byte file** and cannot follow it, so the one
name a Windows user is most likely to double-click was unusable while the
hashes all still verified (they were computed through the link). The three
friendly names are now real copies, and `sha256sum -c` still passes on the
subdirectory paths. A future packaging change should create copies, not links.

## 12. A legitimate blank page was being refused (`18b`, in this tree)

`downloader/validate.go` classifies a solid-colour image as a site-side
placeholder. Until now every portrait solid was fatal, which is correct for a
grey "not available" card but wrong for a page that is simply empty: Fairy Tail
chapter 1 on `readfairytail.com` contains one plain white page in the middle of
46 real ones, and the chapter was refused whole — the page-2 rejection was
recorded in the recovery round as an external quirk and left there.

The Windows edge-case audit surfaced it again (a white page in a Guya chapter),
so the rule now separates the two cases: `blankPaper` samples the same 12x12
grid and treats a fully opaque solid whose every channel is at or above
`blankPaperColour = 240` as a legitimate blank page; grey, saturated, black and
any transparent solid stay hard failures. The card and strip rules are
untouched, so `nyxscans.com` cards and `renrensm.com` strips behave as before.

Verified end to end: `readfairytail.com/manga/fairy-tail` chapter 1 now saves a
CBZ of 83 entries, `verify-cbz OK`, and two independent runs produce the same
whole-archive sha256 `d15a6fed932a75a709ccf7ebc61cf5ec3454dd57741e55ddaac1ff0e652f1186`.
Tests: new `downloader/validate_blankpage_test.go` (white and near-white
accepted, light grey still fatal, transparent refused) and
`downloader/validate_test.go` updated — its old "solid white page is a
placeholder" expectation was the behaviour being corrected.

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
