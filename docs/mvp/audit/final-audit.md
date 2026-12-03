# Final independent audit — MVP round `mvp-20261203`

Auditor: `auditor-mvp` (delegated, read-only outside `docs/mvp/audit/`).
Date: 2026-12-03 (Asia/Shanghai). Repo: `H:\PersonalComputerSoftware\Code\repository\manga-downloader`
(WSL `/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader`), branch `ai/rework`,
HEAD `d5eb54a`, working tree dirty only in the files this round touched.
Audited binary: `/tmp/md-mvp-final`, sha256 `21e8d662d7e6025e706f00388c3e6b619092bf7947b72e63f677398566578d32`.
Audit verifier build: `/tmp/verify-cbz-audit` built from the working tree with
`go build -o /tmp/verify-cbz-audit ./tools/verify-cbz`.

Constraint honoured: **no network requests and no downloads were performed.** Everything below was
measured from bytes on disk, Git objects, and local Go tooling. Only this file was written; nothing was
committed, reverted or modified.

---

## 1. Verdict summary

| # | Claim | Verdict |
|---|---|---|
| 1 | `download-evidence.jsonl` + `regression.jsonl` describe archives whose sha256 equals the bytes on disk, both in the run trees and in `artifacts/manga-downloader-cbz/mvp-20261203/` | **CONFIRMED** |
| 2 | Every archive passes `go run ./tools/verify-cbz` | **CONFIRMED** — 12/12 artifacts + 24/24 run-tree archives, exit 0 |
| 3 | `adapter-matrix.csv` and `mvp-sites.csv` agree with the evidence: same 12 domains/adapter/tier, no duplicate, no alias pair counted twice | **CONFIRMED** |
| 4 | `verify-l8-final.md` matches `/tmp/mvp-final/run1` and `run2`: identical entry names, order, page count and whole-archive sha256 for every site | **CONFIRMED** |
| 5 | Code changes are what they claim and nothing more: `Sec-Fetch-*` metadata only, selector-table hoist did not alter existing entries, MANHVA path falls back to DOM | **CONFIRMED for 5a/5b/5d; the 5c premise is WRONG** — `Test()`'s spinner-only Madara acceptance is **not new** (it exists at HEAD, commit `b028f2d`), and it cannot steal Tcb sites anyway (two-pass identification). See §7. |
| 6 | No fake evidence; no page count/hash mismatch; no `l7`/`l8` set for a failed download | **CONFIRMED for the data files**; **WRONG for several prose claims** (`docs/mvp/*.md`): 9-language count, 108read size/language, worklog page total and renrensm hash/size, phantom 11th test. See §8 and §12. |
| 7 | `go vet ./...` and `CGO_ENABLED=0 go test ./... -count=1` pass now | **CONFIRMED** (both exit 0; no `-race` re-run) |
| 8 | The §5 honest-exclusion list is supported by repo evidence | **CONFIRMED for 6 of 7** (hentai20 true with one invalid clause; renrensm true, 20/40 really differ; sleepy/toonhunter/natsu/mycomic consistent). **WRONG for 108read.com** — the stated size and language are both false. See §9. |
| 9 | No half-finished state: no `zz_*`/scratch tests, no debug prints, no TODO claimed as done | **CONFIRMED for code hygiene.** Caveat: the entire `docs/mvp/` tree, both new test files and `tools/mvp/` are untracked; a commit containing only the Go product files would leave the fixtures missing. See S11. |

Overall: the **numeric/archival core of the round reproduces exactly** — 12 domains, 397 pages/run,
101,399,789 bytes, 24 run-tree archives, identical sha256 in three locations, zero `verify-cbz` failures.
The defects are in the **prose around the data**, not in the data itself, plus one small token-leak in the
new Tcb error path. There is no evidence that a verification standard was lowered, that a login/captcha/WAF
was bypassed, or that a failed download was marked L7/L8.

---

## 2. Independently recomputed per-domain hashes and verify results

