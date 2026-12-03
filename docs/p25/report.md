# P25.1 — Full resource-pool restoration, adult inclusion, adapter expansion

Round `p25-20261203`. Repository `H:\PersonalComputerSoftware\Code\repository\manga-downloader`.
Baseline HEAD `6a97e436aafaf0b9b417a05156a93d3bc9b8a4eb`; this round commits on top of it.
Build for all evidence: clean `CGO_ENABLED=0 go build -tags nodynamic`, binary sha256
`f9b5fb1e630ec5b3d3916bd996c65b9316c87d79ea6df2b1a3cf77c9411f548c`, git head `fcfd221`.

---

## 0. 摘要

本轮把「内容分类」和「技术可用性」彻底解耦。结果：

- Go 代码里 5 处硬性 NSFW 闸门全部移除，成人 Profile 现在能被识别、激活、下载。
- Python 侧 14 处候选/轮次/清单过滤器全部移除或改为显式操作者选择。
- 统计口径里成人站点不再被剔除：**LIVE 166（GENERAL 149 / ADULT 15 / UNKNOWN 2）**，
  而上一轮是 154 且成人 LIVE 记录为 0。
- P24 被丢掉的三个人工智能 LIVE（hentai1.io / nhentaiyaoi.com / yurionair.top）从干净构建
  重新验证，**逐字节复现 P24 归档**，并各自拿到 L8。
- 独立审计又找出第 4 个被丢掉的成人 LIVE（hentaideck.com），以及 7 个从未被任何一轮记录过的
  成人 LIVE，全部二次下载验证并进入权威矩阵。
- 新增 `content_rating` / `age_gate` / `access_status` 三维元数据，旧 JSON、旧 Profile、
  旧数据库、旧矩阵全部向后兼容。
- 独立审计（Agent F）给出 6 条结论：2 条 CONFIRMED、3 条 WRONG（本轮据此修正）、
  1 条 CONFIRMED WITH DEFECTS（缺陷已记入 §17 残余风险）。

---

## 1. What changed

### 1.1 Runtime (Go)

| File | Change |
|---|---|
| `content/content.go` (new) | Single vocabulary for the three axes: `Rating`, `AgeGate`, `Access`, `AccessFromCheck`, `IsAdult`. No dependencies, so `catalog` and `profile` cannot drift. |
| `catalog/schema.go` | `Site` gains `content_rating`, `age_gate`, `access_status` (all `omitempty`). `NSFW` stays verbatim as upstream provenance. `(*Site).Classify()` derives the three axes at load time. `SortSites` no longer ranks NSFW last. |
| `catalog/query.go` | `Filter` gains `ContentRatings []string` + `IncludeUnknown bool`; the hard `if s.NSFW && !f.IncludeNSFW { continue }` is gone. `Stats` gains `ByContent`, `ByAccess`, `ByAgeGate`. `IncludeNSFW` is kept but inert for old callers. |
| `cmd/catalog.go` | `--content-rating` (repeatable, default all), `--include-unknown` (default true), `--nsfw` kept as deprecated no-op. Table and detail views show content/access/age gate plus `upstream nsfw=`. |
| `profile/profile.go` | `Metadata` gains the same three fields; `Rating()`, `Adult()`, `Gate()`, `Access()`; `validateClassification()` rejects a malformed value in a profile (strict) while the catalog path stays tolerant. |
| `grabber/generic.go` | **The single most important removal**: `(*ProfileAdapter).Test()` used to `return false, nil` for any `metadata.nsfw` profile, which made every adult profile answer "Site not recognised". Identification now depends only on the page. |
| `cmd/profiles_activate.go`, `cmd/profiles_store.go` | The two remaining live gates became *authorization* gates: `--allow-adult` is required to activate/enable an ADULT profile, with a message that says the operator must be authorized. A rating never silently becomes a permission. |

### 1.2 Tooling (Python)

