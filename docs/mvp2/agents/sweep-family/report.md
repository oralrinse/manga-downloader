# C1_FAMILY_PROFILE sweep — all 200 queued domains

Operator: `sweep-family` subagent. Date: 2026-12-03 (Asia/Shanghai).
Evidence: `docs/mvp2/agents/sweep-family/results.jsonl` (200 lines, one per domain).
Pinned binary throughout: `/tmp/md-mvp2`, sha256 `712a4205d34c1b111a44d04f4fbaf6a08541138fcc725023b534590c2c243873`, built from commit `b6180b0`. No rebuild, no Go source edits.

## 1. Scope

`docs/mvp2/queue.csv` rows with `state=QUEUED_ELIGIBLE` and `tier=C1_FAMILY_PROFILE`: 200 unique
domains, i.e. every site the research DB labels with a profile family (madara/mangareader/
mangathemesia/foolslide) plus at least one profile id, but which had never been download-verified.
Family labels as queued: 128 madara, 52 mangareader, 18 mangathemesia, 2 foolslide
(`ramareader.it`, `read-nifteam.info`).

## 2. Method (reproducible)

Driver: `tools/mvp2/sweep-family/sweep.py` (resumable; `--start/--limit/--only/--workers`,
`--scheme http`). Per domain:

1. Fetch `https://<domain>/`, fall back to `http://`, follow redirects through the proxy; record
   the final host and strip `www.`.
2. Extract series candidates with the MVP probe heuristic — path regex
   `^/(manga|webtoon|manhwa|comics?|series|book|mangas?)/[^/?#]+/?$`, same-host first, up to three
   candidates tried until one answers 200. No candidate → `NO_SERIES_LINK`.
3. Download chapter 1 with the pinned binary and the exact CLI
   `-f cbz -c 5 -C 10 -r 1 --timeout 45s -x http://127.0.0.1:10808` into
   `/tmp/mvp2/sweep-family/<domain>/`.
4. Verify the archive (`tools/verify-cbz`, default min-pages 3).
5. `LIVE` → a **second, independent** invocation into `<domain>-run2` (never a copy of run 1),
   compared on sorted entry names + page count + whole-archive sha256: identical → **L8**,
   otherwise **L7** with the difference written into `notes`.
6. Append one JSON row immediately (flock + fsync) so a crash loses at most one site.

Pacing: batches of ten with at most three domains in flight; one chapter per site; page
concurrency 10 and retry 1 as instructed. A 429 on the homepage got a 45 s cooldown and, if it
cleared, a chapter-1 run at `-C 2` (`retry429.py`); the three hosts that stayed 429 are recorded as
blocked rather than retried harder. A domain that redirects into another candidate domain is
folded as `ALIAS` and not counted twice.

## 3. Counts (200/200 classified)

| status | n | meaning |
|---|---|---|
| NO_SERIES_LINK | 78 | homepage reachable, no series URL in the HTML the probe could use |
| UNREACHABLE | 53 | no usable HTTP answer (30 TLS cert rejected by Go, 22 origin 5xx, 1 TCP timeout) |
| BLOCKED | 44 | 40 Cloudflare/challenge, 3 persistent HTTP 429, 1 HTTP 403 |
| UNRECOGNISED | 8 | binary says "Site not recognised" on the series page |
| LIVE | 6 | exit 0 + archive verified + L8 |
| ALIAS | 4 | redirect into an already-known host, folded |
| CHAPTER_FAIL | 3 | series page found, chapter page unusable/404 |
| LIVE_PARTIAL | 2 | archive produced and reproducible, but exit code 3 or verify pending |
| SHORT_CHAPTER | 1 | real chapter is smaller than min-pages |
| NO_CHAPTERS | 1 | series page parses but the binary finds no chapter list |

Homepage status mix over the 200: 200×113, 503×36, 403×28, 522×7, 429×3, 500×2, 400/401/521/523/525×1 each, transport error×3, not attempted×3.

