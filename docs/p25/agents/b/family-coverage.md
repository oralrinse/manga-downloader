# P25.1-B — Family coverage for adult domains (live HTTP evidence)

Two passes, both fetching **only public listing/series HTML** (no chapter images, no downloads):

1. `tools/p25/profiles/probe_family_markers.py` — homepage of 80 domains (27 existing profiles + the 53
   highest-ranked family candidates), marker scan, then the first series-like link. Raw:
   [`family-probe.csv`](family-probe.csv).
2. `tools/p25/profiles/probe_series.py` — for the 26 domains that looked promising, a real **slug** series URL
   (`/manga/<slug>/`, `/series/<slug>/`, …) and a decision from the markup the generic adapters actually
   select (`grabber/generic.go` `genericSpecs`), not loose tokens. Raw:
   [`family-series-probe.csv`](family-series-probe.csv).

Merged deliverable: [`family-coverage.csv`](family-coverage.csv) — 26 rows, one per series-probed domain.

## Discrimination rule used

Both Madara and MangaThemesia are WordPress themes, so "WordPress" proves nothing. The decisive markers are
the chapter-list containers each adapter selects:

| family | decisive marker | reader marker |
|---|---|---|
| madara | `li.wp-manga-chapter`, `div.reading-content` | `div.reading-content img` |
| mangathemesia | `#chapterlist li`, `.listupd .bsx` | `#readerarea img`, `ts_reader.run(...)` |
| mangareader | `#chapterlist > ul > li`, `#en-chapters > li.chapter-item` | `div#readerarea img` |
| foolslide | `div.list div.element` | `var pages = [...]` |

`wp-manga-chapter` outranks `.bsx` (a Madara page may carry both), and foolslide needs `var pages =` to be
believed — `div.list div.group` alone also matches comment/widget markup, so foolslide hits are downgraded to
**weak**.

## Result: 13 high-confidence confirmations

All 13 have a matching rule-provenance hypothesis (`rule_family` = the P11 Mihai/Kotatsu family) **and** the
decisive chapter markup on a live series page.

| domain | family | evidence (series page) | series URL |
|---|---|---|---|
| pornhwaz.com | madara | `li.wp-manga-chapter` ×118 | https://www.pornhwaz.com/webtoon/… |
| webtoontr.net | madara | `li.wp-manga-chapter` ×31 | https://webtoontr.net/webtoon/… |
| apollcomics.es | madara | `li.wp-manga-chapter` ×48 | https://apollcomics.es/manga/las-manos-sanadoras-del-doctor/ |
| kuroimanga.com | madara | `li.wp-manga-chapter` ×4 | https://www.kuroimanga.com/manga/… |
| hentaixdickgirl.com | madara | `li.wp-manga-chapter` ×1 | series page 200 |
| doujinx-h.com | madara | `div.reading-content` ×4 | series page 200 |
| hentai20.ink | madara | `div.reading-content` ×4 | https://www.hentai20.ink/manga/… |
| hentaiteca.online | madara | `div.reading-content` ×4 | series page 200 |
| hentaixcomic.com | madara | `div.reading-content` ×4 | series page 200 |
| doujin69.com | mangathemesia | `#chapterlist` + `.bsx` ×5 | https://doujin69.com/genres/manhwa/ → series 200 |
| hentaideck.com | mangathemesia | `#chapterlist` + `.bsx` ×7 | series page 200 |
| hentaidesi.com | mangathemesia | `#chapterlist` + `.bsx` ×7 | https://hentaidesi.com/manga/small-beast/ |
| rakuentranslations.com | mangathemesia | `#chapterlist` + `.bsx` ×3 | https://rakuentranslations.com/manga/nukitashi-r/ |

Note that **all four MangaThemesia confirmations are adult sites** — the adult half of the catalog is
MangaThemesia-heavy in a way the stock (filtered) bundle is not (its 71 mangathemesia profiles are general).

## Weak / inconclusive (do not claim)

| domain | observation | why weak |
|---|---|---|
| cartoonporn.to | `div.list div.group` ×89 on the series page; pass 1 also saw `wp-manga` + `reading-content` on a *different* URL | foolslide marker is generic; conflicting Madara evidence. Needs the chapter page, not the series page |
| cocomic.co | `div.list div.group` ×6 | same |
| arhentai.net | homepage 200 had `wp-manga`, `wp-manga-chapter`, `page-item-detail`, `reading-content`; no `/manga/<slug>/` link on the homepage | series URL not discoverable from the homepage (`/manga/` listing likely JS) |
| comicsvalley.com, doujinhentai.net, gedecomix.com, hentai4free.net, revolutionscantrad.com | homepage 200, no slug link | series discovery failure, not a family verdict |
| cafecomyaoi.com.br, comiz.net, covendasbruxonas.com | series page 200, no chapter-list marker | reader page may still work; chapter-list markup is not in the probed URL |
| yuri-online.com, hentaizone.xyz | 403 on the series page (homepage 200) | Cloudflare/WAF |
| mantrazscan.org, scantrad-vf.me, truyentranhfull.net, yaoibar.gay, yaoimanga.es, yaoitr.fun, my.id | 0 / no connection, direct **and** via proxy `http://127.0.0.1:10808` | dead or geo-blocked |

Homepage-level only (first pass, 80 domains): 10 × HTTP 403, 2 × 503, 19 unreachable, 16 pages with no family
marker at all, and the rest carried at least one Madara/MangaThemesia token. Those 403s are the dominant
reason the adult half looks unpromising in the ledger (CAPTCHA 49 + WAF 1 + UNREACHABLE 158 of 599).

## What this means for coverage

* The 13 confirmations are **coverable today** by the existing Madara / MangaThemesia adapters; they need only
  an adult-labelled, enabled profile, no new Go code.
* 243 adult domains have a family hypothesis; only 29 currently have any adapter, and 13 of those 29 are
  now confirmed live. The bottleneck is not markup, it is (a) the NSFW gate and (b) blocking/geo.
* Zero mangareader and zero foolslide confirmations in the probed set — the adult catalog's generic-theme mass
  is Madara and MangaThemesia.
