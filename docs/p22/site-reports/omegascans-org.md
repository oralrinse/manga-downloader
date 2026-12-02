# omegascans.org — P22 site investigation

Investigator: p22-site-01 · Date 2026-12-02 · Read-only, 45-min time-box.
Fixtures: `fixtures/` (+ `fixtures/MANIFEST.md` with sha256). Probes: `evidence.jsonl`.
Rendering was done only through the shared helper `p22-render.py` (never BAC directly).

> **Headline:** Next.js **App Router** (`self.__next_f` flight chunks, **no `__NEXT_DATA__`**).
> The series page is 100 % server-rendered *except the chapter list*, which is fetched
> client-side from an **open, unauthenticated JSON API** (`api.omegascans.org`). The reader
> page ships its **entire page-image array inside the flight payload** (`chapter_data.images`)
> while the static DOM contains **zero page `<img>`**. HTML and API are reachable
> **directly**; image bytes on `media.omegascans.org` are **only** reachable through the
> proxy (`127.0.0.1:10808`). Newest chapter is time-gated (paywall), everything else is free.

Site shape: `https://omegascans.org/series/<slug>` → `https://omegascans.org/series/<slug>/chapter-<n>`
(chapter number only, no slug suffix — unlike woopread/procomic). Media origin:
`https://media.omegascans.org/file/zFSsXt/…` (bucket `zFSsXt`, Cloudflare fronted).

---

## A. Home / series discovery

| probe | mode | status | bytes | note |
|---|---|---|---|---|
| `https://omegascans.org/` | direct | 200 | 194,668 | title `Omega Scans - High Quality Comics and Novels` |
| `https://omegascans.org/` | proxy | 200 | 195,035 | same DOM, +367 B nonce/timestamp |
| `https://omegascans.org/series/` | direct | 308 | 0 | `location: /series` |
| `https://omegascans.org/series` | direct | 404 | 6,125 | **no series index exists** (redirect dead-ends) |
| `https://omegascans.org/comics` | direct | 200 | 66,981 | browse hub, but grid is client-side |
| `https://omegascans.org/comics?page=2` | direct | 200 | 67,380 | same, 0 series links |
| `https://api.omegascans.org/series/all` | proxy | 200 | 75,050 | whole catalog: **357 series** |
| `https://omegascans.org/robots.txt` | direct | 200 | 1,248 | **0 non-comment lines — no rules at all** |
| `https://omegascans.org/sitemap.xml` | direct | 200 | 397 | only `/`, `/comics`, `/novels` — no series sitemap |

The static home document already contains the full discovery surface — **no render needed**:

```
94 unique /series/... hrefs = 32 series pages + 62 chapter links
```

- Series link: `<a href="/series/a-magical-girl-never-loses">`
- Chapter link: `<a href="/series/a-magical-girl-never-loses/chapter-14">`
- Nav hubs: `/comics`, `/novels`, `/recommendations` (novels are text; not a manga target).
- `/comics` renders **no** series links server-side (`/series/` count 0, `series_slug` count 0 in
  flight payload), so it is useless without JS. For full-catalog enumeration use the API:
  `GET https://api.omegascans.org/series/all` → 357 objects
  `{id, title, series_slug, thumbnail, latest_chapter, meta}`. `page`/`perPage` are **ignored**
  (`?page=2`, `?perPage=1000` return the identical 357-row body), so it is one request, not a
  paginated crawl. `robots.txt` places no restriction; `sitemap.xml` does not list series.

Discovery verdict: **direct HTTP is enough**; render only if you insist on scraping `/comics`.

---

## B. Series page — the chapter list is an API call, not markup

### B.1 Static HTML is complete except the chapter list

`https://omegascans.org/series/get-out` → **200, 128,710 bytes** (identical via proxy),
`<title>Get Out! - Omega Scans</title>`.

```
0 chapter hrefs · 0 self.__next_f chapter records · 0 "__NEXT_DATA__" · 0 "/api/" strings
```

The list shell exists, empty:

```html
<div id="radix-:Rlt7rrpgqjta:-content-chapters_list" role="tabpanel">
  <div class="space-y-4"></div>
</div>
```

