#!/usr/bin/env bash
# One command that answers "is this tree still good?".
#
# Each step is a gate that has actually caught something in this repository:
#   gofmt        - a stray format change that would land in the next diff
#   go vet       - a broken call site (the fetchFileOnce arity break)
#   go test      - logic regressions the fake fixtures can see
#   make_sums    - documentation or manifest that no longer matches the disk
#   verify_claims- data numbers that disagree with the matrix
#   regress      - a real site that no longer produces the archived bytes
#
# usage: tools/mvp2/check.sh <binary> [out-root] [--no-regress] [--jobs N]
# Needs Go (WSL). Stops at the first failing step and prints what failed.
set -u

BIN=""
OUT=${TMPDIR:-/tmp}/mvp2-check
RUN_REGRESS=1
JOBS=4

while [ $# -gt 0 ]; do
  case "$1" in
    --no-regress) RUN_REGRESS=0; shift ;;
    --jobs) JOBS=${2:?--jobs needs a value}; shift 2 ;;
    -h|--help) sed -n '2,14p' "$0"; exit 0 ;;
    *) if [ -z "$BIN" ]; then BIN=$1; else OUT=$1; fi; shift ;;
  esac
done

[ -n "$BIN" ] || { echo "usage: check.sh <binary> [out-root] [--no-regress] [--jobs N]" >&2; exit 2; }
cd "$(dirname "$0")/../.." || exit 1
export PATH=/home/larva/.local/go/bin:$PATH

step=0
fail_step=""

run() {
  name=$1; shift
  step=$((step + 1))
  printf '\n== %d. %s\n' "$step" "$name"
  if "$@" ; then
    printf '   OK\n'
  else
    printf '   FAILED: %s\n' "$name"
    fail_step=$name
    return 1
  fi
}

check_gofmt() {
  # Only tracked Go files: docs/ carries captured fixtures and old overlay
  # snapshots that are deliberately not gofmt-clean.
  out=$(git ls-files '*.go' | xargs gofmt -l 2>/dev/null)
  if [ -n "$out" ]; then
    echo "$out"
    return 1
  fi
  return 0
}

run gofmt check_gofmt || { echo "check: stopped at $fail_step"; exit 1; }
run "go vet" go vet ./... || { echo "check: stopped at $fail_step"; exit 1; }
run "go test" go test ./... -count=1 || { echo "check: stopped at $fail_step"; exit 1; }
run "checksum manifest" python3 tools/mvp2/make_sums.py --check || { echo "check: stopped at $fail_step"; exit 1; }
run "data claims" python3 tools/mvp2/data/verify_claims.py || { echo "check: stopped at $fail_step"; exit 1; }

if [ "$RUN_REGRESS" -eq 1 ]; then
  run "site regression" bash tools/mvp2/regress.sh --jobs "$JOBS" "$BIN" "$OUT" \
    || { echo "check: stopped at $fail_step"; exit 1; }
else
  echo
  echo "== 6. site regression skipped (--no-regress)"
fi

echo
echo "check: all $step gate(s) passed"
