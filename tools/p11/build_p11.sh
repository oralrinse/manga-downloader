#!/usr/bin/env bash
set -e
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader || exit 1
GO=/home/larva/.local/go/bin/go
mkdir -p dist/p11
export CGO_ENABLED=0
build() {
  os=$1; arch=$2; out=$3
  GOOS=$os GOARCH=$arch "$GO" build -tags nodynamic -trimpath -ldflags "-s -w" -o "dist/p11/$out" .
  echo "$out $(stat -c %s "dist/p11/$out")"
}
build windows amd64 manga-downloader-windows-amd64.exe
build linux amd64 manga-downloader-linux-amd64
build linux arm64 manga-downloader-linux-arm64
cd dist/p11
sha256sum manga-downloader-windows-amd64.exe manga-downloader-linux-amd64 manga-downloader-linux-arm64 > SHA256SUMS.txt
cat SHA256SUMS.txt
