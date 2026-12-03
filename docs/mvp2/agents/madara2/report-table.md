| bucket | host | shape | HTTP | bytes | chapter rows `div`/`li` | `listing-chapters_wrap` | `wp-manga` | ajax POST status/rows | first chapter href | why this bucket |
|---|---|---|---|---|---|---|---|---|---|---|
| a | `zazamanga.com` | /manga | 200 | 115981 | 11/0 | 2 | 31 | 404/0 | `www.zazamanga.com/manga/confessional-sex/chapter-11` | Madara markup, chapters are `div.wp-manga-chapter`; URL has no trailing slash |
| b | `clanmanhwa.com` | /manga | 200 | 182675 | 0/0 | 1 | 74 | 404/0 | `www.clanmanhwa.com/manga/this-man-is-really-a-dog/chapter-1` | Madara fork; server-rendered rows removed, list comes from `window.getChaptersUrl` JSON |
| b | `diamondfansub.com` | /manga | 200 | 194714 | 0/0 | 1 | 75 | 404/0 | `www.zinmanga.art/manga/my-contractually-married-husband-want` | alias: `getChaptersUrl` points at zinmanga.art, same comic ids |
| b | `harimanga.co.uk` | /manga | 200 | 191403 | 0/0 | 1 | 77 | 404/0 | `www.harimanga.co.uk/manga/that-time-i-got-reincarnated-as-an` | same fork/backend |
| b | `kunmanga.co.uk` | /manga | 200 | 191654 | 0/0 | 1 | 76 | 404/0 | `www.kunmanga.co.uk/manga/this-man-is-really-a-dog/chapter-1` | same fork; `/manga/.+` without trailing slash |
| b | `kunmanga.online` | /manga | 200 | 205916 | 0/0 | 1 | 77 | 404/0 | `www.kunmanga.online/manga/that-time-i-got-reincarnated-as-an` | same fork |
| b | `zinmanga.art` | /manga | 200 | 191807 | 0/0 | 1 | 75 | 404/0 | `www.zinmanga.art/manga/my-maid-cant-keep-her-mouth-shut/chap` | same fork |
| b | `zinmanga.net` | /manga | 200 | 222974 | 0/0 | 1 | 75 | 404/0 | `www.zinmanga.net/manga/that-time-i-got-reincarnated-as-an-ev` | same fork |
| c | `bacakomik.pics` | /series | 200 | 62995 | 0/0 | 0 | 0 | 404/0 | `` | WP 7.1.5 / hello-elementor; `div.chapter-list` but 0 chapter anchors |
| c | `heavenmanga.com` | /manga | 200 | 81710 | 0/0 | 0 | 5 | 404/0 | `` | Madara post type, but this URL serves an archive template with 0 chapters (One Piece licensed -> viz.com) |
| c | `razure.org` | /series | 200 | 173003 | 0/0 | 0 | 0 | 404/0 | `razure.org/i-became-the-girl-nobody-wrote-down-chapter-1/` | WP / webnovel-theme; list is `div.cn-chapter` rows, not Madara |
| c | `scantrad-union.com` | /manga | 200 | 96234 | 0/0 | 0 | 1 | 404/0 | `scantrad-union.com/read/although-we-were-transported-to-an-a` | WP 7.1.5 / theme REM; `/read/<slug>/chapter-0.00/page-1/` routes |
| c | `shirodoujin.com` | /series | 200 | 154349 | 0/0 | 0 | 0 | 404/0 | `shirodoujin.com/taming-a-female-bully-chapter-95-bahasa-indo` | WP 7.1.5 / theme Mangazp; flat `/<slug>-chapter-95-...` routes |
| c | `woopread.com` | /series | 200 | 212083 | 0/0 | 0 | 0 | 404/0 | `woopread.com/series/i-was-mistaken-for-a-musical-genius-afte` | WP, Tailwind grid, `/series/<slug>/chapter-N`; not Madara selectors |
| d | `9grid.cc` | /series | 200 | 114227 | 0/0 | 0 | 0 | 404/0 | `` | Next.js, no WP markers |
| d | `eternalmangas.org` | /series | 200 | 72452 | 0/0 | 0 | 0 | 404/0 | `` | custom `div.em-chapter-row`, no WP markers |
| d | `freemangatop.com` | /manga | 200 | 662 | 0/0 | 0 | 0 | None/None | `` | serves a 662-byte "Wayback Machine Downloader DEMO" placeholder |
| d | `luxmanhwa.com` | /series | 200 | 18952 | 0/0 | 0 | 0 | 405/0 | `luxmanhwa.com/series/pregnant-and-gone-in-five-months/chapte` | 19 KB client-rendered shell, no WP markers |
| d | `nexcomic.com` | /series | 200 | 189840 | 0/0 | 0 | 0 | 200/0 | `nexcomic.com/series/listen-to-my-lady-s-story-conquest-recor` | Vite SPA, `div.sp-chapters`, no WP markers |
| d | `platinumlilyscan.com` | /series | 200 | 59705 | 0/0 | 0 | 0 | 404/0 | `platinumlilyscan.com/series/gyaru-to-gyaru-no-yuri/chapter/1` | Next.js, no WP markers |
| d | `revivalscans.com` | /series | 200 | 72268 | 0/0 | 0 | 0 | 404/0 | `` | Next.js, `/read/<slug>/<n>` |
| d | `rocksmanga.com` | /manga | 200 | 100222 | 0/0 | 0 | 1 | 404/0 | `rocksmanga.com/manga/even-if-i-fall-into-a-horror-story-i-st` | Next.js front-end; only WP trace is a legacy `post_type=wp-manga` form field |
| d | `toon-hub.com` | /comics | 200 | 165466 | 0/0 | 0 | 0 | 404/0 | `` | Next.js, `/en/comics/<slug>/episode-1/` |
| d | `ycscan.com` | /manga | 404 | 922 | 0/0 | 0 | 0 | 404/0 | `` | nginx 404; the series URL is dead |
| e | `webtoonlib.to` | /series | 403 | 5552 | 0/0 | 0 | 0 | 403/0 | `` | 403 Cloudflare interstitial — wall recorded, not bypassed |