Series metadata is in the flight payload as chunk `30`:

```json
30:{"id":789,"series_slug":"get-out","thumbnail":"https://media.omegascans.org/file/zFSsXt/f8tdao3fyccgz97hs8cxqsgo.webp","title":"Get Out!","…":"…"}
```

…and the tab component is seeded with `{"series_id":789,"series_type":"Comic","seasons":[]}`.
`"series_id":789` occurs 4× in the document — that is the join key.

### B.2 The real endpoint (found in chunk `page-97d6148ff88be879.js`)

SWR call in the bundle:

```js
useSWR("/chapter/query?" + new URLSearchParams({page:"1", perPage:"10000", series_id: t.toString()}), n._i)
```

API base: `https://api.omegascans.org`.

```
GET https://api.omegascans.org/chapter/query?page=1&perPage=10000&series_id=789
→ 200, 9,099 B, application/json, unauthenticated, 0.82 s direct / 2.24 s via proxy
```

```json
{"meta":{"total":21,"per_page":10000,"current_page":1,"last_page":1},
 "data":[{"id":15280,"chapter_slug":"chapter-21","chapter_name":"Chapter 21",
          "chapter_title":null,"price":12,"free_at":"2026-12-05T04:01:44.322+00:00",
          "chapter_thumbnail":"https://media.omegascans.org/file/zFSsXt/lojlmcs4rg2s5ewsmnk2t9po.jpg",
          "series":{"series_slug":"get-out","id":789}}, …20 more…]}
```

- Order: **newest → oldest** (chapter-21 first, chapter-1 last).
- `price`/`free_at` are the paywall signal: ch21 `price:12, free_at 2026-12-05` (future), ch20…ch1 `price:0`.
- A cheaper sibling exists: `GET https://api.omegascans.org/chapter/all/789` → 200, 5,350 B,
  21 rows `{id, chapter_slug, chapter_name, index, chapter_thumbnail, chapters_to_be_freed}` —
  **no `price`/`free_at`**, so paywall detection still needs `/chapter/query`.

### B.3 Rendering the series page does produce the list — but it is expensive

| render | wait/settle | bytes | chapter anchors |
|---|---|---|---|
| `p22-render.py` default-ish | wait 20 s / settle 12 s | 164,389 | **0** |
| `p22-render.py` patient | wait 30 s / settle 30 s | 193,589 | **20** |

So the list is late-bound behind a client fetch; **around 20–30 s** is required, and even then
you get 20 anchors while the series has 21 chapters — the newest (paid) chapter renders as a
**button**, not a link:

```html
<button … aria-haspopup="dialog" aria-expanded="false" aria-controls="radix-:r5:"
        data-state="closed">…Chapter 21…</button>
```

Rendered row markup (chapter-20), newest-first, inside
`<div class="max-h-[720px] overflow-y-auto pr-1"><ul class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">`:

```html
<li class="h-full list-none"><a class="text-foreground visited:text-[rgb(79,0,225)] block w-full h-full"
   href="/series/get-out/chapter-20"><div class="flex min-h-[96px] sm:min-h-[120px] …">
   <div class="h-[60px] w-[100px] sm:h-[86px] sm:w-[143px] …"><img loading="lazy" alt=""
        src="https://media.omegascans.org/file/zFSsXt/bpf4fp3qlmo8k44c02760pzu.jpg" class="h-full w-full object-cover"></div>
   <div …><span class="m-0 text-sm sm:text-base font-semibold line-clamp-1">Chapter 20</span>
   <div class="flex flex-wrap gap-2 items-center"></div>
   <span class="text-muted-foreground text-[10px] sm:text-[12px] block">11/28/2026</span></div></div></a></li>
```

No "Load More", no pagination — `perPage=10000` in the SWR call is the design.

**Count trap:** a rendered series page has `chapters_count` rows but only `chapters_count − (paid rows)`
anchors, and the paid row is invisible to any `a[href]` selector. Use the API for correctness.

---

## C. Reader page — page list lives in the flight payload

