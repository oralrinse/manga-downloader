#!/usr/bin/env python3
"""One-off: add the two adapters added in MVP-2 to SUPPORTED_SITES.md."""
import pathlib

REPO = pathlib.Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader")
path = REPO / "SUPPORTED_SITES.md"
text = path.read_text(encoding="utf-8")

anchor = (
    "| mycomic.com | `mycomic.go` | 我的漫畫，系列页自己的章节表 = 唯一 Alpine "
    "`chapters:[{id,title}]` JSON（其余 `<a>` 是跨站「最新更新」噪音）；读者页 "
    "`img[x-ref=page-N]`，图在 biccam.com CDN 需 mycomic.com Referer |\n"
)
assert anchor in text, "mycomic row not found"

rows = (
    "| jjmhw.cc / jjmhw2.top / mxshm.top / mxs12.cc / ikanhm.top | `jjmhw.go` | "
    "久久漫畫，系列 `/book/<id>`、章节 `/chapter/<id>`，图在 `www.jjmhw13.one`；"
    "五个域名同一内容源（同一 CBZ sha256，已记为 MIRROR），内联广告条自动剔除 |\n"
    "| manwauu.cc / manwadz.cc / manwali.cc / mwuu.cc / manwari.cc | `manwa.go` | "
    "漫蛙 MANWA，公开 JSON API（`page`/`page_size`/`image_source`），响应 AES-256-CBC "
    "解密后为 WebP；章节表带 `isVip`，付费章不做绕过 |\n"
)

text = text.replace(anchor, anchor + rows, 1)

note_anchor = "## 站点专属 grabber（独立抓取逻辑）\n"
assert note_anchor in text
text = text.replace(
    note_anchor,
    note_anchor
    + "\n> 本表是人工维护的说明；`manga-downloader sites` 才是权威目录，"
    "它由验证矩阵生成，带内容分级、语言、搜索/下载能力与证据等级。\n",
    1,
)
path.write_text(text, encoding="utf-8")
print("SUPPORTED_SITES.md updated")
