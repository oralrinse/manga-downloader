# P25.1-B — ACTIVATE_FAILED review (was the NSFW block the cause?)

Population: **40 distinct sites / 81 ACTIVATE_FAILED records** from the P23/P24 ledgers
(`/tmp/p23/prof-ledger-*.jsonl`, `/tmp/p23/retry-ledger-*.jsonl`, `/tmp/p24/retry-af-*.jsonl`), aggregated by
`tools/p25/profiles/activate_failed_review.py` into [`activate-failed.csv`](activate-failed.csv)
(columns: `site, profile_id, family, attempts, profile_name, adult_name_signal, c1_retry_status,
c1_retry_adapter, classification, reasons`).

## Verdict: 0 of 40 were caused by the removed NSFW block

The block in `grabber/generic.go` `(*ProfileAdapter).Test()` read `Metadata.NSFW` of the **profile**. Every one
of the 682 embedded profiles carries `metadata.nsfw=false` (census: `profile_nsfw_flag` is `false` for all 27
adult-domain profiles too). A gate keyed on a field that is false for every profile **cannot have fired for any
of these 40 sites**. The removed block will change behaviour only for profiles that are regenerated with
`nsfw=true` (the 256 net-new ones), not for the historical failures.

The one *adult* site in the population failed for a DOM reason, not for the gate:

| site | reason | adult? | classification |
|---|---|---|---|
| cartoonporn.to | `no chapters found on cartoonporn.to` | yes — profile `auto-madara-cartoonporn.to`, DB `w00409:nsfw=0`, name `CartoonPorn` | `nsfw-plausible` → re-classified **real-breakage:parser** (its homepage is 200 and carries `wp-manga` + `reading-content`, so the site is live and Madara-shaped; the activation used a URL with no chapter list) |

`adult_name_signal=yes` occurs for exactly this one site across the 40.

## Classification of the 40

| classification | n | meaning |
|---|---:|---|
| `real-breakage:parser` | 12 | site live, chapter/page markup did not parse (`no chapters found`, `no page images found`) |
| `real-breakage:host-moved` | 10 | series URL host not covered by the profile's `domains` (e.g. `asurascans.us` → `mangapark.tv`) |
| `retry-live` | 8 | the P24 C1 retry of the same profile succeeded |
| `unclassified` | 6 | series URL returned 404 at retry time, so neither markup nor liveness could be judged |
| `real-breakage:blocked` | 3 | 403/404 at retry: bloomscans.com, starzmanga.net, zinmanga.net |
| `nsfw-plausible` | 1 | cartoonporn.to — see above; not a gate failure |

## The 8 that went live on retry (no code change)

`amangaplanet.com.tr`, `dragontranslation.org`, `lectortaurus.com`, `mangatop.org`, `marmota.me`,
`montetaiscanlator.xyz`, `nabicix.com`, `ninjacomics.xyz`.

Five of the eight were originally `no chapters found` and succeeded on retry, i.e. transient (403/timeout or a
temporarily empty listing), not NSFW-related. `nabicix.com` still had `no page images found` in its AF record
and only passed with the `ts_reader` fallback → that is MangaThemesia/DOM variation, unrelated to content
rating.

The 6 `unclassified` are all 404 on the stored series URL at retry: `borutoexplorer.com.br`, `diamondfansub.com`,
`kalango.org`, `komikav.net`, `mangalivre.net`, `natsu.id`. They need a fresh series URL from the site's
listing before anything can be said about their parser.

## Actionable

1. Do **not** re-run the ACTIVATE_FAILED population on the strength of the NSFW removal; expected gain is 0.
2. `cartoonporn.to` is a genuine adult Madara site that is PUBLIC and live; it belongs in the adult bundle
   (`auto-madara-cartoonporn.to`, already present) and would need `nsfw=true` + `--allow-adult` to activate.
3. The 10 `host-moved` failures are a data bug (profile `domains` vs. the catalog `url`), worth a separate
   pass: the profile keeps the old domain while the DB row's `url` points elsewhere.
