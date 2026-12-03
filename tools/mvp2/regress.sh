#!/usr/bin/env bash
# Real-site regression against the release-candidate binary.
#
# For each domain the script reads the series URL, chapter and archive hash that
# the canonical raw ledgers record, downloads that chapter again, and compares
# the whole-archive sha256. The point is not "it downloaded" but "it produced the
# same bytes as the archive the matrix cites", so a silent change in extraction,
# image ordering or archive writing shows up as a mismatch.
#
# usage: tools/mvp2/regress.sh <binary> <out-root> [domain ...]
set -u

BIN=${1:?usage: regress.sh <binary> <out-root> [domain ...]}
OUT=${2:?usage: regress.sh <binary> <out-root> [domain ...]}
shift 2 || true
PROXY=${PROXY:-http://127.0.0.1:10808}
cd "$(dirname "$0")/../.." || exit 1
mkdir -p "$OUT"

# Default set: the two adapters written this round plus one representative of
# each older adapter family that the release candidate ships.
DEFAULT="manwauu.cc jjmhw.cc flash-manga.net inu-manga.net arbxcomix.com mangadrama.com"
TARGETS=${*:-$DEFAULT}

python3 - "$TARGETS" >"$OUT/plan.tsv" <<'PY'
import glob, json, sys
want = set(sys.argv[1].split())
rows = {}
for path in sorted(glob.glob("docs/site-integration/raw/downloads-*.jsonl")):
    for line in open(path, encoding="utf-8"):
        line = line.strip()
        if not line:
            continue
        rec = json.loads(line)
        # Evidence rows sometimes record the host with a www. prefix while the
        # matrix and this script use the bare domain; normalise so a lookup does
        # not silently skip a site that does have an archive.
        host = (rec.get("host") or "").lower()
        if host.startswith("www."):
            host = host[4:]
        if host in want and rec.get("cbz_sha256"):
            rows[host] = rec  # later files win: newest evidence
for host in sorted(want):
    rec = rows.get(host)
    if not rec:
        print(f"{host}\tMISSING\t\t\t")
        continue
    extra = " -r 2 --timeout 60s" if host in ("manwauu.cc", "mangarama.com.ua") else ""
    print(
        f"{host}\t{rec.get('series_url','')}\t{rec.get('chapter','1')}\t"
        f"{rec['cbz_sha256'][:16]}\t{extra}"
    )
PY

fail=0; total=0
while IFS=$'\t' read -r host url chapter want extra; do
  [ -n "$host" ] || continue
  if [ "$url" = "MISSING" ] || [ -z "$url" ]; then
    echo "SKIP $host (no recorded series_url)"
    continue
  fi
  total=$((total + 1))
  dir="$OUT/$host"
  rm -rf "$dir"; mkdir -p "$dir"
  # shellcheck disable=SC2086
  timeout 1800 "$BIN" "$url" "$chapter" -f cbz -o "$dir" -x "$PROXY" $extra \
    >"$OUT/$host.log" 2>&1
  code=$?
  cbz=$(find "$dir" -name '*.cbz' | head -1)
  if [ "$code" -ne 0 ] || [ -z "$cbz" ]; then
    echo "FAIL $host exit=$code (no archive)"
    tail -3 "$OUT/$host.log" | sed 's/^/    /'
    fail=$((fail + 1))
    continue
  fi
  got=$(sha256sum "$cbz" | cut -c1-16)
  if [ "$got" = "$want" ]; then
    echo "SAME $host $got $(stat -c%s "$cbz") B"
  else
    echo "DIFF $host got=$got want=$want ($(stat -c%s "$cbz") B)"
    fail=$((fail + 1))
  fi
done <"$OUT/plan.tsv"

echo "regression: $total checked, $fail failure(s)"
exit $((fail > 0))
