# P25.1 / Agent E — cross-site structural map and capability expansion

Scope: find repeated DOM/JSON templates over the **whole** inventory (not the previously probed subset),
identify parsing primitives that cover many sites at once, and rank capability additions by sites-per-effort.

Artifacts: `clusters.csv` (machine-readable), `primitives.md` (per-primitive detail + code shapes),
`samples/` (10 saved pages/fragments proving the signatures, see `samples/README.md`).

---

## 1. Method (and its limits — read before quoting the numbers)

Populations that had never been fingerprinted (0 domain overlap with `/tmp/p24-cluster/classify.json`
and `docs/p23/frontier-ok.csv`):

| pool | rows | check_status ok | declared family |
|---|---|---|---|
| **P-A** `excluded_reason` empty | 320 | 307 | madara 174, mangareader 56, native 53, mangathemesia 35, foolslide 2 |
| **P-N** `nsfw=yes` | 575 | 330 | 4 rows with any profile; 571 with nothing |
| total never-fingerprinted | **895** | **637** | — |

Sample: 116 domains (54 from P-A, 62 from P-N deduped by final host), fetched through the proxy with
curl (Chrome/131 UA, 28 s timeout, https then http). 76 gave a classifiable page; 40 were unreachable
(18×403, 8×503, 3 transport errors, 2×404, 1 each 408/521/522, 6×0-byte).

Fingerprints used: generator meta, WP theme slug, marker literals (`self.__next_f`, `_nuxt`, `_app/`,
`astro-island`, `ts_reader`, `alg_lib`, `window.__bdata`, `listupd`, `wp-manga`, `cf-chl`), series-link
regex, URL shapes, title pattern. Cross-checked against a 269-homepage corpus (194 P24 + 75 fresh).

Limits, stated because they bound every estimate below:
- **No browser available** (chrome stub), so Cloudflare-walled and JS-gated sites are classified only as
  "walled", never by their real template.
- One homepage per domain; `ts_reader` and the MangaThemesia reader live on chapter pages, so C03 is
  under-detected by construction.
- N = 76 classifiable pages. Shares carry roughly ±10 percentage points; the inventory estimates are
  order-of-magnitude, not counts.

## 2. Headline result

**16 clusters identified, 13 with ≥2 observed members.** Four are served by an existing code path today
(C01, C02, C03, C04) — but for two of those the inventory's family label is wrong more often than right.
Five are pure template families we cannot parse at all (C05–C09). Four are not templates but gates or
artefacts (C12 Cloudflare, C13 anti-bot shells, C11 hash SPA, C16 parked/spam).

Class distribution of the 76 classifiable fresh pages:

| class | total | P-A | P-N |
|---|---|---|---|
| WP_MADARA (C01) | 14 | 6 | 8 |
| WP_MANGAREADER (C02/C03) | 13 | 11 | 2 |
| Cloudflare wall (C12) | 13 | 2 | 11 |
| OTHER / unresolved (C06–C08, C11, C13, C14, C15) | 20 | 11 | 9 |
| CUSTOM_HTML (C09, komiku, mangafox, …) | 6 | 2 | 4 |
| custom WP theme (C10) | 4 | 1 | 3 |
| Next App Router (C05) | 2 | 2 | 0 |
| parked (C16) | 4 | 1 | 3 |

## 3. Cluster map

Full signature / membership / effort in `clusters.csv`. Condensed:

