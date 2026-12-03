# CLI product report (M3: usable CLI, no rewrite)

Scope: the `cmd/` package only. No change was made to `grabber/`, `downloader/`,
`catalog/`, `profile/`, `content/` or `packer/`. Requests for those packages are
collected at the end.

Base: `HEAD b6180b0`, Go 1.26.5 (`/home/larva/.local/go/bin/go`), WSL build:

```bash
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader
CGO_ENABLED=0 /home/larva/.local/go/bin/go build -tags nodynamic -o /tmp/md-prod .
```

> The working tree also contains changes from other agents (adapters, downloader
> validation, packer, site docs). They are not mine. Numbers below that depend on
> the adapter registry (`sites` row count, adapter count) reflect the tree at the
> time of writing; the commands and code do not depend on those exact values.

## 1. What already existed (read first, then extended)

Before this change the `cmd/` package already had:

- a cobra root that accepts `manga-downloader [flags] <series-url> [ranges]`,
  identifies the site with `grabber.NewSite`, lists chapters, filters by
  `ranges.Parse`, downloads through `downloader.FetchChapterContext`, packs with
  `packer.PackSingle` / `packer.PackBundle`, and keeps per-chapter success/failure
  counters;
- exit codes `0` OK, `3` partial (`--allow-partial` makes it `0`), `1` failure,
  `130` interrupt, and a signal handler that cancels once and force-exits on the
  second Ctrl+C;
- subcommands `catalog` (stats/search/show/validate/install/rollback/history),
  `completion`, `help`, `profiles` (list/show/validate/activate/verify/enable/
  disable/store), `search`, `sites`, `status`, `version`;
- flags `-b/--bundle`, `-c/--concurrency`, `-C/--concurrency-pages`,
  `--convert-images`, `-t/--filename-template`, `-f/--format`, `-l/--language`,
  `-o/--output-dir`, `-x/--proxy`, `--resume`, `-r/--retry`, `-s/--scanlator`,
  `--timeout`, `--allow-partial`, the `--bac*` flags, `--browser-visible*`, and
  `-v/--version`;
- tests for exit codes, ranges, resume, stderr routing, output dir, output
  sanitising, profiles activation and search.

So the "how do I download" path existed and worked end to end. What was missing:
a real site directory, chapter-selection transparency, distinct diagnostics for
the failure classes the old code collapsed into one message, and any
config/env support. `sites` printed only the raw adapter registry.

## 2. Deliverable 1 — one coherent site directory (`sites`)

`cmd/sites.go` was rewritten (the old 64-line registry dump is gone).

Data sources, merged per canonical domain:

1. `grabber.Adapters()` — what this binary can actually talk to: domain(s),
   adapter name/ID and mode, plus search capability via a recover-guarded
   `grabber.Searcher` type assertion.
2. the embedded catalog — language and content rating enrichment only.
3. `docs/site-integration/inventory/site-test-matrix.csv` — verification
   evidence: status, content rating, evidence level/date, notes. Path override:
   `--evidence-csv` > `MANGA_DOWNLOADER_SITE_MATRIX` > the default relative path.
   A missing file is *not* an error: the command prints adapter/catalog data with
   state `identified` (explicit `--evidence-csv`/env path gets a warning instead).

Columns and JSON fields (one row per domain):

| column | JSON | meaning |
| --- | --- | --- |
| DOMAIN | `domain` | canonical domain (matrix aliases folded into it) |
| ALIASES | `aliases` | domains the matrix declares `ALIAS` of this row |
| ADAPTER | `adapter`, `adapter_id`, `adapter_mode` | matched adapter |
| RATING | `content_rating` | `GENERAL`/`TEEN`/`ADULT`/`UNKNOWN` |
| LANG | `language` | catalog language when known, else `unknown` |
| SEARCH | `search` | `yes`/`no`/`unknown` (adapter implements `Searcher`) |
| DOWNLOAD | `download` | `yes` only for verified/historical, `no` for blocked/unreachable/alias, `unknown` for identified |
| STATE | `verification` | `verified`/`historical`/`identified`/`blocked`/`unreachable`/`alias` |
| EVIDENCE | `evidence_date`, `evidence_level` | `L<level> YYYY-MM-DD` or `-` |
| — | `notes` | matrix note for the domain |

