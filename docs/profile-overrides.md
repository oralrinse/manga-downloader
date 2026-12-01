# Profile overrides

`profile/data/profiles-v1.json.gz` is generated from the upstream rule
repositories (Keiyoushi / KotatsuApp). It is not edited by hand: a site fix
found during live verification cannot be written back into that generator, and
regenerating would drop it again.

`profile/data/overrides-v1.json` is the reviewable place for those fixes. It is
compiled into the binary, applied to the embedded bundle at load time, and each
entry must name a `profile_id` that exists in the bundle — an unknown or
misspelled id is a hard error, not a silent no-op.

Precedence, lowest to highest:

1. `profiles-v1.json.gz` (generated bundle)
2. `data/overrides-v1.json` (this file, ships with the binary)
3. `~/.config/manga-downloader/profiles.json` (the local overlay)

An override may set `selectors` and/or `limits`; a field it does not set keeps
the bundled value. Merging is field by field, so an override that sets only
`max_chapters` cannot zero `max_images` (a zero there makes `profiles activate`
reject every image URL, since that path does not re-normalise limits). Numbers
therefore cannot be reset to zero by an override: omit them, or put a small
positive value in the generated bundle instead.

## What an override does not do

It does not enable the profile. Enabling stays an explicit, evidenced decision
(`profiles verify` → `profiles enable`), so a fresh checkout still downloads
nothing through a profile until an operator runs that workflow. The override
only makes sure the selectors it verifies against are the ones that work.

## Current entries

### auto-mangareader-komiku.org

komiku.org renders its chapter list as a schema.org table
(`#Daftar_Chapter tr[itemprop="itemListElement"]`) and its reader pages inside
`#Baca_Komik` with `img.ww`. The MangaReader family defaults (`#chapterlist >
ul > li`, `#readerarea img`) match nothing on that theme, so the profile
reported "no chapters found" even though the markup is fully server-rendered.

`max_chapters` is raised to 2000 because one-piece lists 1219 rows and the
stock cap of 1000 silently keeps the newest 1000, dropping the oldest chapters
(the table runs newest first).

Reproducing a komiku.org download from a clean checkout:

```bash
profiles verify --id auto-mangareader-komiku.org \
  --url https://komiku.org/manga/kingdom/ --evidence /tmp/verify.json

profiles enable --id auto-mangareader-komiku.org \
  --authorization not-required --verification live-verified \
  --evidence /tmp/authorization.md --verification-evidence /tmp/verify.json

manga-downloader -o /tmp/komiku "https://komiku.org/manga/kingdom/" 890
```

Verified on 2026-12-01: 896 chapters parsed, chapter 1 = 56 JPEG pages,
chapter 890 = 20 WebP pages, both CBZs pass `tools/verify-cbz`, and the same
chapter 890 archive (sha256 `a9cf10d1c458fd47…`) is produced from an empty
`XDG_CONFIG_HOME` after the two commands above.

## Adding an entry

1. Verify the site with `profiles verify` and record what the real page needs.
2. Add the smallest override that makes it correct (do not copy a whole
   selector set from the overlay).
3. Write the `reason` and `source` fields: a future reader has to know which
   live evidence justified the change.
4. `go test ./profile/` — the embedded bundle test asserts the entry applies
   and that the file decodes with unknown fields rejected.
