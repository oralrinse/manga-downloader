#!/usr/bin/env bash
# P25.1: re-verify the three adult LIVE sites that the P24 sweep discovered and
# then excluded. Two independent downloads of one chapter each, seven days of
# evidence replaced by fresh evidence from the current HEAD build.
#
# Usage: adult-reverify.sh <binary> <out-root>
set -u

cd "$(dirname "$0")/../.." || exit 1
export PATH=/home/larva/.local/go/bin:$PATH
export CGO_ENABLED=0

BIN=${1:-/tmp/md-p25}
OUT=${2:-/tmp/p25}
PROXY=http://127.0.0.1:10808
ROUND=p25-20261203

mkdir -p "$OUT/run1" "$OUT/run2" "$OUT/verify" "$OUT/evidence-p24"

# Preserve the P24 originals before /tmp is ever cleared.
cp -n /tmp/p24/fq/out/hentai1.io/*.cbz "$OUT/evidence-p24/" 2>/dev/null
cp -n /tmp/p24/fq/out/nhentaiyaoi.com/*.cbz "$OUT/evidence-p24/" 2>/dev/null
cp -n /tmp/p24/fq/out/yurionair.top/*.cbz "$OUT/evidence-p24/" 2>/dev/null

SITES="hentai1.io|https://hentai1.io/manga/heart-pounding-s-matching/
nhentaiyaoi.com|https://nhentaiyaoi.com/manga/saishi-ga-shinko-taisho-kara-choai-o-ukeru-hanashi/
yurionair.top|https://yurionair.top/manga/sunstone-stjepan-sejic/"

echo "$SITES" | while IFS='|' read -r site url; do
  [ -z "$site" ] && continue
  for run in run1 run2; do
    dir="$OUT/$run/$site"
    mkdir -p "$dir"
    echo "=== $site $run ==="
    timeout 900 "$BIN" "$url" 1 -f cbz -o "$dir" -x "$PROXY" \
      > "$OUT/log-$site-$run.txt" 2>&1
    echo "exit=$? for $site $run"
  done
done

echo "=== verify + hash ==="
{
  for site in hentai1.io nhentaiyaoi.com yurionair.top; do
    for run in run1 run2; do
      dir="$OUT/$run/$site"
      for f in "$dir"/*.cbz; do
        [ -e "$f" ] || { echo "MISSING $f"; continue; }
        sha256sum "$f"
      done
      /home/larva/.local/go/bin/go run ./tools/verify-cbz "$dir"/*.cbz 2>&1 | sed "s|^|$site $run |"
    done
  done
} > "$OUT/verify-report.txt" 2>&1

cat "$OUT/verify-report.txt"
