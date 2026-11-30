# grabber/testdata/fanfox

Real captures from `fanfox.net`, copied from the S-FANFOX squad evidence
(`docs/site-integration/squads/fanfox.net/fixtures/`) so the adapter tests run
against the site's actual markup instead of synthetic strings.

| file | source URL | captured | sha256 |
|---|---|---|---|
| `series.html` | `https://fanfox.net/manga/tomie/` (via the squad's proxied recon) | 2026-11-29 | `aff24895eed936fd7337c84388b6f6d7341da66022939d1f9e0925635e791409` |
| `parked.html` | `https://fanfox.net/manga/one_piece/` direct egress: `302 → http://parking.fanfox.net/`, final 1,606 B splash | 2026-11-29 | `a5520a3bb59a35753fc5f2632ba941afe190b03b0e32757be06722f56d28a82c` |

Notes:

- `series.html` is trimmed (it keeps `#chapterlist`, 32 `p.title3` rows and the
  `.detail-info-right-title-font` title) but not edited: every tag is the site's.
- `parked.html` is the whole page; it has no `#chapterlist` and no title node,
  which is exactly what the adapter must turn into a clear error instead of
  "0 chapters".
- Both files contain no cookies, tokens or user data. `isAdult` is set by the
  adapter at runtime, not stored here.
