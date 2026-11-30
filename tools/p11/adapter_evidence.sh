#!/usr/bin/env bash
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader || exit 1
grep -o 'ID: "[a-z0-9-]*"' grabber/registry.go | sed 's/ID: //;s/"//g' | while read -r id; do
  f="grabber/${id}_test.go"
  if [ -f "$f" ]; then
    if grep -q httptest "$f"; then
      echo "$id FIXTURE"
    else
      echo "$id UNIT"
    fi
  else
    echo "$id STATIC"
  fi
done