`https://omegascans.org/series/get-out/chapter-1` → **200, 94,192 bytes**,
`<title>Get Out! - Chapter 1 - Omega Scans</title>` (same bytes via proxy).

Static DOM: **0 page `<img>`**. The payload carries all 14 page URLs. Flight graph for the reader:

```
2b:[ "<url1>", … "<url14>" ]                      ← page list
2f:{"images":"$2b"}                               ← chapter_data object (ref form)
2e:{"id":14117,"series_id":789,"index":"1.0","chapter_name":"Chapter 1",
    "chapter_data":"$2f","price":0,"chapter_unique_id":"1786465945658-an6ldr",
    "storage":"s3","public":true,"free_at":"2026-08-16…", …}
2d:{"chapter":"$2e","previous_chapter":null,"next_chapter":"$35","media_token":null}
```

- `media_token:null` → images need **no signature and no Referer** (verified: with and without
  `Referer`, the proxy returns the identical 3,362,520-byte JPEG).
- `chapter_data` is a `"$2f"` **ref**, so a parser must either resolve the ref chain
  (`2e → 2f → 2b`) or take the expanded copy (the document also contains the inline
  `\"chapter_data\":{\"images\":[…]}` block) — a plain `json.loads` of the whole document
  does not work because the payload is JS string fragments.

### C.1 Exact image URL pattern (get-out ch1, 14 pages)

```
https://media.omegascans.org/file/zFSsXt/uploads/series/get-out/1786465945658-an6ldr/NN-<12char>.jpg
                                                          ^slug        ^chapter_unique_id
01-x0liujp8qiv89teibjdxjskl.jpg
02-lo1u0w55xc84mfc5eco0zna6.jpg
…
14-egzpitore4j1omisngcva1st.jpg
```

- Host `media.omegascans.org`, bucket segment `zFSsXt` (constant per site, not per chapter).
- Directory = `<13-digit epoch ms>-<6 lowercase alnum>` = `chapter_unique_id` from the payload;
  it is **chapter-specific and NOT derivable** from series slug + chapter number.
- `NN` = page index, **2-digit zero-padded**, followed by `-<12 alnum>` + `.jpg`.
  Covers 01–14; no chapter with ≥100 pages was found in a 4-series sample (all 9–14 pages),
  so 3-digit padding (`100-…`) is **unproven** — do not synthesise names, use the array.
- Filename prefix is not universally numeric: `banging-my-friends-mom` ch8 uses
  `BFM8-01-jlq0syv3eg8jnn567g7i3ybz.jpg … BFM8-13-…jpg` (chapter code prefix, still 2-digit page pad).
- A **promo image** can sit in the DOM/flight outside the array:
  `https://media.omegascans.org/file/zFSsXt/jitf4rji67mcigc59r6eobgf.jpg` (no `/uploads/` path)
  appeared between pages 3 and 4 of that chapter but is **not** in `chapter_data.images`.
  Filter on `/uploads/series/<slug>/` (or parse the array) — never "all media URLs".

Second sample, `https://omegascans.org/series/wireless-onahole/chapter-131` → 200, 95,098 B,
9 pages, dir `1795774667951-1uni8k`, names `01-…` … `09-…` — same shape.

### C.2 Rendered reader DOM (if you render)

`p22-render.py` → 179,981 B, 14 `<img>`:

```html
<div class="relative flex w-full justify-center select-none">
  <img class="block object-contain h-auto w-full max-w-full lg:w-auto lg:max-w-full"
       src="https://media.omegascans.org/…/01-x0liujp8qiv89teibjdxjskl.jpg"
       loading="eager" data-fallback-index="0">
</div>
```

inside `<div class="w-full lg:container"><div class="flex w-full flex-col items-center justify-center overflow-hidden lg:px-0">`.
`src` is plain (no `data-src`/lazy attribute switch), first image `loading="eager"`, rest `lazy`.
Reader nav: `a[href="/series/get-out/chapter-2"]` appears twice (top and bottom); no prev link on ch1.

### C.3 Paywall

`https://omegascans.org/series/get-out/chapter-21` → 200, **62,598 B**, and the payload says:

```json
"paywall":true, "price":12, "free_at":"2026-12-05T04:01:44.322+00:00", "chapter_data":{"images":[]}
```

i.e. 0 pages, `chapter_data.images` empty. Only the newest chapter of `get-out` is gated, and it
becomes free on a timer (`free_at` in the future) — the same record in `/chapter/query` shows
`price:12`. Treat as **BLOCKED-per-chapter**, not site-blocked: 20/21 chapters are freely readable
and anonymous. No login wall was encountered anywhere.

---

## D. Transport matrix

| target | direct HTTP | proxy `127.0.0.1:10808` | BAC render |
|---|---|---|---|
| home HTML | ✅ 200 / 194,668 B | ✅ 200 / 195,035 B (nonce differs) | n/a (not needed) |
| series HTML | ✅ 200 / 128,710 B | ✅ 200 / 128,710 B | ✅ list only after ~20–30 s settle |
| reader HTML | ✅ 200 / 94,192 B | ✅ 200 / 94,192 B | ✅ 200 / 179,981 B |
| `api.omegascans.org` JSON | ✅ 200 / 9,099 B / 0.82 s | ✅ 200 / 9,099 B / 2.24 s | n/a |
| `media.omegascans.org` image | ❌ **blocked** | ✅ 200 / 3,362,520 B / 4.30 s / 781 KB/s | n/a |

Direct image failure detail (both attempts):

```
attempt 1: 200, stalled at 58,945 / 3,362,520 bytes
           curl: (28) Operation timed out after 30007 milliseconds
attempt 2: curl: (35) Recv failure: Connection was reset
thumbnail .jpg direct: curl: (35) Recv failure: Connection was reset
```

So the Cloudflare edge serves text/JSON to this machine's direct path but resets/stalls on image
bytes; the proxy path is fine and needs no `Referer`/cookie. BAC is **not required** for any data
on this site — it is only a fallback if `api.omegascans.org` is ever blocked.

Environment trap (cost me the first probes): this machine exports
`HTTP_PROXY=HTTPS_PROXY=http://127.0.0.1:10808`, so a bare `curl` is **not** direct. All "direct"
figures above used `curl --noproxy '*'` / `urllib.ProxyHandler({})`.

---

## E. Comparison with existing grabbers — and LIVE verdict

### E.1 Same family as procomic / woopread, but easier

| trait | omegascans.org | procomic.net (sibling report) | woopread.com (sibling evidence) |
|---|---|---|---|
| framework | Next.js App Router, `self.__next_f` | same | same |
| chapter list in static HTML | **no** | no | **yes** (90 anchors) |
| how the list is obtained | **open JSON API** `/chapter/query` | second host `procomic.pro` HTML | full array in flight payload |
| reader page list | flight `chapter_data.images` | flight data | n/a (novel text) |
| `/series/` trailing-slash trap | 308 → `/series` → **404** | 301 → `/{locale}` | 308 → `/series` → **301 `/browse`** |
| catalog dump | `api/series/all` (357) | none found | `/browse?page=N` |
| images | `media.omegascans.org`, **proxy-only** | `app.procomic.pro` (anon) | n/a |
| robots.txt | no directives at all | — | `Disallow: /` |

So this is a *third* variant of the same Next.js-App-Router family: unlike procomic it needs no
second host, unlike woopread the list is not in the HTML — but it has the cleanest API of the three.

### E.2 Declarative selectors I would use (only valid *after* rendering / in a browser profile)

```yaml
# discovery (works in plain static HTTP)
series_links: a[href^="/series/"][href*="/chapter-"]        # chapter links
series_page:  a[href^="/series/"]                          # series links (32 on home)

# series page — REQUIRES BAC with >=20-30 s settle, and misses paid rows
chapter_list:  div[id$="-content-chapters_list"] ul.grid a[href*="/chapter-"]
chapter_title: div[id$="-content-chapters_list"] ul.grid a span.line-clamp-1
chapter_date:  div[id$="-content-chapters_list"] ul.grid a span.text-muted-foreground
chapter_thumb: div[id$="-content-chapters_list"] ul.grid a img[loading="lazy"]

# reader page — REQUIRES BAC (static DOM has no page images)
page_imgs: div.relative.flex.w-full.justify-center.select-none > img
img_attr:  src            # plain attribute, no data-src
```