Whole-file sha256 was computed with WSL `sha256sum` on three independent locations per domain — the
artifact directory, `/tmp/mvp-final/run1/<domain>/*.cbz`, `/tmp/mvp-final/run2/<domain>/*.cbz` — and
compared to `cbz_sha256` / `run2_sha256` in `docs/mvp/download-evidence.jsonl`. All 36 values agree.
Page counts are ZIP entry counts, checked with Python `zipfile`; entry names are `000.<ext>` … `N-1.<ext>`.
`verify-cbz` exit code is the exit of `/tmp/verify-cbz-audit <archive>` (same source as `go run ./tools/verify-cbz`).

| Domain | Adapter | Tier | Pages | Bytes | sha256 (artifact = run1 = run2) | verify exit |
|---|---|---|---|---|---|---|
| flash-manga.net | tcb | C0 | 26 | 15,316,392 | `b302db802826ede36251ac78cee9117b13e8fd665b7c030d5794e242828853ca` | 0 |
| hotcabaretscan.com | tcb | C0 | 21 | 1,699,156 | `dbe8bf9ef309ef6ea3cbedae1bca32ca5c13a3463a6a48ac6a7cf53d7bc347f4` | 0 |
| inu-manga.net | tcb | C0 | 40 | 6,511,185 | `5e58896860e507540bef985ec0cdbf6ec5174233fe99ec983fbedfabf724fd60` | 0 |
| xn--l3c0azab5a2gta.com | tcb | C0 | 53 | 7,783,199 | `500b0cde9f483c5c702d2bd792cbd843bd225a7cdbc0f9d8d0f2afb3d49fe8ed` | 0 |
| arbxcomix.com | tcb | C0 | 46 | 4,517,224 | `51f4108313bfae123c36659d613b06425e22f954576f53e890733932ea984cdb` | 0 |
| asialotuss.com | tcb | C0 | 22 | 5,780,828 | `604326373d3edd589ed56c4d8af291a5ea2ba0b189be011470bbdd29f15ea1e3` | 0 |
| kanzenin.info | tcb | C0 | 10 | 11,067,075 | `36209c72756ba5f93b42cf1b7841471054e13fc4bdae51cce949a66a929c6592` | 0 |
| toomtam-manga.com | tcb | C0 | 18 | 8,300,928 | `96ab9db82f724a0f7e5e0dd7e1ba86aa6ed2627873e7327cd3ebe46904376dc3` | 0 |
| zaimanhua.com | zaimanhua | C0 | 21 | 6,961,725 | `0f6df7363711fba4ac8742acd2412530c81dbdcfff03d30ea6fb63fc2ffa0eff` | 0 |
| twbzmg.com | baozimh | C0 | 36 | 3,203,428 | `898d4920c870aa7e66339c7e80125176e42f6ce1caa78c85e760e6820e15fc57` | 0 |
| mangadrama.com | plain-html | C2 | 17 | 3,898,663 | `087a79c1c0a2d88293bb714e827f3ef4a85e01a6eb92e9015e9ac5c40bada01e` | 0 |
| mangarama.com.ua | tcb | C2 | 87 | 26,359,986 | `ac3dbe7a10e53c924f190cacea628ae722494310b3d4fed5e20eb7b7912552ec` | 0 |

Totals: **397 pages**, **101,399,789 bytes** (both run1 and run2). Image extensions: `webp` for
asialotuss / hotcabaretscan / mangarama / twbzmg, `jpg` for the other eight. `docs/mvp/SHA256SUMS.txt`
(126 entries, including all 12 archives and every doc/source file) passes `sha256sum -c` with zero failures.

---

## 3. Claim 1 — evidence hashes vs bytes on disk: CONFIRMED

- 12 rows in `docs/mvp/download-evidence.jsonl`, 12 unique domains. Every row's `cbz_archive` exists,
  `cbz_bytes` equals `os.path.getsize`, `cbz_sha256` equals the recomputed hash, `verify_exit == 0`,
  `run2_verify_exit == 0`, `l7 == l8 == true`; `pages_downloaded` equals the ZIP entry count for all 12.
