# InManga fixtures

All fixtures were fetched on **2026-11-29** from the public site, anonymous
(no cookies, no login), with the Chrome user agent:

```
Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36
```

The acceptance series is **Solo nosotras dos**, identification
`d50934d1-0b30-4499-99f4-d0be440244e9`. Its feed has three chapters, in the
order the live API returns them (newest first):

| Number | Identification | Id | PagesCount | FriendlyChapterNumber |
| --- | --- | --- | --- | --- |
| 3 | `EC51D47E-2A53-4611-A33F-5F34D6FDC4B1` | 76675 | 17 | `03` |
| 2 | `B2F7E028-F211-44D6-9DA1-BC6F5A02954A` | 76677 | 26 | `02` |
| 1 | `A438C267-B282-4B27-A337-D6F21BBEE1F9` | 76678 | 32 | `01` |

| Fixture | Source URL (HTTP 200) | Live size | Fixture size | Trim |
| --- | --- | --- | --- | --- |
| `chapters.json` | `https://inmanga.com/chapter/getall?mangaIdentification=d50934d1-0b30-4499-99f4-d0be440244e9` | 1267 B | 1267 B | None. Byte-identical copy of the response body (the UTF-8 BOM added by the local save was removed), SHA-256 `f0cea27a38eed6ccfc0de756d4a93a38b1b2de42bde846f139e4f788394e9abf`. |
| `series.html` | `https://inmanga.com/ver/manga/Solo-nosotras-dos/d50934d1-0b30-4499-99f4-d0be440244e9` | 23638 B | 943 B | Kept `<title>`, the `input#Identification` hidden field, the `<h1>Solo nosotras dos</h1>` heading, the panel description, the chapter-list heading and `<div id="ChaptersContainer">` (emptied). Removed header/search/nav/sidebar, the hidden `#noSearchResultElement` anchor and the chapter-list markup, scripts and ads. `FetchTitle` only reads the first `h1`. |
| `pages.html` | `https://inmanga.com/chapter/chapterIndexControls?identification=A438C267-B282-4B27-A337-D6F21BBEE1F9` | 24189 B | 5461 B | Kept the two identical `select.PageListClass` (32 `option`s each, top and bottom navigation), one `select.ChapterListClass` (3 `option`s) and the `input#ChapterIdentification` / `input#MangaIdentification` hidden fields. Removed the second `ChapterListClass` select (3 `option`s), the page scripts, nav, ads and comments. 70 live `option` tags → 67. |
| `reader.html` | `https://inmanga.com/ver/manga/Solo-nosotras-dos/1/A438C267-B282-4B27-A337-D6F21BBEE1F9` | 21715 B | 694 B | Kept only the inline declarations `var cu`, `var pu`, `var cid` and `var mid` inside a `<script>` block, which carry the image URL template. Removed the reader markup, image container, navigation and remaining scripts. |

Notes:

- `pages.html` deliberately keeps both `PageListClass` copies (they are
  byte-identical on the live page) so a test can prove only the first one is
  read.
- `reader.html` has no `img.ImageContainer`; the live page serves its pages
  through the inline `pu` template.
- The page-1 image URL built from these fixtures
  (`https://cdn1.intomanga.com/i/m/d50934d1-0b30-4499-99f4-d0be440244e9/c/a438c267-b282-4b27-a337-d6f21bbee1f9/o/66d7eb4c-aa6b-4e0e-bb7e-58ae66897323.jpg`)
  answered `200 image/jpeg` on the same date.
- No fixture contains cookies, tokens or private data; all pages are public.
