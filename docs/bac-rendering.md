# Rendering pages in a real browser (BAC)

Some sites refuse this tool's HTTP client because they fingerprint the TLS
handshake, and some render their chapter list only after JavaScript runs. For
those, the CLI can hand a page to the locally running
[BAC](../../browserAutomation) daemon, which owns a real Chrome, and read the
rendered DOM instead of the raw response.

This is opt-in and prefix-scoped. Nothing changes for a normal run.

## Usage

```bash
manga-downloader \
  --bac \
  --bac-token-file "$HOME/browserAutomation/data/daemon.json" \
  --bac-render "https://www.example.com/series/,https://www.example.com/read/" \
  -o ./downloads \
  "https://www.example.com/series/some-manga"
```

| flag | meaning |
| --- | --- |
| `--bac` | route the matching URLs through BAC instead of the HTTP client |
| `--bac-url` | daemon base URL (default `http://127.0.0.1:8790`) |
| `--bac-token-file` | `daemon.json`, which holds the bearer token (default: `$BAC_DAEMON_JSON`) |
| `--bac-render` | comma-separated URL prefixes that may be rendered |

`GET /api/health` is used as a reachability check, so a dead daemon fails the
run immediately with an explicit message instead of silently downloading
nothing.

## How the prefix list works

A URL is rendered when its lowercase form starts with one of the prefixes.
Everything else keeps using the plain HTTP client.

This matters more than it sounds. A prefix of `https://site.example/` also
matches the site's JSON API, and a JSON response rendered by Chrome comes back
wrapped in `<html><body><pre>…`, which no parser accepts. Point the prefix at
the page paths (`/series/`, `/read/`, `/manga/`) and leave `/api/` alone. This
was observed directly: rendering all of `danke.moe` broke its title fetch with
`invalid character '<' looking for beginning of value`; scoping the prefix to
`https://danke.moe/read/` produced a byte-identical archive to the plain run.

## Behaviour and limits

- **One page, serialised.** BAC owns a single browser and the client keeps one
  page, so renders happen one at a time. `-c`/`-C` still apply to the plain
  HTTP requests that follow (images are usually unaffected); for a page-bound
  site the run is effectively sequential while listing chapters.
- **Only the HTML goes through the browser.** Image downloads still use the
  HTTP client, so a site that also gates images stays blocked.
- **No challenge solving.** If a page lands on a Cloudflare interstitial, a
  gatekeeper form or a login wall, the rendered DOM is that interstitial and
  the adapter fails as usual. This tool does not attempt to pass access
  controls; a site behind one stays `BLOCKED`.
- **Egress policy still applies.** The renderer is a second network stack, so
  the URL is checked with the same rules as a direct dial: public targets only,
  unless the process has explicitly allowed private hosts (test fixtures). A
  page cannot be used to reach `localhost`, RFC1918 or link-local addresses
  through the browser.
- **Tokens stay out of logs.** The bearer token is read from the daemon file at
  startup; it is never written to output, fixtures or reports.

## Evidence

A rendered run of a site that already works must produce the same archive as a
plain run. That is the sanity check used for the integration:

| run | command | result |
| --- | --- | --- |
| plain | `-c 1 -C 4 "https://danke.moe/read/manga/confession-series/" 2` | CBZ 1,569,048 B, `sha256 d64f49f9…5c67` |
| rendered | same, plus `--bac --bac-render "https://danke.moe/read/"` | CBZ 1,569,048 B, `sha256 d64f49f9…5c67` |

`tools/verify-cbz -min-pages 1` reports `OK` for the rendered archive.

## When it does not help

Measured on 2026-12-01, one navigation per host:

- `mangahere.cc`: Chrome gets the real series page (no more parking
  interstitial), but the chapter list is not in the DOM — the page carries a
  single chapter link and the list endpoint is undisclosed. Its reader pages do
  render fully (`chapterid`, `imagecount`, `dm5_key` all present), so the block
  is the chapter list, not TLS.
- Sites behind a Cloudflare interstitial (`mangafire.to`, `atsu.moe`,
  `manhuaus.com`, `mycomic.com`, `dragontea.ink`, `toongod.org`, `comix.to`,
  `kenscans.com`) return the challenge page, not content.
- `mangakakalot.com` / `manganelo.com` answer 522 (origin down).
- `taiyo.moe` renders, but its reader redirects to `/auth/sign-in`: the gate is
  a session, not JavaScript.
