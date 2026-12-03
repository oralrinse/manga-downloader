# mvp2 / data consistency — derived reconciliation report

Status: **complete and reproducible for the pinned inputs below**. No production
catalog, database, inventory, matrix or historical archive was modified.

## 1. What was verified, in one table

| # | Defect | Verdict | Evidence |
|---|---|---|---|
| 1 | `catalog-v1.json.gz` rating vs `site-inventory.csv` rating | real but definitional; both are non-authoritative projections | 41 catalog sites relabel GENERAL→ADULT under the derived rule; 16 of 3379 inventory rows change |
| 2 | `check_results.final_url` mis-join | **confirmed as a permutation**, prior number approximately right; prior "2136" not reproducible | 2529/2682 non-own exact; 2382 name another row's exact domain; 2129 rows can be deterministically re-aligned, 1337 stay unknown |
| 3 | one source counted once | implemented | 3438 alias groups → 3420 groups (−18 net), +8 non-alias groups → 3428 groups; 3 placeholders → **3425 real sources** |
| 4 | trustworthy headline stats | implemented | `stats.json`, generation rules and group aggregation below |

## 2. Reproduce

All commands run in WSL at
`/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader`.

```bash
python3 tools/mvp2/data/build_all.py
# built in 1 attempt(s)
# identity: 3428 groups, 3425 real sources,
#           ratings {'ADULT': 600, 'GENERAL': 2817, 'UNKNOWN': 8}
# catalog: {'ADULT': 588, 'GENERAL': 3039} -> {'ADULT': 629, 'GENERAL': 2998}, 41 changed
# realign: {'aligned': 161, 'realigned': 2129, 'unknown': 1337}
# stats: live_total 185, general_live 148, adult_live 32, ...
```

`build_all.py` hashes every input before and after the run and refuses to
publish artifacts if an input changed mid-run (3 attempts, then non-zero exit).
`docs/mvp2/data/run-manifest.json` records the pinned hashes and artifact
hashes/sizes. The numbers in this report are for that manifest.

```bash
python3 tools/mvp2/data/verify_claims.py
# PASS catalog sites: 3627
# PASS direct join disagree: 25 (all ADULT->GENERAL)
# PASS realign totals: {'aligned': 161, 'unknown': 1337, 'realigned': 2129}
# ...
# all checks passed
```

`verify_claims.py` pins the claims in this report (counts, sums, reasons,
protected catalog-v1 hash) and exits non-zero on any drift; it is the quick
regression check after any catalog change.

Pinned inputs:

| input | sha256 |
|---|---|
| `catalog/data/catalog-v1.json.gz` | `7e6292f661cddfff8d6bd0e4aa9104ff355dfbb3b2e74c767315ce72a184446b` |
| `docs/site-integration/inventory/site-inventory.csv` | `1d21b368ddefdc1dc297485ab659d6401a1abd02c5d9be40763df7d395a1b783` |
| `docs/site-integration/inventory/site-test-matrix.csv` | `699bce6efb845119351a08e15fbc2ece370789a132d3c0f65133ea4c91281f6d` (259 rows, mtime `2026-12-03T09:26:30Z`) |
| `docs/p25/ledger/alias-groups.csv` | `9667c738efda764f780af1b760cc5d91f3c4d385abae30a0dfd3b49a0ca1df2f` |
| `docs/site-integration/inventory/content-overrides.csv` | `c848a4412db9ab901fabbf1d9cb40333d21d0d069c0e1ba211a4f2a854cefa8a` |
| `grabber/registry.go` | `1952c14e89f12748b44a4e8308c5b791700d9e4dd2cc004fde0c879404e589b8` |
| `manga.db` (read-only) | `ea5d04fb8b78eb08cc1e4d27dbe5b06b5aabad0877f81bd2dff338877b47a17c` |

The matrix is being edited by other agents. If its hash changes, the derived
artifacts must be regenerated; the manifest is the citation contract.

## 3. Defect 1 — catalog vs inventory ratings

### 3.1 What disagrees, exactly

The two files are different units, which is why the raw totals were never
comparable:

* `catalog-v1.json.gz` = **3627 website rows**; `nsfw=false` 3039, `nsfw=true`
  588; no `content_rating`/`age_gate`/`access_status` stored, so Go fills them
  at load.
