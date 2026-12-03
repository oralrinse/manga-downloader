# MVP-2 candidate queue

rows: 3379 content sites (registrable domain, alias-folded)

## state
- QUEUED_ELIGIBLE: 1668
- DEAD: 1237
- BROKEN: 213
- CLOSED_LIVE: 164
- CLOSED_BLOCKED: 24
- HISTORICAL: 22
- NOT_REACHABLE: 21
- CLOSED_UNREACHABLE: 19
- CLOSED_MVP_PENDING_MERGE: 10
- CLOSED_ALIAS: 1

## queued-eligible tiers
- C2_RULES: 1461
- C1_FAMILY_PROFILE: 200
- C0_ADAPTER: 7

## queued-eligible content rating: {'GENERAL': 1344, 'ADULT': 324}
## queued-eligible category: {'F': 1461, 'D': 18, 'B': 128, 'C': 52, 'A': 7, 'E': 2}

## rules
- A site with matrix LIVE_DOWNLOAD_VERIFIED or MVP evidence is CLOSED and never re-queued here.
- Alias domains fold onto the registrable domain of the row that owns them; one content source counts once.
- `dead`/`broken` in the inventory are technical states, not content states; a `dead` site is only re-opened by new evidence, not by this queue.
- UNKNOWN content rating is never converted to GENERAL or ADULT.