- 12 rows in `docs/mvp/regression.jsonl`; `run1_sha256`/`run2_sha256` equal the evidence row values,
  `identical_archive`, `same_page_names`, `pages_equal`, `per_page_equal` all `true`, verify exits 0.
- All twelve `cbz_archive` paths point into `.../artifacts/manga-downloader-cbz/mvp-20261203/` (no `/tmp`
  references in the JSONL).
- The whole-file hashes are identical in artifact dir, run1 and run2: 36/36 comparisons.

Note: the JSONL `tier` field is `C0`/`C2` (adaptation cost), not L7/L8; L7/L8 live in `l7`/`l8`.

## 4. Claim 2 — `verify-cbz`: CONFIRMED

Built the tracked `./tools/verify-cbz` (unchanged since commit `92af332`, working tree clean for it) and ran:

- 12/12 archives in the artifact directory → exit 0, `OK`.
- 24/24 archives in `/tmp/mvp-final/run1` and `run2` → exit 0.

Default threshold is still `MinPages = 3` (`tools/verify-cbz/main.go:54`), no working-tree change to the tool.
`toonhunter.com`'s 2-entry archive is rejected with `only 2 image entries, expected at least 3`, which is the
tool working as intended, not a lowered bar.

## 5. Claim 3 — CSVs vs evidence: CONFIRMED

`docs/mvp/adapter-matrix.csv` and `docs/mvp/mvp-sites.csv` each have 12 data rows, 12 unique domains, and
their `adapter`/`tier`/`pages` match the JSONL row-for-row (tcb ×9, zaimanhua ×1, baozimh ×1, plain-html ×1;
C0 ×10, C2 ×2; 26/21/40/53/46/22/10/18/21/36/17/87 pages).
No alias domain appears as a selected row: `inu-manga.com`, `natsu.id`, `asurascans.us` are absent from both
CSVs and both JSONLs; they appear only inside prose/notes (e.g. `mvp-sites.csv:4` notes that `inu-manga.com`
redirects to `inu-manga.net` and is counted once). `twbzmg.com` is a live mirror of the dead `baozimh.com` and
is the only row from that family — no double count.

## 6. Claim 4 — `verify-l8-final.md` vs the run trees: CONFIRMED

Recomputed independently with Python `zipfile` + `hashlib`:

- For every one of the 12 domains, run1 and run2 have the **same entry names in the same order**, the same
  page count, the same per-entry uncompressed sha256, and the same whole-archive sha256.
- Page counts: 26, 21, 40, 53, 46, 22, 10, 18, 21, 36, 17, 87 → 397 per run.
- All 12 certificate table rows contain the same whole-archive sha256 as `download-evidence.jsonl`.
- `/tmp/mvp-final/run1/status.txt` and `run2/status.txt` show 12/12 `exit=0` in both runs. run1's status is
  mtime 13:04:45; run2's archives are mtime 13:05:00–13:06:xx and run2's status is 13:06:42, i.e. run2 really
  started after run1 finished. Logs contain no `error|fail|retry|429|403|timeout|skip` lines.
- ZIP timestamps are fixed (`1980-00-00 00:00`), which is why two genuine runs can produce byte-identical
  archives; run2 logs still show real page progress (e.g. mangarama to 87 pages), so this is a re-download,
  not a copy.

Residual limitation: "independent" here means separate processes/output directories, not an externally
attested second machine. That is what the round claims (L8 = two independent runs), and it holds.

## 7. Claim 5 — the code changes

### 5a. `downloader/fetch.go`: CONFIRMED — request metadata only, no bypass

The diff is one hunk on the **page-image** request map; it adds exactly

```go
"Sec-Fetch-Dest": "image",
"Sec-Fetch-Mode": "no-cors",
"Sec-Fetch-Site": "same-site",
```

next to the existing `Accept: imageAcceptHeader`. No cookie jar, no token, no retry, no JS, no UA/challenge
logic, and the HTML path is untouched (`TestPageRequestsKeepHTMLAccept` still passes). These are ordinary
browser request-metadata headers; they do not authenticate or evade a challenge. `TestFetchChapterSendsFetchMetadataHeaders`
asserts the trio on every image request.

