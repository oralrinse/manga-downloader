# P25.1 Agent C — resource recount and NSFW filter-chain audit

All numbers below are reproducible from the queries and files named in `stats.json`
(`generated_from` + each `value`'s `source`). Inputs are pinned, not read live where the working
tree is moving: `docs/p25/ledger/inputs/site-inventory-HEAD.csv` is
`git show HEAD:docs/site-integration/inventory/site-inventory.csv` (see *drift* below).

## 1. Pool recount (from the DB, `manga.db` read-only)

| pool | count | source |
|---|---|---|
| websites | 3627 | `SELECT COUNT(*) FROM websites` |
| distinct canonical domains | 3365 | `COUNT(DISTINCT base_domain)` after repairing 1 public-suffix bug |
| nsfw 0 / 1 / NULL | 3039 / 588 / 0 | `GROUP BY nsfw` |
| source_rules | 4802 | `SELECT COUNT(*) FROM source_rules` |
| website_sources | 29985 | — |
| repositories | 65 | 3 archived, 1 fork, 65 local_ok |
| check_results | 3627 | 1:1 with websites |
| sites with ≥1 rule file | 3627 | every row is covered by `website_sources` |
| sites with a known adapter | 98 | 95 inventory rows carry `current_adapter`, 5 DB rows inherit it via `alt_domains` |
| inventory rows | 3378 | 3627 sites fold into 3378 rows; the rest are aliases in `alt_domains` |

`excluded_reason` at HEAD: no-adapter-no-profile 1207, dead 1062, **nsfw 575**, blank 320,
broken 214. `check_results`: 200→2128, NULL→945, 403→423, 404→38, 401→12; parked 18,
login_required 18, captcha 327, error 945. Language top: en 873, unknown 391, zh-Hans 307,
id 262, es 260. Category is unusable (unknown 3605 of 3627).

## 2. Deduplicated resources

3627 site rows → **3438 resources** (`alias-groups.csv`); 486 groups hold >1 member and 189 rows
are folded away. 3365 distinct canonical domains, so the net +73 comes from splitting free-hosting
bases into separate publishers (47 `blogspot.com` blogs, 26 `*.my.id`, 1 `wixsite.com` = +74) minus
one cross-domain alias pair (`komiku.com`/`komiku.asia`). Collapsing the free-host blogs would
silently delete 74 sites, so `alias-groups.csv` deliberately keeps them apart — the one place where
it departs from "same registrable domain = one resource". Evidence mix among the 486 multi-member
groups: base_domain 408, aliases field 78, matrix ALIAS 1. 587 rows carry `mirror_of` (the group's
canonical domain; for a subdomain row that repeats `canonical_domain`, because the canonical *is*
the base). Punycode → Unicode produced no collisions, so the DB has no duplicate host pairs.

## 3. NSFW filter chain — five buckets (`filter-chain.csv`, 589 rows)

| bucket | n | meaning |
|---|---|---|
| A | 1 | adult host in a repo artifact but not in the DB: `seinagi.org.es` (inventory S2731, nsfw=yes, `excluded_reason` blank; only its three subdomains are DB rows) |
| B | 583 | in DB and excluded at candidate generation (`excluded_reason=nsfw`) |
| C | 4 | a bundle profile covers the host but is `enabled=false`, `verification_status=unverified`, `metadata.nsfw=false` |
| D | 0 | downloadable but in no LIVE count |
| E | 1 | in the matrix as `LIVE_DOWNLOAD_VERIFIED` while every round reports zero adult sites |

588 nsfw=1 rows: A is the extra non-DB host, so 583+4+1 = 588.

**The three named domains fall into none of A–E as labelled — they are the inverse defect.**
`hentai1.io` (w01018), `nhentaiyaoi.com` (w02449), `yurionair.top` (w03588) are all
`websites.nsfw=0`, so they are absent from the 588 and from `filter-chain.csv`. Yet each has a
verified CBZ download recorded in `content-overrides.csv` (sha256 429eee…/609d6f…/cf581e…, 18/38/27
pages), none appears in `site-test-matrix.csv`, and none is in any LIVE count. In substance that is
bucket **D**; the only missing precondition is the label. They are why the taxonomy is one-sided:
A–E audit rows already labelled adult, and the costly error is the adult site labelled clean. 104
such adult-named/GENERAL domains exist, 18 with hard evidence (3 overrides, 14 hostname signals,
and the matrix LIVE row `yaoiscan.me`; `yuri-online.com` is in both lists).

Profile coverage: 682 profiles, 705 distinct domains (681 from `domains[]`, 24 more from
`base_url`), 704 in the DB, 1 (`seinagi.org.es`) not, exactly **1 nsfw=1 domain has a profile**
(`aishiteru.org`) — and that profile declares `nsfw=false`. All 682 are `unverified`, disabled,
`metadata.nsfw=true` for zero. `profile-coverage.csv` has 1364 (domain, profile) rows; 657 domains
carry two profiles (madara + mangareader variants).

## 4. Final counters (see `stats.json.final_counts` for file+query per row)

total 3627 · GENERAL 3039 · ADULT 588 · UNKNOWN 0 · LIVE 154 · GENERAL LIVE 153 ·
**ADULT LIVE 1** (`omegascans.org`) · evidence-based adult LIVE **4** (adds the three named
domains) · ALIAS 1 · BLOCKED 24 · UNREACHABLE 20 · historical LIVE 22 · distinct CBZ sha256 170
(148 among L7 rows) · L8 147.

## 5. Surprises and anomalies (top 5)

1. **`check_results` is mis-joined.** 2526 of 2682 non-null `final_url` values name a host that is
   not the row's own domain; 2136 name *another DB row's* domain. `websites.final_url/title` equal
   `check_results` exactly, so both carry the defect. Not a sort shift (identity/url/domain sorts
   all score 13/2682; offsets ±3 score ≤13). Every `access_status` is therefore a row-level lower
   bound, and the hentai1.io row's title ("Hentai Season") is really hentaiseason.com's.
2. **The filter was label-based and the labels fail in both directions.** 588 rows carry ADULT;
   only one has a LIVE download. Meanwhile 104 adult-named hosts carry GENERAL and pass the
   p23 frontier (`nsfw=="no"`).
3. **The Go rule changed under the round.** `grabber/generic.go:178-183` no longer rejects on
   `Metadata.NSFW`; `grabber/generic_test.go:200 TestProfileAdapterRecognisesAdultProfile` pins the
   new behaviour ("an adult label must not make a profile invisible"). Bucket C is therefore not a
   verifier veto at all — those 4 rows are accidents of sharing a registrable domain with a
   disabled profile. Blocking now only exists at activation time.
4. **The inventory moved mid-audit.** HEAD excludes 575 rows with `excluded_reason=nsfw`; the
   working tree (11:18-11:20, concurrent P25.1 commit-in-progress) excludes **0** and adds
   `content_rating`/`rating_source`/`age_gate`/`access_status`, reclassifying 17 rows as ADULT
   (14 hostname, 3 override). Both states are in `stats.input_drift`; the ledger reads the pinned
   HEAD copy so the audit stays reproducible.
5. **Access rules disagree three ways.** This ledger: PUBLIC 2105, UNREACHABLE 945, CAPTCHA 327,
   WAF 9. `content.AccessFromCheck` (HEAD): WAF 96, DEAD 58, UNKNOWN 1008. Shipped inventory: no
   WAF at all, UNKNOWN 1178. The task's title-gated rule is strictest and finds only 9 real
   challenge pages; the repo helper would call all 423 `403` rows WAF.

Also worth flagging: 16 matrix hosts have no DB row (`cnbzmg.com`, `guya.moe`, `mangapark1.com`, …);
945 sites have no `final_url`; `age_gate` is UNKNOWN everywhere because no layer records it
(`inventory-notes.md:165`: "age_gate is UNKNOWN unless a profile declares it"); `websites.base_domain`
is parsed as the public suffix `org.es` for the 3 seinagi rows; `has_adapter` is 98 rows, not 95,
because 5 rows inherit an adapter through `alt_domains`.

## 6. Unresolved

- `access_status` cannot be trusted per row until `check_results` is re-joined; only the aggregate
  is usable.
- Whether the 4 C-bucket sites are truly adult is unknown — their profiles declare `nsfw=false`,
  and no content inspection exists in the repo.
- The 3 override domains have CBZ sha256 evidence but no matrix row, so "LIVE" for them rests on
  `docs/site-integration/raw/downloads-*.jsonl` + `content-overrides.csv`, not on the matrix
  contract.
- Free-host dedup (blogspot/my.id) is a deliberate rule departure, not a data defect: 73 sites.
