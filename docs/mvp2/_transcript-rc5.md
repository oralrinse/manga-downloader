Clean environment (empty `HOME=/tmp/cleanhome5`, `env -i`, cwd `/tmp/clean5`):

| step | command | result |
|---|---|---|
| version | `manga-downloader --version` | `Version: af36414 (v1.9.4-mvp2)`, exit 0 |
| site directory | `manga-downloader sites` | table prints; `292 site(s) · verified 210 · historical 22 · identified 16 · blocked 24 · unreachable 20` |
| download | `manga-downloader "https://webtoonoku.org/manhwa/martial-peak/" 1 -f cbz -o dl -x http://127.0.0.1:10808` | exit 0, `Selected 1 of 3839 listed chapter(s): 1`, `Martial Peak 1 - Ch 1.cbz`, sha256 `97c5e5b2c0aa3289…` — the same archive recorded in round `mvp2b-20261203` |
| verify | `verify-cbz "dl/Martial Peak 1 - Ch 1.cbz"` | `OK`, exit 0 |
| config written | `ls /tmp/cleanhome5` | 0 entries — nothing was written outside the output directory |

Not exercised on this candidate: Windows native run (the previous candidate's
native run is recorded in §12 and the Windows binary is hash-identical in
behaviour only by rebuild), arm64 execution (no arm64 hardware on this machine;
the ARM binary is build-only and `file(1)` reports a statically linked aarch64
ELF), profile authentication, and the BAC browser path.
