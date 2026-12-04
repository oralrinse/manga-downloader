# This candidate (`d186901`)

## What changed since `119734f`

One behavioural change, in the image validator: a fully opaque solid page whose
every sampled channel is at or above 240 is kept as a legitimate blank page
instead of being refused as a site-side placeholder. Everything else is
documentation.

## Windows/amd64, native run of the shipped name

Fresh folder holding only `manga-downloader-windows-amd64.exe` and
`verify-cbz.exe`, throwaway `USERPROFILE`, proxy `http://127.0.0.1:10808`:

| step | command | result |
|---|---|---|
| version | `.\manga-downloader-windows-amd64.exe --version` | exit 0, `Version: d186901 (v1.9.9-mvp2)` |
| download | `.\manga-downloader-windows-amd64.exe https://ww9.readfairytail.com/manga/fairy-tail/ 1 -f cbz -o .\out -x http://127.0.0.1:10808` | exit 0, `Selected 1 of 551 listed chapter(s): 1`, saved `Fairy Tail 1 - Fairy Tail Chapter 1.cbz` |
| verify | `.\verify-cbz.exe .\out\Fairy Tail 1 - Fairy Tail Chapter 1.cbz` | exit 0, `OK` |
| hash | `Get-FileHash -Algorithm SHA256` | `D15A6FED932A75A709CCF7EBC61CF5EC3454DD57741E55DDAAC1FF0E652F1186` |

That sha256 is the same archive the Linux build produced twice in the evidence
run, so the shipped Windows binary reproduces the fixed behaviour byte for byte.

This chapter is the whole point of the candidate: before the change it exited 1
with `page 2: image validation failed … uniform-colour placeholder image`,
because the chapter contains one plain white page.

## Not exercised on this candidate

- linux/arm64: built and statically linked, **not executed** — no aarch64
  hardware and no qemu/binfmt handler on this machine.
- The 41-check Windows matrix and the 13-case edge matrix were run against
  `9e4a74a` and `119734f`; this candidate differs only in `downloader/validate.go`
  and documentation, so a spot check of the affected path plus the regression set
  was judged sufficient. `tools/mvp2/regress.sh` on the six-site default set:
  6 checked, 0 failures, byte-identical.
