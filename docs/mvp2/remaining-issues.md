# mvp2 — remaining issues

Split by what a reader should do about each one. Nothing here blocks the local
delivery; the "blocks public release" list is what must be settled before this
goes anywhere public.

## 1. Non-blocking defects and work for a later round

1. **194 sites are recognised by a series URL but not by any adapter.** This is
   the honest parser backlog, not a filter artefact (the count is
   `CLOSED_UNRECOGNISED` in `docs/mvp2/remaining-ledger.csv`; earlier editions of
   this page said 202, which predated the canonical-evidence pass). The three clusters with
   evidence are now **closed**, and the restarted subtasks are what closed them
   (`docs/mvp2/agents/{readfairy,plainhtml2,heavy}/`):
   - the `readfairytail` network — **closed**: a new `readfairy` adapter serves
     all four hosts (551 chapters on Fairy Tail, 47 pages downloaded, L8);
   - the `w-number` single-series WordPress network — **partly closed**: one
     appended PlainHTML selector entry covers `w85.thetowerofgod.com` (113
     pages) and `w14.maid-sama.com` (30 pages), both L8. `w22…` lists only 102
     of 259 chapters and `w5…` uses a different template, so neither was
     claimed rather than silently truncating a catalogue;
   - `hentaireader.org` — **classified blocked-by-runtime**: `#readerarea` is
     empty in the 200 response and the gallery is built by an obfuscated
     `reader-blob.js`; the server-derivable CSS-background path would need a
     capability no `SiteSelector` has, so no code was written.
   Also closed in the same pass: `webtoonoku.org` (3,839 chapters, new
   `webtoonoku` adapter) and `tonarinoyj.jp` (static episode JSON, prev-chain
   walk, new `tonarinoyj` adapter). Classified rather than adapted:
   `dashumanhua.com` and `manhuagui.com` (packed `eval(...)` readers, zero
   `<img>` in the response), `pie.co.jp` (its "chapters" link out to
   `yondemill.jp`/Amazon), `matogrosso.jp` (site says it stopped updating).
2. **The remaining 1,057 "no series link" and 1,237 "dead" sites are mostly
   rule-collection debris.** Re-probing them costs days and yields nothing; the
   states are recorded so nobody repeats that work by accident.
3. **61 domains are rejected by the Go TLS client** (expired certificates, e.g.
   `sushiscan.fr` expired 2026-11-21). An external condition; relaxing
   verification is not an option.
4. **The embedded catalog snapshot still carries the upstream NSFW boolean**
   (`GENERAL 3039 / ADULT 588`), while the inventory derives `2785 / 594` after
   overrides and the hostname signal. Both are documented in
   `docs/mvp2/data/report.md`; the snapshot is generated upstream and was not
   regenerated without authorization.
5. **`check_results.final_url` is corrupted upstream** by a permutation:
   2,529/2,682 non-null values name a host that is not the row's own domain.
   2,129 were deterministically realigned, 1,337 remain unknown.
   Consequently `access_status` in every derived table is a **lower bound**, and
   the reports say so.
6. **Six LIVE pairs in the matrix are the same content on two domains**
   (`drakecomic.net/org`, `genztoons.org/genzupdates.com`,
   `guya.moe/guya.cubari.moe`, `cnbzmg.com/twmanga.com`,
   `manhuabug.com/manhuathai.com`, `renrensm.com/.org`). They are labelled, not
   deleted: the rows are historical evidence. Alias grouping gives 196 grouped
   LIVE sites from 212 rows.
7. **The MANWA mirrors carry upstream labels that disagree with each other**
   (`manwari.cc` ADULT, `manwali.cc`/`mwuu.cc`/`manwadz.cc` GENERAL, `manwauu.cc`
   absent). Only `manwauu.cc` was downloaded and verified; the others are marked
   `identified`. A user filtering by `--content-rating` should not be surprised
   by these, and the fix belongs in the upstream catalogue, not in a guess here.
8. **`baozimhChapterNumber` cannot parse season tags** (`[第二季] 第170話` →
   positional numbering, so chapter 170 returns `[第78話]`). Deliberately
   unchanged: guessing season semantics risks fetching the wrong chapter.
