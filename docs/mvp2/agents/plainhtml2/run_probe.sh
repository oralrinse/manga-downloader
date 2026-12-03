#!/usr/bin/env bash
set -u
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/mvp2/agents/plainhtml2
case "$1" in
  w22)
    python3 snippet.py fixtures/w22-home.html 'a:6' 's:id=["'"'"'][^"'"'"']*chapter' 's:class=["'"'"'][^"'"'"']*chapter'
    ;;
  w5)
    python3 snippet.py fixtures/w5-home.html 'a:6' 's:id=["'"'"'][^"'"'"']*chapter' 's:class=["'"'"'][^"'"'"']*chapter'
    ;;
  hr-series)
    python3 snippet.py fixtures/hr-series.html 'a:8' 's:id=["'"'"']chapterlist' 's:class=["'"'"'][^"'"'"']*(eplister|bsx)[^"'"'"']*' 's:read/57011'
    ;;
  hr-reader)
    python3 snippet.py fixtures/hr-reader.html 'a:6' 's:class=["'"'"'][^"'"'"']*readerarea' 's:Imagenes' 's:<select'
    ;;
esac
