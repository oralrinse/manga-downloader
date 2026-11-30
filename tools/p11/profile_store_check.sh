#!/usr/bin/env bash
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader || exit 1
GO=/home/larva/.local/go/bin/go
export XDG_CONFIG_HOME=/tmp/p11-cfg
rm -rf "$XDG_CONFIG_HOME"
ID=auto-mangathemesia-108read.com
echo "== store before"; "$GO" run . profiles store --json
echo "== disable"; "$GO" run . profiles disable --id "$ID" --note "P11 store persistence check" --json
echo "== store after disable"; "$GO" run . profiles store --json
echo "== enable without evidence (must fail)"; "$GO" run . profiles enable --id "$ID" --json; echo "enable_exit=$?"
echo "== restore backup"; "$GO" run . profiles store --restore-backup
echo "== store after restore"; "$GO" run . profiles store --json