| id | template | observed | est. inventory | existing capability | gap |
|---|---|---|---|---|---|
| C01 | Madara WP (`wp-manga`, `li.wp-manga-chapter`, `/ajax/chapters`) | 21/269 corpus, 14/76 fresh | ~70 | `profile-madara` | 8/40 NSFW Madara sites have **no** family label |
| C02 | MangaReader/oremanga/mangastream (`listupd`, `#chapterlist > ul > li`) | 17/269, 13/76 | ~55 | `profile-mangareader` | 10/12 rows labelled mangathemesia render this |
| C03 | MangaThemesia reader (`ts_reader.run`) | 1 homepage / 10-12 reader pages | ~40 verify-only | `tsReader: true` | not homepage-detectable; needs chapter-fetch verification |
| C04 | FoolSlide (`var pages =`, POST `search/`) | 9 declared, 0 reachable in sample | 9 | `profile-foolslide` | never verified live |
| C05 | Next App Router flight (`self.__next_f`) | 31/269, 5 have bespoke adapters | 30-45 | `flight.go` images only | no generic chapter list; 16/31 hide the catalogue from HTML |
| C06 | Nuxt (`window.__NUXT__`) | 7/269 | 8-15 | none | no reader |
| C07 | SvelteKit (`_app/immutable`) | 5/269 | 6-12 | none | per-site API |
| C08 | Astro islands | 4/269 | 5-10 | none | per-site JSON |
| C09 | ALG PHP reader (`/read/manga/<slug>/<ch>/<page>/`, `#chapterTable`) | 3/269 | 3-8 | none | new walker |
| C10 | private WP themes (mercury, galsa, manga-tema, bryaoi) | 6 domains | 20-30 | `plainhtml.go` hardcoded list | needs config-only selector family |
| C11 | `window.__bdata` hash SPA | 3/269 | 5-10 | none | API inside minified JS |
| C12 | Cloudflare interstitial | 13/76 fresh, 55/269 marker | 60-110 | `plain-html-browser` (unusable here) | clearance infrastructure |
| C13 | 2.7-3.1 KB "Redirecting…" shell | 8/76 | 20-40 (unproven) | none | gate, not template |
| C14 | htmx + `/api/` (komiku.org) | 1/269 | 1-3 | none | endpoint replay |
| C15 | Angular shell (hana-book.fr) | 1/269 | 1-2 | none | unknown API |
| C16 | parked / spam redirect | 8+ fresh, 1 hijack | 25-40 | none — should retire | inventory says `ok` for some |

Members and exact evidence strings are in `clusters.csv`; the saved proofs are in `samples/`.

## 4. What the primitives already cover

Detail in `primitives.md`; the short version:

- `grabber/generic.go:55-100` `genericSpecs` is the whole adapter for C01/C02/C03/C04 — four family rows.
- `grabber/generic_tsreader.go` closes the reader half of C02/C03.
- `grabber/generic.go:443` `extractPageManifest` + `pageJSON` handles C04's inline page array.
- `grabber/flight.go` already parses the Next flight stream and `FlightImages` gets reader images for
  elftoon/luascans — i.e. **the hard part of C05 (joining chunks, `$<id>` refs) is written and tested**;
  only the series→chapter-list mapping is missing.
- `grabber/plainhtml.go` proves the CSS-selector approach works for the one-off sites (C10), it is just
  not config-driven.
- `tools/site-probe/discover.go` already finds detail links for C01/C02/C03/C09; it cannot help the 13
  Next sites with JS-rendered catalogues, and no regex change will.

## 5. Ranked capability expansion (sites per unit effort)

| # | item | clusters | sites gained | effort | Go change? | risk |
|---|---|---|---|---|---|---|
| 1 | **Verification + relabel + selector overrides for Madara/MangaReader** (run `Test()` against every family-labelled row, add `overrides-v1.json` selectors for the variants: desire-scans-child, mangastream, oremanga, murim) | C01, C02, C03 | **80-140** | S | no | low; purely additive, existing error paths report "no chapters found" |
| 2 | **Generic Next flight chapter list** (`initialChapters`/`chapters` decoder + per-profile `chapterPath`), reuse `nextFlightStream`/`FlightImages` | C05 | **30-45** | M | yes (~120 lines + tests) | medium: payload only on some apps (promanga is empty), `initialChapters` paginates |
| 3 | **Config-only "custom" family** (overlay `profile.Selectors` on an empty spec), then one JSON profile per private WP theme | C10 (+C09/C14 later) | **20-30** | M | yes (~15 lines) | low-medium: silent 0-chapter failures if selectors are wrong; `Test()` must stay loud |
| 4 | **Cloudflare clearance path** (cookies/proxy or real browser) | C12 | **60-110** | L | no/adjacent | high: legal/ToS, maintenance, not a parser |
| 5 | **Collapse the mangathemesia family into mangareader** (taxonomy only; keep `tsReader`) | C02, C03 | 0 new, 40-70 rows reclassified | S | no | low; the mts spec (`#chapterlist li`) is a strict subset of mangareader's selector list |
| 6 | **ALG `/read/` walker** (chapter table + `<ch>/<page>/` pagination) | C09 | 3-8 | M | yes | low; pagination loop is the only complexity |
| 7 | **SPA framework APIs** (SvelteKit, Astro, Nuxt: one small adapter each, endpoint found per site) | C06, C07, C08 | 19-37 | L | yes ×3 | high per-site cost, no shared shape |
| 8 | **`window.__bdata` hash-SPA reader** | C11 | 5-10 | L | yes | high; endpoints inside minified bundles |
| 9 | **FoolSlide verification pass** (fetch one chapter per declared row) | C04 | 0-9 | S | no | low |
| 10 | **Retire parked/spam/hijacked rows** (astrascans, herenscan→betting, four 0-byte hosts) | C16 | negative (cleanup) | S | no | none |