### 5b. `grabber/plainhtml.go` selector table: CONFIRMED — no pre-existing entry changed

Compared `git show HEAD:grabber/plainhtml.go` (table was a local `selectors := []SiteSelector{...}` inside
`Test()`) with the new package-level `var siteSelectors` (`grabber/plainhtml.go:1117`), using the same
extraction approach as `tools/mvp/sel_compare.py` and re-running that helper:

- old: 29 entries; new: 30 entries;
- entries 0–28 are field-identical **and in the same order**;
- the only addition is index 29, the mangadrama entry
  `{Title:"h1#manga-title", Rows:"div.chapter-list > div.uk-position-relative:has(a[href*=\"/chapter-\"])", Chapter:"div.uk-flex-none", ChapterTitle:"div.uk-flex-none", Link:"a.uk-button[href*=\"/chapter-\"]", Image:"#chapter-content img"}`;
- `madaraAjaxSelector` remains a standalone var (`grabber/plainhtml.go:249`) and was already standalone at
  HEAD (`git show HEAD:grabber/plainhtml.go:574`), referenced at its old table position.

The `matchSite` split is behaviour-preserving: HEAD already contained the same `rowsYieldChapters` +
`fallbackRows` loop (old lines 444–472), including the spinner fallback (old lines 476–489). The working-tree
change extracts that logic into `matchSite`/`madaraHolderAwaitingChapters` without changing its decisions.

### 5c. "Spinner-only Madara holder steals Tcb sites": the premise is WRONG, the risk is disproved

- The spinner acceptance is **not introduced by this round**. At HEAD (`d5eb54a`), `Test()` already did:
  `if holder := m.doc.Find("#manga-chapters-holder"); holder.Length() > 0 && m.doc.Find(madaraAjaxSelector.Title).Length() > 0 { ... return true, nil }`
  (`git show HEAD:grabber/plainhtml.go:476-489`; introduced by commit `b028f2d`). The diff only moves it into
  `madaraHolderAwaitingChapters` and returns `m.site.Rows == madaraChapterRows`; the result is the same.
  So the implementation report's framing of this as a new risk is stale, and the squad report's statement
  that the old fallback "required `li.madara-chapters-not-loaded` rows" is false (the old code returned
  `true` even when that `Find` returned an empty selection).
- Even if it were new, it **cannot** preempt Tcb. `grabber/site.go:102-125` splits identification into two
  passes: pass 1 is every adapter **except** `plain-html` (in registry order), pass 2 is `plain-html` alone;
  `IdentifySite` (`grabber/site.go:131-149`) only tries pass 2 if pass 1 matched nothing. `site.go` is
  unmodified this round. Therefore a site Tcb matches is claimed by Tcb before plain-html is even tried.
- Empirical check: the three Tcb A/B archives (`hentai1.io`, `nhentaiyaoi.com`, `yurionair.top`) are
  byte-identical before/after (`429eee21…`, `609d6ffc…`, `cf581e64…`).

The only functional widening in this diff is the new index-29 mangadrama entry: plain-html now owns
`mangadrama.com`'s Madara layout, which is the intent of the change. The spinner fallback itself is
pre-existing and unchanged, so its "no adapter → no chapters" effect is not new (and mangadrama is the only
site the new entry can affect). Not a defect for this round's 12.

### 5d. `grabber/tcb.go` MANHVA path: CONFIRMED, with one defect

- Config found (`window.MANHVA_READER_CONFIG`) and API succeeds → returns API pages.
- Config absent → falls through to the pre-existing `#single-pager option` / `div.reading-content img` DOM
  path; pinned by `TestTcbReaderDOMStillUsedWithoutManhvaConfig`.
- API error → warns and falls through to the same DOM path (`grabber/tcb.go:195-208`); the branch exists but
  is **not covered by a test**. `Language: "en"` in the new branch matches the old hardcoded value
  (`grabber/tcb.go:264`), i.e. pre-existing behaviour, not a regression (mangarama is Ukrainian).
