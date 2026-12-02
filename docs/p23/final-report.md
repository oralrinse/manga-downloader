# P23 final report — resource re-mining, structure fingerprinting, C0/C1/C2 expansion

Round id `p23-20261203`. Baseline at handover: HEAD `7149d71`, matrix 155 rows,
LIVE 88, L8 86, distinct CBZ 85. Everything below is generated from
`docs/site-integration/raw/*.jsonl` by `tools/site-matrix/gen_matrix.py`; the
numbers in this document are a snapshot of that generator's output, not a
second source of truth.

## 1. Resource mining

| Source | Volume | Where |
|---|---|---|
| MangaResources websites | 3,627 | `database/manga.db` |
| Source rules | 4,802 (29,985 site↔rule links) | same |
| Profile bundle candidates | 682 (madara 431, mangareader 170, mangathemesia 71, foolslide 10) | `profile/data/profiles-v1.json.gz` |
| Bundle profiles never tested before P23 | 612 (only 70 were in the matrix) | `tools/p23/bundle_vs_matrix.py` |
| Bundle candidates reachable + non-NSFW | 340 | `docs/p23/sweep-candidates.csv` |
| … of those HTTP 200 through the proxy | 148–150 (106–107 on the same host) | preflight |
| … of those with a discoverable series link | 53 | preflight |
| Frontier rows never touched by P22 (family unknown, reachable, non-NSFW, has rule files) | 1,196 | `docs/p23/frontier-ok.csv` |
| Frontier rows actually re-probed / downloaded in P23 | 194 (after preflight pruning) + 40 random sample | ledgers |
| Unrecognised-but-real sites classified by HTML markers | 82 → 24 sampled (5 Next.js, 10+ `chapter_anchor`, 1 CF shell, rest empty) | `tools/p23/classify_unrecognised.py` |
| Declared native domains vs matrix | 88 declared, 4 never tested, 5 declared only via `Test()`, 11 matrix gaps found by the sub-agent | `squad-native` |

Key structural finding: the 682-profile bundle consumes *all* 681
family-known inventory rows, so P23's growth had to come from the 2,615
family-unknown rows and from the hard-coded per-site selector table, not from
more Madara profiles.

## 2. Chinese resources (P23-D)

- 198 de-duplicated Chinese domains across Legado, Yuedu and Aidoku sources.
- Rule readability: 60 plaintext CSS/JSONPath rules, 8 JS-only (unusable
  without a JS engine, not attempted), 14 Aidoku Rust sources, 116 encrypted
  `:_…` rules (not decrypted, per the task constraints).
- Declarative-family matches among them: **0**. The closest was
  `www.52hah.com` (`div#chapterlistload > ul#detail-list-select`), which does
  not satisfy MangaReader's `id="chapterlist"`/`id="readerarea"`.
- Real CBZ evidence in the Chinese track: 4 archives / 3 works, all through the
  existing native Zaimanhua adapter (open API, no cookies).
- Baozimh family root cause proven: every chapter interleaves one site-side
  grey placeholder card (496–1134 B webp, e.g. 970x126), and one such page used
  to abort the whole chapter. Fixed in §5; `www.twmanga.com` now completes.

## 3. Access cost accounting

| Tier | Count | Sites |
|---|---|---|
| C0 (existing adapter / selector table, zero code) | 7 new + 5 alias | madarascans.com, rawkuma.net, asurascans.com, sanascans.com, mangapill.com, demonicscans.org, + twmanga.com re-verified; aliases aurorascans.com, qimanhwa.com, kaynscans.com, drakecomic.org, cnbzmg.com |
| C1 (JSON config only) | 5 (bundle) | manhwabreakup.com, squadxfbs.com, frieren.online, rosyscans.com, violetscans.org |
| C2 (site selector entry / placeholder semantics) | 4 + platform rule | manhwagalaxy.com, lector-mangas.lat, nyxscans.com, mangaonline.fun (one MangaHub entry covers mangafox.fun / mangahub.us) |
| C3 / C4 (shared parser / new adapter) | 0 | — |
| BLOCKED / DROP | 60+ | JS-rendered catalogues, 403 gates, dead hosts, adult-excluded |

New production code: 48 lines in `grabber/plainhtml.go` (5 selector entries),
76 lines in `downloader/validate.go` + `downloader/fetch.go` (placeholder
semantics), 238 lines of new tests. No new adapter, no new runtime.

## 4. Real capability

| Metric | Baseline | Now | Δ |
|---|---|---|---|
| matrix rows | 155 | 199 | +44 |
| LIVE (download verified) | 88 | 132 | +44 |
| L8 (two independent runs, identical archive) | 86 | 126 | +40 |
| distinct CBZ hashes | 85 | 125 | +40 |
| p23 round rows | — | 45 | 45 |
| p23 round LIVE | — | 45 | 45 |