Removed the automatic content-class filters: `tools/p23/frontier.py` (`nsfw == "no"`),
`collect_live.py` (L8 backlog skipped adult), `mk_round.py` (`ADULT_WORDS` + `is_adult()` dropped
LIVE rows before archiving), `split_profiles.py`, `mk_family_jobs.py`, `build_queues.py`
(a −100 score penalty for nsfw — an adult site used to rank *below* a 404),
`analyze_inventory.py`, `tools/site-audit/pick_candidates.py`, `probe_family.py`, `probe_madara.py`,
`build_inventory.py` (the `excluded_reason="nsfw"` branch), and `tools/site-matrix/gen_matrix.py`
gained a `content_rating` column instead of hiding adult rows.

The inventory now separates three questions and answers them from evidence:

```
content_rating : GENERAL | TEEN | ADULT | UNKNOWN      (what the material is)
age_gate       : NONE | SELF_ATTEST | VERIFIED_AGE | LOGIN_REQUIRED | UNKNOWN
access_status  : PUBLIC | CONSENT_REQUIRED | LOGIN_REQUIRED | PAYWALL |
                 CAPTCHA | WAF_BLOCKED | DEAD | UNKNOWN  (how it is reachable)
```

Provenance is explicit: `rating_source = upstream-nsfw | hostname | profile | override`.
`docs/site-integration/inventory/content-overrides.csv` carries the five hand-verified
corrections; an override never overwrites the upstream boolean, it wins only for the derived axis.

---

## 2. Filter-chain audit (the A–E separation)

### 2.1 Locations found

Go, all removed:

| # | Location | Was |
|---|---|---|
| G1 | `grabber/generic.go:178` | `if p.Metadata.NSFW { return false, nil }` inside `ProfileAdapter.Test()` |
| G2 | `cmd/profiles_activate.go:92` | refused to activate an NSFW profile without a test fixture |
| G3 | `cmd/profiles_store.go:257` | refused to enable an NSFW profile |
| G4 | `catalog/query.go:41` | search skipped every NSFW site unless `--nsfw` |
| G5 | `catalog/schema.go:361` | sort demoted NSFW sites |

Python, all removed (file:line of the removed condition):

`tools/p23/frontier.py:27` (`r["nsfw"] == "no"`), `tools/p23/collect_live.py:91` (`not r["adult"]`),
`tools/p23/mk_round.py:125` (`is_adult(site)`, keyword table at `:33`),
`tools/p23/split_profiles.py:18`, `tools/p23/mk_family_jobs.py:55`,
`tools/p23/build_queues.py:46` (score −100), `tools/p23/analyze_inventory.py:108`,
`tools/site-audit/build_inventory.py:443` (`excluded = "nsfw"`), `:505` (`eligible ... and nsfw == "no"`),
`tools/site-audit/pick_candidates.py:30`, `probe_family.py:26`, `probe_madara.py:24`.

Two `nsfw` reads remain **by design** and are documented: `grabber/fanfox.go` /
`grabber/mangahere.go` send the site's own `isAdult` cookie (that is the site's access rule),
and `tools/p23/sweep_size.py` / `crosstab.py` are frozen report generators that only print
counts. `git grep -i -E "nsfw|adult"` is in `docs/p25/filter-chain-audit.txt` for review.

### 2.2 The five buckets, with what was actually in them

| Bucket | Meaning | Count | Evidence |
|---|---|---:|---|
| A | not in the database at all | 0 for the P24 set; 1 in the Chinese cluster (`manwauu.cc`, redirect target of `manwadz.cc`) | Agent C, Agent D |
| B | in the database, dropped by the candidate generator | 583 nsfw=1 rows (of 588) | Agent C ledger; `docs/p25/ledger/resource-ledger.csv` |
| C | profile generated, rejected by the verifier | 4 (`rosesquadscans.aishiteru.org`, `ryukomik.my.id`, `xxx.revolutionscantrad.com`, `yurilabs.my.id`) | Agent C; all disabled/unverified |
| D | downloadable, never scanned | 8 (7 rediscovered + `hentaideck.com`) | §5, §4 |
| E | LIVE but excluded from the matrix/report | 4 (the three P24 sites + `hentaideck.com`) | §3, §4 |