- The `manhvaReaderPages` comment says "The token is never included in error messages" (`grabber/tcb.go:382`),
  but a non-200 returns `*http.HTTPStatusError`, whose `Error()` prints the full URL including `?token=...`
  (`http/status.go:20-25`), and `http.GetText` returns it unsanitised (`http/get.go:55`). The caller logs it
  via `color.Yellow` (`grabber/tcb.go:198`). **This comment is false and the token can reach the log.**
- `manhvaReaderConfig` says "Every field is required" (`grabber/tcb.go:303-313`) while `RestNonce` is optional
  in `manhvaReaderConfigFromDoc`; documentation-only inconsistency.

## 8. Claim 6 — no fake evidence: data CONFIRMED, prose WRONG

Data files: no row claims a page count or hash that does not match its archive; no L7/L8 flag is set for a
failed download (all 12 have archive + exit 0 + two-run identity); totals 397 and 101,399,789 reproduce.
`docs/mvp/*.md` that **are contradicted** by the data:

1. "9 种语言/文字" (`docs/mvp/final-report.md:43`, repeated `docs/mvp/selection-report.md:105`,
   `docs/mvp/README.md:8`). The table's own labels are Thai, Portuguese, English, Arabic, Spanish,
   Indonesian, Chinese, Ukrainian = **8**, not 9; making `inu-manga.net` Thai (its chapter title is
   `ตอนที่ 1`) still leaves 8 because mangadrama is English. 9 is not derivable from the data.
2. `docs/mvp/agent-worklog.md:82-84` says `verify-l8-c0` did "8 个站点 236 页"; `docs/mvp/verify-l8-final.md`
   certifies 12 sites / 397 pages. The worklog records an intermediate `squads/l8-c0/evidence.json` (8 tcb
   C0 sites, 236 pages) and was never updated after the final 12-site certificate (written 13:08).
3. `docs/mvp/agent-worklog.md:75` renrensm "5,162,247 B, sha256 b7362e4a…80e8f7b" is the `/tmp/mvp/run1`
   archive, while `docs/mvp/squads/zh-native/report.md:32,163-170` records 5,160,476 B / `af1c08cf…4e48`
   (the later `/tmp/sq3/out-rrs` archive). Both are real, but the docs never say they are different runs;
   the squad report's hash is not the one the worklog quotes for the same "L7" claim.
4. `docs/mvp/selection-report.md:111` 108read "21.6 MB 量级" — actual 10,881,165 B (10.88 MB).
5. `docs/mvp/selection-report.md:111` 108read "同属中文翻译站" — 108read is Thai (`ตอนที่ 12`; the squad's
   fix for it was `thaiChapterRe`, not a Chinese selector).
6. `docs/mvp/final-report.md:82` / `docs/mvp/implementation-report.md:104` "新增测试 11 个 … 1 选择器表一致性":
   only **10** new Go tests exist, and there is no selector-table consistency Go test (grep for
   `siteSelectors` finds only fixture assertions; `sel_compare.py` is a manual tool, not a test).
7. `docs/mvp/final-report.md:5` "11 个站点的改前/改后逐字节对比": the A/B set is 10 sites / 11 archives
   (mangapill has two archives). `docs/mvp/final-report.md:60-61` "11 个归档（7 个 PlainHTML 站 + 3 个 Tcb 站）"
   parenthetically sums sites to 10; `docs/mvp/implementation-report.md:74` states it correctly
   (7 sites / 8 packages + 3).

## 9. Claim 8 — honest exclusions re-adjudicated

