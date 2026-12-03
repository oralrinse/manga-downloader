# P25.1 independent audit — Agent F

- Repo: `H:\PersonalComputerSoftware\Code\repository\manga-downloader` (HEAD + working tree as observed 2026-12-03 11:16–11:28 Asia/Shanghai).
- Data root: `H:\PersonalComputerSoftware\Code\MangaResources` (`database\manga.db`, opened read-only via `file:...?mode=ro`).
- Scope: read-only audit. The only files written are under `docs/p25/agents/f/` (this report, `filter-chain.csv`, and the three reproduction scripts).
- Every number below was re-measured, not copied from `docs/p24/` or `docs/p25/ledger/`.

> **The tree moved during the audit.** At 11:16–11:19 the three adult sites were absent from the matrix. At 11:20–11:25 the lead regenerated the inventory, appended four `p25-20261203` records, ran the L8 regression, and rewrote the matrix (mtime 11:25:27). Claim 2 and claim 5 therefore have two states; both are reported with timestamps. This is the single most important caveat in this report: a later reader must not compare a 11:16 number with a 11:25 file and conclude a defect.

## Verdict table

| # | Claim | Verdict |
|---|-------|---------|
| 1 | DB baseline: 3627 / 4802 / 29985; nsfw 0→3039, 1→588 | **CONFIRMED** (exact) |
| 2a | Three adult LIVE CBZ exist, sha256 match | **CONFIRMED** (hashes exact; at 11:16 evidence was `/tmp`-only, by 11:25 also archived) |
| 2b | The three are in the DB with `nsfw=1` and absent from the matrix | **WRONG** — all three are `nsfw=0`; matrix absence was true only before 11:25 |
| 2c | The three are still reachable now | **CONFIRMED** (HTTP 200, no interstitial) |
| 2d | "The P24 sweep recorded exactly three adult LIVE sites" | **WRONG** — there were **four**; `hentaideck.com` is also LIVE in the P24 corpus and was never restored |
| 3 | The NSFW filter chain was removed | **WRONG** — the Go runtime is clean, but the sweep/archive pipeline and the inventory's capability labels still drop adult sites |
| 4 | New classification code: old JSON decodes, `nsfw` verbatim, ADULT not "unusable", `--allow-adult` is authorization only | **CONFIRMED** for the code; **caveat** for the shipped catalog snapshot |
| 5 | Matrix integrity and totals | **CONFIRMED at baseline, superseded at 11:25**; 6 LIVE mirror pairs double-counted; no content column |
| 6 | Ledger: duplicate domains, mirror clusters, UNKNOWN→ADULT | **CONFIRMED WITH DEFECTS** (138 duplicate canonical groups / 262 extra rows, 587 mirrors, 82 GENERAL rows excluded as `nsfw`) |

---

## Claim 1 — database baseline: CONFIRMED

Command (script `docs/p25/agents/f/dbcheck.py`, sqlite3 URI `mode=ro`):

```text
websites        3627
source_rules    4802
website_sources 29985
nsfw            0 -> 3039   1 -> 588
nsfw NULL       0
nsfw non-0/1    0
typeof(nsfw)    all integer
```

Extra adversarial checks (all clean):

- duplicate `domain` verbatim: 0 rows;
- duplicate domain after lower/strip/www/base-domain normalisation: 0 groups;
- duplicate URL after scheme/host/trailing-slash normalisation: 0 groups;
- `websites.nsfw` cross-check against `docs/p25/ledger/resource-ledger.csv` `nsfw_raw`: 0 mismatches in either direction.
- DB file mtime `2026-11-29 01:03:55`, i.e. not touched by this round; the round did **not** rewrite the baseline.

The claim's numbers are exact. No NULL and no non-boolean `nsfw` value exists, so any later "nsfw is sometimes NULL" statement would be wrong.

## Claim 2 — the adult LIVE sites (the claimed three, plus one more)

### 2a CBZ evidence and hashes: CONFIRMED

Re-hashed in WSL (`/tmp/p24/fq/out/<domain>/<chapter>.cbz`):

