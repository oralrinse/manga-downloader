# downloader/testdata

Real page images used by `downloader/validate_test.go` and the image checks in
`tools/verify-cbz`.

| file | bytes | sha256 | provenance |
|---|---|---|---|
| `page.webp` | 88,478 | `d63b1dfe9e5ca1fc352f46c21bd7bcda88918ef90920fded75f873ce76566ae6` | `情绪病 1-9999 - bundle.original.cbz` → `Chapter 0053 (2)/001.webp` (800×1019). The CBZ is the catalogue artifact in the repository root, sha256 `2ef4af3dae23870c6c68daaa25b184eab493f3c7fa28e567051f82525dae0d3f`, 1,160,074,422 B; the testdata file is byte-identical to that entry (verified 2026-11-30). |
| `page.avif` | 68,714 | see `sha256sum` | Generated locally from the same synthetic gradient as the other tests (`R=x*7, G=y*11, B=x^y`, 640×960) with `github.com/gen2brain/avif` `avif.Encode(..., Quality: 60, Speed: 10)`. Not a scraped page — it exists so the AVIF branch has a real, decodable AVIF with page dimensions. |
| `tiny.webp` | 2,562 | see `sha256sum` | 64×64 tiny image. Kept as a **rejection** fixture: `TestValidateImageRejectsPlaceholders` expects `placeholder-sized image`. |
| `tiny.avif` | 340 | see `sha256sum` | 32×32 tiny AVIF, same rejection role. |

Do not regenerate `page.webp` from the CBZ at test time — the CBZ is not part of
the repository (it is gitignored), the fixture is. The sha256 above is what ties
the two together.
