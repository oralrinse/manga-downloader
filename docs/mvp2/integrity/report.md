# Download integrity (MVP2): short chapters, placeholder cards, resume, partial failures

Scope: `downloader/`, `packer/`, `tools/verify-cbz/` (the last one because work item 1
names it; it is outside the originally assigned directories, flagged in the hand-off).
All behaviour changes below have offline Go tests. Live checks are evidence, not tests.

Working tree note: HEAD at the time of writing is `d8e52de "feat(mvp2): queue the
remaining candidates and publish the MVP round"`, shared with other agents whose
changes are also uncommitted. Nothing here was committed. My changed files:

```
 M downloader/fetch.go            ?? downloader/fetch_transform_test.go
 M downloader/validate.go         ?? downloader/validate_card_test.go
 M packer/cbz.go                  ?? packer/short.go
 M packer/pack.go                 ?? packer/short_test.go
 M tools/verify-cbz/main.go
 M tools/verify-cbz/main_test.go
```

Evidence binary: `CGO_ENABLED=0 /home/larva/.local/go/bin/go build -tags nodynamic -o /tmp/md-int .`
Live site: `toonhunter.com`, series `onlyfans-fangko-ok` chapter 1 (2 real pages),
proxy `http://127.0.0.1:10808`.

| item | current behaviour before | evidence | change | tests | residual risk |
|---|---|---|---|---|---|
| 1 short chapters | `verify-cbz` default `MinPages=3` rejects every 2-page chapter; a genuine toonhunter chapter fails with `only 2 image entries, expected at least 3` | the chapter page embeds `ts_reader.run({... "sources":[{"source":"Server 1","images":[a.jpg,b.jpg]}]})`: the site's own reader lists exactly 2 images; the downloaded archive holds exactly those 2 | packer writes a ZIP comment `mangadl-short:v1 pages=2 declared=2` **only** when the reader list, the page URL list and the packed files all have the same length; `verify-cbz` accepts a below-minimum archive only from that comment, only at the default minimum, and only when the comment matches the entry count | `packer/short_test.go`, `tools/verify-cbz/main_test.go` (short-chapter tests) | a site that under-declares its own reader cannot be caught without a second independent page-count source (needs grabber work); bundles intentionally carry no evidence |
| 2 placeholder cards | the 12x12 uniform sampler only sees "one colour"; a flat card with legible text on it decoded as uniform-free and was accepted | fixture `textCardImage(640,960)`: #f4f4f2 background, three dark text rows at 45–60 % height; on unpatched HEAD `ValidateImage` returned nil (`validate_card_test.go:57: a text/logo placeholder card was accepted as a manga page`) | `flatCardProblem`: modal background + ink mask; reject when the image is ≥90 % one background colour and its ink is a small inset (≤75 % width, ≤35 % height) horizontally centred with nothing touching the 3 % border | `downloader/validate_card_test.go` (reject card; keep gradient, 1600x1000 spread, border-ink page, real webp) | AVIF is decoded only to `DecodeConfig` (no pixel pass), so an AVIF text card still passes; a card with >8 % ink or ink reaching the border can pass; a genuinely flat page whose only content is a small centred panel would be rejected (none in fixtures) |
| 3 resume / duplicates | `--resume` skipped an existing archive without ever reading it; a truncated CBZ was silently kept and counted as done; a rerun without `--resume` relied on the filename template | live run a–d below | none in this item: `packer.VerifyCBZ` already read every entry to EOF; the quarantine path already existed in `cmd/root.go`; the live runs prove it now behaves correctly | existing `packer/resume_test.go`, `cmd` resume tests | quarantine keeps damaged files forever (by design, never deleted) |
| 4 error semantics | `FetchChapterContext` trusted `PagesCount` against `len(Pages)` (an adapter that drops URLs archives a short chapter as success); `FetchFile` never re-checked bytes produced by `Page.Transform`; `ArchiveCBZ` accepted zero-length entries | the only production `Transform` (`grabber/mangadenizi.go:112`) can return an empty body; `grabber/tcb.go` swallows per-page fetch errors and shrinks `PagesCount` (read-only, request below) | (a) reject `PagesCount>0 && PagesCount != len(Pages)` before any request; (b) re-validate transform output (empty → permanent, non-image → retryable); (c) refuse to pack an empty page; the CLI prints success only after packing succeeds | `downloader/fetch_transform_test.go`, `packer/short_test.go` (`TestArchiveCBZRejectsEmptyPageData`) | `grabber/tcb.go` still hides lost pages; only the Lead can fix that |

## 1. Short-chapter policy (precise)

1. The default minimum stays `MinPages = 3`. `verify-cbz` applies it to every archive
   that does not carry evidence (below). Nothing was lowered globally.