Verification mapping: `LIVE_DOWNLOAD_VERIFIED` → `verified`,
`LIVE_HISTORICAL*` → `historical`, `BLOCKED` → `blocked`, `UNREACHABLE` →
`unreachable`, `ALIAS` → folded, everything else → `identified`.

Flags: `--json`, `--status` (repeatable), `--adapter`, `--language`
(repeatable, case-insensitive), `--content-rating` (repeatable), `--evidence-csv`.
Unknown filter values fail with the accepted vocabulary.

Verified with the real binary:

```console
$ cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader
$ /tmp/md-prod sites | tail -4
275 site(s) · verified 192 · historical 22 · identified 17 · blocked 24 · unreachable 20
evidence: docs/site-integration/inventory/site-test-matrix.csv
download=yes means a live download was recorded, not that the site is reachable right now; use --json for machine-readable output

$ /tmp/md-prod sites --adapter mangapark
DOMAIN          ALIASES         ADAPTER    RATING   LANG     SEARCH  DOWNLOAD  STATE     EVIDENCE
mangapark1.com  mangapark.page  MangaPark  GENERAL  unknown  no      yes       verified  L7 2026-12-01
mangapark.to    -               MangaPark  GENERAL  unknown  no      no        blocked   L0 2026-11-30

$ /tmp/md-prod sites --status unreachable | tail -2
20 site(s) · unreachable 20
```

`--json` emits `generated_from{catalog_digest,evidence_csv,adapter_count}`, `count`
and `sites[]` with the fields above; it is parseable (stdout has no colours or
progress bars). Running the binary from a directory without the CSV degrades to
adapter+catalog rows and exits 0 (observed from `/tmp`: 97 rows, all `identified`).

Known honest limits: `--status alias` returns 0 rows because alias rows are folded
into their canonical row (e.g. `mangapark.page` appears under `mangapark1.com`).
Adapter labels in the CSV are free text; matching uses exact ID/name, the text
before `(`, then whole-token matching (e.g. `"Tcb"` → `tcb`, `"native (baozimh)"`
→ `baozimh`, `"plain-html (theme family)"` → `plain-html`). Unmatched labels keep
the raw label and the catalog rating.

## 3. Deliverable 2 — the download path

Verified before changing anything (real site, proxy `http://127.0.0.1:10808`):
URL positional input, `1`/`1-3`/`1,3-5` selection, reversed ranges, duplicates,
resume, per-chapter CBZ output. These already worked; the following gaps were
real defects and are fixed:

1. **Selected chapters were never printed.** The CLI downloaded silently after
   the prompt. It now prints, before any byte is downloaded (stdout):
   `Selected <n> of <listed> listed chapter(s): <numbers>`, compressing runs:
   `2-4`, `1, 3, 5`, decimal numbers kept verbatim (`24.3`).
2. **An unmatched range only said "No chapters found for the specified
   ranges".** It now includes the requested text and what the series lists:
   `No chapters found for the specified ranges "999": the series lists 27
   chapter(s), 1..24.3` — still exit `1`, still on stderr.
3. **"Download all" could not be scripted and produced a broken bundle name.**
   Added `-y/--yes` (default `false`, so a non-TTY run without it still cancels
   with exit `130`). The prompt path also sets `settings.Range` from the actual
   all-chapters range, so a complete `--bundle` filename now contains `1-27`
   instead of an empty `Number` field (`Series  - bundle`).
4. **Single-chapter mode printed no confirmation of what was written.** Each
   packed chapter now prints `- saved file <name>` (same style as bundle mode).
5. **Progress bars flooded redirected output.** When stdout is not a terminal the
   mpb bars are discarded (`term.IsTerminal(os.Stdout.Fd())`), so a redirected
   live run is two lines, not thousands of ANSI repaints.
6. Post-download checks now open the produced archive (`verifySavedArchive`)
   instead of only `os.Stat`, so a corrupt/empty CBZ is a failure even when the
   packer reported success.

Live smoke (one chapter, never the whole series), output dir and proxy supplied
by the config file; stdout redirected to prove the clean log:

```console
$ cd /tmp && ./md-prod --config /tmp/md-config.json \
    "https://3asq.online/manga/umineko-no-naku-koro-ni-chiru-episode-8-twilight-of-the-golden-witch/" "1"
Selected 1 of 27 listed chapter(s): 1
- saved file Umineko No Naku Koro ni Chiru Episode 8; Twilight of the Golden Witch 1 - 1 - إلى روكينجيما.cbz
exit=0
```

The CBZ was re-opened independently: `zipfile.ZipFile(...).testzip() is None`,
71 entries, 89,605,665 bytes. Resume against the same directory:

```console
$ ./md-prod --config /tmp/md-config.json -o /tmp/md-smoke-cli --resume "<same url>" 1
Selected 1 of 27 listed chapter(s): 1
- 1 - إلى روكينجيما: already archived, skipping (…cbz)
1 of 1 chapters were already archived and were skipped (--resume)
exit=0
```

Decimal chapters are selected by their real number (unit test drives a fake site
with chapter `24.3`; the live series lists `1..24.3`). Chinese numbering
(`第N話`) is parsed inside the `grabber` adapters (`baozimh.go`), not in `cmd/`;
the CLI receives a float and prints it verbatim, so there is nothing to fix here,
but it cannot be demonstrated from `cmd/` alone while baozimh is blocked.

## 4. Deliverable 3 — error semantics

Exit codes are unchanged: `0` OK, `3` partial, `1` failure, `130` interrupt.
What changed is that the messages are now distinct per failure class, and errors
no longer print while returning success.

| failure class | message (stderr) | exit | verified by |
| --- | --- | --- | --- |
| bad URL syntax | `Error: invalid URL "<arg>": expected a full http(s) series URL, e.g. https://example.com/manga/series` | 1 | binary (`not-a-url`) |
| site not recognised | `Error: site not recognised: no adapter matches "<url>"` + `Run \`manga-downloader sites\` …` | 1 | binary (`https://example.com/`) |
| network / access during identification | `Error: site could not be identified: network or access error` + `network error: …` (proxy refused, DNS, TLS, HTTP code) | 1 | binary (bad proxy; unknown host) |
| chapter range not found | `No chapters found for the specified ranges "…": the series lists N chapter(s), a..b` | 1 | binary (range 999) |
| empty range argument | `No chapters requested: the range argument is empty` | 1 | binary |
| image download failure | per-page `- error downloading page N: …` + chapter failure; partial → 3, none → 1 | 1/3 | unit matrix (`TestRunRootHTMLPageIsFailure`, `…FakeJPEGIsFailure`, `…PartialFailureExitsPartial`) |
| access denied / 404 / 429 / 5xx | `access denied (HTTP 403)`, `not found (HTTP 404)`, `rate limited (HTTP 429)`, `site server error (HTTP 5xx)` | 1 | unit (`cmd/errors_test.go`) |
| incomplete bundle | `Bundle is incomplete: X of Y requested chapters` + `…-partial - bundle.cbz`, exit 3 (`0` with `--allow-partial`) | 3/0 | unit (`TestRunRootBundlePartialIsNamedPartial`, `…AllowPartialExitsZero`) |
| corrupt CBZ on disk | `corrupt CBZ <path>: …` / `saved file missing: …` | 1 | unit (`verifySavedArchive` tests; `--resume` quarantine path) |
| bad config | `Error: config file "<p>" does not exist` / `is not valid JSON` / `config file: concurrency must be between 1 and 5, got 99` | 1 | binary |
| invalid `--format` / `--convert-images` | `invalid format "mobi", must be "cbz" or "raw"` / `invalid --convert-images value: …` | 1 | binary |
| Ctrl+C | `Canceled by user; nothing was downloaded` / `Interrupted: no incomplete archive was kept` | 130 | unit |

Additional fixes found by this audit:

- `version` printed `Error checking for updates: …` on **stdout** and exited 0.
  Now it prints `unknown (update check failed)` in the version line and a warning
  on stderr, exit 0.
- `profiles list` sliced `set.Digest[:12]` / `OverlayDigest[:12]` unguarded; a
  short/empty digest would panic. Now `shortDigest()`.