| Site | Stated reason | What the repo evidence shows | Verdict |
|---|---|---|---|
| 108read.com | "60 页 exit 0（21.6 MB 量级）… 同属中文翻译站，12 源已满；能力已由 mangadrama 证明" | Archive `/tmp/sq2-out/108read/...ตอนที่ 12.cbz`: 60 jpg entries, **10,881,165 B**, sha256 `61028a33…c860f2`, verify exit 0. Series/fixture is **Thai** (`ตอนที่ 12`), not Chinese; the fix for it was `thaiChapterRe`, a different capability from mangadrama's encrypted reader. | **WRONG rationale.** The download facts are real; size (21.6 vs 10.88 MB) and language are false, and "capability already covered" is only partly true (Thai numbering is exercised by this site). Looks quota-driven (12 already full, 3 Thai sites already selected), but the stated justification does not survive checking. |
| hentai20.ink | "50 页 exit 0，实际路由到 tcb … tcb 能力已被 8 个 C0 站点覆盖，且它是成人站，优先地区多样性" | Archive 50 entries, 5,917,639 B, sha256 `31a108a4…0605330`, verify exit 0; squad confirms routing `*grabber.Tcb` (110 chapters). Capability coverage is true (9 tcb sites selected). The ADULT clause contradicts `selection-report.md:11-12` ("没有任何站点因为 content_rating=ADULT 被降权或排除"). | **Facts CONFIRMED; one clause WRONG.** Dropping a 10th Tcb site for homogeneity is defensible; citing ADULT is not. |
| renrensm.org | "40 页 exit 0，两次运行 40 个 webp 中 20 个字节不同 → 只到 L7" | Three real archives exist: `/tmp/mvp/run1` 5,162,247 B `b7362e4a…e8f7b`; `/tmp/mvp/run2` 5,157,444 B `ff26fb99…`; `/tmp/sq3/out-rrs` 5,160,476 B `af1c08cf…4e48`. Per-entry compare: run1 vs run2 = **20/40 pages differ** (exactly the claim), run1 vs sq3 = 21, run2 vs sq3 = 17; all verify exit 0, same 40 names/order. | **CONFIRMED.** It really is L7, not a lowered/raised standard. Defect is documentary: no doc cites the run1/run2 pair, and the worklog/squad quote different runs. |
| sleepytranslations.com | Text-only chapter, zero `<img>`, selector would yield 0 pages | Squad fixture `docs/mvp/squads/plainhtml/fixtures/sleepytranslations.com/reader-text.html` has `chapter-type-text` and no `<img>`; sweep `CHAPTER_FAIL`. | **CONFIRMED.** |
| toonhunter.com | 2 pages, `verify-cbz` rejects; not lowering `-min-pages` | Archive has exactly `000.jpg`,`001.jpg` (173,753 B); verify exit 1 with the exact message. Sweep's "LIVE exit 0" is because the sweep does not run `verify-cbz`. | **CONFIRMED.** |
| natsu.id | 301 → natsu.one, same source | `sweep.jsonl` row already uses `https://natsu.one/manga/solo-leveling/` (30-page CBZ). | **CONFIRMED** from repo evidence (no live fetch). |
| mycomic.com | Cloudflare 403 | Squad evidence `mycomic-403.html`, `mycomic-403-fullheaders.html`, `mycomic-probes.txt`; no sweep row. | **CONFIRMED** from repo evidence (no live fetch). |

No site other than 108read has a stated reason that the evidence contradicts. No evidence that any of the
seven was actually downloadable at L8 and hidden; renrensm is explicitly L7 and the L8 certificate excludes it,
which is the honest behaviour the round claims.

## 10. Claim 7 — tests

- `/home/larva/.local/go/bin/go vet ./...` → exit 0.
- `CGO_ENABLED=0 /home/larva/.local/go/bin/go test ./... -count=1` → exit 0; every package `ok`
  (bac 4.4s, grabber 23.0s, downloader 4.7s, cmd 2.5s, …), no skips or failures in the output.
- `gofmt -l` on the six changed/new Go files → empty.
- Did **not** re-run `-race` (the Lead did); treated as not independently verified here.

## 11. Claim 9 — repository hygiene

- No `zz_*`, `*.scratch`, `*.bak` anywhere; no `fmt.Print`/`log.Print`/`println` in non-test `grabber/` or
  `downloader/` code; no `TODO|FIXME|XXX|HACK` in the changed/new files.
- Working tree: exactly `M downloader/fetch.go`, `M downloader/fetch_accept_test.go`, `M grabber/plainhtml.go`,
  `M grabber/tcb.go`; untracked `docs/mvp/`, `grabber/plainhtml_squad_fixtures_test.go`,
  `grabber/tcb_manhva_test.go`, `tools/mvp/` (8 scripts).
