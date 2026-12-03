# P25.1 / Agent A — adult LIVE recovery + rediscovery

Round `p25-20261203`. Repo HEAD `6a97e436aafaf0b9b417a05156a93d3bc9b8a4eb`.
Binary `/tmp/md-p25` sha256 `4c2ca898eaae733d69b259cf27ffdc94d5908f6c9e16966f472aecbe751f37c9`
(p24 binary was `1bb68dd5421c1ea375657e081751ab103bf696d51fb1de6cc164434a07fb9a1d`, git `f86ac8f`).
All network work through `--proxy http://127.0.0.1:10808`. DB and inventory were read-only.

## Bottom line

* All three p24 adult LIVE downloads are intact and byte-identical to the ledger.
* All three sites are still LIVE today; current HEAD still parses them and downloads chapter 1 with the same page counts.
* Root cause of the original exclusion is a classification bug, not a technical limit: all three are **Madara** sites and are handled by the *structural* `Tcb` adapter (`grabber/tcb.go`: `regexp manga\/(.*)\/$` + `ajax/chapters` + `li.wp-manga-chapter` fallback), which needs no per-domain registration. The inventory says `no-adapter-no-profile` because no adapter lists these domains.
* Rediscovery: 190 homepages probed, 13 Madara-shaped candidates run through the CLI, **7 additional adult LIVE sites** found (all `verify-cbz` OK).

## 1. Historical evidence (p24 CBZ survival)

Files under `/tmp/p24/fq/out/<site>/` all still present. Recomputed hashes match `/tmp/p24/fq/ledger-{0,2,4}.jsonl` exactly:

| site | bytes | sha256 | verify-cbz |
| --- | --- | --- | --- |
| hentai1.io | 14932324 | `429eee21862b5c15ac419937f03c7f516568046038121abceee6c057d8b9693f` | `OK` exit 0 |
| nhentaiyaoi.com | 11006965 | `609d6ffc8ccd2b089062ce4117b37382e923becfe2d88131035272eac773f981` | `OK` exit 0 |
| yurionair.top | 56114008 | `cf581e64e8f8daea44721c09f7615b4936ce1bc6e801c22a80fed7dbd76149f9` | `OK` exit 0 |

Command per file:

```
wsl -e bash -lc 'cd /mnt/h/.../manga-downloader && GOFLAGS=-mod=mod CGO_ENABLED=0 \
  /home/larva/.local/go/bin/go run -tags nodynamic ./tools/verify-cbz "<cbz>"'
```

Copied with `cp -p` to `H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\p25-20261203\restored-adult\<site>\`; sha256 recomputed **at the destination** is identical in all three cases.

## 2. Current liveness + full pipeline

### 2a. Homepage

| site | proxy | direct | title (as served) |
| --- | --- | --- | --- |
| hentai1.io | 200 `https://hentai1.io/` | 000, `curl (35) Recv failure: Connection reset by peer` | `Read Webtoon 18+Online : Manga1` |
| nhentaiyaoi.com | 200 | 200 | `nHentai Yaoi \| Doujin, Manga Hentai & Comics Yaoi (Gay)` |
| yurionair.top | 200 | 200 | `Seu leitor online de Mangás, Manhwas, Manhuas e Webcomics Yuri — Yuri on Air` |

So only hentai1.io needs the proxy from this host; the other two also work direct.

### 2b/2c. Series page and chapter count

| site | series GET | DOM | chapters now | p24 |
| --- | --- | --- | --- | --- |
| hentai1.io | 200, 92594 B | `li.wp-manga-chapter` in page; ajax POST 200 | **29** (ajax: 29 `<li>`) | 29 |
| nhentaiyaoi.com | 200, 105782 B | no inline list; Read First = Read Last = `chapter-1/` | **1** | 1 |
| yurionair.top | 200, 224871 B | no inline list; Primeiro=`capitulo-01`, Último=`capitulo-05`; ajax 404 | **5** | 5 |

All three still parse. Note yurionair.top's ajax endpoint 404s — `Tcb.Test()`'s series-page DOM fallback is what keeps it working.

### 2d. Fresh download (current HEAD)

```
/tmp/md-p25 --proxy http://127.0.0.1:10808 -r 1 -o /tmp/p25-a/out/<site> --bundle "<series_url>" 1
```

| site | exit | CBZ | bytes | sha256 | pages | ledger pages | verify |
| --- | --- | --- | --- | --- | --- | --- | --- |
| hentai1.io | 0 | `Heart-Pounding S-Matching 1 - bundle.cbz` | 14932792 | `93491f97…f25cb212` | 18 | 18 | OK exit 0 |
| nhentaiyaoi.com | 0 | `Saishi ga shinko taisho kara choai o ukeru hanashi 1 - bundle.cbz` | 11007953 | `988c41da…c763259` | 38 | 38 | OK exit 0 |
| yurionair.top | 0 | `Sunstone (Stjepan Sejic) 1 - bundle.cbz` | 56114710 | `8be6babb…f7bc6dd` | 27 | 27 | OK exit 0 |

