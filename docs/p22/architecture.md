# P22 — Architecture: where a site's rules live, and what onboarding costs

The repository now has three onboarding routes. The point of P22 was to make the
cheapest one reachable more often, and to measure the others honestly.

```
                      ┌──────────────────────────────────────────────┐
  CLI / IdentifySite  │ grabber/registry.go — 51 native adapters +   │
                      │ 4 profile-family adapters (madara,           │
                      │ mangareader, mangathemesia, foolslide)       │
                      └───────────────┬──────────────────────────────┘
                                      │ host match
              ┌───────────────────────┼─────────────────────────┐
              │                       │                         │
      native adapter            profile family            flight adapter
   (Go, site-specific)     (selectors from data)     (Go, platform-shared)
              │                       │                         │
              │            profile/data/profiles-v1.json.gz     grabber/flight.go
              │            profile/data/overrides-v1.json       ├─ nextFlightStream
              │            profile/data/sites-v1.json  ← new    ├─ extractBalancedJSON(At)
              │            profile/load.go mergeCuratedSites    └─ FlightImages
              │
     grabber/omegascans.go  ← new (RSC + JSON API platform)
```

## Route A — data only (profile family)

A site whose HTML matches an existing family is a **record**, not code.

- `profiles-v1.json.gz` is the generated 682-record bundle (all disabled).
- `overrides-v1.json` patches selectors/limits per profile id (P16, komiku).
- `sites-v1.json` (new in P22) holds project-curated records. `mergeCuratedSites`
  (`profile/load.go:195`) replaces a generated record with the same id **only if
  it is not enabled**, appends new ids, then re-runs `ValidateBundle` (duplicate
  ids, domain ownership conflicts). An enabled record can never be silently
  replaced.
- A record must carry `verification_status: live-verified` and a non-unknown
  authorization status before `enabled: true` is legal (`profile/profile.go:152-219`).

Measured cost: `s2read.com` = one JSON record (madara family, two domains,
`max_images: 300`, provenance → `docs/p22/site-reports/s2read-com.md`), one
`profiles verify --record`, one two-run. **No Go change, no build.**

Limit: profile selectors describe *static HTML*. They cannot express a POST
with a nonce (linkmanga/utoon), an API call per series (omegascans), or flight
JSON. Those sites fall through to the other routes.

## Route B — shared platform parser (flight adapter)

For Next.js App Router sites the data is not in the DOM at all:

- series page: chapter container empty; chapter list either an API or a
  truncated flight list;
- reader page: zero page `<img>`; URLs are inside the flight payload behind a
  `"images":"$<row>"` reference.

`grabber/flight.go` is the shared half:

| function | line | job |
|---|---|---|
| `nextFlightStream` | `grabber/flight.go:25` | collect every `self.__next_f.push([1,"…"])` chunk, JSON-unescape each, concatenate |
| `extractBalancedJSON` | `grabber/flight.go:50` | find a key marker, then extract the balanced JSON value |
| `extractBalancedJSONAt` | `grabber/flight.go:62` | same, from an offset (used for `$ref` rows) |
| `FlightImages` | `grabber/flight.go:118` | `"images":"$2b"` → row `2b:[…]` → ordered URL array; inline fallback; empty array is an error |
| `unmarshalFlightImages` | `grabber/flight.go:140` | decode, drop empties, keep order |

`grabber/omegascans.go` is the first site on this route (≈250 lines including
comments): series id from the payload (`omegascansSeriesID`, `:219`), chapter
list from `api.<host>/chapter/query` with the paywall rule
(`omegascansChaptersFromAPI`, `:113`), pages from `FlightImages` (`:158`).

Measured cost: 1 new file, 5 tests, 4 fixtures, 1 registry entry
(`grabber/registry.go:141`). Reuse: `teamshadowi.go` and `rsccomic.go` were
rebased onto the same primitives instead of keeping private copies.

What a second RSC site still costs: its own chapter source (API vs flight), its
own image-host rule (omegascans `images[]` works; procomic needs
`appImages[].desktop`), and its own completeness rule (procomic's public payload
has 3 pages per chapter — a preview, so it is not downloadable even though every
URL resolves).

## Route C — bespoke or nothing

`utoon` (mangaverse AJAX) needed a native adapter before P22 and still does; it
was re-verified without changes. `taiyo` is a dead tRPC adapter over a
now-login-gated site; `linkmanga` is a Madara site behind a Cloudflare challenge;
`woopread` is a novel. These are documented and stopped, not half-built.

## Cost table (measured, not estimated)

| route | files touched | tests | evidence needed | verified example |
|---|---|---|---|---|
| A profile record | 1 JSON (+ optional override) | none new (family tests exist) | `profiles verify` + two-run | s2read.com |
| B flight adapter | 1 adapter + registry + optional fixtures | 5 | fixtures + L7 + L8 | omegascans.org |
| B' rebase existing adapter onto flight | 1 file | existing | `go test` | teamshadowi, rsccomic |
| C bespoke | 1 adapter | site-specific | L7 + L8 | utoon.us (already existed) |

## Invariants kept

- The registry test pins the adapter count deliberately (now 51 native; bumping
  it is a conscious act — `grabber/regression_matrix_test.go`).
- No JS engine, no `eval`, no cookie/token reuse: the flight payload is plain
  JSON in the HTML, parsed with `encoding/json`.
- SSRF and image validation are untouched by P22: `http.CheckPublicURL` still
  runs before any rendered fetch, and image validation still decodes every page.
- Fixtures are marked `-text` in `.gitattributes` so their bytes (and hashes)
  survive checkout on Windows.
