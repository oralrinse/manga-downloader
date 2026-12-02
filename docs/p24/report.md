# P24 frontier round: what the pool actually still held

Round `p24-20261203`. Everything below comes from the generated matrix
(`tools/site-matrix/gen_matrix.py`) and the raw ledgers under
`docs/site-integration/raw/`, not from hand counting.

## Numbers

| measure | before p24 | after p24 |
|---|---|---|
| matrix rows | 199 (p23 close: 209 with p23's later rows) | 215 |
| live (download verified) | 132 | 148 |
| with L8 | 126 | 142 |
| archived CBZ, round | 45 (p23) | 22 (p24) |
| distinct archived sha256 | 125 | 142 |

Round p24 holds 22 live domains. Five of them (`dragontranslation.org`,
`lectortaurus.com`, `montetaiscanlator.xyz`, `ninjacomics.xyz`, `rosyscans.com`)
are re-verifications of sites P23 already proved; `twbzmg.com` is a byte-identical
alias of `www.twmanga.com`. That leaves **16 new independent domains** for the
round:

amangaplanet.com.tr, borutoexplorer.com.br, elftoon.net, hxy4.com,
kamisama.com.br, karikari.app, mangastep.com, mangatop.org, manhwaus.net,
marmota.me, nabicix.com, readcomicsonline.lol, toongod.cc, up-manga.com,
wamanga.ru, yaoiscan.me.

One of them is Chinese (`hxy4.com`, 布丁漫画). One new native adapter
(`Readcomics`, native count 52 → 53) and one new flight tenant (`Elftoon`,
registry golden 51 → 52, delivered by the flight squad and integrated here).

## Where the candidates came from

The P23 frontier file listed 1196 hosts with "ok" health. Re-bucketing it against
every ledger and preflight row showed the number was inflated: 317 of those hosts
had **never had a series-link discovery pass at all** — the P23 preflight only
proved the home page answered.

| bucket | hosts |
|---|---|
| live already | 27 |
| failed a real download | 221 |
| no series link found | 160 |
| unreachable | 471 |
| never probed for series links | 317 |

Three sweeps came out of that:

1. **317-domain sweep** (5 workers): 304 had no discoverable series link on the
   home page, 7 unreachable, 3 live — all three adult, all excluded.
2. **Parallel discovery** on the 304: 57 came back with candidate series URLs.
   46 of 57 then failed with `Site not recognised`; one (`manhwaus.net`) is live
   and archived.
3. **C1 retry batch** of the 39 historical `ACTIVATE_FAILED` sites with the fixed
   binary: 8 live, of which 3 were new (`amangaplanet.com.tr`, `mangatop.org`,
   `nabicix.com`) — all three failed in P23 for reasons already fixed since.

A fourth pass (`disc2`, 68 jobs after de-duplication) produced exactly one live
site (`yaoiscan.me`) for 67 failures, which is the clearest signal that the
HTTP-reachable template pool is now exhausted: what is left either needs a real
new parser or is externally blocked.

## Cost tiers, this round

| tier | count | what |
|---|---|---|
| C0 | 3 | `mangatop.org`, `nabicix.com`, `manhwaus.net` — existing adapters, the only change was the binary that had already been fixed |
| C1 | 1 | `twbzmg.com` (+4 simplified-Chinese mirrors) via the Baozimh host whitelist; alias, not new content |
| C2 | 12 | curated PlainHTML table entries: toongod, wamanga, karikari, hxy4, amangaplanet, mangastep, marmota, nabicix rows, `leitor.*`-style Madara sites via the domain-agnostic TCB |
| C3 | 4 sites + 2 platforms | reader pagination, lazy image attribute chain, chapter-number chain, Madara AJAX fallback, TCB relative href, year-vs-chapter-number |
| C4 | 1 | `Elftoon` (delivered as a thin flight tenant, not a runtime) |

## Defects fixed (all reproduced first)

- `site-probe -discover` accepted `-workers`, then walked the list serially and
  buffered every result until the end: a 340-host batch produced **zero** rows in
  40 minutes. Now it fans out and streams; the same 304 hosts give results in
  40 seconds.
- `Tcb` used the raw `href` of a chapter link, so a site with relative links
  failed every chapter with `blocked URL scheme ""`. Now resolved against the
  series URL.
- Madara profiles had no `/ajax/chapters` path, so a theme that renders the list
  only through that endpoint reported zero chapters (8 sites in the false-negative
  batch). The fallback now exists in both `Test()` and `FetchChapters()`.
- A trailing year in a chapter label was read as the chapter number
  (`Capítulo 66 outubro 1, 2026` → `1`), which made the CLI refuse the range.
- PlainHTML picked the first curated entry whose `Rows` selector matched, so a
  generic `.chapter-list` class could shadow the correct entry and the site ended
  up with an empty list. It now picks the first entry that yields a chapter.
- Reader pages split across `<a id="nextPage">` were silently truncated: hxy4
  archived 5 of 25 pages. Now followed, same host, capped at 60, loop-safe.
- Page URLs that only exist in `data-source` / `data-original` were dropped, which
  archived an empty chapter on wamanga and a 1×1 gif on hxy4.

## Evidence

- `artifacts/manga-downloader-cbz/p24-20261203/` holds 22 CBZ plus a
  `SHA256SUMS.txt` covering exactly those 22 files.
- `docs/site-integration/raw/downloads-p24-20261203.jsonl` (22 records),
  `cbz-archive-p24-20261203.csv`, `regression-p24-20261203.jsonl` (17 sites with
  `l8: true`, each with two run directories, identical archive sha256 and zero
  differing pages).
- Independent audit: `docs/p24/audit.md`.

## Known limits

- Readers whose page URLs are produced by JavaScript we cannot run: manhuagui
  (Dean-Edwards packer + LZString), pipimanhua (obfuscated decryptor),
  ysk-comics (Nuxt client render), vomicmh (empty RSC list), mangatv (packed
  `ts_reader`). These are recorded, not attempted.
- `tiraninha.world` and `1668manga.com` return 403 to this network for both
  host forms; `umimanga.com` serves a 687-byte shell for the reader page;
  `mangarama.com.ua` gates the reader behind its premium plugin.
- Cloudflare-gated sites stay blocked: this machine's `google-chrome` is a stub,
  so the browser-based fallback cannot be exercised.
- The 39 remaining `Site not recognised` hosts each have a distinct DOM; each one
  needs its own evidence before it can join the table.
- Vertical solid-colour pages are still fatal by design; the audit of that rule
  found no reproducible misjudgement, plus one hole (a placeholder card with
  legible text can pass the uniform sampler and get archived as a page).
