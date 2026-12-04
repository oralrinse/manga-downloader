#!/usr/bin/env bash
# Real-site regression against a built binary.
#
# For each domain the script reads the series URL, chapter and archive hash that
# the canonical raw ledgers record, downloads that chapter again, and compares
# the whole-archive sha256. The point is not "it downloaded" but "it produced the
# same bytes as the archive the matrix cites", so a silent change in extraction,
# image ordering or archive writing shows up as a mismatch.
#
# The default set is one representative per adapter family, because a shared
# parser change (tcb chapters, Flight payloads, PlainHTML image joins) can break
# families that the unit tests only ever see as fixtures. A domain that is in the
# default set but has no evidence row is a SKIP, and a SKIP is a failure unless
# --allow-skip is passed: a gate that silently skips is not a gate.
#
# usage: tools/mvp2/regress.sh [--jobs N] [--family NAME] [--allow-skip] [--list]
#                              <binary> <out-root> [domain ...]
set -u

ALLOW_SKIP=0
JOBS=1
FAMILY=""
LIST_ONLY=0

while [ $# -gt 0 ]; do
  case "$1" in
    --allow-skip) ALLOW_SKIP=1; shift ;;
    --family) FAMILY=${2:?--family needs a value}; shift 2 ;;
    --jobs) JOBS=${2:?--jobs needs a value}; shift 2 ;;
    --list) LIST_ONLY=1; shift ;;
    --) shift; break ;;
    *) break ;;
  esac
done

if [ "$LIST_ONLY" -eq 0 ] && [ $# -lt 2 ]; then
  echo "usage: regress.sh [--jobs N] [--family NAME] [--allow-skip] [--list]" >&2
  echo "                  <binary> <out-root> [domain ...]" >&2
  exit 2
fi

BIN=${1:-}
OUT=${2:-}
[ "$LIST_ONLY" -eq 1 ] || shift 2 || true
PROXY=${PROXY:-http://127.0.0.1:10808}
cd "$(dirname "$0")/../.." || exit 1
[ "$LIST_ONLY" -eq 1 ] || mkdir -p "$OUT"

# One site per adapter family. Extend this when a new adapter family lands; the
# script fails loudly if a named site has no evidence row, which is the signal
# that the family was never archived and therefore cannot be regression-tested.
DEFAULT="manwauu.cc jjmhw.cc flash-manga.net inu-manga.net asuratoons.info \
readfairytail.com webtoonoku.org tonarinoyj.jp hentaimanga.me manhwabuddy.com \
mangadrama.com zazamanga.com komiku.org mangaread.org"

TARGETS=${*:-$DEFAULT}

PLAN=$OUT/plan.tsv
[ "$LIST_ONLY" -eq 1 ] && PLAN=$(mktemp)

python3 - "$TARGETS" "$FAMILY" <<'PY' >"$PLAN"
import glob, json, sys
want = set(sys.argv[1].split())
family = (sys.argv[2] if len(sys.argv) > 2 else "").lower()
# Hosts whose ledger rows are ambiguous: several archived series under one host,
# or an older schema with no chapter field. Pinning them keeps the gate honest -
# the expected bytes belong to one named chapter instead of "whatever this host
# was archived with last".
PINNED = {
    # MangaReader declarative profile family. komiku.org has four archived
    # series, so newest-wins would pair one series URL with another's hash.
    "komiku.org": (
        "https://komiku.org/manga/kingdom/",
        "1",
        "f1c8e8198f9e7861",
        "profile-mangareader",
    ),
    # Declarative Madara profile family. The p14..p18 rows carry no chapter
    # field, so chapter 1 is pinned with the hash that archive produced.
    "mangaread.org": (
        "https://mangaread.org/manga/kukuku-he-is-the-weakest-of-the-four-heavenly-kings-",
        "1",
        "24343f730877aa2c",
        "profile-madara",
    ),
}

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
        if rec.get("cbz_sha256"):
            rows[host] = rec  # later files win: newest evidence
for host in sorted(want):
    pin = PINNED.get(host)
    if pin:
        url, chapter, sha, adapter = pin
        if family and family not in adapter:
            print(f"{host}\tFILTERED\t\t\t\t")
            continue
        print(f"{host}\t{url}\t{chapter}\t{sha}\t\t{adapter}")
        continue
    rec = rows.get(host)
    if not rec:
        print(f"{host}\tMISSING\t\t\t\t")
        continue
    adapter = (rec.get("adapter") or "").lower()
    if family and family not in adapter:
        print(f"{host}\tFILTERED\t\t\t\t")
        continue
    # Every row gets the same retry budget: a dropped page is a network fact,
    # and the comparison is on the archive hash, so retrying cannot hide a real
    # regression. manwauu.cc needs a longer timeout on top of that.
    extra = " -r 3 --timeout 3m"
    if host in ("manwauu.cc", "mangarama.com.ua"):
        extra = " -r 2 --timeout 60s"
    print(
        f"{host}\t{rec.get('series_url','')}\t{rec.get('chapter','1')}\t"
        f"{rec['cbz_sha256'][:16]}\t{extra}\t{adapter}"
    )
PY

if [ "$LIST_ONLY" -eq 1 ]; then
  cat "$PLAN"
  exit 0
fi

fail=0; total=0; skipped=0

run_one() {
  host=$1; url=$2; chapter=$3; want=$4; extra=$5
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
    return 1
  fi
  got=$(sha256sum "$cbz" | cut -c1-16)
  if [ "$got" = "$want" ]; then
    echo "SAME $host $got $(stat -c%s "$cbz") B"
    return 0
  fi
  echo "DIFF $host got=$got want=$want ($(stat -c%s "$cbz") B)"
  return 1
}

while IFS=$'\t' read -r host url chapter want extra _adapter; do
  [ -n "$host" ] || continue
  if [ "$url" = "FILTERED" ]; then
    continue
  fi
  if [ "$url" = "MISSING" ] || [ -z "$url" ]; then
    echo "SKIP $host (no recorded series_url)"
    skipped=$((skipped + 1))
    continue
  fi
  total=$((total + 1))
  run_one "$host" "$url" "$chapter" "$want" "$extra" &
  while [ "$(jobs -rp | wc -l)" -ge "$JOBS" ]; do
    wait -n 2>/dev/null || true
  done
done <"$PLAN"
wait

# run_one's exit codes are lost through `wait`, so re-derive the verdict from the
# archives it left behind: an archive that exists but whose sha differs is still
# a DIFF, and a missing archive is a FAIL.
while IFS=$'\t' read -r host url chapter want extra _adapter; do
  [ -n "$host" ] || continue
  [ "$url" = "MISSING" ] && continue
  [ "$url" = "FILTERED" ] && continue
  cbz=$(find "$OUT/$host" -name '*.cbz' 2>/dev/null | head -1)
  if [ -z "$cbz" ]; then
    fail=$((fail + 1))
    continue
  fi
  got=$(sha256sum "$cbz" | cut -c1-16)
  [ "$got" = "$want" ] || fail=$((fail + 1))
done <"$PLAN"

if [ "$ALLOW_SKIP" -eq 0 ] && [ "$skipped" -gt 0 ]; then
  fail=$((fail + skipped))
  echo "gate: $skipped site(s) skipped; pass --allow-skip to accept that"
fi

echo "regression: $total checked, $fail failure(s), $skipped skipped"
exit $((fail > 0))