- Cobra printed the error **and** full usage **and** `Execute` printed the error
  again for config errors. `SilenceUsage`/`SilenceErrors` are on and `Execute`
  prints the single `Error: …` line, exit 1.

## 5. Deliverable 4 — config, environment and precedence

Precedence, strongest first, applied in `rootCmd.PreRunE` (only the root
download path; `sites`/`catalog`/`profiles`/`status` are unaffected):

1. explicit CLI flag (`flag.Changed`)
2. environment variable
3. config file
4. flag default

Config file: `--config <path>` > `MANGA_DOWNLOADER_CONFIG` > platform user
config dir (e.g. `~/.config/manga-downloader/config.json`). JSON, strict
(unknown keys rejected):

```json
{
  "output_dir": "/data/manga",
  "concurrency": 3,
  "concurrency_pages": 4,
  "retries": 1,
  "timeout": "45m",
  "proxy": "http://127.0.0.1:10808",
  "bac": { "enabled": true, "url": "http://127.0.0.1:8790",
           "token_file": "/path/to/daemon.json", "render": "https://taiyo.moe/" }
}
```

| setting | flag | env | file key | range/default |
| --- | --- | --- | --- | --- |
| output dir | `-o/--output-dir` | `MANGA_DOWNLOADER_OUTPUT_DIR` | `output_dir` | `./` |
| chapters concurrency | `-c/--concurrency` | `MANGA_DOWNLOADER_CONCURRENCY` | `concurrency` | 1..5 |
| pages concurrency | `-C/--concurrency-pages` | `MANGA_DOWNLOADER_CONCURRENCY_PAGES` | `concurrency_pages` | 1..10 |
| retries | `-r/--retry` | `MANGA_DOWNLOADER_RETRIES` | `retries` | 0..3 |
| overall timeout | `--timeout` | `MANGA_DOWNLOADER_TIMEOUT` | `timeout` | Go duration, ≥0 |
| proxy | `-x/--proxy` | `MANGA_DOWNLOADER_PROXY` | `proxy` | empty |
| BAC enabled | `--bac` | `MANGA_DOWNLOADER_BAC` | `bac.enabled` | false |
| BAC URL | `--bac-url` | `MANGA_DOWNLOADER_BAC_URL` | `bac.url` | `http://127.0.0.1:8790` |
| BAC token file | `--bac-token-file` | `MANGA_DOWNLOADER_BAC_TOKEN_FILE` | `bac.token_file` | — |
| BAC render prefixes | `--bac-render` | `MANGA_DOWNLOADER_BAC_RENDER` | `bac.render` | empty |

Security: there was no pre-existing config format, so nothing needed a migration.
The file is read-only for the CLI (no `config init`), must not contain
credentials: a proxy URL with `user:password` is rejected with a pointer to
`--proxy`/`MANGA_DOWNLOADER_PROXY`, and `bac.token_file` must be a path (a pasted
token longer than 40 characters without a path separator is rejected); the BAC
bearer token is only ever read from that file. Unknown fields, out-of-range
numbers, non-durations and trailing JSON are errors; an explicitly named missing
file is an error, while the implicit default path missing means "no config".

Binary verification of the precedence chain (same series, range `999`, so nothing
is downloaded). Config file sets a dead proxy; env and flag fix it:

```console
# file only (dead proxy in file): identification fails through 127.0.0.1:1
$ ./md-prod --config /tmp/md-bad.json "<url>" 999
Error: site could not be identified: network or access error
  network error: … proxyconnect tcp: dial tcp 127.0.0.1:1: connect: connection refused
exit=1

# env overrides the file's proxy → identification works, range still missing
$ MANGA_DOWNLOADER_PROXY=http://127.0.0.1:10808 ./md-prod --config /tmp/md-bad.json "<url>" 999
No chapters found for the specified ranges "999": the series lists 27 chapter(s), 1..24.3
exit=1

# flag overrides both env and file (bad env proxy + bad file proxy)
$ MANGA_DOWNLOADER_PROXY=http://127.0.0.1:1 MANGA_DOWNLOADER_TIMEOUT=5s \
  ./md-prod -x http://127.0.0.1:10808 --timeout 90s --config /tmp/md-bad.json "<url>" 999
No chapters found for the specified ranges "999": the series lists 27 chapter(s), 1..24.3
exit=1

# flag overrides the file's output_dir (real one-chapter download)
$ ./md-prod --config /tmp/md-config.json -o /tmp/md-smoke-cli "<url>" 1
Selected 1 of 27 listed chapter(s): 1
- saved file …cbz
exit=0        # file exists in /tmp/md-smoke-cli, not /tmp/md-smoke-out
```

