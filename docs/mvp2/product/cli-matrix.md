# CLI matrix

Status legend: **live** = exercised with `/tmp/md-prod` against a real site
(proxy `http://127.0.0.1:10808`, one chapter max); **unit** = covered by
`cmd/*_test.go` (offline); **not verified** = runs but was not exercised here.

## Root: download

| command / flag | purpose | status | example |
| --- | --- | --- | --- |
| `manga-downloader <url> <range>` | download selected chapters | live | `manga-downloader https://3asq.online/manga/…/ 1` |
| `manga-downloader <url> 1,3-5,7` | list/range selection | live/unit | `manga-downloader <url> 1,3-5,7` |
| `manga-downloader <url> 4-2` | reversed range (normalised) | unit | `manga-downloader <url> 4-2` |
| `manga-downloader <url> 24.3` | decimal chapter | unit (live series lists 24.3) | `manga-downloader <url> 24.3` |
| `manga-downloader <url>` | whole series, asks for confirmation | live (prompt/decline), unit (`--yes`) | `manga-downloader <url>` |
| `-y, --yes` | skip the whole-series prompt | unit | `manga-downloader -y <url>` |
| `-o, --output-dir` | output directory | live | `-o /data/manga` |
| `-x, --proxy` | proxy for HTTP + browser | live | `-x http://127.0.0.1:10808` |
| `--resume` | skip intact existing archives | live | `--resume` |
| `--timeout` | overall deadline | live (timeout path unit) | `--timeout 45m` |
| `-b, --bundle` | one CBZ for all selected chapters | unit | `-b <url> 1-3` |
| `--allow-partial` | exit 0 on partial bundle | unit | `--allow-partial -b <url> 1-3` |
| `-f, --format cbz\|raw` | archive or image folder | unit | `-f raw` |
| `-t, --filename-template` | filename template | unit | `-t "{{.Series}} {{.Number}}"` |
| `--convert-images` | convert avif/webp to jpeg | not verified (validation live) | `--convert-images avif` |
| `-c, --concurrency` | chapter concurrency (≤5) | unit (clamp in grabber) | `-c 3` |
| `-C, --concurrency-pages` | page concurrency (≤10) | unit (clamp in grabber) | `-C 4` |
| `-r, --retry` | page retries (≤3) | not verified live | `-r 2` |
| `-l, --language` | language filter | not verified live (message unit) | `-l es` |
| `-s, --scanlator` | scanlation group filter | not verified live (message unit) | `-s "Group"` |
| `--config` | JSON config file | live | `--config ~/.config/manga-downloader/config.json` |
| `--bac*` | render through local browser daemon | not verified | `--bac --bac-render https://taiyo.moe/` |
| `-v, --version` | version + update check | live | `manga-downloader --version` |
| `-h, --help` | usage | live | `manga-downloader --help` |

## Subcommands

| command | purpose | status | example |
| --- | --- | --- | --- |
| `sites` | site directory: domain, aliases, adapter, rating, language, search, download, verification, evidence | live | `sites` |
| `sites --json` | machine-readable directory | live | `sites --json` |
| `sites --status` | filter by verification state (repeatable) | live | `sites --status blocked` |
| `sites --adapter` | filter by adapter ID/name | live | `sites --adapter mangapark` |
| `sites --language` | filter by language | live | `sites --language ar` |
| `sites --content-rating` | filter by rating | live | `sites --content-rating ADULT` |
| `sites --evidence-csv` | alternative evidence matrix | unit | `sites --evidence-csv matrix.csv` |
| `status` | what this build can do (catalog/adapters/profiles/search) | live | `status` |
| `status --json` | same, JSON | live | `status --json` |
| `catalog stats` | catalog counts | live | `catalog stats` |
| `catalog search <q>` | metadata search | live | `catalog search 3asq --limit 3` |
| `catalog show <id\|domain\|url>` | site details | live | `catalog show 3asq.online` |
| `catalog validate` | validate embedded/current catalog | not verified | `catalog validate` |
| `catalog install --file` | install a catalog snapshot | not verified | `catalog install --file c.json.gz --sha256 …` |
| `catalog rollback` | roll back to previous snapshot | not verified | `catalog rollback` |
| `catalog history` | installed snapshots | not verified | `catalog history --json` |
| `profiles list` | declarative profiles | live | `profiles list` |
| `profiles show <id>` | one profile | not verified | `profiles show <id>` |
| `profiles validate` | validate profile bundle | live | `profiles validate` |
| `profiles activate` | verify a profile then enable it | unit | `profiles activate --id <id> --url <url> --authorization not-required --chapters 1` |
| `profiles verify` | verify an enabled profile | unit | `profiles verify --id <id>` |
| `profiles enable/disable` | toggle an overlay decision | unit | `profiles enable --id <id>` |
| `profiles store` | show the local store | unit | `profiles store` |
| `search <query>` | search native providers + enabled profiles | not verified live (unit: search_test) | `search "one piece" --limit 5` |
| `version` | version, license, update check | live | `version` |
| `completion bash\|zsh\|fish\|powershell` | shell completion | live (bash) | `completion bash` |
| `help [command]` | help | live | `help sites` |

## Exit codes

| code | meaning | example |
| --- | --- | --- |
| `0` | success (or `--allow-partial` with a partial bundle) | `md-prod <url> 1` |
| `1` | failure: bad URL/site/network/range/config/format/image/CBZ | `md-prod not-a-url` |
| `3` | some chapters failed (or bundle incomplete) | `md-prod <url> 1-3` with one failure |
| `130` | interrupted, or whole-series prompt declined | `md-prod <url>` in a non-TTY |

## Error message examples (all exit 1 unless noted)

```text
Error: invalid URL "not-a-url": expected a full http(s) series URL, e.g. https://example.com/manga/series
Error: site not recognised: no adapter matches "https://example.com/"
Run `manga-downloader sites` to see the recognised domains.
Error: site could not be identified: network or access error
  network error: … proxyconnect tcp: dial tcp 127.0.0.1:1: connect: connection refused
No chapters found for the specified ranges "999": the series lists 27 chapter(s), 1..24.3
No chapters requested: the range argument is empty
Error: invalid format "mobi", must be "cbz" or "raw"
Error: config file: concurrency must be between 1 and 5, got 99
Error: config file "/tmp/nope.json" does not exist
Error: config file "/tmp/bad3.json": the proxy URL contains credentials; storing them in plaintext is not allowed. Use --proxy or MANGA_DOWNLOADER_PROXY instead
```

The text above is the current contract: the download path prints
`Selected N of M listed chapter(s): …` on stdout before downloading and
`- saved file <name>` per written archive; progress bars are shown only when
stdout is a terminal.
