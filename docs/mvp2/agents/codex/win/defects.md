# Real defects found

## 1. `search` rejects the product proxy flag

Reproduction: `& $exe search '女友是触手怪' --site zaimanhua -x http://127.0.0.1:10808`

Expected: search uses the root help's proxy (`used for all requests`).

Actual: exit 1 — `Error: unknown shorthand flag: 'x' in -x`.

## 2. Illegal filename-template characters are not sanitized on Windows

Reproduction: `& $exe -x http://127.0.0.1:10808 -o <temp> -t '{{.Series}} 😀 :*? {{.Number}}' $url 1`

Expected: sanitize `:`, `*`, `?`, or reject before downloading without residue.

Actual: exit 1 — rename fails with `The parameter is incorrect`; a zero-byte `.女友是触手怪 😀 ` remains.

## Non-product mismatch

The requested frozen evidence reference was 285 rows / 218 LIVE / 211 L8. The read-only working-tree CSV had advanced to 286 / 219 / 212. This failed the baseline check but is input drift, not a downloader defect.
