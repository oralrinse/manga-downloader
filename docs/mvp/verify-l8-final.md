# Final MVP set — independent L8 verification (run 1 vs run 2)

- Verifier: `verify-l8-c0` (independent download verifier; wrote no Go code, edited nothing outside this file).
- Date: 2026-12-03 (Asia/Shanghai).
- Binary for both runs: `/tmp/md-mvp-final`, sha256 `21e8d662d7e6025e706f00388c3e6b619092bf7947b72e63f677398566578d32` (re-hashed on disk before use; matches the pinned value; not rebuilt).
- Plan: `docs/mvp/plan-final.csv` (12 rows, 4th `opts` column; `mangarama.com.ua` carries `-C 2 -r 3`). Plan was not edited.
- Evidence roots: run 1 `/tmp/mvp-final/run1/<domain>/`, run 2 `/tmp/mvp-final/run2/<domain>/`.

## How this was verified

The second run was executed only after run 1 had finished (run 1 status: all 12 `exit=0`, completed 13:04), so the two runs never competed for the same CDN/rate limits — this matters for `mangarama.com.ua`, whose media host returns 429 at higher page concurrency. Run 2 used the exact command

```
bash tools/mvp/download-round.sh /tmp/md-mvp-final /tmp/mvp-final/run2 docs/mvp/plan-final.csv run2
```

from the repo root and produced `exit=0` for all 12 domains (`/tmp/mvp-final/run2/status.txt`).

For each site, the verifier located the single `.cbz` in each run and compared, independently of the downloader's own logs:

1. the archive file's whole-file sha256 (bytes on disk) and byte size;
2. the ZIP entry list: count, names, and order;
3. the page count (non-directory entries);
4. per-entry sha256 over each entry's **uncompressed** bytes (so a ZIP re-compression with a different deflate level cannot fake equality, and a single changed page cannot hide);
5. `go run ./tools/verify-cbz <archive>` from the repo root on **both** archives, recording exit code and output.

`tools/verify-cbz` re-checks the bytes without trusting the downloader: readable ZIP, per-entry CRC, magic-byte format, full image decode, extension/content agreement, and a minimum of 3 pages. It imports only `packer/imgfmt` plus the image decoders, so the unrelated worktree edits other agents made to `downloader/fetch.go` and `grabber/*.go` cannot affect these checks (and the pinned binary was not rebuilt).

A site is certified **L8** only when: entry count, names and order are identical; page counts are identical; every per-page sha256 is identical; the whole-archive sha256 is identical; and `verify-cbz` exits 0 for both archives. **L7** means both archives contain real, verifiable pages but differ in bytes. No archive was edited, repacked, or otherwise coerced.

## Results

