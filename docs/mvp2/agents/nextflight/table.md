| # | domain | bucket | payload key | chapters | reader | CLI today | note |
|---|--------|--------|-------------|----------|--------|-----------|------|
| 1 | mangamori.dev | b | `chapters` | 266 | ok:66 | unrecognised | chapters+rawChapters, chapterNumber+id; reader /truyen/<slug>/<n>; 'pages' with imageUrl |
| 2 | astramanga.org | b | `chapters` | 168 | template-gap | unrecognised | 168 chapters (id,number,volume_number,no slug); reader URL template not found (/chapter-1/ and /1 both 404); Madara-shaped per grabber/tcb.go:50 comment |
| 3 | nexusscanlation.com | b | `capitulos` | 124 | template-gap | unrecognised | Spanish keys (capitulos/numero/slug capitulo-<n>) — English-only key lists miss it |
| 4 | revivalscans.com | b | `chapters` | 74 | template-gap | unrecognised | 74 chapters id/number/title/accessRoles (newest are role-gated) |
| 5 | oremanga.net | b | `chapters` | 60 | template-gap | claims-partial-broken | 60 chapters in payload but a PlainHTML-style adapter already claims the domain and lists only 2; it also joins image URLs without '/' -> blocked host www.oremanga.netpuzzle |
| 6 | asuratoons.info | b | `chapters` | 52 | ok:14 | unrecognised | chapterNumber+slug, 52 chapters incl. ch1; reader /chapter/<series>-chapter-<n>; pages in reader 'images' array |
| 7 | rocksmanga.com | b | `chapters` | 45 | template-gap | unrecognised | 45 chapters number+title+id |
| 8 | nuviatoon.org | b | `chapters` | 40 | template-gap | unrecognised | 40 chapters id/number/title; chapter URLs are id-based and were not resolved |
| 9 | punkrecordz.com | b | `chapters` | 25 | template-gap | unrecognised | 25 chapters number+slug+pageCount+firstPageUrl(/api/media/thumbnail...) |
| 10 | monomanga.com.tr | b | `initialChapters` | 24 | ok:2 | unrecognised | the p25 sample shape: chapterNumber+slug bolum-128.2, 24 chapters + volumes; reader /manga/<slug>/bolum-<n> is 200 but its page list is not one JSON array (only 2 cdn urls in HTML) |
| 11 | toongrab.com | b | `chapters` | 20 | ok:17 | unrecognised | chapterNumber+id (no slug); reader /manga/<slug>/chapter-<n>; signed CDN 'images' |
| 12 | yaoiflix.fit | b | `chapters` | 17 | ok:30 | unrecognised | number+slug bolum-<n>; reader /manga/<slug>/bolum-<n>; 'images' = 30 objects with position/url |
| 13 | silentquill.net | b | `chapters` | 13 | ok:37 | unrecognised | chapter_no+full slug; reader /<chapter-slug>/; 'pages' 37 entries |
| 14 | kawaiimanga.org | b | `hasPart` | 12 | template-gap | unrecognised | schema.org hasPart: 12 ComicIssue URLs /reader/<slug>/<n> |
| 15 | katamanga.com | b | `hasPart` | 10 | template-gap | unrecognised | schema.org hasPart inside payload: 10 absolute /manga/<slug>/chapter-<n> URLs |
| 16 | philiascans.org | b | `chapters` | 9 | shell | claims-but-empty | 9 chapters + 'rows' with slug chapter-9-1; the claiming adapter reports 'No chapters found'; reader /series/<slug>/chapter-1 is 200 but shows only cover art, page list likely via /api/media |
| 17 | renascans.net | b | `chapters` | 9 | template-gap | unrecognised | 9 chapters chapter_number+is_locked/coins |
| 18 | toon-hub.com | b | `episodes` | 8 | ok:11 | unrecognised | episodeNumber+slug episode-<n>; reader /comics/<slug>/episode-<n>; 'panels' array |
| 19 | yurinekoz.com | b | `chapters` | 5 | template-gap | unrecognised | 5 chapters, number strings incl. 'Bonus 58' |
| 20 | platinumlilyscan.com | b | `chapters` | 1 | template-gap | unrecognised | 1 live chapter only (downloadable=false, previewUrl) — not worth an adapter |
| 21 | manhwashot.lat | c | `chapters+anchors` | 974 | template-gap | unrecognised | payload chapters = 957 bare integers; URLs only as 974 anchors /manga/<slug>/capitulo-<n>/ |
| 22 | komiwa.net | c | `chapters+chaptersTruncated` | 129 | template-gap | unrecognised | payload carries 3 chapters of numChapters=12 with chaptersTruncated, but 129 /chapter/<uuid> anchors |
| 23 | keikomik.net | c | `anchors` | 105 | template-gap | unrecognised | 105 server-rendered /chapter/<slug>-chapter-<n> anchors; __NEXT_DATA__ has only item/komikList |
| 24 | kairatoon.net | c | `__NEXT_DATA__.props.pageProps.ssrChapters` | 73 | ok:0 | unrecognised | 73 chapters {id,number,title,is_premium_only}; reader /webtoon/<slug>/<n> is 200 but no page array |
| 25 | webnex.cc | c | `anchors` | 59 | shell | claims-but-empty | payload has only 'choices' (scanlation group); 59 /read/<id> anchors are the chapter list; the claiming adapter says 'No chapters found' |
| 26 | readhindimanga.app | c | `initialChapters($refs)` | 42 | template-gap | unrecognised | 84 entries alternating "$1a:props:firstChapter" refs and chapter objects |
| 27 | 9grid.cc | c | `issues+anchors` | 32 | ok:33 | unrecognised | 'issues' holds 3 entries (partial); real list is 32 /read/17610/<n> anchors; reader /read/17610/1 gives 'pages' 33 entries |
| 28 | toonx.to | c | `initialChapters($refs)` | 15 | template-gap | unrecognised | initialChapters alternates RSC refs like "$1a:props:firstChapter" with the real objects |
| 29 | webtoonclub.com | c | `initialChapters($refs)` | 15 | template-gap | unrecognised | same RSC ref pattern; 30 entries ref+{id,chapterNumber,title,slug,pageCount} |
| 30 | hyakuro.net | c | `__NEXT_DATA__.props.pageProps.chapters` | 10 | template-gap | unrecognised | pages-router: 10 chapters {name,number,date} in __NEXT_DATA__ and in /_next/data/k_5Vt9HFZDEbkqTdIlUhJ/manga/<slug>.json; chapter links /manga/<slug>/download/<n> |
| 31 | ichicomi.com | c | `api` | 0 | template-gap | unrecognised | 177 'chapterish' anchors are other /series/<slug> links, not chapters; per-episode list must come from an XHR |
| 32 | jumptoon.com | c | `api` | 0 | template-gap | unrecognised | no chapter array in 143KB stream; anchors are nav only |
| 33 | leituramanga.net | c | `api` | 0 | template-gap | unrecognised | 67 pushes but no chapter array; only 3 anchors |
| 34 | to-corona-ex.com | c | `__NEXT_DATA__.props.pageProps.fallbackData` | 0 | template-gap | unrecognised | pages-router, buildId DS4b1QnX3qhtY7L277q35; no chapter arrays in pageProps; 1 /episodes/<id> anchor |
| 35 | emaqi.com | d | `chapters` | 329 | n/a | unrecognised | 329 chapters but VIZ-licensed, price/subscriptionAvailable/unlockWaiting -> paywall |
| 36 | toontaku.com | d | `chapterWindow` | 20 | n/a | unrecognised | 20 entries all isLocked/isAccessible=false, accessType coin_required |
| 37 | lezhin.jp | d | `none` | 0 | n/a | unrecognised | adult/age gate; no chapter data server-side |
| 38 | simply-hentai.com | d | `none` | 0 | n/a | unrecognised | URL is a listing page (series/sort-commented), not a series page; NSFW |
| 39 | tapas.io | d | `none` | 0 | n/a | unrecognised | SPA, 0 __next_f pushes, no payload |
| 40 | webtoonlib.to | d | `none` | 0 | n/a | unrecognised | HTTP 403 (Cloudflare-ish challenge) -> wall |