The important correction to the round's own premise: **the three P24 sites were not dropped by the
NSFW flag at all.** `websites.nsfw` is `0` for all three (`w01018`-style rows), so the inventory
labelled them GENERAL and excluded them as `no-adapter-no-profile`. They disappeared because
(a) their only evidence was a `/tmp` ledger that `mk_round.py` refuses to archive adult names from,
and (b) no tool promoted `/tmp` evidence into `docs/site-integration/raw/`. That is bucket E, plus
an upstream labelling defect — see §8.

### 2.3 Before / after

| Metric | before (HEAD 6a97e43) | after |
|---|---:|---:|
| inventory rows | 3379 | 3379 |
| `excluded_reason=nsfw` | 575 | **0** |
| eligible (`excluded_reason==""`) | 320 | **332** |
| eligible ADULT | 0 | 5 |

The 575 formerly-`nsfw` rows redistributed: +328 `no-adapter-no-profile`, +234 `dead`,
+2 eligible, remainder `broken`. Removing the filter did not manufacture capability — it exposed
that most of those sites were already unusable for a *technical* reason, which is the whole point:
the content filter was masking the real status.

---

## 3. The three P24 adult LIVE, restored

Located from `/tmp/p24/fq/ledger-{0,2,4}.jsonl` (binary `f86ac8f`, all `adapter: Tcb`,
`verify_exit 0`). Re-run twice each from the clean P25 build into separate output trees
(`tools/p25/adult-reverify.sh`).

| Site | P24 sha256 | P25 run1 = run2 | pages | bytes | verify | L8 |
|---|---|---|---|---:|---:|---|---|
| hentai1.io | `429eee21862b5c15ac419937f03c7f516568046038121abceee6c057d8b9693f` | identical to P24 | 18 | 14,932,324 | OK | yes |
| nhentaiyaoi.com | `609d6ffc8ccd2b089062ce4117b37382e923becfe2d88131035272eac773f981` | identical to P24 | 38 | 11,006,965 | OK | yes |
| yurionair.top | `cf581e64e8f8daea44721c09f7615b4936ce1bc6e801c22a80fed7dbd76149f9` | identical to P24 | 27 | 56,114,008 | OK | yes |

* "identical to P24" is whole-archive sha256 equality, not just equal page counts. Page counts are
  also equal (18/38/27).
* The P24 archives were copied to `$OUT/evidence-p24/` **before** any new run, so the only copy of
  the original evidence no longer depends on `/tmp` surviving.
* Access findings: all three return HTTP 200 with the full listing through the proxy
  (119,604 / 130,007 / 319,716 B); no consent click, no age interstitial, no login.
  `age_gate=NONE`, `access_status=PUBLIC` are evidenced, not assumed.
* Mirrors: none. Different templates (madara-child / Mangabooth child / stock Madara), different
  image hosts, different analytics. `yurionair.top` embeds assets from `yuri.live`, which is dead —
  a relaunch trail, not a mirror.
* Why they were excluded: `Tcb.Test()` is *structural* (`manga\/(.*)\/$` + `ajax/chapters` +
  `li.wp-manga-chapter` fallback), so any Madara site works without domain registration. The
  inventory's `no-adapter-no-profile` was a false negative for all three.

---

## 4. The fourth adult LIVE the audit found: hentaideck.com

The independent auditor read `/tmp/p24/cj-0.jsonl` and found a LIVE row that every published
document had lost:

* P24: `PlainHTML`, 294 pages, 13,049,867 B, sha `17cfc4847543d3d7c8694ba3a3302fe52faab03848180cc9fc1950ac8bccbaaf`.
* P25.1: two fresh runs, 336 pages each, 14,843,592 B,
  sha `73cb23ac620f5c5a6667d83367cd63673cc58aab9bde62e83fd67505b6643929`, identical to each other, both `verify-cbz OK`.
* The P25 archives do **not** reproduce the P24 container (the site grew 294 → 336 pages since),
  so the row claims L8 on the P25 pair only. This distinction is recorded in the ledger note rather
  than smoothed over.
* Root cause of its disappearance: `tools/p23/mk_round.py` had `"hentaideck"` in its `ADULT_WORDS`
  tuple. The round builder therefore skipped the row when assembling the P24 archive. That keyword
  table is now deleted.

---

## 5. Seven more adult LIVE that no round had ever recorded