9. **`verify-cbz` success is not proof of complete content.** It proves the zip,
   the images and (now) that the reader declared the page count. A parser that
   silently drops pages is caught for Tcb and for the generic path, but a
   *site-specific* adapter could still be lossy; per-site page-count checks are
   the honest next step.
10. **`mangarama.com.ua` needs `-C 2`**: its media CDN answers 429 above that
    page concurrency. The rate limit is the site's, not ours; raising our own
    retries would only generate more 429s.
11. **`hotcabaretscan.com` renamed chapter 1 during the round.** The output
    filename changed while the archive bytes stayed identical (same sha256), so
    the evidence is stable but the filename is not.
12. **Reruns of a *different* engine version legitimately change archive bytes**
    (the zip comment, mtime normalisation, image re-encode). Evidence always
    records the binary sha256 for that reason; an L8 claim is only valid for the
    pinned binary.
13. **The sweep and the adapter path disagree on some hosts.** `jjmhw.cc` was
    recorded `CLOSED_NO_CHAPTERS` by a sweep pass (one book showed a
    `uniform-colour placeholder image (720x800, ~#ffffff)`) while the adapter
    itself downloads that host's other books with 220 pages and a stable
    sha256. The ledger now lets a canonical archived row outrank an agent sweep
    row, and the disagreement is recorded rather than one side being deleted;
    the placeholder rejection itself is worth a second look later.
14. **`doujinx-h.com` answers browsers but resets the Go client.** Re-checked this
    round: the homepage returns 200 in 1.3 s through the proxy, while
    `tools/mvp2/identify` and the downloader get
    `read: connection reset by peer` on the series URL — the same shape as
    `starzmanga.net` (curl 200, Go 403). Its two runs are archived and L8, but the
    adapter attribution stays `unknown` with a note rather than being guessed from
    a page the shipped client cannot fetch.

16. **The readfairytail network is a client-rendered site, not a missing
    selector.** The sweep agent reported 588 chapter anchors and 159 static
    `cdn.readfairytail.com` images, implying a cheap fix. Checked by hand on
    2026-12-03: the homepage's "chapter anchors" are direct
    `/chapter/<slug>-chapter-N/` links to *chapters*, not a series listing;
    the real series page is `https://ww9.readfairytail.com/manga/<slug>/` (200,
    232 KB) and it contains the title (`h1`) but **no chapter list** — the payload
    is loaded by a Vite bundle (`/build/assets/site-*.js`), and the two obvious
    endpoints (`/manga/<slug>/chapters/`, `/api/manga/<slug>/chapters`) both 404.
    Chapter pages themselves are cheap (`img.js-page` with plain `src`), so this
    is one JSON endpoint away from being a thin adapter; without it the site needs
    a JS runtime for the chapter list, which is more than one source is worth
    today. Recorded so the next round does not re-derive it.
15. **`lectovela.com` apex is `DEAD`, `leer.lectovela.com` serves content.**
    `leemiau.com` is an entry point to `leer.lectovela.com`; the apex row comes
    from a probe that saw no site. A future pass should probe subdomains before
    marking an apex dead, since that is exactly the shape that hid three adult
    LIVE sites in P25.1.

17. **The short-chapter marker is self-declared.** `packer/short.go` mints
    `mangadl-short:v1 pages=N declared=N` from `chapter.PagesCount`, and the Tcb
    reader derives that number from the same page list it downloaded. A 1–2 page
    truncation that survives the two guards above would therefore describe itself
    as a complete short chapter. Only `verify-cbz -min-pages 4` proves otherwise.
    The marker is honest for reader-declared short chapters (toonhunter) and is
    not, by itself, proof of completeness — treat a short archive as L7 evidence
    plus a note, never as a complete chapter.
18. **Two archives carry a marker from an earlier build.** `azorafly.com` (16
    pages) and one other row were downloaded before `ShortChapterMinimum = 3`
    landed, so their zip comment says `pages=16 declared=16`. The bytes are the
    real evidence; re-running them today produces no comment. Re-download before
    quoting their comments.
