#!/usr/bin/env bash
# P25.1 adult rediscovery re-verification.
#
# Agent A found seven additional adult sites that are live and downloadable but
# that neither the inventory nor the matrix ever recorded (all of them are
# nsfw=1 DB rows the old candidate filters threw away).  This script re-runs
# chapter 1 of each site twice from one clean build so the promotion step has
# two independent archives per site and can award L8 on whole-archive equality.
#
# Usage: tools/p25/rediscovery-reverify.sh <binary> <run1-root> <run2-root>
set -u

cd "$(dirname "$0")/../.." || exit 1
export PATH=/home/larva/.local/go/bin:$PATH
export CGO_ENABLED=0

BIN=${1:?binary}
RUN1=${2:?run1 root}
RUN2=${3:?run2 root}
PROXY=http://127.0.0.1:10808

mkdir -p "$RUN1" "$RUN2"

# site|series url  (series URLs from docs/p25/agents/a/rediscovery.csv)
SITES=(
  "allporncomic.io|https://allporncomic.io/manga/2021-swimsuit-edition/"
  "apollcomics.es|https://apollcomics.es/manga/amorios-en-clase/"
  "hentai-scantrad.org|https://hentai-scantrad.org/manga/27585/"
  "klikmanga.org|https://klikmanga.org/manga/becoming-necromancer-god-through-a-skeleton-clone/"
  "mangacrazy.net|https://mangacrazy.net/manga/boarding-diary-uncensored-fan-edition/"
  "mangaforfree.net|https://mangaforfree.net/manga/a-turning-point/"
  "mangamaniacs.org|https://mangamaniacs.org/manga/corrosive/"
)

for entry in "${SITES[@]}"; do
  site=${entry%%|*}
  url=${entry#*|}
  for pass in 1 2; do
    case $pass in 1) out=$RUN1/$site ;; 2) out=$RUN2/$site ;; esac
    mkdir -p "$out"
    echo "==> $site run$pass" >&2
    timeout 900 "$BIN" -x "$PROXY" -r 1 -o "$out" "$url" 1 >"$out.log" 2>&1
    echo "exit=$?" >>"$out.log"
  done
done

echo "==> sha256" >&2
for entry in "${SITES[@]}"; do
  site=${entry%%|*}
  echo "$site"
  sha256sum "$RUN1/$site"/*.cbz "$RUN2/$site"/*.cbz 2>/dev/null | sed 's/  .*\//  /'
done | tee /tmp/p25-rediscovery-sha.txt