Agent A probed 190 homepages (P24 ledger adult-lexicon hosts + all DB `nsfw=1` rows + known
mirrors): 107×200, 36×000, 21×403, 17×301, 4×302. 23 carried `wp-manga` markup; 13 got a real
1-chapter CLI run.

| Site | pages | bytes | adapter | L8 |
|---|---:|---:|---|---|
| allporncomic.io | 46 | 4,765,506 | Tcb | yes |
| apollcomics.es | 54 | 13,318,230 | Tcb | yes |
| hentai-scantrad.org | 26 | 31,975,933 | Tcb | yes |
| klikmanga.org | 47 | 12,160,612 | Tcb | yes |
| mangacrazy.net | 89 | 258,673,387 | Tcb | yes |
| mangaforfree.net | 16 | 5,034,244 | Tcb | yes |
| mangamaniacs.org | 79 | 5,099,290 | Tcb | yes |

Six candidates had no downloadable chapter (`No chapters found` / 0 pages): hentaixcomic.com,
hentaixdickgirl.com, cocomic.co, manga18x.net, manga18free.com; three were walls and were **not**
bypassed: yurinekoz.com (login, 405 on `/login?callbackUrl=…ajax/chapters`), hentaizone.xyz (403),
sayhentai.net (429 + JS shell). All 25 walls are recorded in `docs/p25/agents/a/blocked.csv`.

The fact that all seven are `Tcb` is the round's structural lesson: the adapter is template-shaped,
so "no adapter mentions this domain" is not evidence that a site is unsupported.

---

## 6. Classification, and how the CLI exposes it

```
$ manga-downloader catalog stats
sites       3627 (general 3039, adult 588, unknown 0)
content      GENERAL=3039 ADULT=588
access       PUBLIC=2110 UNKNOWN=1008 CAPTCHA=336 WAF_BLOCKED=96 DEAD=58 LOGIN_REQUIRED=18 PAYWALL=1
age gate     UNKNOWN=3627
status       ok=2110 error=945 captcha=327 http_403=96 http_404=38 login=18 parked=18 …

$ manga-downloader catalog search --content-rating adult
$ manga-downloader catalog search --content-rating all --include-unknown
$ manga-downloader profiles enable --id auto-madara-pornhwaz.com --allow-adult ...
```

Two readings of "how many adult sites": the embedded snapshot carries the *upstream* labels
(3039 GENERAL / 588 ADULT, `age_gate` UNKNOWN for all 3627 because the snapshot has no gate
evidence and the derivation refuses to guess); the inventory applies the five verified overrides
and the hostname signal on top (2785 / 594 over 3379 rows). Both are reported, neither overwrites
the other, and the matrix uses the inventory reading.

`--content-rating` accepts `all|general|teen|adult|unknown`, repeatable. Omitting it means *no
filter*, which is the behaviour change: the catalogue used to exclude adult sites by default.

`--allow-adult` is an acknowledgement, not a classifier: it is required for
`profiles activate/enable` on a profile classified ADULT, and it says clearly that the operator must
be authorized. Classification never grants download permission by itself.

---

## 7. Backward compatibility

* Old snapshots deserialise unchanged — the three fields are `omitempty` and `Classify()` fills them
  from `nsfw` + `status` + `http_status` when absent. Test:
  `catalog.TestOldSnapshotWithoutClassificationStillLoads`.
* Explicit values always win over derivation (`catalog.TestClassifyKeepsExplicitClassification`).
* `catalog.Filter.IncludeNSFW` still exists (inert) so external callers keep compiling.
* `--nsfw` on `catalog` still parses, now documented as deprecated.
* `profile.Metadata.NSFW` is untouched and still serialised; a profile may say `nsfw:true` and
  `content_rating:TEEN` — the boolean is provenance, the explicit rating is the classification.
* Matrix gains one column (`content_rating`) at position 2; every other column keeps its name, so
  name-keyed consumers are unaffected.

---

## 8. Resource-pool recount

Database (`H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db`, read-only):

| Table | Rows |
|---|---:|
| websites | 3627 |
| source_rules | 4802 |
| website_sources | 29985 |
| repositories | 65 |
| domains | 3365 |
| check_results | 3627 |
| websites.nsfw=0 / =1 | 3039 / 588 |

