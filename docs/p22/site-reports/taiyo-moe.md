# taiyo.moe — P22 investigation report

Investigator: p22-site-05 · Date: 2026-12-02 (UTC+8) · Protocol: `P22-INVESTIGATION-PROTOCOL.md`
Box: 45 min, read-only, no account created, no login attempted, no captcha or
Cloudflare challenge touched. All numbers below are from this session's own
requests and are backed by `evidence.jsonl` and `fixtures/`.

## Verdict in one line

**The website is 100 % member-only (every HTML content route 307s to
`/auth/sign-in`), but the platform's REST API is public and unauthenticated and
returns the same chapter lists and the same absolute CDN image URLs.** The site
is therefore *not* readable as a website, but *is* fully downloadable as an API
client.

---

## 0. Stack and identifiers (needed to read the rest)

- Home page is **server-rendered**, not a client SPA: static HTML is 133,020 B
  and already contains the whole landing copy; a BAC render only adds ~15 KB of
  hydration (148,216 B). The *app* behind the landing is a React Router SPA
  (bundle `/assets/index-BqcBQQl8.js`, 443,407 B) with a server-side auth gate
  in front of it.
- Identifiers are **UUIDs only**. URLs are `/media/<media-uuid>` and
  `/chapters/<chapter-uuid>`; there is no slug anywhere, and the media JSON has
  no `slug` and no `title` field (titles live in `titles[]`).
- API host `api.taiyo.moe` is a separate REST service (every reply is wrapped in
  `{success, data, timestamp, requestId}`, the usual NestJS interceptor shape)
  publishing **OpenAPI 3.1, `info.version: 2.4.0`**, 2,778,013 B. Its
  description states:
  > "Everything the site does goes through these endpoints, so you can build
  > your own app on top of them. Taiyō is open source:
  > https://github.com/taiyomoe/taiyo."
  Every operation in the document ends with an explicit line
  `**Authentication:** none` / `optional` / `signed-in user`.

---

## A. Home / series discovery — reachable, but no discovery

| check | result |
| --- | --- |
| `GET https://taiyo.moe/` direct | `200`, 133,020 B |
| same via proxy `127.0.0.1:10808` | `200`, 133,020 B, identical |
| BAC render of `/` | 148,216 B, same landing |
| series links in static HTML | **0**; no `<a href>` points at `/media/`, `/chapters/`, `/manga/` or `/series/` |
| links present | `/auth/sign-in`, `/auth/sign-up`, `discord.gg/RYbnyeWcM2`, `/terms`, `/privacy`, `/dmca` |
| title | `Taiyō · Read in the light` |
| `robots.txt` | `200`, 67 B, `User-agent: *` + empty `Disallow:` (i.e. allow all) |
| `sitemap.xml`, `manifest.json` | `307` → sign-in |

The landing is a deliberate parody page ("Read in the light", six
self-deprecating reasons to leave, fake 1.1-star reviews). There is no catalogue
on it and none in the JS shell either: the in-app nav is *Home / Latest updates /
Recently added / Browse media / Browse groups / Random media*, and every one of
those routes is gated (see B).

**Discovery that does work** is the API, e.g. `GET /medias/showcase` (4,798 B),
`GET /medias/featured` (14,744 B), `GET /chapters/latest` (2,300 B), and
`GET /search?q=…`.

---

## B. Series page — BLOCKED by an account wall

Every content route on the web host answers the same way; the `Location` header
is quoted verbatim (one line each):

```
GET /media/a2c9c857-0291-4480-91aa-16e23ac3d4de
→ 307  location: /auth/sign-in?redirect=%2Fmedia%2Fa2c9c857-0291-4480-91aa-16e23ac3d4de
GET /chapters/75158ac6-e5a5-41d6-961c-5ec0f3370dae/
→ 307  location: /chapters/75158ac6-e5a5-41d6-961c-5ec0f3370dae      (slash normalisation)
GET /chapters/75158ac6-e5a5-41d6-961c-5ec0f3370dae
→ 307  location: /auth/sign-in?redirect=%2Fchapters%2F75158ac6-e5a5-41d6-961c-5ec0f3370dae
```

