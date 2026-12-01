# komiku.org fixtures

Real bytes from komiku.org, kept small so the tests stay offline and fast.
Nothing here is synthetic: the banner's whole point is that it is a real
artwork banner, which a generated gradient would not prove.

## `banner-928x60.webp` — 2,680 B

- URL: `https://img.komiku.org/upload5/overgeared-new/350/2026-11-27/11_part2_667b21.webp`
- Page: `https://komiku.org/chapter/overgeared-new-chapter-350/` (Overgeared New, chapter 350)
- Format: WebP (`RIFF….WEBPVP8 `), 928×60
- SHA-256: `c94fc23dc03812a580d60c1283ea86132843912dd7bed7144ad1741ec4f3d6c1`
- Not uniform: it is a "KOMIKU.ORG" watermark with text on a light background,
  so `uniformImageProblem` reports nothing and only the shape rule can skip it.

Captured on 2026-12-01 during the P16 investigation, from the failing CLI run
that reported:

    image validation failed for .../11_part2_667b21.webp:
    placeholder-sized image (928x60, minimum edge 64 px)
    (HTTP 200, content-type "image/webp", 2680 bytes, head 52494646…56503820)

That error used to abort the whole chapter. With the banner-shape rule the
same bytes are classified `ErrAdStrip` and skipped.

## `page-445x640.jpg` — 76,285 B

- Source: `komiku-org-f1c8e8198f9e.cbz` entry `038.jpg`, from
  `H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\p16-20261201\`
  (Kingdom chapter 1, downloaded from komiku.org on 2026-12-01 and verified by
  `tools/verify-cbz`).
- Format: JPEG (`ff d8 ff e0`), 445×640
- SHA-256: `84291b91a2180dcd1f6be7040080d8c4a6a43a67087f9e29d6f6c04e4576db86`

It is the negative case: an ordinary portrait page from the same site must
keep passing validation, so the banner rule cannot be tightened into a
false-positive machine.