Inventory (3379 rows; 248 DB rows fold into aliases/free-host clusters):

| Axis | Counts |
|---|---|
| content_rating | GENERAL 2785, ADULT 594, UNKNOWN 0, TEEN 0 |
| rating_source | upstream-nsfw 3360, hostname 14, override 5 |
| excluded_reason | no-adapter-no-profile 1535, dead 1296, broken 216, eligible 332 |

Ledger: `docs/p25/ledger/resource-ledger.csv` (3627 rows × 27 columns) gives every domain its DB id,
alias group, raw nsfw, classification, adapter, profile count, rule sources, probe status, evidence
and mirror parent. 3438 alias groups (486 multi-member) mean 189 rows are folds, not independent
sites; `mirror_of` marks 587 rows. No adult domain is counted twice.

### 8.1 Defect: the upstream `nsfw` boolean is unreliable in both directions

* Five adult sites are `nsfw=0` upstream (hentai1.io, nhentaiyaoi.com, yurionair.top,
  hentaideck.com, pornhwaz.com) — corrected by `content-overrides.csv`, origin preserved.
* 104 adult-named hosts labelled GENERAL passed `frontier.py`'s `nsfw=="no"` test, i.e. the boolean
  was not even a working adult filter.
* Consequence: the boolean is now *one input* to the classification, never the definition.

### 8.2 Defect: `check_results` is mis-joined

2526 of 2682 non-null `final_url` values name a host that is not the row's own domain; 2136 name
another DB row's domain (`pornhwaz.com`'s check points at `ridibooks.com`; `nyanukafe.com`'s points
at `pornhwaz.com`). `websites.final_url`/`title` carry the same corruption. Therefore every derived
`access_status` is a **lower bound**, and the override file exists to correct the cases that matter.
This is an upstream data defect, not something this round can fix without touching the exporter.

---

## 9. Adult ledger and candidate list

| Artifact | Contents |
|---|---|
| `docs/p25/ledger/resource-ledger.csv` | 3627 domains, full traceability (Agent C) |
| `docs/p25/ledger/alias-groups.csv` | 3438 alias groups, 177 KB |
| `docs/p25/agents/b/adult-profile-census.csv` | 599 adult domains, profile/family status (Agent B) |
| `docs/p25/agents/b/family-candidates.csv` | 243 adult domains with a known family |
| `docs/p25/agents/a/rediscovery.csv` | 47 rows: every probed host, every CLI probe, mirror checks |
| `docs/p25/agents/a/blocked.csv` | 25 walls, with the blocking mechanism |
| `docs/p25/agents/d/candidates.csv` | 579 Chinese candidates |
| `docs/p25/agents/e/clusters.csv` | 16 DOM clusters with member counts and reuse verdict |