19. **A progress-bar write sat outside the mutex — fixed.** `cmd/root.go` rendered
    the mpb bar straight to `barOutput` (the same writer as `progressOutput` on a
    terminal) while chapter workers wrote "saved file" lines under `progressMu`.
    The bar now draws through `lockedWriter`, which takes the same mutex, so a bar
    refresh cannot cut a log line in half. `cmd/progress_writer_test.go` proves it
    with a writer that fails if two writers are ever inside `Write` at once.
20. **The one-off `tools/mvp2/_*` scripts are now documented — resolved.** The
    audit was right that they can rewrite docs, ledgers or sources if run blindly.
    `tools/mvp2/README.md` classifies every tool as permanent, read-only reporter,
    anchor-asserting document patch, or state mutator, and names what each mutator
    changes. The four superseded `_update_install*.py` installers were deleted in
    favour of `update_install.py`, which re-hashes the artifacts it documents.

## 2. Unresolvable external blocks (do not re-invest)

- **252 blocked sites**: Cloudflare `cf-ray` challenges, `Attention Required!`
  pages, hard 403/429/451, login walls. Not bypassed, not to be bypassed.
- `18comic.vip`, `bakamh.com`, `18mh.org` (Cloudflare), `mycomic.com`
  (Cloudflare on every header combination, with and without proxy),
  `kalamhw.com` (Chinese click challenge), `yurinekoz.com` (login 405),
  `hentaizone.xyz` (403), `sayhentai.net` (429 + JS shell).
- `manhuagui.com`: the chapter page has zero `<img>` and its payload is a decoy
  (`['\x73\x70\x6c\x69\x63']` = "splic"). Adapting it would mean implementing
  their obfuscation, which is out of scope by policy.

## 3. Needs a user decision

- **The 938 generated profiles (256 net-new) are not installed.** They pass
  `profiles validate` but were never enabled; enabling them would add candidate
  sites whose quality is unproven. Do you want them installed in the user
  profile store as `enabled: false` for review, or left as a repository
  artefact?
- **Upstream `MangaResources` fixes.** The `check_results` mis-join and the
  stale NSFW labels are upstream data defects. Fixing them needs authorization
  to modify the research DB, which this round deliberately did not take.
- **Public release.** Nothing has been pushed or published. A public release
  needs: a decision on adult-catalogue display, licence/provenance review of the
  test fixtures and CBZ archives, and (optionally) an installer and code
  signing.
- **arm64 hardware testing.** The Linux arm64 binary is built and reproducible
  but was never executed (no aarch64 emulation here). If the Ubuntu tablet is
  available, one smoke run would close that gap.

## 4. Blocks public release

None of these blocks the local delivery. For a public release:

1. **No code signing / no installer.** The Windows `.exe` is unsigned, so
   SmartScreen will warn. Acceptable for a CLI, not for a "product".
2. **arm64 unexecuted** (see above) — keep it labelled build-only.
3. **Test fixtures and CBZ archives are local-only.** They contain third-party
   page images; they must not be published with a release. The licence review of
   fixtures, dependencies and the adult-catalogue display policy is a release
   gate, not a code task.
4. **The embedded catalog snapshot is upstream-stale.** A public release that
   claims "3,627 sites with content ratings" would be quoting upstream labels,
   not verified classification. The wording in `product-results.md` and
   `site-results.md` keeps the distinction; a release note must keep it too.

21. **One `zazamanga.com` series serves its images from a CDN that refuses us.**
    `https://cdn.zinmanga1.com//zin/<slug>/1/0.webp` answers 403 `text/html`
    through the proxy with and without `Referer`, with and without the Fetch
    Metadata headers, and with either one or two slashes. The *site* downloads
    fine on another series (`confessional-sex`, 152 pages, L8), so this is a
    per-CDN block, not an adapter defect: the site's own page embeds those URLs
    and a browser would load them. Recorded as an external block; no header
    change is justified by one host.
22. **`oremanga.net` downloads but loses its chapter title.** The series page
    lists fewer chapters than the Next.js payload carries, and the reader yields
    the attribute words `width`/`height`/`blurhash`/`src`/`saver`/`puzzle` as
    image candidates (now dropped, and the 120 real pages download). The output
    is named `… - untitled.cbz` because no `SiteSelector` entry supplies a
    chapter-title selector for this host. Cosmetic, and cheaper to fix with the
    generic entry than to guess.
