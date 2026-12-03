# unrecognised triage — closure of the failed agent's task

The `unrecognised-triage` agent died in the 17:32 fleet collapse after writing
its scratch probes (`_work/`) but before any report. This note finishes the job
from evidence already on disk; nothing here touched the network.

`tools/mvp2/triage_unrecognised.py` reads every `docs/mvp2/agents/*/results.jsonl`,
drops the rows that ended in an archived download, and classifies the rest by
what the sweep actually recorded (status, markers, notes). Output:
`triage.csv`, one row per site with `bucket`, `reason`, `status`, `markers`.

## Result

**1,632 sites have no archived download** and are classified as:

| bucket | n | what it means |
|---|---:|---|
| `no-series` | 1,119 | homepage fetched, no series-shaped link to test — rule-collection debris |
| `wall` | 250 | Cloudflare challenge, hard 403/429/451, login wall — not to be bypassed |
| `unknown` | 159 | no adapter matched and the markup names no framework |
| `next-flight` | 40 | a Next.js/Nuxt payload appears to hold the catalogue |
| `reader` | 29 | chapters listed, reader not readable (404 / failure / short) |
| `wordpress` | 20 | WordPress or Madara markup without a matching adapter |
| `chapter-list` | 15 | series page parsed, chapter list did not |

This is a classifier, not a verdict. A row here only means "no archive proved
this site"; the bucket says what to try next.

## What is being followed up, and where

- `next-flight` (40) — `docs/mvp2/agents/nextflight/`: the existing Flight
  primitive in `grabber/flight.go` already decodes `initialChapters` payloads, so
  the question is which of these 40 expose the same shape.
- `wordpress` (20) and `chapter-list` (15) — `docs/mvp2/agents/madara2/`: the
  domain-agnostic `tcb` adapter is supposed to claim Madara sites, so each
  rejection is either a gap in its `Test()` predicate or a site that is not
  really Madara.
- `wall` (250) and `no-series` (1,119) are closed as external / debris; re-probing
  them is exactly the work `docs/mvp2/remaining-issues.md` says not to repeat.

## Reproduce

```bash
python3 tools/mvp2/triage_unrecognised.py
```

The tool is deterministic and read-only, so it can be rerun after any new sweep
to see how the buckets moved.