The same 307 set was observed for `/browse`, `/browse?page=2`, `/latest`,
`/recently-added`, `/rankings`, `/titles`, `/chapters`, `/api`, `/api/health`.
It is not a WAF/Cloudflare artefact — the proxy gets the identical redirect —
and it is not only a server gate: the SPA repeats the check client-side in the
root route's `beforeLoad`:

```js
if (o === null && !n.some(e => Mf.includes(e.routeId)))
  throw u({ to: '/auth/sign-in', search: { redirect: t.href } })
```

Rendering does not help. `fixtures/series.bac.html` (79,799 B) is what the
browser actually ends up on — `<title>Taiyō — Sign in</title>`, a sign-in form
with Google / Discord / email options and the line "Pick up right where you left
off". Consequently:

- title element of a series page: **unobtainable**
- cover: **unobtainable** (it is in the API: `covers[].url`)
- chapter-list container and row markup: **unobtainable**; there is no
  chapter-list DOM to quote, with or without JS. No AJAX/XHR for the list was
  observed because the page never loads its component.
- pagination / "load more": **unobtainable**

Per protocol this is recorded as **BLOCKED (member-only)**, proven by the 307 +
`Location` + the rendered sign-in document, and no attempt was made to log in.

What the gated page *would* load is inferable from the public API (and is
confirmed by it): the chapter list comes from `GET /medias/{id}/chapters`, and
the reader from `GET /chapters/{id}`.

---

## C. Reader page and images — gate, then public CDN

The reader route `/chapters/<uuid>` is behind the same wall
(`fixtures/reader.bac.html`, 79,805 B, sign-in page). No image container, no
lazy-load attribute, no next-chapter link can be quoted from the DOM, because
none is served.

The page images themselves are **not** behind auth. They are absolute URLs in
the chapter JSON, on their own host:

```json
GET https://api.taiyo.moe/chapters/75158ac6-e5a5-41d6-961c-5ec0f3370dae   (auth: optional)
{"success":true,"data":{
  "id":"75158ac6-…","mediaId":"a2c9c857-…","number":250,"language":"pt_br",
  "status":"PUBLISHED","flag":"OK",
  "pages":[{"id":"dd546195-…","url":"https://cdn.taiyo.moe/medias/a2c9c857-…/chapters/75158ac6-…/dd546195-….jpg"}, … 77 items ]}}
```

- URL shape (all 77 matched one regex):
  `^https://cdn\.taiyo\.moe/medias/([0-9a-f-]+)/chapters/([0-9a-f-]+)/([0-9a-f-]+)\.(\w+)$`
- format: per-page JPEGs, not a long strip; ordered `pages[]` (1 → 77), no
  pagination, no signing.
- CDN host: **`cdn.taiyo.moe`** (Cloudflare; edge 172.67.179.129 /
  104.21.51.112). One page fetched anonymously: `200`, 420,487 B,
  `image/jpeg`, magic `ffd8ffdb`, sha256 `d5092cc6…`; headers
  `cache-control: max-age=31536000`, `etag: "509029d4…"`, `cf-cache-status: HIT`.
- No cookie, no token, no `Referer`, no `Origin` needed; appending `?x=1`
  returns the same bytes — the URLs are not signed.
- Spot checks across languages and positions all returned real pages:
  ch.1 pt_br (16/16 pages, 72,583 B img), ch.113 pt_br (22/22, 93,046 B),
  ch.1 fr (42/42, 49,597 B), ch.250 pt_br (77/77, 420,487 B); every
  `pageCount` in the chapter list equalled `len(pages)`, every `flag` was `OK`,
  every `status` `PUBLISHED`. There is no locked/paid chapter in this sample and
  no entitlement field anywhere in the schema.

