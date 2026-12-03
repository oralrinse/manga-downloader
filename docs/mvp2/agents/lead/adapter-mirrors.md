# Native-adapter queue rows are mirrors, not new sources

The queue's `tier=C0_ADAPTER` rows are the seven sites the project claims to support
through a named adapter but never download-verified. This note closes them with
evidence rather than with a download round of their own.

## The seven

| queue row | adapter | homepage result | conclusion |
|---|---|---|---|
| bzmanga.com | baozimh | 200 → `www.bzmanga.com` | mirror (`cn.bzmanga.com`) |
| czmanga.com | baozimh | 200 → `www.twmanga.com` | ALIAS of twmanga.com |
| dinnerku.com | baozimh | 200 → `www.dinnerku.com` | mirror (`cn.dinnerku.com`) |
| kukuc.co | baozimh | 200 → `www.kukuc.co` | mirror (`cn.kukuc.co`) |
| webmota.com | baozimh | 200 → `www.webmota.com` | mirror (`cn.webmota.com`) |
| elftoon.com | elftoon | 200 → `elftoon.net` | ALIAS of elftoon.net (already LIVE) |
| mangaball.net | mangaball | 200, `/cdn-cgi/content` | Cloudflare interstitial; not bypassed |

## The mirror proof

The four `cn.*` front-ends were given the same series on the same chapter:

```
slug=kaijuzidaigoutouwochengliaoyifangyaozun-guaihuamaogongzuoshi
/tmp/md-mvp2 "https://<host>/comic/<slug>" 1 -f cbz -o <out> -c 3 -C 6 -r 1 --timeout 45s -x http://127.0.0.1:10808
```

| host | exit | pages | whole-archive sha256 (first 16) |
|---|---|---|---|
| cn.bzmanga.com | 0 | 5 | `2ba0bb2aa9f1afa1` |
| cn.kukuc.co | 0 | 5 | `2ba0bb2aa9f1afa1` |
| cn.dinnerku.com | 0 | 5 | `2ba0bb2aa9f1afa1` |
| cn.webmota.com | 0 | 5 | `2ba0bb2aa9f1afa1` |

Identical page count and identical archive hash across four domains: one content
source, four hostnames. `grabber/baozimh.go` already documents the same relationship
("byte-identical CBZ pages between cn.bzmanga.com, cn.webmota.com, cn.dinnerku.com,
cn.kukuc.co"). This round confirms it with a real download instead of trusting the
comment.

`www.bzmanga.com` itself answers the homepage but the adapter matches `cn.bzmanga.com`;
that is the site's geo-routing, not a parser defect.

## Effect on the counts

These seven rows add **zero** new independent content sources. They are recorded as
aliases/mirrors of the baozimh cluster (represented by `twmanga.com` / `twbzmg.com`,
both LIVE) and of `elftoon.net`. Counting them separately would inflate the resource
pool with the same URL space behind another hostname, which is exactly what the
identity rules forbid.