2. A chapter archive may carry the ZIP comment `mangadl-short:v1 pages=<N> declared=<N>`.
   It is minted by `packer.ShortChapterComment` only when **all** of these hold:
   - the chapter object is present and `PagesCount > 0`;
   - `len(chapter.Pages) == len(files) == PagesCount` (the reader list, the URL list and
     what was actually downloaded agree);
   - every file is non-nil, non-empty and its bytes sniff as a known image format.
   If any page was dropped (inline ad strip, placeholder card, transform loss) the
   lengths no longer agree and no evidence is written. Bundles never carry it.
3. `verify-cbz` (`shortChapterVerdict`) accepts fewer entries than the minimum only when:
   - the default was not raised (`*minPages <= MinPages`; `-min-pages 4` still refuses);
   - the comment parses as exactly `pages=N declared=N` with `N > 0`;
   - `N` equals the number of image entries in the archive (checked against actual
     entries, so a hand-edited comment cannot excuse missing pages).
   A malformed comment, or one whose number disagrees with the entries, is a failure.
4. There is no per-site allowlist and no site-specific rule. The evidence is per archive,
   minted from the same reader payload that produced the page list; a second independent
   fetch of the reader page is not needed for the accepted case (the reader JSON is the
   page-count field required by the task) and was not implemented, because the downloader
   cannot make a second request at pack time without a grabber change.
5. Live proof: 2-page archive passes with
   `OK   ... (short chapter: 2 page(s), declared by the site reader)`; an archive of the
   same shape without evidence still fails with `only 2 image entries, expected at least 3`.

## 2. Placeholder cards (both directions)

Reproduced: the card fixture (`textCardImage`) was accepted before the fix. The fixture is
synthetic because there is no image sample to borrow: `docs/site-integration/squads/**/fixtures`
and `docs/mvp/squads/**` contain only `.md/.html/.json/.jsonl/.csv/.js/.sh/.log/.xml/.py/.go`
files, no PNG/JPEG/WebP pages. After the fix:

```
--- PASS: TestValidateImageRejectsTextPlaceholderCard      (640x960 card, 3 text rows)
    --- PASS: TestValidateImageKeepsRealPagesAfterCardRule/gradient_page
    --- PASS: TestValidateImageKeepsRealPagesAfterCardRule/double-page_spread
    --- PASS: TestValidateImageKeepsRealPagesAfterCardRule/sparse_page_with_border_ink
    --- PASS: TestValidateImageKeepsRealPagesAfterCardRule/real_webp_page_fixture
```

The pre-existing contracts still hold: solid white page → `uniform-colour placeholder`,
fully transparent → `fully transparent placeholder`, and a mostly-white credits page with
a bottom 60 px black strip is accepted (its ink touches the page border, so the card rule
does not fire). Unusual real shapes exercised: 1600x1000 double-page spread, 445x640 jpeg,
banner-shaped 928x60 rejected as ad strip, 64x64 rejected as placeholder-sized.

Rule summary: after the uniform check passes, `flatCardProblem` samples at most 256 px per
axis, takes the modal 4-bit colour bucket as background, marks a sample as ink when any
channel is >24 away, and rejects as a placeholder card when background share ≥ 90 %,
ink share is between 0.05 % and 8 %, and the ink bounding box is inside the 3 % border,
≤ 75 % of the width, ≤ 35 % of the height, horizontally centred within 12 %, vertical
centre within 25–75 %. Error class carries the dimensions and the share, e.g.
`flat placeholder card (640x960): 3% of the image is one background colour holding only
a small centred inset of text or a logo, i.e. a site placeholder card`.

## 3. Resume and duplicates: live commands and results

One site, one chapter, archives 173,788 B each. Working dir `/tmp/mdr5`.

(a) **valid CBZ skipped on rerun** (`--resume`):

```
/tmp/md-int -x http://127.0.0.1:10808 -r 1 -o /tmp/mdr5/out \
  "https://toonhunter.com/manga/onlyfans-fangko-ok/" 1-1
→ EXIT=0  - saved file Onlyfans[Fangko_ok]น้องฟาง 1 - ตอนที่ 1.cbz
  sha256 44b639ae7b45300277d54865eed0d1cb4ed6472187505da58a036ffcece9c9ec
/tmp/md-int --resume ... (same URL/range)
→ EXIT=0
  - ตอนที่ 1: already archived, skipping (Onlyfans[Fangko_ok]น้องฟาง 1 - ตอนที่ 1.cbz)
  1 of 1 chapters were already archived and were skipped (--resume)
  same sha256, same mtime 17:27:08.063341902, file untouched
```

(b) **truncated CBZ quarantined and re-downloaded** (`--resume` after `truncate -s 50000`):

```
- ตอนที่ 1: existing archive was damaged (archive is corrupt:
  ...: zip: not a valid zip file); moved it to
  Onlyfans[Fangko_ok]น้องฟาง 1 - ตอนที่ 1.cbz.corrupt and downloading it again
- saved file Onlyfans[Fangko_ok]น้องฟาง 1 - ตอนที่ 1.cbz
EXIT=0; out/*.cbz.corrupt = 50000 B (kept, not deleted); new .cbz = 173788 B,
sha256 44b639ae…; verify-cbz → OK (short chapter: 2 page(s), declared by the site reader)
```

