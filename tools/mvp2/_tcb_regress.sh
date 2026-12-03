#!/usr/bin/env bash
# Regression: re-download one chapter of Tcb LIVE sites recorded in the raw
# ledgers and print pages/bytes/sha, so the new missing-page guard can be
# compared against the recorded evidence instead of against a memory of it.
#
# Usage: bash tools/mvp2/_tcb_regress.sh [binary] [out-dir] [domain ...]
set -u
cd "$(dirname "$0")/../.."
bin="${1:-/tmp/md3}"
out="${2:-/tmp/tcb-regress}"
shift 2 2>/dev/null || true
proxy="http://127.0.0.1:10808"
rm -rf "$out"; mkdir -p "$out"

plan="$out/plan.txt"
python3 - "$@" > "$plan" <<'PY'
import glob, json, sys
want = set(sys.argv[1:])
seen = set()
for path in sorted(glob.glob("docs/site-integration/raw/downloads-*.jsonl")):
    for line in open(path, encoding="utf-8"):
        line = line.strip()
        if not line:
            continue
        row = json.loads(line)
        if row.get("kind") != "download" or row.get("status") != "LIVE":
            continue
        if row.get("adapter") != "tcb":
            continue
        host = row.get("host", "")
        if not host or host in seen:
            continue
        if want and host not in want:
            continue
        seen.add(host)
        print("%s|%s" % (host, row["series_url"]))
PY

count=0
while IFS='|' read -r domain url; do
  [ -z "$domain" ] && continue
  count=$((count + 1))
  echo "== $domain"
  timeout 900 "$bin" "$url" 1 -f cbz -o "$out/$domain" -x "$proxy" -C 4 -r 1 2>&1 | tail -2
  for f in "$out/$domain"/*.cbz; do
    [ -e "$f" ] || continue
    python3 - "$f" <<'PY'
import sys, zipfile, hashlib, os
p = sys.argv[1]
z = zipfile.ZipFile(p)
pages = [n for n in z.namelist() if not n.endswith("/")]
print("  pages=%d bytes=%d sha=%s" % (len(pages), os.path.getsize(p), hashlib.sha256(open(p, "rb").read()).hexdigest()[:16]))
PY
  done
  [ "$count" -ge "${LIMIT:-4}" ] && break
done < "$plan"