Adult segment in numbers: 594 classified ADULT in the inventory (599 by Agent B's wider census);
243 have a family from rule provenance (madara 184, mangareader 49, mangathemesia 8, foolslide 2);
29 had any runnable adapter before this round; **15 are now LIVE with download evidence**.

Highest-value unexploited adult targets, ranked:

1. `pornhwaz.com` — already proven (§10), 118 chapters, stock Madara, series path is `/webtoon/<slug>/`.
2. `hentaideck.com` — PlainHTML, 336-page chapter, L8.
3. `jjmhw.cc` cluster (jjmhw2.top, mxshm.top, mxs12.cc, ikanhm.top) — one 62 KB template, verified
   selectors, 15 chapters / 228 pages; five domains for one adapter (Agent D).
4. MANWA cluster (manwadz.cc → manwauu.cc, manwali.cc, mwuu.cc, manwari.cc) — static series HTML,
   JSON reader API `/api` (`data.images[]`, `pagination.total_pages`); needs one new primitive.
5. `hentaideck`-class PlainHTML sites and the ~83 nsfw-pool stock Madara/MangaReader sites that need
   only a profile row and a verification run (Agent E).

---

## 10. Adapter and profile coverage

* The declarative track is live: `grabber/registry.go:192-199` registers four profile adapters
  (`profile-madara|mangareader|mangathemesia|foolslide`) over `profile.Active()` (embedded bundle +
  user store). `set.Match` only considers **enabled** profiles, so the 682 embedded profiles are
  inert until enabled — which is why P24's profile sites lived in `~/.config/manga-downloader/profiles.json`.
* `pornhwaz.com` is the proof that the track now reaches adult sites end to end:
  `profiles verify --id auto-madara-pornhwaz.com` → 118 chapters, 30 pages, 2 images, digest
  `b3dcb80c…`; `profiles enable --allow-adult --authorization documented --verification live-verified`;
  two CLI runs → identical 12,816,092 B archive `69ef1cdacd20dde1…`; store restored to its exact
  pre-run sha256 `c488c3d8…`.
* Agent B regenerated the bundle with the classification bug fixed: 938 profiles, 256 net-new
  (madara +192, mangareader +35, mangathemesia +26, foolslide +3), `profiles validate` clean,
  nothing enabled. It lives in `docs/p25/agents/b/profiles-adult/` and is **not** installed:
  enabling 256 unverified adult profiles is a policy decision, not a build step.
* Two bundle profiles are generator artefacts on public suffixes (`auto-madara-my.id`,
  `auto-foolslide-org.es`) and are flagged do-not-enable.
* ACTIVATE_FAILED population: 40 sites / 81 records; **zero** attributable to the removed NSFW block.

---

## 11. Chinese resources

Agent D's census: 579 zh-ish candidates, of which 51 are `nsfw=1` (Chinese is 8.7% of the flagged
catalogue). Live probe of 245: 145×200 (132 usable), 70×000, 20×403, 3×5xx.

* **0** Tcb candidates (no Chinese homepage uses `/manga/<slug>/`), 0 real Madara
  (`li.wp-manga-chapter`), 0 MangaThemesia/MangaReader. Two Madara look-alikes
  (`toonlook.com`, `baozimh.one`) fail `/ajax/chapters` 404.
* 14 built-in-adapter runs all exited 1 `Site not recognised` — including mainstream manhuagui and
  8comic, i.e. the native adapters do not cover mainstream Chinese either.
* `profiles verify --file` (data-only, no download) gave 4 PASS: jjmhw.cc (15 chapters / 228 pages /
  3 images), jjmhw2.top and mxshm.top (mirrors, identical `images_sha256 d8b7910d…`), and 311s.com
  as a mainstream control (800 chapters / 18 pages).
* Working selector set for the 久久 cluster:
  `{"title":".comic-name, h1","chapter_list":"ul#detail-list-select li","chapter_link":"a[href]","page_image":"div.comiclist img.lazy"}`;
  `grabber/generic.go:627` already reads `data-original`, so no Go change is needed.
* Not bypassed: 18comic.vip / bakamh.com / 18mh.org (Cloudflare), kalamhw.com (Chinese click
  challenge). Recorded, not worked around.

---

## 12. Agent roster and work log

| Agent | Scope | Owned files | Result |
|---|---|---|---|
| A | adult LIVE recovery + rediscovery | `docs/p25/agents/a/` | 3 restored byte-for-byte, 7 new LIVE, 25 walls recorded |
| B | adult profile/family mining | `docs/p25/agents/b/`, `tools/p25/profiles/` | 599-domain census, 938-profile bundle (+256), pornhwaz proof |
| C | full DB rescan + ledger | `docs/p25/ledger/`, `tools/p25/ledger/` | 3627-row ledger, A/B/C/D/E buckets, alias + mirror discipline |
| D | Chinese adult investigation | `docs/p25/agents/d/` | 579 candidates, 4 verified, 3 unexploited clusters |
| E | DOM template / primitive reuse | `docs/p25/agents/e/` | 16 clusters, 3 ranked primitives, P24 "exhausted" verdict refuted |
| F | independent read-only audit | `docs/p25/agents/f/` | 6 verdicts, 4th adult LIVE, 9 discrepancies (§15) |
| Lead | integration, code, matrix, report | everything else | Go/Python changes, 12 promoted downloads, stats, this report |

Disjoint ownership held: no two agents wrote the same file; the lead integrated the shared files
(`site-inventory.csv`, `site-test-matrix.csv`, raw ledgers) alone.