- The two new fixture tests open files under `docs/mvp/squads/...`; since `docs/mvp/` is untracked, the round
  must be committed as one coherent change set or the tests fail on a fresh clone. This is a delivery risk,
  not a code defect (S11).

---

## 12. Defects, ordered by severity

### S1 — HIGH (report integrity): 108read exclusion rationale is contradicted by the evidence
`docs/mvp/selection-report.md:111`. Actual archive 10,881,165 B (not "21.6 MB 量级"), Thai (not "中文翻译站").
The site was genuinely downloaded and verified (60 pages, exit 0), so this is not fake data, but it is the one
exclusion whose stated reason does not reproduce, and the "capability covered" argument is weaker than stated
(the Thai chapter-number path was written for this site). Recommend rewriting the row to the real reason
(quota/regional sampling) or selecting it and dropping a redundant site.

### S2 — MEDIUM (security/diagnostics): MANHVA token leaks into error logs
`grabber/tcb.go:382` claims the token is never in error messages; `grabber/tcb.go:198` logs the error from
`http.GetText`, which on a non-200 returns `*http.HTTPStatusError` printing the full URL with `?token=`
(`http/status.go:20-25`, `http/get.go:55`). Fix: wrap with `shortURL`/redact the query before logging, and
correct the comment.

### S3 — MEDIUM (documentation): `agent-worklog.md` contradicts the final certificate
`docs/mvp/agent-worklog.md:82-84` says 8 sites / 236 pages where `verify-l8-final.md` certifies 12 / 397;
`:75` quotes the `/tmp/mvp/run1` renrensm hash/size while the squad report quotes the `/tmp/sq3` archive,
without saying they are different runs; the `### squad-zh-native（已完成）` heading is duplicated at lines 51
and 67. Fix: mark the 8-site/236-page block as an intermediate result or delete it, and cite the run1/run2
pair for renrensm.

### S4 — MEDIUM (documentation): "9 languages" is false
`docs/mvp/final-report.md:43`, `docs/mvp/selection-report.md:105`, `docs/mvp/README.md:8`. Correct value: 8
(Thai, Portuguese, English, Arabic, Spanish, Indonesian, Chinese, Ukrainian). Fix the three places.

### S5 — MEDIUM (documentation): phantom 11th test
`docs/mvp/final-report.md:82` and `docs/mvp/implementation-report.md:104` count "1 选择器表一致性" test that
does not exist; actual new tests = 10 (1 fetch header + 3 Tcb + 6 PlainHTML). `implementation-report.md:106`
enumerates the same 10, so the doc contradicts itself. `sel_compare.py` is a manual tool, not a Go test.

### S6 — LOW (policy consistency): hentai20 exclusion cites ADULT
`docs/mvp/selection-report.md:112` "且它是成人站" contradicts `docs/mvp/selection-report.md:11-12` and
`docs/mvp/final-report.md:70` ("ADULT 未被降权或排除"). Remove the clause; the capability/homogeneity reason
is sufficient and true.

### S7 — LOW (arithmetic): "11 sites" vs 10 sites / 11 archives
`docs/mvp/final-report.md:5` and the parenthetical at `:60-61` ("7 个 PlainHTML 站 + 3 个 Tcb 站") sum to 10
sites, while the A/B set is 11 archives across 10 sites (`mangapill.com` has 2). `implementation-report.md:74`
is correct ("7 个站、8 个包"). Fix the final report wording.

### S8 — LOW (stale risk note): implementation report's plain-html takeover risk is already neutralised
`docs/mvp/implementation-report.md:112-113` says plain-html is registered before tcb and may claim Madara
sites first; in the actual code `grabber/site.go:102-149` runs plain-html only in pass 2, so this cannot
happen, and the spinner acceptance pre-dates this round (commit `b028f2d`). The note overstates a risk that
the code already removes; keep it only as a note about future registry/pass changes.

