#!/usr/bin/env bash
# Download one chapter for every site in a plan CSV, one run, separate output
# directory per site. This is the reproducible "run 1" of the L7/L8 pair.
#
#   tools/mvp/download-round.sh <binary> <out-root> <plan.csv> [run-label]
#
# The plan CSV needs at least `domain` and `series_url`; an optional `chapter`
# column defaults to 1, and an optional `opts` column is appended verbatim to the
# CLI call for sites that need gentler settings (e.g. "-C 2 -r 3" for a media
# host that rate-limits at the default page concurrency). Logs land next to the
# archives as <domain>.log.
set -u

BIN="${1:?usage: download-round.sh <binary> <out-root> <plan.csv> [label]}"
OUT="${2:?missing out-root}"
PLAN="${3:?missing plan.csv}"
LABEL="${4:-run}"

cd "$(dirname "$0")/../.." || exit 1
export PATH="/home/larva/.local/go/bin:$PATH"
export CGO_ENABLED=0
PROXY="http://127.0.0.1:10808"

mkdir -p "$OUT"
echo "binary: $BIN ($(sha256sum "$BIN" | cut -d' ' -f1))"
echo "label:  $LABEL"
echo "out:    $OUT"

tail -n +2 "$PLAN" | while IFS=, read -r domain series chapter opts _rest; do
  [ -z "${domain:-}" ] && continue
  [ -z "${chapter:-}" ] && chapter=1
  dir="$OUT/$domain"
  rm -rf "$dir"
  mkdir -p "$dir"
  log="$OUT/$domain.log"
  echo "== $domain chapter $chapter ${opts:-}"
  # shellcheck disable=SC2086 # opts is an intentional flag list, never a path
  timeout 1200 "$BIN" "$series" "$chapter" -f cbz -o "$dir" \
      -c 5 -C 10 -r 1 --timeout 45s -x "$PROXY" ${opts:-} > "$log" 2>&1
  code=$?
  echo "exit=$code $domain" >> "$OUT/status.txt"
  echo "   exit=$code $(tail -1 "$log" | cut -c1-100)"
done
echo "--- status"
sort "$OUT/status.txt" 2>/dev/null | uniq
echo "--- archives"
find "$OUT" -name '*.cbz' -printf '%s %p\n' | sort -n
