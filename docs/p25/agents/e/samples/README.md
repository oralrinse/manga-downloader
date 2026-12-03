# samples/ — evidence for each template signature

All pages fetched 2026-12-03 through `http://127.0.0.1:10808` with a Chrome/131 UA.
Each file is trimmed only where marked (one excerpt); the rest are the raw response bodies.
Sizes are all ≤200 KB.

| file | domain | fetched URL | cluster | signature it proves |
|---|---|---|---|---|
| `madara_animeshinigami.html` | animeshinigami.com | homepage | C01 | `wp-manga` ×12, `wp-manga-chapter` ×3, `reading-content` ×2 — Madara theme, 80 series links |
| `mangareader_oremanga_108read.html` | 108read.com | homepage | C02 | `listupd` ×5 — WordPress "oremanga" variant of the MangaReader grid (declared `mangathemesia` in the inventory, i.e. mislabelled) |
| `next_initialChapters_monomanga.html` | monomanga.com.tr | `/manga/tomodachi-game` | C05 | **excerpt** (2 KB before + 60 KB after the marker): `"initialChapters":[{... "chapterNumber":128.2,"title":"…","slug":"bolum-128.2" …}]` plus series metadata (`lastChapterDate`, `bannerImage`, `volumes`). 25 chapter slugs. Note the flight chunk boundary splitting the key — why `nextFlightStream` must join first |
| `next_nopayload_promanga.html` | promanga.pro | `/series/a-glimpse-into-jianghu-935` | C05 | negative fixture: 61 KB Next App Router page, 3 `__next_f` chunks, **zero** chapter rows — series fetched after hydration (needs API discovery, not a flight decoder) |
| `alg_hachirumi_series.html` | hachirumi.com | `/read/manga/earth-recording-0001/` | C09 | `tbody#chapterTable`, `tr[data-chapter]`, `td.chapter-title a[href="/read/manga/<slug>/<ch>/<page>/"]`, `alg_lib` |
| `alg_mahoushoujobu_series.html` | mahoushoujobu.com | `/read/manga/Magical-Trans/` | C09 | 181 `/read/manga/` links, same ALG URL shape — second, independent member of the cluster |
| `cf_challenge_hentaicube.html` | hentaicube.xyz | homepage | C12 | `Just a moment...` Cloudflare interstitial, 5.5 KB, no content — the wall, not a template |
| `bdata_spa_crystalcomics.html` | crystalcomics.com | homepage | C11 | `window.__bdata` ×3, hash-route `/#/` only, catalogue absent from HTML |
| `sveltekit_hcomic.html` | h-comic.com | homepage | C07 | `_app/` ×6, 74 svelte references — SvelteKit app shell, data via `/api/` |
| `wp_theme_galsa_goonscans.html` | goonscans.org | homepage | C10 | private WP theme `galsa` (298 refs) + `ajaxUrl` admin-ajax endpoint, 120 series links, no shared chapter DOM class |

Cross-references: `../report.md` §3 and §6, `../clusters.csv`, `../primitives.md` §P5/P9/P10.
