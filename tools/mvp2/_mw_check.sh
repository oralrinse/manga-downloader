#!/usr/bin/env bash
# Verify a directory of CBZ files: run verify-cbz on each and print size/sha256.
set -u
cd "$(dirname "$0")/../.."
export PATH=/home/larva/.local/go/bin:$PATH
dir="$1"
shopt -s nullglob
for f in "$dir"/*.cbz; do
  echo "== $f"
  ls -l "$f" | awk '{print "bytes", $5}'
  sha256sum "$f"
  CGO_ENABLED=0 go run ./tools/verify-cbz "$f" 2>&1 | tail -2
done