`NO_SERIES_LINK` is not a lazy bucket — every one of those homepages was re-fetched and classified
(`ns_scan.py` → `ns-scan.jsonl`):

| why no series link | n | examples |
|---|---|---|
| content site, no manga series links at all (novel/anime-fansub/portal) | 44 | adumanga.com, babelwuxia.com, mangalivre.net (links out to editorajbc/comikey/toomics) |
| near-empty / parked page | 15 | barmanga.com, futari.info |
| JS-rendered app shell (`__NEXT_DATA__`, `/_next/static`, react root) | 9 | astrascans.org, komikcast.li, mangayaro.id |
| chapter links but no series link | 6 | adonisfansub.com (episode links), guncelmanga.net |
| Madara theme but unrecognised series base | 2 | jellycomics.online (`/truyen/`), tilkiscans.com (`/seri/`) |
| series under an unknown path base | 2 | sushiscan.fr (`/catalogue/`), mangalivre.net (`/mangas/<collection>/…`) |

## 4. Download evidence — 8 archives, all L8

| domain | final host | series | pages | bytes | sha256 | verify | L8 | new? |
|---|---|---|---|---|---|---|---|---|
| doujinx-h.com | doujinx-h.com | `/doujin/currently-filming/` | 60 | 13900323 | `beb3bd47a1640f794b47baf289adabf564349a106274fad20e46bf0bba30719e` | structural PASS † | ✅ | **NEW** |
| leemiau.com | leer.lectovela.com | `/manga/condicion-matrimoni4l/` | 41 | 40852813 | `54eba63f43cffa8ba31e4acc896a2dc45750e9b5d2a14100c61a9f7c9297e001` | structural PASS † | ✅ | **NEW** |
| tsundoku.com.br | tsundoku.com.br | `/manga/um-ultimo-hurrah-os-herois-grisalhos-exploram-um-futuro-vivido/` | 3 | 726510 | `2548d8869f072b9ac1040cbfb92e52c7007965bbce42169174a95ed0766f948f` | exit 0 | ✅ | **NEW (thin)** |
| 108read.com | 108read.com | `/manga/i-became-the-manager-of-a-sponsored-idol/` | 60 | 15597802 | `b90468e0dc1cb17c4a483f64e8cf42051740cbe26556548f1ad5c0b20d092490` | exit 0 | ✅ | duplicate |
| inu-manga.com | inu-manga.net | `/manga/i-became-the-madam-of-the-house/` | 40 | 6511185 | `5e58896860e507540bef985ec0cdbf6ec5174233fe99ec983fbedfabf724fd60` | exit 0 | ✅ | duplicate |
| speed-manga.com | speed-manga.com | `/manga/nuclear-explosion-swordsmanship-one-slash-one-kill/` | 23 | 12156203 | `baca9683b04e6ceb727a1e995f39736ccc2647578ee6c972ab6f5813c0fd0b38` | exit 0 | ✅ | duplicate |
| natsu.id | natsu.one | `/manga/solo-leveling/` | 15 | 6014749 | `fa85398364b220988cc19183854927603ec249b32ae59e48ea7aaa6e8404bc69` | exit 0 | ✅ | duplicate |
| hentai20.ink | hentai20.ink | `/manga/rooftop-sex-king/` | 16 | 14752888 | `fdfb3dfca7b6a696c9fa3e47b0db58767390954b3c6957afa563add9507b7d47` | exit 0 | ✅ | mirror of LIVE `hentai20.io` |

† Two archives (`doujinx-h.com`, `leemiau.com`) could not be run through `tools/verify-cbz` because
the shared worktree does not compile right now (another agent mid-edit:
`downloader/fetch.go:280:37: too many arguments in call to fetchFileOnce / have (…http.RequestParams, bool) / want (…http.RequestParams)`).
Both were checked with `cbz_check.py` instead: valid zip, CRC ok, 60 and 41 image entries, no
zero-byte entries, plus the L8 second run. Re-run `verify-cbz` on
`/tmp/mvp2/sweep-family/doujinx-h.com-direct/*.cbz` and
`/tmp/mvp2/sweep-family/leemiau.com-direct/*.cbz` once the tree compiles.