---

## D. Transport matrix

Direct means `curl` with `http_proxy/https_proxy` unset **and** `--noproxy '*'`.
This matters: the WSL shell exports `http_proxy=http://127.0.0.1:10808`
globally, so an unqualified `curl` is a *proxy* request. The first "direct" home
fetch in this session was in fact proxied and was redone.

| layer | direct | proxy `127.0.0.1:10808` | BAC render |
| --- | --- | --- | --- |
| web home `taiyo.moe/` | 200, 133,020 B | 200, 133,020 B (identical) | 200, 148,216 B (same page + hydration) |
| web series `/media/<uuid>` | **307 → sign-in** | **307 → sign-in** | lands on sign-in page (79,799 B) |
| web reader `/chapters/<uuid>` | **307 → sign-in** | **307 → sign-in** | lands on sign-in page (79,805 B) |
| API `api.taiyo.moe` | 200 (all public ops) | 200, same bytes | n/a (JSON, no need to render) |
| CDN `cdn.taiyo.moe` image | 200, 420,487 B | 200, byte-identical | n/a |

Transport is not the blocker anywhere: the site answers identically on both
paths. The only transport-level difference found is a WAF quirk — `api.taiyo.moe`
answers **403, 17 B, `error code: 1010`** when the `User-Agent` is
`Python-urllib/3.12`, while curl, an empty UA, a `Mozilla/5.0…` UA and a custom
`manga-downloader/0.1` UA all get 200. (Python's default UA is blocked; any
other UA is fine.)

BAC exit codes: all renders returned 0 (documents saved). No BAC failures.

---

## E. Template comparison — what is shared, what is unique

Compared against the four sibling reports I could read (`woopread-com`,
`procomic-net`, `s2read-com`, `utoon-us`):

**Shared with the family:**
- Cloudflare in front (`taiyo`, `procomic`, `s2read`), but *reachability differs*:
  woopread/procomic/utoon work direct, s2read needs the proxy, taiyo works
  direct but is gated by account.