The radix id is dynamic (`radix-:Rlt7rrpgqjta:-content-chapters_list` — per-request), which is why
`div[id$="-content-chapters_list"]` is the stable form. Still: **a pure declarative profile is the
wrong tool here** — plain `SiteSelector` HTTP yields 0 chapters, and the browser path needs a
30-second settle plus loses the paid row. The API is strictly better.

### E.3 LIVE-capable end-to-end?

**Yes** — with one routing requirement:

1. `GET /series/<slug>` (direct or proxy) → regex `"series_id":(\d+)` (or parse flight chunk `30`).
2. `GET https://api.omegascans.org/chapter/query?page=1&perPage=10000&series_id=<id>` → full,
   newest-first chapter list with `price`/`free_at`; skip `price>0 && free_at in the future`.
3. `GET /series/<slug>/<chapter_slug>` (direct) → page list from the flight payload.
4. `GET <image url>` **through the proxy** (no Referer needed) → JPEG pages.
5. Pack CBZ in payload order.

No login, no Cloudflare challenge, no PoW, no signed `media_token`. 20/21 chapters of the sample
series are free and anonymous; the newest one becomes free on a published timer, so a scheduled
re-check reclaims it later.

### E.4 What needs bespoke Go code

`grabber/plainhtml.go` `SiteSelector` cannot express this (chapter list absent from HTTP, image
list absent from DOM). A `grabber/omegascans.go` needs four non-declarative pieces:

```go
// 1. series_id from the series page (flight payload, 4 occurrences)
reSeriesID = regexp.MustCompile(`"series_id":(\d+)`)            // -> 789
// 2. chapters via open API (no auth); honour price/free_at for paywall
GET https://api.omegascans.org/chapter/query?page=1&perPage=10000&series_id=789
// 3. page list: flight ref chain 2e.chapter_data="$2f" -> 2f.images="$2b" -> 2b:[urls]
//    pragmatic equivalent: collect media URLs containing "/uploads/series/<slug>/" in doc order,
//    dedupe; this excludes promo images that are not pages.
// 4. transport split: HTML+API direct, media.omegascans.org via the configured proxy
//    (proxy env is already set globally on this box; a per-host proxy selector is cleaner)
```

Also worth encoding: `price>0 && free_at>now` → per-chapter `BLOCKED` (not a site-level failure),
and `chapters_to_be_freed` from `/chapter/all/<id>` as a cheap "will free up" signal.

---

## F. Limitations / open questions

- **>99-page chapters untested** — the 2-digit `NN-` pad is proven for 9–14-page chapters only; a
  13th–20th-order sample never exceeded 14 pages. Never construct page URLs arithmetically anyway.
- **Paid chapters** return `paywall:true` + empty `images`; the exact unlock flow (points/purchase)
  was not exercised — out of scope and would require an account.
- `api.omegascans.org` rate limits / auth expiry were not measured; all probes were anonymous, and
  a 1-series-1-chapter workflow used ~4 requests total.
- The two sibling sites in this audit (procomic, woopread) are the same Next.js generation; if the
  repo adds a "nextjs-flight" helper, all three can share the `self.__next_f` ref-resolution code.

## Reproduction (exact commands used)

```bash
# direct (proxy stripped)
curl.exe -sS --noproxy '*' -o series_get-out.html -w "%{http_code} %{size_download}\n" https://omegascans.org/series/get-out
# proxy
curl.exe -sS -x http://127.0.0.1:10808 -o proxy_series_get-out.html https://omegascans.org/series/get-out
# render (shared helper only)
wsl -e bash -lc 'cd /mnt/h/PersonalComputerSoftware/Code/audits/manga-downloader-p22-20261202 && \
  python3 p22-render.py "https://omegascans.org/series/get-out" omegascans-org/series_get-out_rendered2.html --wait-ms 30000 --settle-ms 30000'
```