* `site-inventory.csv` = **3379 grouped domains**; shipped 2785 GENERAL,
  594 ADULT, 5 explicit overrides, 14 hostname-inferred ADULT.
* The derived identity table groups the same domains into **3425 sources**.

After the derived rule, **41 of 3627 catalog sites change**, all in the
GENERAL→ADULT direction. There is **no ADULT→GENERAL** change.

A direct exact-domain join (inventory `primary_domain` = catalog `domain`)
shows the same disagreement at inventory level: 3017 rows agree, 337 rows have
no exact catalog domain (adapter/profile-only keys, free-host bases, aliases),
and **25 rows disagree, all ADULT→GENERAL** (the inventory said ADULT where the
catalog site's own `nsfw` was false). The 25 are exactly:

* 14 hostname-token rows: `doujin69.com`, `e-hentai.org`, `hentai-img.com`,
  `hentai-ita.net`, `hentai-one.com`, `hentai.name`, `hentai.yoga`,
  `hentai18.net`, `hentai20.ink`, `hentai20.lol`, `neko-hentai.net`,
  `only-yuri-scan-trad.fr`, `vi-hentai.pro`, `yuri-online.com`;
* 5 override rows: `hentai1.io`, `hentaideck.com`, `nhentaiyaoi.com`,
  `pornhwaz.com`, `yurionair.top`;
* 6 rows whose group already had an upstream-nsfw ADULT member:
  `hentaichan.live`, `hipmh.com`, `ikmmh.com`, `revolutionscantrad.com`,
  `scanreader.net`, `toomics.com`.

The 337 no-exact-match rows are why the two headline totals (3627 sites vs
3379 groups) cannot be subtracted directly; the identity layer, not a string
join, is the comparison unit.


| change kind | sites | why |
|---|---:|---|
| `group-adult` | 20 | another domain in the same verified mirror group has upstream `nsfw=true`; per-site nsfw was false |
| `hostname` | 16 | first hostname label contains an explicit ADULT token and upstream had no ADULT label |
| `override` | 5 | `content-overrides.csv` says upstream `nsfw=0` is wrong |

`group-adult` domains (20): `beta.hentaizone.xyz`, `hentaichan.live`,
`hipmh.com`, `ikmmh.com`, `link.manhwaland.land`, `m.scan-manga.com`,
`manwadz.cc`, `manwali.cc`, `members.luscious.net`, `mwuu.cc`,
`online.seinagi.org.es`, `reader.seinagi.org.es`, `revolutionscantrad.com`,
`scanreader.net`, `toomics.com`, `v5.luvyaa.co`, `v6.luvyaa.co`,
`v9.yaoi-chan.me`, `w.mangairo.com`, `zandynofansub.aishiteru.org`.

`hostname` domains (16): `doujin69.com`, `e-hentai.org`, `g.e-hentai.org`,
`hentai-img.com`, `hentai-ita.net`, `hentai-one.com`, `hentai.name`,
`hentai.yoga`, `hentai18.net`, `hentai20.ink`, `hentai20.lol`,
`neko-hentai.net`, `only-yuri-scan-trad.fr`, `yaoi.only-yuri-scan-trad.fr`,
`yuri-online.com`, `vi-hentai.pro`.

`override` domains (5): `hentai1.io`, `hentaideck.com`, `nhentaiyaoi.com`,
`pornhwaz.com`, `yurionair.top`.

Every one of the 41 rows has its reason in `rating-diff.csv`
(`rating_reason`, `change_kind`); the unchanged rows are present too, with
`changed=no`.

### 3.2 Inventory side

16 of 3379 inventory rows change under the same rule:

| inventory row | direction | derived composition |
|---|---|---|
| S0318 `blogspot.com` | ADULT → **MIXED** | 6 ADULT, 41 GENERAL, 1 UNKNOWN (48 groups, 47 real blogs + placeholder) |
| S2193 `my.id` | ADULT → **MIXED** | 2 ADULT, 24 GENERAL, 1 UNKNOWN (27 groups, 26 real blogs + placeholder) |
| S3220 `wixsite.com` | GENERAL → **MIXED** | 1 GENERAL, 1 UNKNOWN (2 groups, 1 real blog + placeholder) |
| S1920 `mangitto.com` | GENERAL → ADULT | group includes `mangtto.com` upstream nsfw=true |
| S2049 `manwadz.cc`, S2051 `manwali.cc`, S2188 `mwuu.cc` | GENERAL → ADULT | `manwa` mirror group contains `manwari.cc` nsfw=true |
| S1236 `kaynscan.org`, S1705 `mangahub.com`, S1807 `mangapark.page`, S1808 `mangapark.to`, S1810 `mangapark1.com`, S1959 `manhuatop.com`, S2611 `renrensm.com`, S2612 `renrensm.org`, S3106 `utoon.us` | GENERAL → **UNKNOWN** | no catalog site at all, hence no upstream label; the old GENERAL was invented by defaulting |

Unchanged: 3363 rows = 2771 GENERAL + 592 ADULT. The three `MIXED` rows are a
real inventory defect: one row hides 47 / 26 / 1 distinct blogs; the identity
table expands them to separate sources and reports MIXED, while keeping the
original row untouched. `S2731 seinagi.org.es` stays ADULT after the `org.es`
root repair described in §5.

`docs/mvp2/data/rating-diff-inventory.csv` has all 3379 rows with shipped vs
derived rating and `identity_site_ids`.

### 3.3 Runtime rule (override > upstream > derived > unknown)

Precedence, applied by `build_identity.py` and carried into the snapshot:

1. **Explicit override** (`content-overrides.csv`) → ADULT. Human evidence
   beats every automated label.
2. **Any catalog member of the mirror group has `nsfw=true`** → ADULT
   (`rating_source=upstream-nsfw`).
3. **ADULT hostname token** on the queried domain or a group member →
   ADULT (`rating_source=hostname`), using the same token list as
   `tools/site-audit/build_inventory.py`.
4. **Any catalog member has `nsfw=false`** and no ADULT evidence → GENERAL.
5. Otherwise → UNKNOWN. Never default to GENERAL.

The **matrix `content_rating` is deliberately not an evidence source**: its
labels were copied from the inventory, so using it would be circular. The
upstream `nsfw` column is also never rewritten; derived values live in
separate fields.

### 3.4 Generated snapshot

`docs/mvp2/data/catalog-mvp2.json.gz` is a new file. It preserves all 3627
sites, 4802 rules, 65 repos, schema version 1 and the source block, and adds per
site: `content_rating`, `rating_source`, `rating_reason`, `age_gate`,
`access_status`, `site_identity_id`, `mirror_group`, `canonical_domain`.
`age_gate` is `NONE` only for the 5 override rows, `UNKNOWN` everywhere else —
not invented.

Wire compatibility was checked with the real loader:

```text
$ go run /tmp/checkcat.go docs/mvp2/data/catalog-mvp2.json.gz
sites=3627 rules=4802 repos=65 schema=1
manhua.zaimanhua.com rating=GENERAL gate=UNKNOWN access=PUBLIC nsfw=false
twmanga.com rating=GENERAL gate=UNKNOWN access=PUBLIC nsfw=false
```

Because `catalog.Classify` only fills empty values, the derived
`content_rating` survives a normal Go load. `catalog-v1.json.gz` remains
untouched; switching production to the derived file is a Lead decision.

## 4. Defect 2 — `check_results` mis-join

### 4.1 Confirm/refute

Measured directly on `manga.db` (`check_results` 3627 rows, join by
`website_id`):

| measure | value |
|---|---:|
| checks with non-null `final_url` | 2682 |
| checks with null `final_url` | 945 |
| final host == own exact domain | 153 |
| final host is a subdomain of own domain | 2 |
| final host is under own non-public base domain | 6 |
| final host == another DB row's exact domain | **2382** |
| final host is under another row's base domain | 32 |
| final host is not any DB domain | 107 |

So **2529/2682** rows do not name their own exact domain (2682 − 153), and
**2521** have no own-domain/own-base relation at all. The prior p25 claim
“2526/2682” is therefore **approximately confirmed**, with the 5-row spread
explained by `www`/subdomain/base handling. The prior “2136 name another row's
domain” is **not reproduced**: the exact-other count is 2382 (2414 including
base-domain hosts), and 2228 if targets that have their own self-check are
excluded. Treat 2136 as an unreproducible/undefined variant, not a second
defect.

This is a permutation, not a sort offset: real-wid deltas have no constant
value (128 at 0, then 75 at 223, 55 at 41, …), and there are 675 inversions
between check order and final-host order.

### 4.2 Deterministic re-alignment

`realign_check_results.py` writes `realign.csv`, one row per check, and never
edits the DB. Rules, in order:

1. **aligned** — final host is the row's own exact domain, a subdomain of it,
   a declared alias, or under its own non-public base domain. 161 rows
   (153 exact + 2 subdomain + 6 base).
2. **realigned** — for rows with no self evidence: the final host equals
   exactly one other DB domain and that target has not been claimed by another
   check yet (2105 rows). Or the final host is uniquely under one other row's
   base domain and is unclaimed (24 rows). Result: 2129 rows, each target
   claimed exactly once, and every target is a **different registrable
   domain** from the assigned row.
3. **unknown** — everything else: 945 no `final_url`; 284 final host already
   claimed by another check (`final_host_claimed_by_other_check`, duplicates
   are not guessed); 107 final host absent from the whole catalog; 1
   ambiguous base-domain target. 1337 rows, `confidence=none`.

Title similarity is **not** primary evidence. It corroborates only 1022 of
2129 realigned rows, and matches the assigned row's own name in only 5 of
3627 cases. A redirect chain is unavailable in the DB (only an integer
`redirects` count), so no chain-based rule is claimed.

Output columns: `check_id, assigned_website_id, assigned_domain, final_url,
final_host, redirects, http_status, title, resolved_website_id,
resolved_domain, resolved_name, status, reason, evidence, title_match,
confidence`. Duplicates stay unknown; unknown is never silently promoted.

## 5. Defect 3 — site identity and counting

`docs/mvp2/data/site-identity.csv` is the single domain→source table. One row
per domain, 4047 universe domains, columns:

`domain, site_id, mirror_group, canonical_domain, adapter, aliases, evidence,
inventory_site_ids, website_ids, in_catalog, in_inventory, in_matrix,
is_placeholder, inventory_collapsed, content_rating, rating_source,
rating_reason, access_status, status_source, matrix_status, l8, cbz_sha256`.

`site_id` is content-derived: `M` + first 8 hex of `sha256(mirror_group)`
(e.g. `M0C10E873`). It does **not** renumber when an unrelated domain is added.
A collision check aborts the build.

### 5.1 How 3438 alias groups become 3428 identity groups

1. Start from the 3438 rows of `docs/p25/ledger/alias-groups.csv`; their members
   are edges in a union-find.
2. Add each multi-domain **specific** adapter's registry `Domains` list as a
   clique. `plain-html-browser` is excluded (generic matcher). `jjmhw` is
   excluded because its three inventory rows have different names
   (`久久漫画-ζ`, `Ikanmh`, `Manga Xiao Si`); merging them would invent identity.
3. Add `cnbzmg.com` and `bzmgcn.com` to baozimh: both are accepted by
   `Baozimh.Test()`; `cnbzmg.com` measured the identical CBZ hash as
   `twmanga.com` (`ccf7bd0c…`, p23).
4. Repair bad alias canonicals. The p25 group `G0016` has canonical `org.es`
   for `adulto/online/reader.seinagi.org.es`. Because the canonical is a bare
   public suffix and the members span one registrable (`seinagi.org.es`), the
   root is repaired to `seinagi.org.es` (group `MCCC07ADF`, ADULT).
5. Exclude bare public suffixes as sources (`blogspot.com`, `my.id`,
   `wixsite.com`), but keep their blog members as separate groups. That gives
   **3 placeholders** and **3425 real sources**.

Arithmetic: 3438 alias groups → 3420 groups after 18 net family merges (8
groups absorb ≥2 alias groups); +8 groups made only of domains absent from the
alias table (`inkwelt.xyz`, `kaynscan.org`, `mangahub.com`, `mangahub.us`,
`mangapark.page`, `manhuatop.com`, `renrensm.org`, `utoon.us`) = 3428 groups.
Subtract 3 placeholders = **3425**.

### 5.2 Required cases

| case | result |
|---|---|
| `zaimanhua.com` vs `manhua.zaimanhua.com` | one group `MFA0E2313`, mirror root `zaimanhua.com`, canonical `manhua.zaimanhua.com` (display, LIVE-preferred), 4 domains incl. `v4api` and `zh.`; inventory row S3342; matrix has a stale `zaimanhua.com UNREACHABLE "no adapter matched"` row and a LIVE child row. Group bucket = LIVE, so **counted once, as LIVE**; the parent row does not subtract a source. |
| `twbzmg.com` vs `twmanga` / baozimh mirrors | one group `M0C10E873`, 28 domains, canonical `twmanga.com`, adapter `baozimh`; 9 inventory rows S0265,S0360,S0361,S0534,S0588,S1345,S3079,S3081,S3176; matrix rows `baozimh.com`+`cn.bzmgcn.com` BLOCKED and `twmanga.com`+`twbzmg.com`+`cnbzmg.com` LIVE. `twbzmg` has a different CBZ hash (`898d4920…`) from `twmanga` (`ccf7bd0c…`); that alone does **not** split the source. |
| baozimh working mirrors | `baozimh.com` itself is BLOCKED, but the same group is LIVE via `twmanga.com`/`twbzmg.com`/`cnbzmg.com`; group bucket LIVE. This is why “baozimh.com BLOCKED” and “one Baozimh source LIVE” are both true. |
| `3438` alias groups | all imported; no group is silently dropped. |
| free-host collapse | S0318 blogspot row expands to 48 groups (47 real blogs + `blogspot.com` placeholder), S2193 `my.id` to 27 (26 + placeholder), S3220 `wixsite` to 2 (1 + placeholder). Inventory still shows one MIXED row each; identity counts the real blogs separately. |

### 5.3 Counting rule

* One identity group = one content source. Many domains in a group count once.
* A different CBZ hash inside a group does **not** create a source. Hash is
  evidence for identity, never an identity key. The reverse is tracked too:
  2 hashes appear in 2 different groups (`manhuabug.com`/`manhuathai.com`, and
  `drakecomic.net`/`drakecomic.org`). Those are left separate pending content
  comparison, because a hash alone must not merge identities either.
* Matrix rows are folded by group; the group takes the **max evidence rank**
  `LIVE > HISTORICAL > BLOCKED > UNREACHABLE > ALIAS`. This is why 259 matrix
  rows produce 242 groups, not 259 sources.
* Rating precedence is the §3.3 rule over the whole group.
* Placeholders are not sources.

## 6. Defect 4 — statistics

`docs/mvp2/data/stats.json` has a `headline` object where every value carries
`{value, derivation, source}`, plus a `breakdown` for identity/catalog/matrix/
realign/hash gaps. Headline (pinned matrix):

| metric | value | derivation |
|---|---:|---|
| total_sites | **3425** | 3428 identity groups − 3 bare-public-suffix placeholders |
| GENERAL | **2817** | groups whose derived content_rating is GENERAL |
| ADULT | **600** | groups whose derived content_rating is ADULT |
| UNKNOWN | **8** | groups with no upstream label, no ADULT token, no override |
| LIVE total | **185** | groups whose max matrix bucket is LIVE |
| GENERAL LIVE | **148** | LIVE groups rated GENERAL |
| ADULT LIVE | **32** | LIVE groups rated ADULT |
| UNKNOWN LIVE | **5** | LIVE groups rated UNKNOWN |
| ALIAS | **0** | no group whose max bucket is ALIAS; the single ALIAS row (`mangapark.page`) is in a LIVE group |
| BLOCKED | **20** | groups whose max bucket is BLOCKED |
| UNREACHABLE | **17** | groups whose max bucket is UNREACHABLE |
| HISTORICAL | **20** | groups with only `LIVE_HISTORICAL_2026-11-29` evidence |
| distinct CBZ hashes | **208** | distinct non-empty `cbz_sha256` over 259 matrix rows; same hash on mirrors counts once |
| distinct LIVE hashes | **187** | distinct hashes attached to the 185 LIVE groups |
| L8 sites | **179** | groups with at least one matrix row `l8=yes` |
| distinct L8 hashes | **180** | distinct hashes on those groups; three L8 groups (baozimh, guya, qimanga) carry two mirror hashes each, so this is not a second site count |

Matrix reconciliation: 259 rows = 192 `LIVE_DOWNLOAD_VERIFIED`, 24 `BLOCKED`,
22 `LIVE_HISTORICAL_2026-11-29`, 20 `UNREACHABLE`, 1 `ALIAS`. Grouping folds
them to 185 LIVE, 20 BLOCKED, 20 HISTORICAL, 17 UNREACHABLE, 0 ALIAS (242
groups). The row-vs-group differences are mirror families: 192 LIVE rows
include several rows per family, while 24 BLOCKED rows collapse into 20 groups.

These numbers are **not** the p25 numbers (p25: LIVE 154, GENERAL LIVE 153,
ADULT LIVE 1, hashes 170, L8 147) because the live matrix has grown since p25
(154 rows in the p25 report, 243 when this task started, 259 at this pin) and
because this report counts groups rather than rows. The ADULT LIVE jump from 1
to 32 is driven by the new adult rows in the pinned matrix, not by a rating
rule change.

## 7. Measured vs inferred

Measured directly: all DB counts, catalog/CSV/MB row counts, hashes, the 41/16
rating diffs, the realign status counts, matrix status counts, and all
`stats.json` headline values (script output + pinned hashes).

Inferred, explicitly: mirror-family membership from `grabber/registry.go` and
its P24 byte-identical-page comment; “stale” zaimanhua parent row (matrix says
no adapter matched, but the registry lists the parent and the child is LIVE in
the same group); “107 hosts not in catalog” is a measured absence, not proof
that those hosts are not real sites. Title similarity is corroboration only.

## 8. Lead decisions / open items

1. **Adopt the derived snapshot?** `catalog-mvp2.json.gz` is wire-compatible
   and validated with `catalog.LoadFile`; production `catalog-v1.json.gz` was
   deliberately left untouched. Switching is a Lead action.
2. **Matrix hygiene.** The `zaimanhua.com` UNREACHABLE row is stale relative
   to the LIVE child; consider marking it superseded. `cnbzmg.com` carries
   `content_rating=UNKNOWN` although it is a baozimh mirror; group aggregation
   already makes the source GENERAL. Do not fix these by hand in the matrix
   without a note.
3. **Cross-hash groups.** `manhuabug.com`/`manhuathai.com` and
   `drakecomic.net`/`drakecomic.org` need content comparison before merging;
   a differing/identical hash alone is not enough.
4. **Free-host inventory rows.** S0318/S2193/S3220 now report MIXED and expand
   to 74 real sources. Decide whether the inventory generator should emit one
   row per blog instead of relying on the identity layer.
5. **Realign consumption.** 2129 rows are deterministically re-aligned;
   284 duplicate-final-host rows remain unknown and need manual review before
   any DB repair. The artifact is not a DB edit.
6. **Stable IDs.** `M`+hash IDs are stable across input changes. If the
   production catalog needs a different ID shape, map it outside this layer.

## 9. Artifacts

| file | contents |
|---|---|
| `docs/mvp2/data/catalog-mvp2.json.gz` | derived 3627-site snapshot with per-site rating/identity/reason |
| `docs/mvp2/data/rating-diff.csv` | 3627 catalog rows, upstream vs derived, reason |
| `docs/mvp2/data/rating-diff-inventory.csv` | 3379 inventory rows, shipped vs derived, MIXED expansion |
| `docs/mvp2/data/realign.csv` | 3627 checks, aligned/realigned/unknown + evidence |
| `docs/mvp2/data/realign-summary.json` | mis-join metrics and unknown-reason counts |
| `docs/mvp2/data/site-identity.csv` | 4047 domain rows → 3428 groups (3425 sources) |
| `docs/mvp2/data/stats.json` | headline + derivation + breakdown |
| `docs/mvp2/data/run-manifest.json` | pinned input/artifact hashes and run summaries |
| `tools/mvp2/data/*.py` | `common`, `build_identity`, `build_catalog_mvp2`, `realign_check_results`, `build_stats`, `build_all`, `verify_claims` |