`tsundoku.com.br` and `toonhunter.com` evidence detail: tsundoku's chapter is genuinely 3 pages
(verify-cbz exit 0 at the default minimum, so it passes, but it is thin); `toonhunter.com`
(`/manga/onlyfans-fangko-ok/`) really has a 2-page chapter → `SHORT_CHAPTER`, recorded with the real
count, `-min-pages` was not lowered.

## 5. New sources vs the matrix

`docs/site-integration/inventory/site-test-matrix.csv` lists `108read.com`, `inu-manga.net`,
`natsu.one`, `speed-manga.com` as `LIVE_DOWNLOAD_VERIFIED` — with the same sha256 this sweep got for
chapter 1, and `hentai20.io` as LIVE, which makes `hentai20.ink` a TLD mirror of an already-verified
brand. Those five are **not** new. Correction after the MVP-2 audit (AUD-011): the 233-row matrix
that existed at the start of the round contained none of them — they entered it *during* this round
(108read was this sweep's own first live result, promoted as `mvp2-20261203`). So they are
independent confirmations of this round's evidence, not pre-existing rows, and the two genuinely
new sources below are still the correct count for this agent.

New independent sources: **2** (`doujinx-h.com`, `leemiau.com`→`leer.lectovela.com`), both absent
from the matrix (`grep -icE 'lectovela|leemiau|doujinx'` = 0). A third, `tsundoku.com.br`, is also
absent from the matrix and passes verification, but its chapters are 3 pages, so it is offered in
`live-plan.csv` with that caveat rather than as a headline win.

Aliases folded (no double count): `asurascans.us`→`mangapark.tv` (matrix LIVE), `lectormangaa.com`→
`lector-mangas.lat` (matrix LIVE), `nightsup.net`→`qimanga.com` (matrix LIVE), `kunmanga.com`→
`manhuatop.org` (queued domain, itself BLOCKED).

## 6. Failure classes and what caused them

| class | n | cause / example |
|---|---|---|
| Cloudflare JS challenge | 40 | `403`/`503` + "Just a moment"/`challenge-platform` in body, e.g. 1668manga.com, apkomik.cc, arhentai.net |
| Persistent HTTP 429 | 3 | kakuseiproject.com, lumos01.com, sleepytranslations.com; 45 s cooldown + `-C 2` retry still 429 |
| HTTP 403 | 1 | bloomscans.com (homepage itself 403) |
| TLS certificate rejected by the pinned Go client | 61 | expired/self-signed certs; e.g. `sushiscan.fr` expired 2026-11-21. 30 of these ended UNREACHABLE, 28 answer on plain http with parked shells | 
| Origin 5xx (Cloudflare 52x / 503) | 22 | harimanga.me (522), 1stkissmanhua.net (503), shootingstarscans.com (525) |
| TCP timeout | 1 | manhwatoon.me |
| JS-rendered app (no HTML series pages) | 9+ | utoon.net (React `/browse`, `/play`), procomic.net (`/ar/series`), komikcast.li |
| Series page parses, chapters don't | 3 | umimanga.com (chapter-1 URL answers a 687-byte stub), webtoontr.net (chapter slug from title 404s), kalango.org (all `/manga/<slug>` links 404 for browser and Go UA) |
| Old domain with a placeholder | 6 | `freemangatop.com` returns a 662-byte "DEMO version only includes 4 pages" waybackmachinedownloader stub; others redirect to `ww17.<domain>` parked/adult templates |
| Foolslide rows | 2 | `read-nifteam.info` homepage is 75 bytes (dead), `ramareader.it` TLS-rejected |

## 7. Walls hit and not bypassed

Recorded honestly, never circumvented: Cloudflare challenges (40), HTTP 403/429 (4), expired or
self-signed certificates (61 — the Go client refused them and no `-skip-verify` equivalent exists in
the pinned binary), origin-side 5xx (22), JavaScript-only sites (no browser used, no JS executed),
dead/parked domains. No login, paywall, captcha, age gate or challenge was solved, and no site was
re-requested aggressively: the 429 hosts got one cooldown retry at `-C 2` and were then left alone.

## 8. Genuine parser gaps worth an adapter

1. **Madara with an AJAX/overridden chapter list** — `tilkiscans.com` (homepage 196 KB, Madara; series
   at `/seri/murim-dunyasina-giris/`) returns "No chapters found". Concrete signal: the series page
   contains `var madara = {"ajaxurl":"https://www.tilkiscans.com/wp-admin/admin-ajax.php", …}` and
   **zero** `<li class="wp-manga-chapter">` elements — `wp-manga-chapter` appears only inside `<style>`
   CSS rules. The chapter list is not in the HTML the parser reads.
2. **Madara chapter list that the parser misses despite full markup** — `tiraninha.world`
   (`/manga/conforme-o-seu-coracao-guiar/`, 151 KB) is the clearest adapter candidate: the HTML does
   contain the list, `<ul class="main version-chap volumns"> <li class="wp-manga-chapter
   has-chapter-thumb "> <a href="https://tiraninha.world/manga/conforme-o-seu-coracao-guiar/…">`,
   with chapter slugs `/chapter/capitulo-01/`, yet the binary reports no chapters. The distinguishing
   markup is the **extra class on the `li`** (`wp-manga-chapter has-chapter-thumb`) plus the
   `capitulo-NN` slug — a `li.wp-manga-chapter a[href*="/chapter/"]` selector would cover it.
3. **Custom Madara slug base** — `doujinx-h.com` works only because it was probed directly: 119
   homepage links sit under `/doujin/`, which the MVP heuristic's `SERIES_KINDS` does not include.
   Adding `doujin`/`truyen`/`seri`/`catalogue` to the probe's slug bases would surface this family
   automatically (jellycomics.online `/truyen/` and sushiscan.fr `/catalogue/` are the same shape,
   though both are otherwise blocked: jellycomics loads its chapter list with JS, sushiscan has an
   expired certificate).

Non-gaps, for the record: `webtoontr.net` and `umimanga.com` fail because the *sites* are broken
(chapter URLs 404 / answer a 687-byte stub for both a browser UA and the Go UA), not because of a
selector mismatch.

## 9. Files

- `results.jsonl` — 200 rows, one per domain (domain, final_host, home_status, series_url,
  series_source, probe_chapters, exit_code, pages, bytes, cbz_sha256, verify_exit, l7, l8, status,
  notes, run1, run2, tls_bad).
- `live-plan.csv` — the three promotable rows with evidence notes.
- `tls-audit.jsonl` — per-domain HTTPS verdict of the Go client's TLS expectations.
- `ns-scan.jsonl` — per-`NO_SERIES_LINK` signal scan that produced §3's second table.
- `results-http.jsonl`, `results-429.jsonl`, `results-fix.jsonl`, `results-direct.jsonl` — the
  repair/probe fragments merged into `results.jsonl` by `merge_results.py`.
- Scripts: `sweep.py` (driver), `direct_probe.py`, `second_run.py`, `retry429.py`, `merge_results.py`,
  `ns_scan.py`, `cbz_check.py`, `tls_join.py`, `set_status.py`, `shapes.py`, `chapter_signal.py`,
  `snippet.py`, `page_grep.py`, `notes_dump.py`, `view_jsonl.py`, `summarize.py`.

## 10. Recommendation

Promote `doujinx-h.com` and `leemiau.com` (leer.lectovela.com) first; both have two independent
identical downloads. Re-run `verify-cbz` on their archives once the worktree compiles. Treat
`tsundoku.com.br` as optional (3-page chapters). For the remaining 200-row group there is nothing
cheap left: the residue is Cloudflare (40), dead/parked hosts (~30) and TLS-broken domains (61), and
the only structural win is extending the probe's slug bases plus a Madara chapter-list selector, as
in §8.
