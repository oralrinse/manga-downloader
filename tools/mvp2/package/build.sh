#!/usr/bin/env bash
# Build the mvp2 release-candidate matrix from a commit, not from the worktree.
#
# Usage:
#   tools/mvp2/package/build.sh
#   REPO=/path/to/repo REV=b6180b0 OUT=/tmp/mvp2-dist tools/mvp2/package/build.sh
#
# Everything is built from a throwaway clone of $REV, so uncommitted worktree
# changes can never leak into a release binary. Binaries are written to $OUT;
# build info (go version -m) and a SHA256 manifest are written next to them.
set -euo pipefail

REPO=${REPO:-/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader}
REV=${REV:-b6180b076f94032d01f7fbd8e2a1286a15522a93}
VERSION=${VERSION:-b6180b0}
TAG=${TAG:-v1.9.1-mvp2}
SRC=${SRC:-/tmp/mvp2-src-build}
OUT=${OUT:-/tmp/mvp2-dist}
GO=${GO:-/home/larva/.local/go/bin/go}

if [ "$(readlink -f "$SRC")" = "$(readlink -f "$REPO")" ]; then
	echo "refusing to build in the source repo: SRC=$SRC" >&2
	exit 1
fi

"$GO" version
rm -rf "$SRC"
git clone -q --shared --no-checkout "$REPO" "$SRC"
git -C "$SRC" checkout -q "$REV"
echo "revision: $(git -C "$SRC" rev-parse HEAD)"
echo "worktree: [$(git -C "$SRC" status --porcelain)]"

LDFLAGS="-X github.com/elboletaire/manga-downloader/cmd.Version=$VERSION -X github.com/elboletaire/manga-downloader/cmd.Tag=$TAG"

mkdir -p "$OUT"
for target in linux/amd64 linux/arm64 windows/amd64; do
	os=${target%/*}
	arch=${target#*/}
	bin=manga-downloader
	[ "$os" = windows ] && bin=manga-downloader.exe
	mkdir -p "$OUT/$os-$arch"
	echo "== $target"
	(
		cd "$SRC"
		env CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
			"$GO" build -trimpath -tags nodynamic -ldflags "$LDFLAGS" \
			-o "$OUT/$os-$arch/$bin" .
	)
done

# verify-cbz is the release gate for every archive, so ship the tool built from
# the same commit/tags for both platforms that get downloads.
(
	cd "$SRC"
	env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "$GO" build -trimpath -tags nodynamic -o "$OUT/verify-cbz" ./tools/verify-cbz
	env CGO_ENABLED=0 GOOS=windows GOARCH=amd64 "$GO" build -trimpath -tags nodynamic -o "$OUT/verify-cbz.exe" ./tools/verify-cbz
)

{
	echo "# Embedded build information (go version -m)"
	echo "# revision $REV, Version=$VERSION, Tag=$TAG"
	echo
	for p in "$OUT"/linux-amd64/manga-downloader "$OUT"/linux-arm64/manga-downloader "$OUT"/windows-amd64/manga-downloader.exe "$OUT"/verify-cbz "$OUT"/verify-cbz.exe; do
		echo "## $p"
		"$GO" version -m "$p"
		echo
	done
} >"$OUT/build-info.txt"

(
	cd "$OUT"
	sha256sum linux-amd64/manga-downloader linux-arm64/manga-downloader windows-amd64/manga-downloader.exe verify-cbz verify-cbz.exe
) >"$OUT/sha256sums.txt"

cat "$OUT/sha256sums.txt"