The 45 p23 rows are not 45 independent content sources:

- 39 are domains absent from the baseline, each with its own CBZ hash;
- 5 are native aliases/mirrors of already-verified sites — `aurorascans.com`
  and `qimanhwa.com` both resolve to `qimanga.com` (byte-identical archives),
  `drakecomic.org` → `drakecomic.net`, `kaynscans.com` → `kaynscan.org`,
  `cnbzmg.com` → `twmanga.com` (shared hash `ccf7bd0ca00f`);
- 1 is a baseline row re-verified (`twmanga.com`).

L8 evidence for the round: `docs/site-integration/raw/regression-p23-20261203.jsonl`
(41 sites, 40 with `l8: true`), each record carrying both run archives, both
SHA256 values, `differing_pages`, the binary SHA256 and the proxy mode.
Archives: `artifacts/manga-downloader-cbz/p23-20261203/` (45 CBZ + `SHA256SUMS.txt`),
re-verified independently with the baseline `verify-cbz`.

## 5. Production defects fixed

1. `profiles activate` could not use a proxy (commit `72dd92a`). The local
   egress IP is 403-blocked by a large part of the candidate pool, and
   `activate` had no way to route its verification requests, so 39 activations
   were false negatives. Added `--proxy` (same transport as `profiles verify`),
   `http.ResetProxy()`, plus a proxy-round-trip test and an invalid-proxy test.
2. `tcb` rejected every Madara site whose `/ajax/chapters` endpoint is missing
   (commit `f41ced8`). It now falls back to the series DOM (`li.wp-manga-chapter`)
   and only fails when both paths fail, with an aggregated error.
3. Unconditional fatal on solid-colour pages (this round). A site-side
   placeholder card (a solid, non-portrait block such as 800x348 or 970x126)
   aborted an otherwise complete chapter — `nyxscans.com` and the whole Baozimh
   family were unreadable because of it. Solid images that are *not* portrait
   are now classified `ErrPlaceholder` and skipped under the same
   ">50 % of pages lost ⇒ fail" guard as `ErrAdStrip`; a portrait blank page
   stays fatal, so the check that caught real blank pages is not weakened.

Tooling defects fixed: `sweep.py` reported a constant "no cbz produced" (the
real CLI reason is now captured, ANSI progress escapes stripped),
`sweep_profiles.py` recorded cobra usage text instead of the failing line,
`two-run.py` reported `pages=0` because `verify-cbz` prints no page count, and
`find_series.py` mis-parsed its own HTTP marker.

## 6. Regression state

`gofmt -l` clean on the touched packages, `go vet ./...` clean,
`CGO_ENABLED=1 go test ./... -count=1` all green (downloader 4.5s, grabber 7.7s).
The placeholder change has positive and negative tests: card skip, card wall,
card+strip wall, card-only chapter, blank-page rejection, square-vs-portrait
boundary, progress accounting and diagnostics.

## 7. Known limits

- The placeholder rule keys on shape, so a *portrait* solid blank page is still
  fatal. `mangafox.fun` chapter 1 page 2 is exactly that (840x1200, 2,128 B,
  confirmed real blank scan), which is why that site is not in the matrix; the
  guya chapter-1 page 5 question is the same class and remains open.
- Reader pages that only expose 3 of N images in the DOM (elftoon.com: 3 of 29)
  need an `"imageUrl"` extraction rule; catalogues fetched client-side
  (manhuascans.org, kunmanga.online, asmotoon.com) are out of scope by design.
- Baozimh CN mirrors (`cn.webmota.com`, `cn.dinnerku.com`, `cn.kukuc.co`,
  `cn.bzmanga.com`) serve the same CMS DOM without the gatekeeper, but are not
  whitelisted yet: they are aliases of `twmanga.com` and add reachability, not
  independent content, so they were left for a later round.
- `kaynscans.com` needs a retry: its series page sometimes exceeds the 15s TLS
  handshake budget (`http/proxy.go:23`).

## 8. Next

Highest-value remaining work: (a) `"imageUrl"` rule for Next.js readers that
inline only a few images (elftoon and its neighbours), (b) Baozimh CN mirror
whitelist once the alias policy is settled, (c) the portrait-blank-page
question (guya + mangafox) as one investigation with a byte/shape rule, not a
global relaxation. Low-value and dropped: encrypted Legado rules, JS-only
catalogues, 403-gated hosts, sitemap-only discovery (7 hits in 44 attempts).