| domain | bytes | sha256 | pages | ledger row |
|---|---|---|---|---|
| hentai1.io | 14932324 | `429eee21862b5c15ac419937f03c7f516568046038121abceee6c057d8b9693f` | 18 | `/tmp/p24/fq/ledger-0.jsonl`, status LIVE, `verify_exit` 0, 2026-12-03T02:32:38+0800 |
| nhentaiyaoi.com | 11006965 | `609d6ffc8ccd2b089062ce4117b37382e923becfe2d88131035272eac773f981` | 38 | `ledger-2.jsonl`, 02:32:27 |
| yurionair.top | 56114008 | `cf581e64e8f8daea44721c09f7615b4936ce1bc6e801c22a80fed7dbd76149f9` | 27 | `ledger-4.jsonl`, 02:33:24 |

All three match the claim byte for byte; `zipfile.testzip()` returned `None` for each. The P24 archive (`artifacts\manga-downloader-cbz\p24-20261203`, 28 files) does **not** contain them, and its `SHA256SUMS.txt` (28 lines) does not list these hashes — the adult evidence was side-channel from the first check.

**But the count "exactly three" is wrong — there is a fourth adult LIVE download.** `/tmp/p24/cj-0.jsonl:4` records `hentaideck.com` with `status LIVE`, `verify_exit 0`, adapter `PlainHTML`, profile `auto-mangathemesia-hentaideck.com`, 294 pages, `cbz_sha256 17cfc4847543d3d7c8694ba3a3302fe52faab03848180cc9fc1950ac8bccbaaf`, timestamp 2026-12-03T03:32:22+0800, `exit_code 0`. The CBZ exists at `/tmp/p24/cj-out-0/hentaideck.com/Stop Smoking 1 - Chapter 1 September 12, 2026.cbz` (13,049,867 B); I re-hashed it and got the same `17cfc4…` digest. It is absent from `downloads-p24-20261203.jsonl` and from the matrix (0 grep hits), and no P25 document mentions it — the restoration missed it. Its DB row is `w01037 HentaiDeck hentaideck.com nsfw 0`, and the inventory (`S0969`) rates it `GENERAL`, `excluded_reason` empty, `profile_count 1` (`auto-mangathemesia-hentaideck.com`) — i.e. it is test-eligible, yet it never reached the matrix because the archive step dropped it. The P24 sweep therefore produced **four** adult LIVE downloads, all with the same evidence quality (one verified run each); the round's census is one short. `mk_round.py`'s `ADULT_WORDS` contains `hentaideck`, so the keyword filter dropped this one just like `hentai1.io`/`nhentaiyaoi.com`.