Same with a CRC-corrupt (not truncated) archive — flipped one byte at offset 2000:

```
existing archive was damaged (archive is corrupt: ...: entry "000.jpg":
zip: checksum error); moved it to ....cbz.corrupt and downloading it again
```

(c) **interrupted download never leaves a successful partial**:

```
timeout -s INT 3.5 /tmp/md-int ... 1-1
→ Selected 1 of 20 listed chapter(s): 1
  - error downloading page 2: cancelled
  - error downloading chapter ตอนที่ 1: cancelled

  Interrupted: no incomplete archive was kept
  (timeout exit 124; out/ empty)
timeout -s KILL 3.5 ... → EXIT=137, out/ empty (no .cbz, no .part)
then a normal rerun → EXIT=0, one 173788 B archive, sha256 44b639ae…, verify-cbz OK
```

(There is no on-disk partial download to resume: pages are held in memory, and the archive
is written to a temp file and hard-linked into place only after it verifies. A SIGKILL
during the pack step could leave a `.<name>.part-*` temp file; nothing publishes it as a
CBZ. Not observed live, covered structurally by `packer/cbz_atomic_test.go`.)

(d) **rerun does not overwrite a valid archive** (no `--resume`):

```
- saved file Onlyfans[Fangko_ok]น้องฟาง 1 - ตอนที่ 1 v2.cbz
EXIT=0; both files 173788 B; original sha256 unchanged; v2 also verify-cbz OK
```

The filename template versions the second copy (`{{.Version}}` → `v2`); the existing
valid archive is never replaced.

## 4. Error semantics

- `FetchChapterContext` now refuses to start when the adapter declares a page count and
  lists a different number of page URLs:
  `chapter %q declares %d pages but listed %d page URLs: pages were lost before download`.
  Zero requests are made in that case (`TestFetchChapterRejectsDeclaredPageCountMismatch`).
- `FetchFile` re-validates `Page.Transform` output, because those bytes are what gets
  packed: empty body → permanent error `page transform produced an empty body` (no retry,
  the transform is deterministic); invalid image → retryable
  `page transform produced an unusable image: %w`.
- `ArchiveCBZ` refuses an entry with no data (`entry %q has no data: refusing to pack an
  empty page`) and never publishes a file when verification or the comment check fails.
- The CLI's success line (`- saved file …`) is printed only from the branch where
  `packer.PackSingle` returned nil; a failed chapter prints `- error creating archive …`
  and is counted as a failure. Live: the interrupted run printed
  `Interrupted: no incomplete archive was kept` and no saved-file line.
- Residual, **outside my ownership**: `grabber/tcb.go` `FetchChapter` prints a warning and
  `continue`s on a page fetch/parse error, then returns `PagesCount: int64(len(pages))`,
  i.e. it shrinks the declared count to the pages it managed to parse. The downloader can
  no longer see that a page was lost. Precise request for the Lead:
  in `grabber/tcb.go`, on a per-page failure either return an error for the chapter or
  keep a separate `DeclaredPages` value; do not overwrite the count with `len(pages)`.

## Verification (exact tails)

```
$ gofmt -l downloader packer tools/verify-cbz
(no output)
$ go vet ./downloader/... ./packer/... ./tools/verify-cbz/
VET_EXIT=0
$ CGO_ENABLED=0 go test ./downloader/... ./packer/... ./tools/verify-cbz/ -count=1
ok .../downloader        4.974s
ok .../packer            1.328s
ok .../packer/imgfmt     0.004s
ok .../tools/verify-cbz  2.086s
TEST_EXIT=0
$ CGO_ENABLED=1 go test -race ./downloader/... -count=1
ok .../downloader        53.832s
RACE_EXIT=0
```

Build: `CGO_ENABLED=0 /home/larva/.local/go/bin/go build -tags nodynamic -o /tmp/md-int .`
→ BUILD_OK. `unzip` is not installed in WSL (`bash: unzip: command not found`); used
`python3`'s `zipfile`/Go tests instead (benign).

## Residual risk / follow-ups

1. `grabber/tcb.go` page-swallow (request above) — the one known path where a truncated
   chapter can still look complete. Not fixable from `downloader/`.
2. AVIF pages get no pixel-level placeholder check (only size, banner shape, dimensions);
   the card hole remains for AVIF. Extending it means fully decoding AVIF, a cost decision.
3. A site that both under-declares its reader list and serves fewer pages than it has is
   indistinguishable from a genuinely short chapter without a second independent source
   (e.g. re-fetching the reader page and requiring a different field to agree). This is the
   boundary the item asked to make explicit rather than to hide.
4. The card rule can reject a legitimate page that is almost entirely flat background with
   only a small centred panel. No such page exists in the fixtures (real credits pages,
   spreads, border-ink pages pass); if one appears, the ink-share ceiling (8 %) and bbox
   caps are the knobs.
5. Damaged archives are moved to `<name>.cbz.corrupt` (then `.corrupt-2` …) and kept
   forever; that is the existing quarantine design, not changed here.