(The 20 s timeout in one early run hit a transient slow response and exited 1
with the timeout message; the retry at 90 s succeeded. No code change was needed.)

## 6. Tests added (all offline, `httptest` origin)

| file | covers |
| --- | --- |
| `cmd/sites_test.go` | CSV parsing (missing/malformed/missing column), alias folding, evidence→state mapping, rating language enrichment, filters + validation, adapter label matching, search probing, print/JSON shape, path precedence |
| `cmd/config_test.go` | file < env < flag precedence, explicit-missing error, invalid JSON/unknown field/trailing data, range validation, duration parsing, proxy credentials refusal, token-pasted refusal, empty file defaults, path resolution |
| `cmd/errors_test.go` | `describeFetchError` (401/403/404/410/429/5xx, network, deadline, cancelled), `verifySavedArchive` (valid, missing, corrupt, empty), `shortDigest` |
| `cmd/selection_test.go` | `chapterSelectionString` compression, `rangeString`, selected-chapters print, unmatched-range message, `--yes` bundle name, decimal chapter selection, invalid URL vs unrecognised vs network identification, saved-file confirmation |
| `cmd/exitcode_test.go` (modified) | `runM1WithCapture` helper (extra flags + captured progress); `--yes` default false; existing exit-code matrix unchanged |

Exact results on the final tree:

```console
$ gofmt -l cmd
                                        # (no output)
$ CGO_ENABLED=0 go vet ./cmd/...
                                        # VET_OK
$ CGO_ENABLED=0 go test ./cmd/... -count=1
ok  github.com/elboletaire/manga-downloader/cmd  2.1s
                                        # 92 tests PASS
$ CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md-prod .
                                        # BUILD_OK
```

## 7. Remaining gaps

- Live bundle (`-b`) was not exercised against a real site (it needs ≥2 chapters;
  the contract is covered by the unit matrix). Bundle naming is unit-verified.
- No live 401/403 test: the blocked-site probe escalated to a visible browser and
  was killed; HTTP classification is unit-tested and the identification path
  prints the classification text.
- `sites` default evidence path is relative to the working directory. Running an
  installed binary outside the repo shows adapter/catalog data only (by design,
  with exit 0). Embedding the matrix, or resolving upward from the executable,
  would fix the display but is a `docs/`/embedding decision, not a `cmd/` bug.
- Chinese-numbered chapter selection is adapter-owned and baozimh is blocked, so
  the CLI-level guarantee is only "the float number is preserved and printed".
- `--status alias` matches nothing (aliases are folded into canonical rows); if
  operators need to find alias domains, add an `--aliases` column/flag later.
- `catalog install/rollback/history` were not re-exercised live (they mutate the
  local catalog store); their code is untouched.

## 8. Requests for other packages

1. `catalog` / `profile`: expose per-domain verification state and evidence date
   in the catalog (or a small `Sites()` view) so `sites` does not depend on a CSV
   under `docs/` at runtime; until then the CSV fallback stays.
2. `grabber`: consider a small exported helper that reports, for a URL, which
   adapter claimed it (or "none") without performing network tests. Today
   "site not recognised" vs "network error" is inferred from whether adapter
   probes returned errors; a registry `LookupByDomain` would make it exact
   without touching identification.
3. `packer`: `PackBundle` already takes the range string; document that callers
   must pass the selected range (cmd now does). No functional request.
4. `docs/site-integration`: either ship `site-test-matrix.csv` next to the binary
   or expose its path through `MANGA_DOWNLOADER_SITE_MATRIX` in install docs; the
   default relative path is the only reason an installed binary loses evidence.
