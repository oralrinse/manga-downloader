# MangaBall fixture manifest

Captured **2026-11-29 ~21:19–21:22 Asia/Shanghai** from WSL2 with a standalone
Go `net/http` client (Go 1.26.5, Chrome 126 desktop User-Agent, redirects
followed by the client). Never `curl`: Cloudflare answers `curl` with a
challenge. No cookies, CSRF values or credentials are stored in any fixture
(the series page was byte-grepped for `csrf`, `X-CSRF`, `set-cookie` and
`PHPSESSID`: all absent). The raw HTML captures do contain Cloudflare's public
beacon string `f741f9b8c63549ea9b2f914001bf23dd` once each — a client-side
analytics identifier the site ships to every visitor, not an auth token; it is
left verbatim so the capture stays byte-faithful and is documented here instead.

`.net` 301s to `.com` (API included); everything below was captured from the
live `https://mangaball.com` host.

## Files

| file | bytes | sha256 | source |
|---|---|---|---|
| `series-baki.html` | 384 | `1027c69398078a5f79d04b23a7557943b6e622fc6e006cdf665261627f19ed07` | trimmed from the live series page (see below) |
| `chapter-listing-baki.json` | 3915 | `0eaeb1cda4b5424118eb89578829205889416b874dec7383e9696258a4804faf` | `POST https://mangaball.com/api/v1/chapter/chapter-listing-by-title-id`, body `{"title_id":"6a5ffe5d90273b5b995225d2","user_id":"demo_user"}`, `Content-Type: application/json`, `Referer` = the series page URL |
| `chapter-listing-tears-reduced.json` | 36757 | `770c9c1693535deac74a0c681188cdd6bb6546c129c8c034a31ac4d7bcb21d01` | reduced from the live response for title `685155e6702284f834178607` (see below) |
| `chapter-detail-baki-ch1.json` | 6314 | `22d4c981b74d72061ad4b6c8a614672e56d85f180060a4037abe54b8985df09e` | `GET https://mangaball.com/api/v1/chapter-detail?chapter_id=6a6711d656b91853f2dc9927`, `Referer` = `https://mangaball.com/chapter-detail/6a6711d656b91853f2dc9927` |

### `series-baki.html` (trimmed)

Live `GET https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2`
redirected to
`https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu`
and returned **147801 B**, sha256
`a18b36056ca13fc19d617cb5c6149f3dad529c9ebdf02bd11800d2e657a42bbb`.

The stored fixture keeps the real `<title>` and the single real
`<h1 class="…">Baki Gaiden: Shin Chiharu</h1>` element verbatim inside a minimal
`<main>` wrapper; the rest of the 147 KB Next.js document is dropped. That is
all `FetchTitle` reads.

### `chapter-listing-tears-reduced.json` (trimmed)

Live response for `POST …/chapter-listing-by-title-id` with
`{"title_id":"685155e6702284f834178607","user_id":"demo_user"}` was **744305 B**,
sha256 `2ec4cf546e284f8b0ea89b4eca9c5d05e97223eb7880b740b495d90b43fd4798`:
**1148 rows**, of which 366 are `lang:"en"`, covering **364** distinct numbers.

The stored fixture is `status` plus the **first 40 `data` rows verbatim**,
2-space indented (no field added, removed or rewritten). Those 40 real rows
contain 17 English releases over 9 distinct numbers (121–129) interleaved with
`id`, `pt-br` and `vi` rows, plus multiple releases per number. Only the row
count is reduced; every stored row is untouched.

## Measured counts (for QA reconciliation)

| title id | title | rows | en rows | distinct `number` (all langs) | distinct `number` (en only) |
|---|---|---|---|---|---|
| `6a5ffe5d90273b5b995225d2` | Baki Gaiden: Shin Chiharu | 6 | 3 (all number 1) | 4 | **1** |
| `685155e6702284f834178607` | Tears on a Withered Flower | 1148 | 366 | 364 | **140** |
| `6851548e702284f83417837b` | God of Blackfield | 2337 | 1148 | 367 | **365** |

The adapter filters English and dedupes by `number`, so the chapter counts it must
report are the last column: 1, 140 and 365. An earlier draft of the squad spec
labelled Baki "6 chapters" (its raw row count) and attributed the 1148→365 shape
to Tears; the spec now carries an errata, and this table is the authoritative
reconciliation. Note the Tears fixture is a 40-row capture, so its stored rows
show 9 distinct English numbers (121–129), not the full 140.

## Image Referer measurement

`GET` on the first page URL of `chapter-detail-baki-ch1.json`
(`https://bulbasaur.poke-black-and-white.net/storage/6a5ffe5d90273b5b995225d2/1/1/mangadex/en/6a6711d656b91853f2dc9927-001.webp`):

| Referer | status | bytes |
|---|---|---|
| none | 200 | 1209624 |
| `https://mangaball.com/chapter-detail/6a6711d656b91853f2dc9927` | 200 | 1209624 |

The shard is Referer-agnostic; the documented `chikorita` shard answered 403
without a Referer, so the existing downloader plumbing (`Referer:
site.BaseUrl()`) is left as-is. The adapter itself makes no image requests.

**Re-measured by the independent reviewer (2026-11-29, same URL):** both with and
without Referer → `200`, **218,256 B**, `Content-Type: image/webp`. The bytes
differ from the capture above because the CDN re-encodes/serves a different
variant over time; the Referer-agnostic conclusion and the `image/webp` magic
both still hold. Do not gate CI on this byte count.
