#!/usr/bin/env bash
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader || exit 1
grep -o 'ID: "[a-z0-9-]*"' grabber/registry.go | sed 's/ID: //;s/"//g' | while read -r id; do
  f="grabber/${id}_test.go"
  case "$id" in plain-html-browser) type=PlainHTMLBrowser ;; plain-html) type=PlainHTML ;; *) type="" ;; esac
  if [ -z "$type" ]; then
    type=$(grep -o "New[A-Za-z0-9]*" "grabber/${id}.go" 2>/dev/null | head -1 | sed 's/^New//')
  fi
  if [ -z "$type" ]; then
    type=$(grep -io "$(echo "$id" | tr -d '-')" grabber/registry.go | head -1)
  fi
  hits=$(grep -l "$type" grabber/*_test.go 2>/dev/null | wc -l)
  if [ -f "$f" ] && grep -q httptest "$f"; then
    echo "$id FIXTURE $type"
  elif [ "$hits" -gt 0 ]; then
    echo "$id UNIT $type"
  else
    echo "$id STATIC $type"
  fi
done