Page counts equal the p24 ledger for every site. New container hashes differ from p24 only because bundling names entries `Chapter 0001/000.jpg…` instead of the flat `000.jpg…` of the single-chapter p24 files (+468/+988/+702 B). Image payload is identical (see 2e).

### 2e. Second independent run (L8)

Same command into `/tmp/p25-a/out2/<site>/`.

* Pages: 18 / 38 / 27 — identical.
* Whole-file sha256: **identical to run 1** in all three cases (zip member mtimes are taken from the archive, so the container is reproducible here).
* Content comparison used: per-entry `(basename, uncompressed size, CRC32)` lists, run1 vs run2 (identical), and run1 vs the p24 CBZ (identical). So this is content identity, not merely equal page counts.

### 2f. Mirrors

No active mirror relationship among the three:

* Templates: all Madara, but hentai1 uses `madara-child`; nhentaiyaoi uses Mangabooth's child theme (`live.mangabooth.com` is the vendor demo, currently 502); yurionair is stock Madara.
* Image hosts: `img.hentai1.io` vs self-hosted `nhentaiyaoi.com` vs self-hosted `yurionair.top` (+ `farm2.staticflickr.com`). No shared CDN or image paths.
* Analytics: `UA-265669437-1` vs `G-L62TNCRVFY` vs none. Cloudflare IPs only, no shared origin.
* One predecessor signal: yurionair.top embeds 6 asset URLs from `https://yuri.live/wp-content/uploads/2018/07/` and links `https://yuri.live/`. `yuri.live` is dead (HTTPS `(35) SSL_ERROR_SYSCALL`, HTTP 503; DB `w03580` status `error`), so this is a relaunch trail, not an active mirror.

## 3. Rediscovery

Source set: 317 p24 ledger rows (304 `NO_SERIES_LINK`, 7 `UNREACHABLE`, 3 `FAILED`, 3 `LIVE`) → 27 adult-lexicon hosts; DB 588 `nsfw=1` rows (all inventory `excluded_reason=nsfw` at first read); obvious predecessors/mirrors.

Probed 190 hosts (home page via proxy, 12-way parallel, 15 s cap): 107×200, 36×000, 21×403, 17×301, 4×302, 1 each 530/526/502/404/401. 23 had `wp-manga` markup; 13 Madara-shaped hosts were given a real 1-chapter CLI run.

| outcome | count | domains |
| --- | --- | --- |
| **LIVE** | **7** | allporncomic.io (46p), apollcomics.es (54p), klikmanga.org (47p), mangacrazy.net (89p), mangamaniacs.org (79p), hentai-scantrad.org (26p), mangaforfree.net (16p) — all `verify-cbz OK` |
| NO_SERIES / 0 pages | 6 | hentaixcomic.com, hentaixdickgirl.com (`No chapters found for the specified ranges`), cocomic.co, manga18x.net (`No chapter could be downloaded`), manga18free.com, manga18x.net |
| BLOCKED | 3 | yurinekoz.com (login: 405 `/login?callbackUrl=…ajax/chapters`), hentaizone.xyz (403 series + ajax), sayhentai.net (429 then JS `Loading...` shell) |

The seven LIVE sites are all `nsfw=1` DB rows that the inventory excludes with `excluded_reason=nsfw`, i.e. they are real, currently downloadable adult sites that the matrix currently throws away.

`rediscovery.csv` has 47 rows (all ledger candidates, all 13 CLI probes, mirror checks, redirect targets).
`blocked.csv` has 25 rows — the 403/401 Cloudflare and login walls met during the sweep, recorded and not bypassed.

## 4. Data-quality findings for the lead

1. `hentai1.io`, `nhentaiyaoi.com`, `yurionair.top` are `nsfw=0` in `websites` and `nsfw=no` / `content_rating=GENERAL` / `excluded_reason=no-adapter-no-profile` in `site-inventory.csv` (S0950/S2276/S3338). Both are wrong: they are explicit adult sites and they are downloadable by the existing structural `Tcb` adapter.
2. Many adult sites have `nsfw=0` in the DB (hentai18.net, eahentai.com, and all 27 p24 adult-lexicon rows) — the DB flag cannot be used alone to find the adult segment.
3. `site-inventory.csv` was rewritten by another agent while this round ran (new columns `content_rating`, `age_gate`, `access_status`; the old `excluded_reason=nsfw` label disappeared). I did not touch it. Whoever owns the matrix needs to decide how the 588/575 adult rows are represented now.
4. The `Tcb` adapter being structural means "no adapter matched that domain" is not a valid exclusion reason for a Madara site. A cheap structural probe (`wp-manga` marker / `/manga/<slug>/` + `ajax/chapters`) would recover many of them.

## 5. Reproduction

Scripts live in WSL `/tmp/p25-a/`: `probe-home.sh`, `probe-series.sh`, `run1.sh`, `run2.sh`, `analyze.py`, `cand.py`, `build-probe.py`, `probe-one.sh` (→ `homeprobe.tsv`), `probe-cli-one.sh` + `run-cli-probes.sh` (→ `cli-probe.jsonl`), `verify-probes.sh`, `gen-csv.py`.