Durability: at 11:16 the only copies were under WSL `/tmp`. By 11:25 the lead had copied them to `artifacts\manga-downloader-cbz\p25-20261203\restored-adult\{hentai1.io,nhentaiyaoi.com,yurionair.top}\` and added four renamed top-level CBZ. Re-hashing the four archived top-level files with `Get-FileHash SHA256` reproduces the matrix values exactly (`429eee…`, `609d6f…`, `cf581e…`, and `69ef1c…` for `pornhwaz.com`), so the archive copies are byte-identical. **There is no `SHA256SUMS` in the p25 archive directory** (p24 has `SHA256SUMS.txt`), and `tools/p25/adult-reverify.sh:21-23` copies the originals to `/tmp/p25/evidence-p24`, which is still volatile. The claim "exists on disk and matches" is true; "the evidence is durably archived with a manifest" is not.

### 2b DB label and matrix presence: WRONG

The three rows exist but **not** with `nsfw=1`:

```text
w01018  Hentai1.io      hentai1.io        nsfw 0  category unknown
w02449  nHentai Yaoi    nhentaiyaoi.com   nsfw 0  category unknown
w03588  Yuri on Air     yurionair.top     nsfw 0  category unknown
```

`resource-ledger.csv` repeats this (`nsfw_raw 0`, `content_rating GENERAL`, `has_adapter no`, `excluded_reason no-adapter-no-profile`, `download_evidence no`, `cbz_sha256` empty, `l8` empty). So the sites the round presents as its adult LIVE exemplars are **not flagged adult anywhere in the baseline**: not in `websites.nsfw`, not in the ledger, and not in the embedded Go catalog (`catalog/data/catalog-v1.json.gz`, still `"nsfw": false` for all three). The same is true of the fourth adult LIVE, `hentaideck.com` (`w01037`, `nsfw 0`). The only place any of them is ADULT is the new `docs/site-integration/inventory/content-overrides.csv` (3 rows, `rating_source=override`; `hentaideck.com` and `pornhwaz.com` are not even in that file).

Matrix presence: absent at 11:16–11:19 (grep found no hit), present from 11:25 as four `p25-20261203` rows (`hentai1.io`, `nhentaiyaoi.com`, `yurionair.top`, plus `pornhwaz.com`), all `LIVE_DOWNLOAD_VERIFIED`, `l7=yes`, `l8=yes`, `cbz_on_disk=yes`, notes "P25.1 re-verification: P24 archive reproduced byte for byte…". The claim's "absent from the matrix" was true when written but is now false; the restored matrix includes them, which is exactly what the round objective asked for.

A fourth adult site was restored outside the stated three: `pornhwaz.com`, sha256 `69ef1cdacd20dde1b75f399d85491cea0131b3fe967559b2a5f4ebf1557469ec`, 30 pages, profile `auto-madara-pornhwaz.com`, "enabled with --allow-adult". It is not covered by `content-overrides.csv`/`adult-reverify.sh` (that script lists only the three at lines 25-27), and its inventory row is still `content_rating GENERAL` / `excluded_reason dead` (see claim 3).

Already-adult LIVE before this round: `omegascans.org` has `nsfw=1` in the DB and an `LIVE_DOWNLOAD_VERIFIED`/`l8=yes` matrix row from `p22-2026-12-02`. So the matrix already counted at least one nsfw=1 LIVE site even before the restoration; the "adult sites are excluded from totals" narrative was never literally true for the matrix file.

### 2c Reachability: CONFIRMED

`curl -L` GET (no content downloaded) at 11:24 Asia/Shanghai:

| URL | code | final URL | bytes |
|---|---|---|---|
| https://hentai1.io/ | 200 | same | 119604 |
| https://nhentaiyaoi.com/ | 200 | same | 128657 |
| https://yurionair.top/ | 200 | same | 319821 |

No redirect to another host, no interstitial. (A first probe at ~03:17 UTC also returned 200 for all three.) The "adult, PUBLIC, no interstitial" notes in the matrix are accurate.

## Claim 3 — the filter chain: WRONG

Measured surface: 1755 regex hits for `nsfw|adult` in the repo; 184 in Go/Python sources; `docs/p25/agents/f/filter-chain.csv` classifies all of them (**509 rows: active 40, removed 26, display-only 443**).

The round's Go commit `fcfd221` really did remove the three runtime exclusions (see claim 4), but the pipeline that produces the matrix still excludes adult sites in four independent ways.

### 3.1 The sweep/archive tool still drops adult LIVE sites — active, unchanged

`tools/p23/mk_round.py`:

- `:5` docstring: "keeps one best LIVE record per site (adult sites are dropped)";
- `:33` `ADULT_WORDS = ("porn","hentai","sex","adult","18+","xxx","nsfw","doujin","lewd","smut","milf","hentaideck","cabaret")`;
- `:72-74` `is_adult(site)` (host/url/name substring match);
- `:125` `if not site or is_adult(site): continue` inside `load_live` — the record is discarded before archiving;
- `:153-169` a second, manual deny list: `--exclude` "domains to leave out of the round even if a ledger recorded a verified download (adult content, aliases)";
- `:170` prints "live (non-adult) sites".

Reproduced read-only with a dry run over the P24 ledger:

```text
python3 tools/p23/mk_round.py --ledger-dir /tmp/p24/fq --round audit-dry --archive-root /tmp/audit-dry --dry-run
-> live (non-adult) sites: 3        (manhwaus.net, yaoiscan.me, yurionair.top)
```

`hentai1.io` and `nhentaiyaoi.com` are removed by `is_adult`; `hentaideck.com` is removed by the same keyword (its name contains `hentaideck`); `yurionair.top` survives the keyword test, so its absence from `downloads-p24-20261203.jsonl` is only reproducible with `--exclude yurionair.top`. Full census: **32** distinct LIVE (`verify_exit=0`) across `/tmp/p24` + `/tmp/p24/fq`; **28** published; the four missing are exactly `hentai1.io`, `hentaideck.com`, `nhentaiyaoi.com`, `yurionair.top`. Both mechanisms are untouched by this round.

### 3.2 The p23 sibling scripts still gate on the label — active

`collect_live.py:19` (`is_adult`), `:91` (L8 jobs only for `not r["adult"]`); `frontier.py:27` (`r["nsfw"]=="no"`); `build_queues.py:33,46`; `split_profiles.py:6,18,29`; `mk_family_jobs.py:21,55`; `analyze_inventory.py:108`; `sweep_size.py:41`. Together these mean the 588 DB rows with `nsfw=1` are never even probed by the p23 pipeline — a pure label exclusion, independent of whether the site is technically downloadable. Concretely, every one of the 588 `nsfw=1` sites would still be skipped by `collect_live`/`frontier` on the strength of the label alone, and of the four adult LIVE downloads, three (`hentai1.io`, `nhentaiyaoi.com`, `hentaideck.com`) are dropped by `mk_round`'s keyword list while `yurionair.top` is dropped by the manual `--exclude`.

### 3.3 The site-audit probes skip adult rows — active

`tools/site-audit/probe_family.py:26`, `probe_madara.py:24` (`not rows[d]["nsfw"]`), and `build_stats.py:50` (`inv_eligible = [... and r["nsfw"] == "no"]`) — the last one is the headline-stats script, so the reported "eligible" universe still excludes adult sites by construction.

### 3.4 The inventory still excludes the restored adult sites — active, capability-flavoured

`docs/site-integration/inventory/site-inventory.csv` (mtime 11:20:25) has no `excluded_reason=nsfw` anywhere, which is the round's real fix. But the four restored sites are still non-eligible because of capability labels:

| site | nsfw | content_rating | excluded_reason | adapter | matrix |
|---|---|---|---|---|---|
| hentai1.io (S0950) | no | ADULT (override) | `no-adapter-no-profile` | `''` | LIVE, L8 |
| nhentaiyaoi.com (S2276) | no | ADULT (override) | `no-adapter-no-profile` | `''` | LIVE, L8 |
| yurionair.top (S3338) | no | ADULT (override) | `no-adapter-no-profile` | `''` | LIVE, L8 |
| pornhwaz.com (S2470) | no | GENERAL | `dead` | `''` | LIVE, L8 |

`tools/site-audit/build_inventory.py` (working tree) makes "test-eligible" depend on `excluded_reason == ""` (line 606), so all four remain outside the generated pipeline even though the matrix has a verified CBZ for each. The capability verdict is factually false: the three were downloaded by the generic `Tcb` adapter with no profile, and `pornhwaz.com`/`omegascans.org` are marked `dead` while the matrix has L8 evidence for them.

This is the exact failure mode the round was meant to end, in a new costume: adult content is no longer the stated reason, but the adult sites are still dropped by a derived label that is wrong.

### 3.5 Real capability limit — Mkissa

`grabber/mkissa.go:101` sends `"allowAdult":false` in the search body. Mkissa-family sites genuinely cannot return adult series through the current code. This is a capability limit, not a label filter, but it is an active adult exclusion and it is not in the round's change set.

### 3.6 Items that are NOT exclusions

- `catalog/query.go:16-27` — `ContentRatings` and the retained `IncludeNSFW` are documented as non-dropping ("adult sites are included by default now"); `catalog/catalog_test.go:147-173` asserts the adult filter selects exactly the adult site and that `ContentRatings:["all"]` and `IncludeNSFW:true` still return all 3 sites.
- `catalog/schema.go:121-129` `Classify` — fills empty fields only, never overwrites.
- `profile/profile.go:112-114` `Adult()` — "labelling helper only; it must never be used as a usability check".
- `cmd/catalog.go` — display/filtering by user request.
- `grabber/fanfox.go:52` (`SetCookie isAdult=1`) and `grabber/mangahere.go:92,121` (`Cookie isAdult=1`) — consent cookies that make adult content reachable; they enable, not exclude.
- `cmd/profiles_activate.go:93-94` and `cmd/profiles_store.go:258-259` — the `--allow-adult` gates. Message: "profile %q is classified ADULT; pass --allow-adult once you are authorized to use adult content on this machine". This is an authorization decision, exactly as the round claims; it does not change whether the profile/adapter can fetch. (It does block activation/enable absent the flag — that is the intended authorization semantics, not a capability limit.)
- `tools/p25/profiles/build_profiles_adult.py:180,225-226,244,270` — `--allow-adult` defaults off, so a profile bundle built without the flag silently omits `nsfw=1` sites. This is a generation-time gate, not a runtime one, but it is another place where an adult site disappears unless the operator opts in.

### 3.7 Removed by the round

`catalog/query.go` old `if s.NSFW && !f.IncludeNSFW`; `catalog/schema.go` old `SortSites` NSFW-last; `grabber/generic.go` old `if p.Metadata.NSFW { return false }` short-circuit; `cmd/profiles_activate.go` "is NSFW and cannot be activated live"; `cmd/profiles_store.go` "is NSFW and cannot be enabled"; `grabber/generic_test.go` `TestProfileAdapterRejectsNSFW` deleted. These are all in commit `fcfd221` and are correctly gone.

**Verdict: WRONG.** The claim "the system no longer excludes by NSFW" holds for the shipped Go runtime only. The measurement pipeline (p23 sweep, site-audit probes, build_stats, adult profile generation) still filters on the label, and the inventory still excludes exactly the restored adult sites on a false capability label.

## Claim 4 — classification code: CONFIRMED (code), caveat (data)

Tests, exact command from the brief, run under WSL (`/home/larva/.local/go/bin`, `CGO_ENABLED=0`), exit 0:

```text
ok  	github.com/elboletaire/manga-downloader/catalog	0.294s
ok  	github.com/elboletaire/manga-downloader/profile	0.058s
ok  	github.com/elboletaire/manga-downloader/content	0.003s
ok  	github.com/elboletaire/manga-downloader/grabber	4.901s
```

- Old JSON decodes: `catalog/catalog_test.go:204-224` pins a fixture with only `"nsfw":true` (bytes at :206-207) and asserts the explicit `content_rating`/`age_gate`/`access_status` are not overwritten and `NSFW` stays true (:221-224). The new fields are `omitempty`; nothing is required.
- `nsfw` is preserved verbatim: `catalog.Site.NSFW` has a plain `json:"nsfw"`; `content.Rating` only consults the boolean when the explicit rating is unrecognised (`content/content.go:73-81`).
- No path turns ADULT into "not technically usable": `grabber/generic.go:178-183` says so explicitly and the short-circuit is gone; `profile.Adult()` is documented as a label; `catalog` filtering is opt-in by `ContentRatings`.
- `--allow-adult` is authorization only (see 3.6).

Caveat (data, not code): the embedded snapshot `catalog/data/catalog-v1.json.gz` (loaded by `catalog/load.go:20`) is from 2026-11-29 and still stores `"nsfw": false` for `hentai1.io`, `nhentaiyaoi.com`, `yurionair.top`. `Classify` therefore ships them as GENERAL, so `catalog search --rating adult` cannot find them and the override CSV has no effect on the binary. A rebuild of the catalog data is required for the shipped CLI to agree with `site-inventory.csv`.

## Claim 5 — matrix integrity: CONFIRMED at baseline, superseded at 11:25

Recount with `docs/p25/agents/f/matrixcheck.py` (independent CSV parse, no reliance on `matrix-summary.txt`):

| metric | 11:16 (claim baseline) | 11:25 (after restoration) |
|---|---|---|
| rows | 221 | 225 |
| LIVE_DOWNLOAD_VERIFIED | 154 | 158 |
| l7=yes | 154 | 158 |
| L8 (l8=yes) | 147 | 151 |
| BLOCKED | 24 | 24 |
| UNREACHABLE | 20 | 20 |
| ALIAS | 1 | 1 |
| LIVE_HISTORICAL_2026-11-29 | 22 | 22 |
| distinct `cbz_sha256` (all rows) | 170 | 174 |
| distinct hash among LIVE | 148 | 152 |
| `evidence_level=7` / `=0` | 176 / 45 | 180 / 45 |
| `cbz_on_disk` archived / not-retained / no-path / yes | 152 / 42 / 24 / 3 | 152 / 42 / 24 / 7 |
| rounds | p24=28, p23=40, 2026-11-29=42, … | p25=4, p24=28, … |

The baseline numbers in `matrix-summary.txt` as read at 11:16 (221 / 154 / 147 / "distinct CBZ hashes among L7 rows: 148" / p24=28) match exactly. Two caveats:

1. **Mirror double-count.** Six LIVE rows share a hash with another LIVE row: `aurorascans.com=qimanhwa.com` (`cd1fdb1353b3`), `cnbzmg.com=twmanga.com` (`ccf7bd0ca00f`), `drakecomic.net=drakecomic.org` (`1fd10402e374`), `genztoons.org=genzupdates.com` (`3f3c6a51dd48`), `guya.cubari.moe=guya.moe` (`ce45bce47aaa`), `manhuabug.com=manhuathai.com` (`05f4426b0af5`). So "158 LIVE" at 11:25 is 152 distinct downloads; at baseline "154 LIVE" was 148 distinct. The matrix has no `mirror_of` column, so a reader cannot see this.
2. **"L7 rows" is ambiguous.** `matrix-summary.txt` says "distinct CBZ hashes among L7 rows: 148", which equals the count for `l7=yes` (154 rows), not for `evidence_level=7` (176 rows, 170 distinct). At 11:25 the same wording gives 152 vs 180. Not wrong, but ambiguous enough to mislead a headline reader.

The three adult sites, had they been added without a second run (the state the brief anticipated): rows 224, LIVE 157, l7 157, L8 147, distinct hashes 173 (151 among LIVE), `evidence_level=7` 179. The observed 11:25 state is one row higher in every count because `pornhwaz.com` was re-verified as a fourth adult site; its L8 came from `regression-p25-20261203.jsonl`, not from a second run counted in `runs` (the row says `runs=1`, `l8=yes` — internally inconsistent for a reader who assumes `runs` counts all runs). And the **fifth** adult LIVE, `hentaideck.com`, is still absent from the matrix entirely: adding its verified CBZ (sha `17cfc4…`, no L8 re-run) would give rows 226, LIVE 159, distinct hashes 175 (153 among LIVE), `evidence_level=7` 181, L8 unchanged at 151.

The adult sites are **no longer absent**; they are LIVE, L7, L8, `cbz_on_disk=yes`, and included in every total. That satisfies the round objective. The remaining gap: **the matrix has no `content_rating`/`nsfw` column**, so the "final matrix" cannot show the adult dimension it is supposed to carry; a reader cannot tell which of the 158 LIVE rows are adult except by reading free-text notes.

## Claim 6 — ledger discipline: CONFIRMED WITH DEFECTS

`docs/p25/ledger/resource-ledger.csv`: 3627 rows, 27 columns.

- (a) Duplicate canonical domain: **138 groups with >1 row, 262 extra rows**; distinct `canonical_domain` 3365. `canonical_domain` is the base domain (`blogspot.com` 47, `my.id` 26, `dmzj.com` 8, `niadd.com` 7, `novelcool.com` 7, …), so many are free-host subdomains rather than true duplicates — but as written the file counts them as separate resources. 752 rows carry aliases; 423 alias strings are also another row's canonical domain.
- (b) Mirror clusters: **587 rows have `mirror_of` set** (3041 non-mirror), and 266 duplicate names cover 676 rows (`longjinman` 14, `baozi manhua` 14, `打开` 11, `niadd` 7, …). Combined with the 6 LIVE hash pairs, the "independent resource" count is inflated by at least the 6 matrix pairs and 587 ledger mirrors.
- (c) UNKNOWN→ADULT: no row has `content_rating=ADULT` with `nsfw_raw=0` (0 such rows); `content_rating` is only GENERAL 3039 / ADULT 588, no UNKNOWN value at all. But the reverse leak exists: `excluded_reason=nsfw` appears **670** times while only **588** rows are ADULT — **82 GENERAL rows are excluded as nsfw**, i.e. the label was applied by name/heuristic, not by the nsfw column. That is an accidental adult classification in the opposite direction, and it is the concrete evidence that the ledger's exclusion reason is not trustworthy.
- `category` is `unknown` for 3605 of 3627 rows, including all 588 ADULT — the category dimension is unusable. `age_gate` is `UNKNOWN` for all 3627.
- The ledger predates the restoration: its rows for `hentai1.io` (w01018), `nhentaiyaoi.com` (w02449), `yurionair.top` (w03588) are GENERAL / no adapter / no evidence, and `pornhwaz.com` (w02651) is GENERAL / `dead`. It therefore contradicts both the new matrix and `content-overrides.csv`.
- `docs/p25/ledger/filter-chain.csv` (the ledger's own artifact) still marks 589 adult rows `currently_usable=no` with reason "inventory excluded_reason=nsfw". That is the HEAD baseline; the working-tree inventory has no `nsfw` exclusion. Two round deliverables therefore disagree about whether adult sites are excluded.

## Where the round is still wrong — ranked

1. **`tools/p23/mk_round.py:125` (+ `--exclude` at :153-169) still drops adult LIVE sites.** The next sweep will silently lose `hentai1.io`/`nhentaiyaoi.com` again, and any adult host with an ADULT_WORD in its name. The P25 evidence was added by a side-channel (`tools/p25/adult-reverify.sh` + hand-written `downloads-p25-*.jsonl`), not by fixing the round builder. This is the one fix that makes the restoration durable.
2. **A fourth adult LIVE was dropped and never restored: `hentaideck.com`.** `/tmp/p24/cj-0.jsonl:4` shows a verified download (294 pages, PlainHTML, `verify_exit 0`, CBZ re-hashed to `17cfc4847543d3d7c8694ba3a3302fe52faab03848180cc9fc1950ac8bccbaaf`), but the site is in no matrix row and no P25 document. The round's census ("exactly three") is one short, and `ADULT_WORDS` contains `hentaideck`, which is why the keyword filter ate it. Restore it with the same L8 treatment as the other three.
3. **`site-inventory.csv` still marks the restored sites unusable.** `hentai1.io`, `nhentaiyaoi.com`, `yurionair.top` are `excluded_reason=no-adapter-no-profile` (false: generic `Tcb` did download them); `pornhwaz.com` and `omegascans.org` are `dead` despite L8 evidence. `build_inventory.py:606` then excludes them from the generated pipeline. Same silent drop, new reason string.
4. **Database `nsfw=0` for the three, `pornhwaz.com` and `hentaideck.com`.** The overrides only patch the Python inventory. The embedded Go catalog (`catalog/data/catalog-v1.json.gz`) still says `nsfw:false`, so `catalog search --rating adult` misses them; `--allow-adult` has nothing to gate. Claim 2b's premise is factually inverted.
5. **`adult_host_signal` misses portmanteau brands.** `build_inventory.py:133-144` compares whole tokens after stripping trailing digits, so `pornhwaz` does not match `porn`; `pornhwaz.com` (DB nsfw=0) stays GENERAL. The heuristic caught 14 sites (all plausible), but it is not a substitute for the upstream label.
6. **Matrix has no content classification column.** Adult LIVE sites are now counted, but invisible as adult. The final matrix cannot be audited for the round's central dimension without parsing notes.
7. **L8/runs bookkeeping.** The p25 rows say `runs=1`, `l8=yes`; the two runs live in `regression-p25-20261203.jsonl` and are not reflected in `runs`. Either rename the field or count regression runs.
8. **Evidence manifest missing.** `artifacts\...\p25-20261203\` has no `SHA256SUMS`; the p24 originals are only in `/tmp/p25/evidence-p24` plus a `restored-adult` copy whose provenance is a `cp`, not a recorded hash. Add a checksum file.
9. **Stale p24 documents.** `docs/p24/report.md:82-84` says 22 CBZ / 22 records; the artifact directory has 28 CBZ and `downloads-p24-20261203.jsonl` has 28 records. `docs/p24/report.md:35` "3 live — all three adult, all excluded" is now the wrong summary (there were four adult LIVE); `docs/p24/audit.md:13` "adult domains kept out of the archive | no hit" is contradicted by the 28-file archive plus the 4 side-channel files.
10. **`build_stats.py:50` and `docs/p25/ledger/filter-chain.csv`** still encode the old `nsfw=no` eligibility; any headline produced from them will report the pre-fix universe.
11. **Commit/state hygiene.** The Go fixes are committed (`fcfd221`); the matrix files, `tools/site-audit/pick_candidates.py` and `tools/site-matrix/gen_matrix.py` are modified but uncommitted, and all of `docs/p25/` plus `tools/p25/` is untracked. A later reader cannot reproduce the 11:25 matrix from a clean checkout.

## Reproduction

- `docs/p25/agents/f/dbcheck.py` — claim 1 (counts, nsfw split, duplicate domains).
- `docs/p25/agents/f/matrixcheck.py` — claim 5 (independent recount of the matrix CSV).
- `docs/p25/agents/f/ledgercheck.py` — claim 6 (canonical/alias/mirror/name/reason counts).
- `docs/p25/agents/f/gen_filter_chain.py` — claim 3 source scan; output `docs/p25/agents/f/filter-chain.csv` (509 rows).
- `docs/p25/agents/f/grep_raw.txt`, `grep_code.txt` — raw `git grep -n -i -E 'nsfw|adult'` output (1755 hits; 184 Go/Py).
- Go tests: `wsl -e bash -lc 'cd /mnt/h/.../manga-downloader && export PATH=/home/larva/.local/go/bin:$PATH && CGO_ENABLED=0 go test ./catalog/... ./profile/... ./content/... ./grabber/... -count=1'` → exit 0 (see claim 4).
- Dry-run exclusion proof: `python3 tools/p23/mk_round.py --ledger-dir /tmp/p24/fq --round audit-dry --archive-root /tmp/audit-dry --dry-run` (writes nothing; prints 3 of 5 LIVE).
- Corpus census proof (32 LIVE vs 28 published; missing `hentai1.io`, `hentaideck.com`, `nhentaiyaoi.com`, `yurionair.top`): walk `/tmp/p24/*.jsonl` + `/tmp/p24/fq/*.jsonl`, select `status=="LIVE" and verify_exit==0`, diff against the `site` field of `docs/site-integration/raw/downloads-p24-20261203.jsonl`.

## Limits

- Read-only: no repo state was changed; only `docs/p25/agents/f/` was written. No git state-changing command was run.
- No adult content was downloaded during this audit; only home-page GETs (claim 2c) and hashes of existing files.
- The tree was being edited concurrently (matrix mtime 11:25:27, inventory 11:20:25). Numbers are labelled with the time they were taken; claim 2b/5 must be read against that timeline.
- WSL `/tmp` evidence is volatile by nature; the archive copy under `artifacts\` is the durable one, and it lacks a manifest.
