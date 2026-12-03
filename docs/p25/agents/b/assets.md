# P25.1-B — Reusable assets for the lead

Everything below is reproducible from the repo; nothing was written to `profile/data/`.

## 1. Patched generator (adult-allowed)

* Script: [`tools/p25/profiles/build_profiles_adult.py`](../../../tools/p25/profiles/build_profiles_adult.py)
  — a copy of `MangaResources/scripts/build_profiles.py` (327 lines) with four edits:
  1. `ROOT` no longer derived from `Path(__file__).parent.parent` (this copy lives in the repo), it is
     `MANGA_RESEARCH_ROOT` or `H:\PersonalComputerSoftware\Code\MangaResources`;
  2. new flag `--allow-adult`; the two `if site["nsfw"] … continue` guards become
     `if site["nsfw"] and not allow_adult` (stat `excluded_nsfw` still counts when the flag is off);
  3. `metadata.nsfw = bool(site["nsfw"])` and `metadata.content_rating = "ADULT"` for nsfw rows (the profile
     structs already have `content_rating`, `age_gate`, `access_status` — see `profile/profile.go:89-105`);
  4. everything else (dedupe, priority, limits, `authorization_status=unknown`, `enabled=false`,
     `verification_status=unverified`) is untouched.
* Exact invocation — **cwd must be the research root**, because `repositories.local_path` is stored relative
  (`repositories/sources/…`) and the Mihon family probe only works from there:

```
cd H:\PersonalComputerSoftware\Code\MangaResources
$env:PYTHONIOENCODING='utf-8'
& "H:\PersonalComputerSoftware\Code\compiler\Python\python.exe" `
  "H:\PersonalComputerSoftware\Code\repository\manga-downloader\tools\p25\profiles\build_profiles_adult.py" `
  --allow-adult --out "H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\p25\agents\b\profiles-adult"
```

Without `--allow-adult` the same invocation reproduces the shipped 682-profile bundle byte-for-byte in
*content* (digest differs only by `generated_at`): 682 / madara 431 / mangareader 170 / mangathemesia 71 /
foolslide 10 and `excluded_nsfw: 330`. Use it as the regression check.

## 2. Bundles produced (offline, validated)

| bundle | profiles | digest | validate |
|---|---:|---|---|
| [`profiles-adult/`](profiles-adult/) | **938** (madara 623, mangareader 205, mangathemesia 97, foolslide 13) | `29caa847f3fd1112287c5c0e7da7eafa53745e7d545d05e87c0589f49984a421` | `profiles validate --file` → `schema v1, 938 (0 enabled, 0 verified)` ✅ |
| [`profiles-baseline/`](profiles-baseline/) | 682 | `11ee7463006b0912fa659879540716fd7040f598bcbfaafef1ae178c8914e7d5` | same command, `682` ✅ |

* `new-adult-profile-ids.txt` — the **256** ids present in the adult bundle and absent from the baseline
  (madara +192, mangareader +35, mangathemesia +26, foolslide +3), all `nsfw=true`,
  `content_rating=ADULT`, `authorization_status=unknown`, `enabled=false`, `unverified`.
* `profiles-adult/profiles-candidates.csv` — one row per profile with `nsfw` column, ready for triage.
* Nothing was live-activated and no image was downloaded; the adult profiles are unverified on purpose.

### Lead integration steps

1. Take `build_profiles_adult.py` (or the four-line edit) upstream into `MangaResources/scripts/` and wire
   `--allow-adult` into the catalog build so the shipped bundle is produced by the canonical generator.
2. Regenerate the **whole** bundle with `--allow-adult` (938 profiles) rather than merging; the 682 stay
   byte-identical in behaviour because their `nsfw` stays false and their `content_rating` stays `GENERAL`.
3. Flip `metadata.nsfw` for the 27 already-present adult-domain profiles listed in
   [`adult-profile-census.csv`](adult-profile-census.csv) (`profile_exists=yes`); they are currently
   `nsfw=false` and would otherwise be enabled without the new `--allow-adult` guard.
