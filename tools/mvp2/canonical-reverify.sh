#!/usr/bin/env bash
# Re-verify the two canonical hosts that were only reachable through a redirect
# from a queue row (mangafox.fun -> mangahub.us, speed-manga.net -> speed-manga.com).
set -u
cd "$(dirname "$0")/../.." || exit 1
BIN="${1:?binary}"
OUT="${2:?out dir}"
PROXY=http://127.0.0.1:10808
mkdir -p "$OUT"

run() {
  local site="$1" url="$2" tag="$3"
  local dir="$OUT/$site-$tag"
  mkdir -p "$dir"
  timeout 600 "$BIN" "$url" 1 -f cbz -o "$dir" -c 3 -C 6 -r 2 --timeout 60s -x "$PROXY" \
    > "$OUT/$site-$tag.log" 2>&1
  echo "exit=$? $site $tag"
}

run mangahub.us "https://mangahub.us/manga/star-martial-god-technique" run1
run mangahub.us "https://mangahub.us/manga/star-martial-god-technique" run2
run speed-manga.com "https://speed-manga.com/manga/nuclear-explosion-swordsmanship-one-slash-one-kill/" run1
run speed-manga.com "https://speed-manga.com/manga/nuclear-explosion-swordsmanship-one-slash-one-kill/" run2

for site in mangahub.us speed-manga.com; do
  for f in "$OUT/$site-run1"/*.cbz "$OUT/$site-run2"/*.cbz; do
    [ -f "$f" ] || continue
    printf '%s  %s\n' "$(sha256sum "$f" | cut -d' ' -f1)" "$f"
  done
done
