#!/usr/bin/env bash
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader || exit 1
GO=/home/larva/.local/go/bin/go
export XDG_CONFIG_HOME=/tmp/p11-cfg
echo "== disable second profile"
"$GO" run . profiles disable --id auto-madara-1manhwa.com --note "second decision" --json
ls -la "$XDG_CONFIG_HOME/manga-downloader"
echo "== store now"; "$GO" run . profiles store --json
echo "== restore"; "$GO" run . profiles store --restore-backup
echo "== store after restore"; "$GO" run . profiles store --json