### S9 — LOW (stale sweep vs squad): §3 NO_CHAPTERS vs §5 "60/50 pages exit 0"
`docs/mvp/selection-report.md:61` lists 108read/hentai20 as NO_CHAPTERS (sweep), while §5 says both were
later downloaded with exit 0. The report never states that the squad work superseded the sweep verdict.
Add a sentence so readers do not see a contradiction.

### S10 — LOW (test gap/doc): MANHVA API-failure fallback untested; config comment wrong
`grabber/tcb.go:195-208` has an untested API-error → DOM fallback; `grabber/tcb.go:303-313` says every field
is required while `RestNonce` is optional. Add a test with a 500/403 replay asserting DOM fallback, and fix
the comment.

### S11 — LOW/DELIVERY: evidence and fixtures are untracked
`git status` shows the whole `docs/mvp/` tree, both new test files and `tools/mvp/` untracked. The new tests
read fixtures from `docs/mvp/squads/...`; committing only the product Go files breaks them. Commit the docs,
fixtures and tools together (or move fixtures under `testdata/`). `SHA256SUMS.txt` already covers the six
changed/new Go files and all eight `tools/mvp/` scripts; regenerate it after the audit/commit so the manifest
stays complete.

### Informational
- `hotcabaretscan.com` series-title drift (`Wild Lilies and Violets` → `The Demon of Vengeance`) is real and
  documented in `docs/mvp/implementation-report.md:115-116`; the archive bytes are unchanged and the ZIP
  entry names are stable. Not a defect.
- `mangarama.com.ua` returns `Language: "en"` in both the new API branch and the old DOM path; the site is
  Ukrainian. Pre-existing mislabel, not introduced by this round.
- `/tmp/mvp` (12-site decision run, includes toonhunter/renrensm) and `/tmp/mvp-final` (final 12-site
  certificate) are different rounds of artifacts; the docs should name them unambiguously.

---

## 13. What this audit did NOT check

- **No live network requests.** Site availability, redirects (`natsu.id` → `natsu.one`), Cloudflare 403
  (`mycomic.com`), WAF/login walls, and the `sweep.jsonl`/`probe-homes.jsonl` outcomes were not re-tested
  against the live internet; they are taken from repo evidence.
- Did not re-run the 12 real downloads, and did not run `-race` (the Lead did), `CGO_ENABLED=1` tests, or
  reproduce the `go build -tags nodynamic` binary. The binary hash and mtimes were checked, not a reproducible
  build.
- Did not verify the 424 homepage probes / 38 candidate sweep rows or the scoring in `candidate-ranking.csv`
  beyond counting rows and spot-reading the exclusion evidence.
- Did not read every squad report line-by-line; only the parts backing the A/B regression and the seven
  exclusions, plus their evidence files.
- Did not validate the `initManga` crypto against the site's JavaScript beyond the fixture/decryption working
  and the garbage-rejection test.
- Did not audit licensing/legal status of the content, nor whether the 12 sites are independent content
  publishers beyond domain/alias checks (e.g. scanlation-group overlap).
- Did not check Git history before `d5eb54a` except `git log -S` for the spinner fallback; no review of
  earlier commits in the round.
- Did not verify `verify-cbz`'s image decoding internals — only its exit codes and the min-pages constant.

---

## 14. Reproduction commands (for the next auditor)

```bash
# whole-archive hashes in the three locations
sha256sum /mnt/h/.../artifacts/manga-downloader-cbz/mvp-20261203/*.cbz
sha256sum /tmp/mvp-final/run1/*/*.cbz /tmp/mvp-final/run2/*/*.cbz
sha256sum -c docs/mvp/SHA256SUMS.txt

# verify-cbz on every archive
go build -o /tmp/verify-cbz-audit ./tools/verify-cbz
for f in /tmp/mvp-final/run{1,2}/*/*.cbz; do /tmp/verify-cbz-audit "$f" || echo "FAIL $f"; done

# tests (WSL, repo root)
/home/larva/.local/go/bin/go vet ./...
CGO_ENABLED=0 /home/larva/.local/go/bin/go test ./... -count=1

# selector table comparison
python3 tools/mvp/sel_compare.py <(git show HEAD:grabber/plainhtml.go) grabber/plainhtml.go
```