23. **Flight chapter decoding and Madara chapter-API paging are verified; the
    remaining bucket-b hosts need route or reader evidence.**
    `FlightChapters` handles the five archived list shapes, numeric strings,
    decimals and id templates, and refuses an explicit truncation flag; one
    adapter covers the 20 bucket-b domains. Six of them now have two independent
    verified runs (section 3c of site-results.md), and `Tcb` chapter-API paging
    unblocked `clanmanhwa.com` with an archive byte-identical to the earlier
    overlay proof. Still open, per host: `revivalscans.com`, `punkrecordz.com`,
    `yurinekoz.com` and `astramanga.org` list chapters but expose no reader route
    or no payload URL, so the adapter aborts instead of archiving a short
    chapter; `nuviatoon.org`, `kawaiimanga.org`, `platinumlilyscan.com` and
    `toongrab.com` render readers client-side, and `toongrab.com` also reports an
    incomplete payload (20 entries against 32 visible anchors);
    `philiascans.org`, `renascans.net`, `nexusscanlation.com` and the Madara apex
    hosts answer 403 or reset connections when fetched in a burst, so they stay
    recorded as walls rather than defects; `yaoflix.fit` has no DNS and the
    working entry point is `yaoflix.nl`.

24. **A white empty page was treated as a placeholder** (fixed in this tree).
    `readfairytail.com` chapter 1 carries one plain white page; the validator
    called it a placeholder and the chapter was refused. A fully opaque solid at
    or above 240 in every channel is now accepted as a blank page; grey,
    saturated, black and transparent solids are still refused. Re-run
    `downloader/validate_blankpage_test.go` if the rule changes again.

25. **Explicit stop list: nine hosts that were investigated and are not worth
    another round.** Each one was probed with the current binary, the reason is
    the same class the earlier sweeps recorded, and closing them is a decision
    rather than a missing capability. Re-open one only if its site changes.

    | host | what happens | why we stop |
    |---|---|---|
    | `yurinekoz.com` | lists chapters, reader yields 0 pages | image list is fetched after hydration; no `images`/`pages` array in SSR |
    | `renascans.net` | lists 56..64, 0 reader pages | same client-rendered reader |
    | `philiascans.org` | 0 pages | same, plus 403 on burst |
    | `nuviatoon.org` | 40 chapters via DOM anchors, 0 reader pages | `/comics/<slug>/chapter/<n>` works but the image API is unknown |
    | `kawaiimanga.org` | `hasPart` gives absolute reader URLs, 0 images | reader calls `POST /api/ad-attempt` on an external host; needs a runtime |
    | `platinumlilyscan.com` | 1 chapter, `pageCount 49`, `pages: []` | payload declares pages it does not carry |
    | `toongrab.com` | refuses: "20 payload entries, 32 visible anchors" | payload truncated to the newest 20 of 373; completeness cannot be proven |
    | `astramanga.org` | "no chapters with a usable URL and number" | series page has no chapter array at all |
    | `nuviatoon.org`-class `nexusscanlation.com` | connection reset on burst | transport-level block; single fetch succeeds, batch does not |

    Yield context, so this list is not mistaken for laziness: the last full sweep
    probed 1,312 remaining domains and produced 8 LIVE (0.6 %). Continuing the
    tail costs hours per source while the matrix already carries 222 LIVE sites
    and 215 at L8. The recommendation is to spend the next round on the first-use
    path instead, and that is what the Windows re-check below covers.

26. **Windows first-use path re-checked against the shipped candidate.** The
    docs audit found the quick start was the most likely place for a Windows
    user to give up; after the corrections, the README block and the install
    page were executed verbatim from a fresh directory with the published
    binary (not a repo build), and the transcript is recorded in
    `docs/mvp2/install/install-verification.md`. `--version`, `sites`,
    `search -x`, a chapter download into a path with a space, and
    `verify-cbz.exe` all run from the page's own commands.
