#!/bin/bash
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader || exit 1
for u in \
  "https://ww3.readfairytail.com/manga/edens-zero/" \
  "https://w85.thetowerofgod.com/manga/tower-of-god-chapter-653/" \
  "https://hentaireader.org/manga/57011" \
  "https://mangakakalot.fun/manga/unordinary_102" \
  "https://w14.maid-sama.com/manga/maid-sama-chapter-oneshot-special-5/" \
  "https://w22.thebeginningaftertheendmanga.com/manga/the-beginning-after-the-end-chapter-259/" \
  "https://holyscans.com.tr/manga/smac-tutkusu/" \
  "https://kitsunedawn.com/series/d212b6b9-cbab-4e95-a22d-2136e873b3ef" ; do
  echo "==== $u"
  timeout 45 python3 tools/mvp2/sweep-probe-a/inspect_site.py "$u" 2>&1 | head -40
done
