# mangahere test fixtures

Source host: `www.mangahere.cc` (fetched 2026-12-01 through the local HTTP proxy; the
direct connection gets the `parking.mangahere.cc` app-download interstitial because of
TLS fingerprinting).

| file | bytes | what it is |
|---|---|---|
| `series.html` | 852 | trimmed series-page skeleton: title element + one `.detail-main-list` row. Not a real capture; enough to pin the selectors. |
| `parking.html` | 755 | the app-download interstitial (`mangazoneapp.com/download`), used by `TestMangahereGateDetected`. |
| `age-gated.html` | 16350 | **real capture** of what the series page returns without the `isAdult=1` consent cookie: HTTP 200, `#checkAdult` notice, zero `.detail-main-list` rows. Used by `TestMangahereAgeGatedFixture`. |

`age-gated.html` sha256 `753f1b8bf13b172d056b2084c376d6a1adcfb33f7782a2e3946c3a7feb6e0383`; it
contains no cookies, tokens or user data — only the public age notice.

Why the consent cookie is not an access-control bypass: `isAdult=1` is the flag the site's own
`comic.js` sets from its "I am 18 or older" button (`$.cookie("isAdult", 1); location.reload()`).
It is a self-declared age acknowledgement, not a login, subscription or captcha. The reader and
`chapterfun.ashx` responses are byte-identical with and without it.