Honesty notes:
- Items 1 and 3 are **estimates from a 76-page sample**, not counts. Item 1's upper bound assumes the
  declared-family distribution holds and that most "OTHER" in P-A are JS-gated rather than different themes.
- Item 4's 60-110 is the largest raw number and the least actionable: it is infrastructure, and until it
  exists those sites cannot even be classified.
- Item 2 is the only item where the underlying hard primitive (flight chunk join + `$id` indirection) is
  already merged and tested; that is why it ranks above items that "look" bigger.
- Nothing in this list is a guess about *code*: every capability named exists at HEAD. The guessing is
  confined to the inventory extrapolations, which are labelled `est.`.

## 6. What I could not classify

1. **20/76 fresh pages (OTHER)** — no recognisable marker. Of those, 8 are 2.7-3.1 KB "Redirecting…"
   shells (novelmic, manhuazone, seitacelestial, 4uscans, astrames, freecomiconline, seinagi, hensekai),
   1 htmx (komiku), 1 Angular (hana-book), 2 Next, 2 `__bdata` SPAs, rest unknown. Without a browser
   these are terminal.
2. **40/116 unreachable** — 18×403 and 8×503 are very likely the same Cloudflare wall (cf marker present
   in the 13 that did return a challenge page); 6 returned HTTP 200 with an empty body.
3. **`ts_reader` prevalence** — cannot be measured from homepages; the corpus shows 1 marker while 10/12
   mangathemesia-declared sites proved to be MangaReader-markup. Any claim of "N ts_reader sites" from
   homepage data is a lower bound only.
4. **hentaifox.com** — a gallery (`/category/manga/`, `/parody/`), no chapter model; should be dropped
   rather than adapted.
5. **herenscan.com** — inventory `final_url` is a Vietnamese betting site (`moimuoihaiphong.com`): domain
   hijack or parked redirect. Its family label (`madara`, theme `mercury`) is stale.

## 7. Was the P24 "template pool is exhausted" conclusion wrong?

**Yes as stated, no as scoped.** Three separate problems:

1. **The claim was never tested on 895 of 3378 inventory rows.** `classify.json` (194 homepages) and
   `frontier-ok.csv` have **zero** overlap with the 320 `excluded_reason`-empty rows and the 575 NSFW
   rows. P24 exhausted *its own probe list*, which had been built from the failing buckets of earlier
   rounds. The 13 Cloudflare walls in the fresh sample (11 of them NSFW) and the 31 Next sites in P24's
   *own* corpus were never treated as template classes — walls were counted as failures, Next sites as
   "no series found".
2. **The pool is not empty where it was never looked.** 20% of the NSFW sample (8/40) is stock Madara
   and 5% stock MangaReader — ~83 sites in that pool alone that need only a profile row and a
   verification run, no new parser. That is not "exhausted", it is "unlabelled".
3. **The conclusion conflated "has a family label" with "we can parse it".** Measured precision of the
   declared family on the A-sample: `madara` 5/11 ≈ 45 %, `mangareader` 1/8 ≈ 12 %,
   `mangathemesia` 10/12 render MangaReader markup. 682 rows carry a family label; the label is a
   provenance declaration from keiyoushi/Kotatsu, not an observation of our parser.

Where P24 was right: the **cheap** generic families really are saturated. Every WP-family gain left is
config + verification (items 1, 3, 5 above), and the remaining genuinely new parsers are 3-45 sites each,
in frameworks that share no DOM. There is no fourth `genericSpecs` row that unlocks hundreds of sites.

## 8. Recommended next steps (in order)

1. Run `Test()` over all 682 family-labelled rows and write `overrides-v1.json` for the variants found
   (item 1). This is measurable in one run and needs no Go change.
2. Add the `initialChapters` decoder behind a `flightChapterPath` profile field and wire `Test()` to it
   (item 2). `monomanga.com.tr` is the fixture; `promanga.pro` is the negative fixture.
3. Do not start C12 (Cloudflare) or C06-C08 (SPA APIs) until 1 and 2 are done — they are 5-10× the effort
   per site and 4 cannot even be measured without a browser.
4. Fix the inventory itself: `check_status`/`final_url` are stale for hijacked and parked domains (C16),
   and `family` should be store-observed, not provenance-declared.
