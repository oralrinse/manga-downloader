# Common errors (cross-site) — first squad batch

Derived from `docs/site-integration/errors/site-errors.csv` (67 rows after the first fixes),
the squad analyses under `squads/`, and the Lead's own probes on 2026-11-29. Only patterns that
repeat across sites are here; per-site detail lives in each squad's `source-analysis.md` /
`website-analysis.md`.

## E02 — DOMAIN_MOVED (the most expensive failure mode)

| site | evidence | consequence |
|---|---|---|
| `asurascans.us` | `GET /` → `301` → `https://mangapark.tv/`; every other path returns the same ~1.2 KB SPA (`<title>Flight Zone Viewer</title>`), no WordPress, no `wp-manga-*`; the Location **drifts** (catalogue recorded `babesource.com`, same-day curl got `mangapark.tv`) | squad cancelled; cannot enable; the real `asurascans.com` is a different custom-API site behind a CF challenge |
| `cosmic-scans.com` | 2026-11-28 upstream check landed on adult `damconuong.help`; 2026-11-29 probe `401` → `ww547.cosmic-scans.com/?tkn=`; all 5 mirror index entries `isBroken:true` | squad cancelled at analysis stage; Kotatsu rule is `@Broken` |
| `en-hijala.to` | DNS dead (E01); `en-hijala.com` is the live mirror | adapter now verified on the live mirror only |
| `qimanhwa.com`, `aurorascans.com` | byte-identical mirrors of `qimanga.com` | count once (matrix collapses them) |

**Rule learned:** a 200 is not evidence of a site. Before investing in a squad, compare the
**final URL host** after redirects against the requested host, and require a real series page with
a chapter count. `websites.check_status=ok` only means the landing page answered.

## E03 — HTTP rejection (403 / 5xx) is usually a WAF, not a bug

`mycomic.com` (Cloudflare 403), `baozimh.com` / `twbzmg.com` (gatekeeper PoW), `mangakakalot.com`,
`manganelo.com`, `atsu.moe` (403), `asurascans.com` (CF challenge on `/comics/*`, `/chapter/*`).
None of these is a code defect, and none may be bypassed. They stay `BLOCKED` /
`HTTP_REJECTED` and must never be counted as supported.

## E08 — chapter-list parsing: three distinct root causes behind one symptom

1. **Number format too narrow** (fixed): `projectsuki.com` rejected `"Vol 2, Ch. 51 - S2 START"`
   with `Chapter\s+([\d.]+)`; now `(?i)(?:chapter|ch\.?)\s*([\d.]+)` and the site downloads.
2. **Wrong site generation behind the same adapter** (worked around, 3 sites): Keyoapp's 12 domains
   are no longer one platform. `ezmanga.org` needed its own API adapter (`vapi.ezmanga.org`),
   `en-hijala.com` needed a vcomics/slug variant, `kenscans.com` is a third (React "vcomics") and
   remains `BLOCKED_E10`. Lesson: never scale a "family" by domain list without checking the
   markup of *each* domain.
3. **Empty data shape is not an error**: inmanga's feed returns HTTP 200 + `result:[]` for a bad
   UUID, which surfaced as "empty chapter list". Every endpoint that can return an empty-but-200
   payload must be treated as an error in code (inmanga spec D2).

## E10 — chapter lists that only exist client-side (family-level, still open)

Madara sites increasingly render **zero** chapter rows in the series HTML and load them with
`POST <series>/ajax/chapters/` (Kotatsu `MadaraParser.kt:648`) or a JS app. Measured today:
`gdscans.com` (61 `wp-manga` markers, 0 chapter rows; `/ajax/chapters/` on the series URL returned
404 — a third variant), `mangahot.org` (9 KB JS shell), `kenscans.com` (React, 13 links only).

Consequence: `ProfileAdapter.Test()` requires a parsed chapter list (`grabber/generic.go:180-183`),
so these sites are invisible to the whole `madara` family (431 profiles) even though the family
would parse their pages fine. This is the highest-value family fix after M1, and it must be done
as **one** implementer-owned change (new `chapterList()` with an AJAX fallback), not per site.

**Correction measured 2026-11-29 (lead recheck):** the earlier "ajax 404" reading for `gdscans.com`
was wrong — a `POST` to `<series>/ajax/chapters/` with `X-Requested-With: XMLHttpRequest` returns
HTTP 200 and the full chapter list. `gdscans.com` (13 chapters) and `ksgroupscans.com` (25 chapters)
both render **zero** DOM chapter rows and both are already downloadable today through the native,
domain-agnostic **`tcb`** adapter (`grabber/tcb.go:41` posts exactly that endpoint). Evidence:
`gdscans` ch13 18 pages sha `667cd81b…`, `ksgroupscans` ch24.2 17 pages sha `9b6d58b0…`, both
`verify-cbz OK`; probe dump `raw/madara-ajax-probe.jsonl`.

So the gap is narrower and better defined than E10 first read: **the `tcb` code path already has the
AJAX fallback; `ProfileAdapter` (431 profiles) does not.** The family fix is still worth doing for
the sites that have a profile but no native adapter, but it is not required to reach these two
sites, and it must not be claimed as "unlocks 431 sites". A site with an empty DOM list and a
working AJAX endpoint is reachable *today* through `tcb`; a site where both are empty (JS app)
needs a real adapter, not a fallback.

## E17 — success/failure reporting (fixed in M1, keep the invariant)

Declining the "download all?" prompt used to exit 0 with an empty directory. Now it returns 130
(`cmd/exitcode_test.go::TestRunRootDeclinedPromptIsInterrupt`). Any new early exit needs the same
treatment.

## Counters that must never be re-broken

- `PagesCount*2` progress denominator is by design (download + pack), not a duplicate download.
- A mirror serving identical bytes is one site, not two.
- `verify-cbz OK` proves ZIP + CRC + decodable images; it does not prove the site's chapter list
  was complete — only a chapter-count comparison against the site does that.