4. **Exclude** `auto-madara-my.id` and `auto-foolslide-org.es`: their `domains[]` are public suffixes
   (`my.id`, `org.es`) shared by dozens of unrelated sites — a generator bug (`canonical_domain` fallback),
   not a real site. Add `my.id` to `PUBLIC_SUFFIX_2`.

## 3. Family-level selector knowledge (concrete strings)

From `grabber/generic.go` `genericSpecs` (lines 57–100) — the selectors the adult confirmations were validated
against:

```
madara        title h1
              chapters li.wp-manga-chapter
              images   div.reading-content img
              search   .c-tabs-item__content  /  h3 a, a[href]
mangareader   title h1
              chapters #chapterlist > ul > li, #en-chapters > li.chapter-item
              images   div#readerarea img, .container-reader-chapter > div > img  (+ ts_reader fallback)
              search   .manga-item, .listupd .bs
mangathemesia title h1.entry-title, h1
              chapters #chapterlist li
              images   #readerarea img  (+ ts_reader.run fallback)
              search   .listupd .bs .bsx  /  a[href]
foolslide     title h1.title, h1
              chapters div.list div.element, div.group div.element
              images   none — reads `var pages = [...]` (pageJSON)
              search   POST search/search/ with field `search`
```

New, adult-specific observations to fold into family detection (they are *not* in the Go code today):

* **MangaThemesia is over-represented in the adult catalog**: all four confirmed MangaThemesia sites here
  (`hentaideck.com`, `hentaidesi.com`, `doujin69.com`, `rakuentranslations.com`) are adult, and the adult
  bundle adds 26 mangathemesia profiles vs. 71 total in the stock bundle. A `.bsx` + `#chapterlist` page must
  be classified MangaThemesia **before** Madara, because WP-Madara child themes reuse `.bsx` in listings.
* **Madara chapter list is not always `li.wp-manga-chapter`**: some adult Madara installs render chapters
  through the "list" reader (`styleList`), and the series page exposes `div.reading-content` only on the
  chapter page. `li.wp-manga-chapter` was present on 5/9 confirmed Madara sites, `div.reading-content` on the
  other 4 — treat either as sufficient evidence, and do not require both on the same URL.
* **Series URL infix varies per install**: `/manga/<slug>/` (most), `/webtoon/<slug>/` (pornhwaz.com,
  webtoontr.net), `/series/<slug>/` (cartoonporn.to), `/comics/<slug>/` (mangalivre). Activation must be given
  the site's own URL; constructing `/manga/<slug>` will 404 on those installs.
* **Age gates are not HTTP blocks**: the adult Madara sites served full markup to a plain `GET` with no cookie
  (only 10/80 answered 403, all Cloudflare). No cookie/`--allow-adult` interaction is needed at the HTTP layer;
  the flag is purely a policy gate in the CLI.

## 4. Other script assets

| script | purpose |
|---|---|
| `tools/p25/profiles/adult_census.py` | builds the 599-row census + 243-row family shortlist from DB + bundle + ledger |
| `tools/p25/profiles/explain_existing.py` | proves why each of the 27 adult-domain profiles exists (second `nsfw=0` row) |
| `tools/p25/profiles/build_profiles_adult.py` | the patched generator above |
| `tools/p25/profiles/diff_bundles.py` | adult-vs-baseline delta, writes `new-adult-profile-ids.txt` |
| `tools/p25/profiles/probe_family_markers.py` | homepage marker sweep (80 domains) |
| `tools/p25/profiles/probe_series.py` | decisive series-page probe (26 domains) |
| `tools/p25/profiles/merge_coverage.py` | merges both probes into `family-coverage.csv` |
| `tools/p25/profiles/activate_failed_review.py` | aggregates the P23/P24 ledgers into `activate-failed.csv` |
