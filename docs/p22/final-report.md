# P22 — Final report

**Question:** after P15–P21 the project downloads 88 sites by evidence, but each
new site used to cost a bespoke adapter. Which page structures recur, can one
reusable parser serve several sites, and what does onboarding cost now?

**Answer in one line:** six real structures across seven investigated sites; one
new reusable parser (Next.js RSC flight payloads) plus one data-only onboarding
route; three sites re-verified or newly verified end-to-end (L7 + L8); two
blocked by external conditions; one dropped as out of scope. Two real defects
were found and fixed on the way.

## 1. What was investigated

Seven sites, each by an independent read-only agent plus the lead's own probes,
all against live pages on 2026-12-02. Selection rule: public chapters, public
images, and structure different from the four existing families
(Madara / MangaReader / MangaThemesia / FoolSlide), preferring pages that need a
rendered DOM so the BAC question is answered with evidence.

Sites: `omegascans.org`, `woopread.com`, `linkmanga.com` (assigned) +
`procomic.net`, `taiyo.moe`, `utoon.us`, `s2read.com` (chosen).

Every claim below is backed by a capture, a probe log or a download; the raw
material is in `H:\PersonalComputerSoftware\Code\audits\manga-downloader-p22-20261202\`
and the per-site reports are copied verbatim into `docs/p22/site-reports/`.

## 2. Results

| site | structure | verdict | evidence level | note |
|---|---|---|---|---|
| utoon.us | WordPress "mangaverse" theme: 10 rows static, rest via `admin-ajax` `mangaverse_load_more`; images in `data-src`, 1×1 GIF in `src` | **LIVE + L8** | L8 | existing `grabber/utoon.go` was correct; the earlier UNREACHABLE was a probe artifact (301 → `/en/` → `www.`) |
| s2read.com | stock WordPress + Madara; Cloudflare challenges the egress IP, not the site | **LIVE + L8** | L8 | onboarded as a data record (`sites-v1.json`) — no parser code |
| omegascans.org | Next.js App Router: series page has no chapter list, reader has no `<img>`, page URLs in the flight payload, chapters from a public JSON API, newest chapter paid | **LIVE + L8** | L8 | new `grabber/flight.go` + `grabber/omegascans.go` |
| procomic.net | Next.js App Router, cross-host (`procomic.pro`), page URLs only as `appImages[].desktop` on `app.` host, `images[]` host always 403 | **NOT VERIFIED (preview-limited)** | L5 | images *are* downloadable (3 per chapter on `app.`) but every public chapter is a 3-page preview, so no full chapter exists to verify; 54-chapter series exposes 16 rows and no cursor |
| linkmanga.com | stock Madara behind a Cloudflare managed challenge (every HTML page except `/` is 403; BAC also blocked) | **BLOCKED (CF)** | L1 | only home (30 cards), an admin-ajax `<select>` of 159 chapter options and a 476k-URL sitemap are reachable; image names are not derivable |
| taiyo.moe | REST API + member-gated reader (`/media/…`, `/chapters/…` → `/auth/sign-in`) | **NOT VERIFIED (login wall, API open)** | L1 | the site gates reading while `api.taiyo.moe`/`cdn.taiyo.moe` are open — technically downloadable with a REST family, but out of P22's scope by rule |
| woopread.com | Next.js novel site, text only (`div[data-paragraph-index]`), `robots.txt: Disallow: /` | **DROP** | — | not a manga source |

Matrix movement (`gen_matrix.py`, gate exit 0):

| metric | P21 | P22 |
|---|---|---|
| rows | 154 | 155 |
| LIVE (any recorded round) | 85 | **88** (+3: utoon re-verified, s2read, omegascans) |
| LIVE_HISTORICAL_2026-11-29 | 23 | 22 |
| L8 | 83 | **86** |
| BLOCKED | 24 | 24 |
| IDENTIFIED | 1 | **0** |
| UNREACHABLE | 20 | 20 |
| distinct CBZ hashes | 82 | 85 |

## 3. Code changes

| commit | what |
|---|---|
| `fc7e3b5` | `profile/data/sites-v1.json` + `mergeCuratedSites` (`profile/load.go:195`): project-owned records supersede disabled generated candidates by id, re-validated as a bundle; tests split generated-bundle invariants from merged-bundle invariants |
| `1becba2` | `grabber/flight.go` (shared RSC primitives: `nextFlightStream`, `extractBalancedJSON(At)`, `FlightImages`), `grabber/omegascans.go` (native adapter), `grabber/omegascans_test.go` + 4 fixtures, registry entry, `.gitattributes` (`-text` for fixtures) |
| (this commit) | store evidence-trail fix + two tests, registry golden order, `docs/p22/*`, matrix p22 round |

`teamshadowi.go` lost its private flight decoders (−88 lines) and both it and
`rsccomic.go` now call the shared helpers.

## 4. What actually generalised

1. **The flight payload decoder.** The `self.__next_f` format is identical on
   every Next.js App Router site; the only site-specific part is *which* JSON
   shape holds the pages. `FlightImages` handles the `"images":"$2b"` →
   `2b:[…]` indirection that a naive regex misses — the single detail that made
   a previous attempt on this platform return zero images.
2. **The "series page has no chapter list" rule.** On both RSC sites the DOM
   never contains a usable chapter list, so a selector-driven profile will
   always see zero chapters. The right probe conclusion is "API or flight", not
   "unreachable".
3. **Data-only onboarding for family sites.** `s2read.com` took one JSON record:
   the family selectors already matched, only the record (domains, limits,
   provenance, verification) was missing, and Cloudflare required a proxy rather
   than code.
4. **The probe rule about redirects.** `utoon.us` was mislabelled UNREACHABLE
   for several rounds because the probe parsed a 301 body. Following the chain
   recovered a site with an existing adapter and a 29-page chapter.

## 5. What did not generalise

- **procomic** shows the limit of "RSC = reusable": the same platform but a
  different content host, a different image field (`appImages` vs `images`), a
  cross-host URL rewrite, AVIF packaging, and a chapter list truncated to recent
  rows with an uncaptured cursor. The shared primitives get you the JSON; the
  remaining 40 % is per-site.
- **taiyo** and **linkmanga** are not parser problems at all: one needs a login,
  the other a Cloudflare bypass. Calling them "adapter TODO" would be dishonest;
  they are external blockers.
- **woopread** is a novel site. The downloader's assumptions (images, pages)
  do not apply; supporting it would be a different product.

## 6. Defects found and fixed

1. **Profile store poisoned by a bundle-enabled record** (P1, regression):
   after `s2read.com` was enabled by the shipped bundle, the local store failed
   to load (`enabled profile … has no evidence trail`), silently disabling every
   store-activated profile — `komiku.org` became "Site not recognised". Fixed in
   `profile/store.go`: evidence is required only for profiles the store itself
   enables; two tests pin both halves. Confirmed by re-downloading komiku and
   reproducing its P21 hash `f1c8e8198f9e…`.
2. **Registry golden list drift**: the adapter count test (54) and native count
   test (50) had to be bumped deliberately (55 / 51) and `omegascans` inserted
   at its real position.

Neither was caused by the seven-site investigation; both were caught by running
the full suite and the live spot checks instead of trusting the new tests alone.

## 7. Git record

Branch `ai/rework`, nothing pushed. Commits in this round:
`fc7e3b5` (curated sites) → `1becba2` (flight + omegascans) → *(this)* docs,
store fix, matrix p22. Working tree after the final commit contains only the
long-standing `grabber/mangadex.go` CRLF stat artifact plus untracked scratch
outside the repo.

## 8. Verification summary

- L7 + L8 for 3 sites, two-run whole-archive SHA identical, `differing_pages=0`.
- `go test ./... -count=1` all green; `-race` on grabber/profile/http/packer/
  downloader/cmd all green; `go vet` clean; `gofmt` clean on changed trees;
  five cross-platform builds ok.
- Old-site spot checks: drakecomic (byte-identical to P21), kaynscan,
  madarascans (byte-identical), komiku (byte-identical), guya (chapter 1 is a
  placeholder page refused by validation; chapter 2 verified).
- Matrix `--check` exit 0.

Details: `docs/p22/verification.md`.

## 9. Honest limits

- Seven sites are a small sample; the claim "RSC flight is the next big family"
  rests on two sites (omegascans verified, procomic structurally identical but
  preview-limited).
- The omegascans adapter reads a public API; if that API starts requiring a
  token the adapter breaks even though the parser is fine.
- No new BAC capability was added: BAC was used to prove that the chapter list
  and images are genuinely absent from the DOM, which is why the flight parser
  is the right answer rather than "render harder".
- procomic's cursor, AVIF packaging and cross-host rewrite were documented, not
  implemented. That is deliberate: it is a preview, not a site.
- After the independent audit, five P3 metadata/labelling issues were corrected
  (record method string, adapter labels, provenance path, two verdict labels, the
  matrix ALIAS count); no page count, byte size, archive or hash changed. See
  `verification.md` §8.

## 10. Suggested next step

The marginal value of another Madara site is now a JSON record (cheap but small);
the marginal value of another RSC/API site is a ~200-line adapter plus fixtures
(medium, and the second one will be cheaper than the first because
`FlightImages` exists). The obvious candidates are in the UNREACHABLE/BLOCKED
lists whose failures look structural rather than environmental — but that is a
P23 decision, and P22 stops at the evidence above.
