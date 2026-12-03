#!/usr/bin/env bash
set -u
echo "== URLs =="
grep -aoE 'https?://[^"'"'"' ]{4,140}' /tmp/reader-blob.js | sort -u | head -60
echo "== keyword tokens =="
grep -aoE '(ajax|api|reader|page|img|json|src|url|fetch|read)[A-Za-z0-9_./?=&%-]{0,90}' /tmp/reader-blob.js | sort -u | head -100
echo "== tail =="
tail -c 4000 /tmp/reader-blob.js