- Separate image CDN on its own hostname, plain per-page JPEG/AVIF/WebP, no
  `Referer` requirement on taiyo and utoon (procomic's `cdn2` conversely 403s).
- Page images are never plain `<img src>` in static HTML: siblings expose them
  in an RSC payload (`woopread`, `procomic`) or in `data-src` lazy attributes
  (`s2read`, `utoon`); taiyo goes furthest — the reader HTML does not exist for
  anonymous users at all, the page list is only in JSON.
- Same overall download shape: series → chapters → page URLs → CDN bytes.

**Genuinely unique to taiyo:**
1. **Whole-site account wall** — the only one of the four siblings I read where
   every HTML content route 307s to `/auth/sign-in`, server-side *and* in the
   client router. All four siblings read free without an account.
2. **A documented public OpenAPI 3.1 REST API** (2.4.0) that exposes exactly the
   gated content, including the full 705-row chapter list in one response. Not
   "an internal endpoint found by devtools" — a published contract with
   per-operation auth annotations.
3. **UUID-only identifiers** — no slugs, so series identity must come from
   `search` → `titles[].id`, not from the URL or page title. Siblings use
   `/series/<slug>`, `/manga/<slug>/`, `/ar/a-<slug>-<id>`.
4. **Multiple language rows per chapter number**: media `a2c9c857` has 705
   chapter rows over 250 distinct numbers — `pt_br` 523 rows / 267 distinct
   numbers, `fr` 176 / 174, `pt_pt` 6 / 6 (numbers 2–7, no chapter 1). Chapter 1
   exists as separate pt_br and fr UUIDs. Note the *within-language* duplicates:
   pt_br has 523 rows for 267 numbers (re-uploads/specials), and the showcase
   badge `chapterCount: 267` matches exactly the distinct pt_br count. A
   downloader must select a language **and** deduplicate by number, or it will
   fetch the same chapter several times. No sibling has this.
5. **Parody/anti-marketing landing** and an open-source claim — irrelevant to
   scraping but explains the API's quality.

---

## Extra: the working API recipe (what a profile/adapter should do)

All of the following are anonymous (`Authentication: none/optional`):

1. **Search** — `GET https://api.taiyo.moe/search?q=<title>&limit=20`
   → `data.titles[]`, each `{id, title, matchedTitle, coverUrl, status, type}`.
   Use `id` (UUID) as the media id.
2. **Media** — `GET /medias/{id}` → `titles[]` (pick `isMainTitle`, language
   `en|fr|pt_br|pt_pt`), `covers[]` (`isMainCover`), `synopsis`, `tags`.
3. **Chapters** — `GET /medias/{id}/chapters?page=N&perPage=100&language=pt_br&sort=number&order=asc`
   → `data[]` rows `{id, number, volume, title, language, isExternal, pageCount, groups[]}`,
   `meta: {page, perPage, total}`. `perPage` max 100 (larger → `422 too_big`).
   **Filter by `language`** or you get all 705 rows — 523 of them pt_br for only
   267 distinct pt_br numbers, so deduplicate by number too.
4. **Pages** — `GET /chapters/{id}` → `data.pages[].url` (absolute, ordered).
   `GET /chapters/{id}/reader` returns all chapter rows + history in one shot,
   useful to avoid paginating step 3.
5. **Images** — GET the `cdn.taiyo.moe` URL as-is, any UA except
   `Python-urllib/*`, no Referer.
6. **Not usable**: `GET /medias` and `GET /rankings/medias` (401, role-gated);
   `GET /chapters/{id}/pages` does not exist (404); `/api/*` on the web host is
   redirected.

Envelope on every REST reply: `{success, data, timestamp, requestId}`; errors
`{success:false, code:"UNAUTHORIZED"|"NOT_FOUND"|…, message, timestamp,
requestId}`.

---

## Impact on the shipped adapter — it is dead as written

`grabber/taiyo.go` (added 2026-07-23, commit `5409369`) targets a previous
incarnation of the site and now fails at both network steps:

- line 197: `url.JoinPath(baseUrl, "api", "trpc", "chapters.getByMediaId")` —
  that URL now answers `307 → /auth/sign-in`, and the tRPC shape
  (`feed[0].result.data.json.chapters`) no longer exists anywhere; the API host
  returns `404 NOT_FOUND` for `/trpc/...` and `/api/trpc/...`.
- line 128: `url.JoinPath(t.BaseUrl(), "chapter", tchap.ID, "1")` — now
  `307 → /auth/sign-in`; the live reader path is `/chapters/<uuid>` and is gated
  anyway. `taiyoChapterPages` (RSC `\"mediaChapter\"` regex, lines 213–217) can
  never match again.
- `FetchTitle` reads `<title>` from `/media/<uuid>`, which is now the sign-in
  page.
- Still correct: `mediaID()` UUID extraction from `/media/<uuid>`, and the CDN
  URL construction in `FetchChapter` (`cdn.taiyo.moe/medias/{mediaId}/chapters/{chapterId}/{pageId}.{ext}`)
  — though the IDs/extensions should come from `pages[].url` instead of being
  rebuilt.

A working replacement is ~150 lines of Go: search → media → chapters
(paginated, language-filtered) → `/chapters/{id}` → `pages[].url`.

## Declarative profile — cannot express this site

The profile schema v1 (`docs/profile-schema.md`) is deliberately narrow:
`family` ∈ {`madara`, `mangareader`, `mangathemesia`, `foolslide`}, CSS-only
selectors, no scripts, no arbitrary expressions, no dynamic targets, and the
foolslide family is the only one that reads JSON (`var pages = […]`). taiyo
matches none of the four families and violates three engine assumptions at once:

- data source is a **REST JSON API**, not HTML; chapter list and page list are
  JSON arrays reached through UUID path segments;
- the series page that a profile would scrape **does not exist for anonymous
  users** (307), so `Test()`/`FetchTitle`/`FetchChapters` have no HTML to work
  on;
- chapter identity needs a **language filter** and the row count (705) is 2.8×
  the number count (250) — a family engine that just walks chapter links would
  duplicate numbers.

What a profile *could* carry is only metadata (domains, base_url, language,
nsfw, limits) plus a hypothetical new family name. Expressing the API needs a new
family interpreter in Go — i.e. a code change, not a profile — with fields like
`search_path`, `media_id_regex`, `chapters_json_pointer`, `chapters_pagination`,
`language_param`, `pages_json_pointer`. That is a reasonable generic "rest-json"
family, but it is out of scope for schema v1 as documented.

## LIVE verdict

- As a **website**: not LIVE-capable — member-only, and the protocol forbids
  logging in or bypassing the wall.
- As an **API/CDN client**: LIVE-capable today, anonymously: search → media →
  chapters → pages → JPEG, with no cookie, token, `Referer` or JS, and the
  existing adapter's `Test()`/URL assumptions (`taiyo.moe`, `/media/<uuid>`)
  still hold.
- Anything forcing bespoke Go: yes — a new REST family/adapter. No declarative
  profile can cover it.

## Fixtures and evidence

`fixtures/` (all verbatim; MANIFEST has URL, mode, status, bytes, sha256):
`home.direct.html`, `home.bac.html`, `series.bac.html` (sign-in page),
`reader.bac.html` (sign-in page), `api-media-a2c9c857.json`,
`api-chapters-a2c9c857-p1.json`, `api-chapter-75158ac6.json`,
`api-reader-75158ac6.json`, `page-001.jpg`.
`evidence.jsonl` — 28 JSONL probe records (validated with `json.loads`).

Probe scripts kept in `_probe/`: `scan_bundle.py`, `openapi_auth.py`,
`openapi_desc.py`, `params.py`, `probe_chapter.py`, `analyze.py`,
`auth_redirect.py`, `collect_fixtures.sh`, `legacy_endpoints.sh`,
`ua_matrix.sh`, `reader_flags.py`, `spot_check.py`, `shape.py`.

## Command errors during this investigation (per standing directive)

1. **PowerShell heredoc quoting** broke twice early on (`ParserError`, a stray
   `head`): fixed by writing `.py`/`.sh` files and invoking them — no inline
   heredocs afterwards; every later multi-line step is a file.
2. **`curl --noproxy *` unquoted** in a `wsl -e bash -lc "…"` string: bash
   glob-expanded `*` against `/tmp`, producing hundreds of `Could not resolve
   host:` lines and a runaway command; killed the background job, rewrote the
   probe as `legacy_endpoints.sh` with `--noproxy '*'` quoted, re-ran cleanly.
3. **`python3` heredoc through `wsl -e bash -lc '…'`** (`syntax error near
   unexpected token 'newline'`): fixed by editing the script file directly with
   the edit tool instead of piping a heredoc through the WSL layer.
4. **`api-reader` JSON key error** (`KeyError: 'chapters'`) and **`/search`
   shape error** (`KeyError: 0`): both were my wrong assumptions about the
   envelope, not site faults — the live payload is `{success, data:{chapters…}}`
   and `data` for search is an object `{titles, groups, users}`; scripts fixed
   and re-run, outputs recorded above.
5. **`HTTP Error 403` in the Python spot-check**: caused by `Python-urllib`
   UA being WAF-banned (Cloudflare 1010); fixed by sending a custom UA, then
   confirmed as UA-only with `ua_matrix.sh`. This is now recorded as a real
   site behaviour, and it is the reason the adapter must not use Python's
   default UA.
6. Two transient `curl` exits 28 (timeouts) on `/chapters/{id}/pages` and on
   `perPage=200`; clean retries returned the definitive `404` and `422`. Treated
   as environmental, not site behaviour.