---

## 13. Real download evidence

All twelve P25 archives are in
`H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\p25-20261203\` and were re-hashed
after copying. Every row below passed `tools/verify-cbz` (exit 0) and has two independent runs with
identical whole-archive sha256.

| Site | Adapter | Pages | Bytes | sha256 (first 16) |
|---|---|---:|---:|---|
| hentai1.io | Tcb | 18 | 14,932,324 | `429eee21862b5c15` |
| nhentaiyaoi.com | Tcb | 38 | 11,006,965 | `609d6ffc8ccd2b08` |
| yurionair.top | Tcb | 27 | 56,114,008 | `cf581e64e8f8daea` |
| pornhwaz.com | profile-madara | 30 | 12,816,092 | `69ef1cdacd20dde1` |
| allporncomic.io | Tcb | 46 | 4,765,506 | `6c265da9ff2090f8` |
| apollcomics.es | Tcb | 54 | 13,318,230 | `b9102d0ef9dd9891` |
| hentai-scantrad.org | Tcb | 26 | 31,975,933 | `58f7718d757f2db4` |
| klikmanga.org | Tcb | 47 | 12,160,612 | `f61c49379d95a046` |
| mangacrazy.net | Tcb | 89 | 258,673,387 | `64a74e168598b1ad` |
| mangaforfree.net | Tcb | 16 | 5,034,244 | `aba0cf0f59146f1e` |
| mangamaniacs.org | Tcb | 79 | 5,099,290 | `87708d096862abac` |
| hentaideck.com | PlainHTML | 336 | 14,843,592 | `73cb23ac620f5c5a` |

Raw rows: `docs/site-integration/raw/downloads-p25-20261203.jsonl`,
`regression-p25-20261203.jsonl`, `cbz-archive-p25-20261203.csv`
(written by `tools/p25/promote_evidence.py`; the script refuses to write if run1 ≠ run2,
if a page count is zero, or if the three P24 sites fail to reproduce their P24 hash).

---

## 14. Regression and tests

Executed on this tree, not quoted from history:

| Command | Result |
|---|---|
| `gofmt -l content catalog cmd grabber profile` | clean |
| `go vet ./...` | clean |
| `CGO_ENABLED=0 go test ./... -count=1` | all 17 packages `ok` |
| `CGO_ENABLED=1 go test -race ./... -count=1` | all packages `ok` (bac 5.4 s, downloader 40.2 s, grabber 25.0 s) |
| `python3 -m py_compile` on every edited tool | clean |
| `python3 tools/site-audit/build_inventory.py` | 3379 rows, 332 eligible |
| `python3 tools/site-matrix/gen_matrix.py` | 233 rows, 166 LIVE |
| `python3 tools/p25/final_stats.py` | matches the matrix exactly |

Untouched by this round and still unformatted: `docs/site-integration/squads/rizzfables.com/tools/selcheck.go`
(a pre-existing artefact outside the build).

---

## 15. Independent audit (Agent F)

`docs/p25/agents/f/audit.md`, `filter-chain.csv` (509 rows: 40 active / 26 removed / 443 display-only).

| # | Claim under audit | Verdict | Action taken |
|---|---|---|---|
| 1 | DB baseline 3627 / 4802 / 29985, nsfw 3039/588 | CONFIRMED exact; 0 NULL, 0 duplicates | none needed |
| 2a | three CBZ exist, hashes match | CONFIRMED | archived outside `/tmp` |
| 2b | the three are nsfw=1 and absent from the matrix | **WRONG** — they are nsfw=0 | §8.1 documented; overrides added |
| 2c | the three are reachable now | CONFIRMED | — |
| 2d | P24 recorded exactly three adult LIVE | **WRONG** — four | hentaideck.com restored (§4) |
| 3 | the NSFW filter chain is removed | **WRONG** at audit time | all Python filters removed (§2) |
| 4 | classification code, old JSON, `--allow-adult` semantics | CONFIRMED; snapshot caveat | §17 |
| 5 | matrix integrity | CONFIRMED, then superseded | `content_rating` column added (§6) |
| 6 | ledger duplicates / mirrors / UNKNOWN→ADULT | CONFIRMED WITH DEFECTS | §17 |

---

## 16. Final matrix and statistics

`docs/site-integration/inventory/site-test-matrix.csv` (233 rows), `matrix-summary.txt`, and
`docs/p25/stats.json` (machine-readable; generated by `tools/p25/final_stats.py`, which validates
the numbers below by an independent join).

| Metric | Value |
|---|---:|
| total sites (database) | 3627 |
| GENERAL sites | 2785 |
| ADULT sites | 594 |
| UNKNOWN sites | 0 |
| **LIVE total** | **166** |
| GENERAL LIVE | 149 |
| **ADULT LIVE** | **15** |
| UNKNOWN LIVE | 2 (`cnbzmg.com`, `inkwelt.xyz`) |
| ALIAS | 1 |
| BLOCKED | 24 |
| UNREACHABLE | 20 |
| LIVE_HISTORICAL_2026-11-29 | 22 |
| L8 (two runs, identical archives) | 159 |
| distinct CBZ sha256 among LIVE | 160 |
| distinct CBZ sha256 across all rows | 182 |

Round-over-round: 154 → 166 LIVE, 147 → 159 L8, 148 → 160 distinct CBZ hashes, 221 → 233 rows.
P25 contributed exactly 12 rows, all L7 + L8.

The 15 ADULT LIVE domains: allporncomic.io, apollcomics.es, hentai-scantrad.org, hentai1.io,
hentaideck.com, klikmanga.org, mangacrazy.net, mangaforfree.net, mangamaniacs.org, nhentaiyaoi.com,
omegascans.org, online.seinagi.org.es, pornhwaz.com, yuri-online.com, yurionair.top.
Three of them (`omegascans.org`, `online.seinagi.org.es`, `yuri-online.com`) were already LIVE but
unlabelled; the other twelve are this round's restoration.

**Adult LIVE is not subtracted from any total in this report.**

---

## 17. Residual risks and what the next round should do

1. **`check_results` mis-join** (§8.2) — 2526/2682 wrong `final_url`s. Every `access_status` derived
   from it is a lower bound. Fix belongs in the upstream exporter; until then, overrides are the only
   trustworthy source for a specific site.
2. **The embedded catalog snapshot still says `nsfw:false`** for the restored sites, so
   `catalog search --content-rating adult` will not list them until the snapshot is regenerated
   upstream. The Go side classifies correctly; the snapshot is data.
3. **82 GENERAL rows carry `excluded_reason=nsfw`** in the ledger's legacy column — the label and the
   rating disagree. The inventory no longer has that reason at all; the ledger column is historical.
4. **574 adult sites remain untested.** The top of the ranked list is §9; the Madara-family tail is
   the cheapest next win (profile row + verify, no Go change).
5. **256 generated adult profiles are not installed.** Enabling them is a policy + verification
   workload, deliberately left to the operator.
6. **hentaideck.com grew 294 → 336 pages between P24 and P25.** Evidence ages; the ledger records
   page counts so drift is visible.
7. Six LIVE mirror pairs double-count in the matrix (audit finding 5) — `mirror_of` in the ledger is
   the intended dedupe path, not yet wired into the matrix.

---

## 18. Reproduce

```bash
# inventory (classification first), then matrix, then stats
python3 tools/site-audit/build_inventory.py --repo-root . \
  --out-csv docs/site-integration/inventory/site-inventory.csv
python3 tools/site-matrix/gen_matrix.py --repo-root .
python3 tools/p25/final_stats.py

# the three P24 adult sites, twice each, from a clean build
CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md .
bash tools/p25/adult-reverify.sh /tmp/md /tmp/p25-runs

# the seven rediscoveries, twice each
bash tools/p25/rediscovery-reverify.sh /tmp/md /tmp/p25-r1 /tmp/p25-r2

# promote evidence (refuses on any mismatch) and regenerate the matrix
python3 tools/p25/promote_evidence.py --runs /tmp/p25-runs
python3 tools/site-matrix/gen_matrix.py --repo-root .
```

`docs/p25/SHA256SUMS` covers every file this report cites.