| domain | run1 pages | run2 pages | run1 sha256 | run2 sha256 | identical archive | verify exits (run1/run2) | verdict |
|---|---|---|---|---|---|---|---|
| flash-manga.net | 26 | 26 | b302db802826ede36251ac78cee9117b13e8fd665b7c030d5794e242828853ca | b302db802826ede36251ac78cee9117b13e8fd665b7c030d5794e242828853ca | yes | 0 / 0 | L8 |
| hotcabaretscan.com | 21 | 21 | dbe8bf9ef309ef6ea3cbedae1bca32ca5c13a3463a6a48ac6a7cf53d7bc347f4 | dbe8bf9ef309ef6ea3cbedae1bca32ca5c13a3463a6a48ac6a7cf53d7bc347f4 | yes | 0 / 0 | L8 |
| inu-manga.net | 40 | 40 | 5e58896860e507540bef985ec0cdbf6ec5174233fe99ec983fbedfabf724fd60 | 5e58896860e507540bef985ec0cdbf6ec5174233fe99ec983fbedfabf724fd60 | yes | 0 / 0 | L8 |
| xn--l3c0azab5a2gta.com | 53 | 53 | 500b0cde9f483c5c702d2bd792cbd843bd225a7cdbc0f9d8d0f2afb3d49fe8ed | 500b0cde9f483c5c702d2bd792cbd843bd225a7cdbc0f9d8d0f2afb3d49fe8ed | yes | 0 / 0 | L8 |
| arbxcomix.com | 46 | 46 | 51f4108313bfae123c36659d613b06425e22f954576f53e890733932ea984cdb | 51f4108313bfae123c36659d613b06425e22f954576f53e890733932ea984cdb | yes | 0 / 0 | L8 |
| asialotuss.com | 22 | 22 | 604326373d3edd589ed56c4d8af291a5ea2ba0b189be011470bbdd29f15ea1e3 | 604326373d3edd589ed56c4d8af291a5ea2ba0b189be011470bbdd29f15ea1e3 | yes | 0 / 0 | L8 |
| kanzenin.info | 10 | 10 | 36209c72756ba5f93b42cf1b7841471054e13fc4bdae51cce949a66a929c6592 | 36209c72756ba5f93b42cf1b7841471054e13fc4bdae51cce949a66a929c6592 | yes | 0 / 0 | L8 |
| toomtam-manga.com | 18 | 18 | 96ab9db82f724a0f7e5e0dd7e1ba86aa6ed2627873e7327cd3ebe46904376dc3 | 96ab9db82f724a0f7e5e0dd7e1ba86aa6ed2627873e7327cd3ebe46904376dc3 | yes | 0 / 0 | L8 |
| zaimanhua.com | 21 | 21 | 0f6df7363711fba4ac8742acd2412530c81dbdcfff03d30ea6fb63fc2ffa0eff | 0f6df7363711fba4ac8742acd2412530c81dbdcfff03d30ea6fb63fc2ffa0eff | yes | 0 / 0 | L8 |
| twbzmg.com | 36 | 36 | 898d4920c870aa7e66339c7e80125176e42f6ce1caa78c85e760e6820e15fc57 | 898d4920c870aa7e66339c7e80125176e42f6ce1caa78c85e760e6820e15fc57 | yes | 0 / 0 | L8 |
| mangadrama.com | 17 | 17 | 087a79c1c0a2d88293bb714e827f3ef4a85e01a6eb92e9015e9ac5c40bada01e | 087a79c1c0a2d88293bb714e827f3ef4a85e01a6eb92e9015e9ac5c40bada01e | yes | 0 / 0 | L8 |
| mangarama.com.ua | 87 | 87 | ac3dbe7a10e53c924f190cacea628ae722494310b3d4fed5e20eb7b7912552ec | ac3dbe7a10e53c924f190cacea628ae722494310b3d4fed5e20eb7b7912552ec | yes | 0 / 0 | L8 |

Byte sizes are identical too (run 1 = run 2), per site:

| domain | bytes | pages |
|---|---|---|
| flash-manga.net | 15,316,392 | 26 |
| hotcabaretscan.com | 1,699,156 | 21 |
| inu-manga.net | 6,511,185 | 40 |
| xn--l3c0azab5a2gta.com | 7,783,199 | 53 |
| arbxcomix.com | 4,517,224 | 46 |
| asialotuss.com | 5,780,828 | 22 |
| kanzenin.info | 11,067,075 | 10 |
| toomtam-manga.com | 8,300,928 | 18 |
| zaimanhua.com | 6,961,725 | 21 |
| twbzmg.com | 3,203,428 | 36 |
| mangadrama.com | 3,898,663 | 17 |
| mangarama.com.ua | 26,359,986 | 87 |

Totals: 24 archives verified (2 per site), **397 pages per run**, **0 differing pages**, **0 differing archive digests**. Download exits: 12/12 `exit=0` in run 1 and 12/12 `exit=0` in run 2; no retries were needed and no failure classification applies.

Archive filenames contain non-ASCII characters (U+2019 in `Genius Archer’s Streaming` and `The Hottie’s Good at Football`, Thai `ตอนที่ 1`, Arabic `أصدقاء زوجة أبي`, Chinese `超人的時代` / `小小的魔王与勇者与追求大作战`, Ukrainian `Тільки я можу воскресати`). Entry names were compared as exact strings in their original order and matched byte-for-byte in every archive.

## Sites that could not be certified

None. All 12 sites are certified **L8**.

No site was L7: none showed differing entries, differing byte counts, or CDN re-encoding — the whole-archive digest matched exactly for every site, including the WebP-serving sites and `mangarama.com.ua` under its throttled `-C 2 -r 3` settings.

## Reproduction

```bash
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader
sha256sum /tmp/md-mvp-final   # 21e8d662...578d32
bash tools/mvp/download-round.sh /tmp/md-mvp-final /tmp/mvp-final/run2 docs/mvp/plan-final.csv run2
for f in /tmp/mvp-final/run1/*/*.cbz /tmp/mvp-final/run2/*/*.cbz; do
  PATH=/home/larva/.local/go/bin:$PATH go run ./tools/verify-cbz "$f" || echo "FAIL $f"
done
sha256sum /tmp/mvp-final/run1/*/*.cbz /tmp/mvp-final/run2/*/*.cbz
```

Evidence on disk (`/tmp/mvp-final/run1`, `/tmp/mvp-final/run2`) was left untouched; this run only read it.
