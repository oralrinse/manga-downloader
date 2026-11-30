#!/usr/bin/env python3
"""Update final-report.md statistics to the 29-LIVE state."""
from pathlib import Path

p = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/site-integration/final-report.md")
s = p.read_text(encoding="utf-8")

pairs = [
    ("| 2 | 实际去重网站数（参与测试） | 89 |", "| 2 | 实际去重网站数（参与测试） | 88 |"),
    ("| 3 | 已测试网站数 | 89 |", "| 3 | 已测试网站数 | 88 |"),
    ("| 6 | 其他识别失败（无适配器匹配/证书失效） | 15 |", "| 6 | 其他识别失败（无适配器匹配/证书失效） | 14 |"),
    ("| 9 | 章节目录完整解析 | 27 |", "| 9 | 章节目录完整解析 | 29 |"),
    ("| 10 | 图片解析成功 | 27 |", "| 10 | 图片解析成功 | 29 |"),
    ("| 11 | 实际图片下载成功（退出码 0） | 27 |", "| 11 | 实际图片下载成功（退出码 0） | 29 |"),
    ("| 12 | CBZ 完整验证（独立 verify-cbz） | 27 |", "| 12 | CBZ 完整验证（独立 verify-cbz） | 29 |"),
    ("| 13 | **LIVE_DOWNLOAD_VERIFIED** | **27** |", "| 13 | **LIVE_DOWNLOAD_VERIFIED** | **29** |"),
    (
        "状态分布：`LIVE_DOWNLOAD_VERIFIED 27 / PARTIAL 1 / IDENTIFIED 41 / UNREACHABLE 20`；",
        "状态分布：`LIVE_DOWNLOAD_VERIFIED 29 / PARTIAL 1 / IDENTIFIED 39 / UNREACHABLE 19`；",
    ),
    (
        "错误分布：`E18 41 / E03 20 / E08 1`；回归：**32/32 通过**；",
        "错误分布：`E18 41 / E03 20 / E08 1`；回归：**35/35 通过**；",
    ),
    ("## 三、通过的站点（27 个去重站点，矩阵直接生成）", "## 三、通过的站点（29 个去重站点，矩阵直接生成）"),
    (
        "所有 sha256 全值与命令见 `raw/downloads.jsonl`；**32 条回归记录**见 `raw/regression.jsonl`。",
        "所有 sha256 全值与命令见 `raw/downloads.jsonl`；**35 条回归记录**见 `raw/regression.jsonl`。",
    ),
    (
        "1. **能可靠下载的站点从 24 增加到 27**（本轮新增 leercapitulo、rizz、mangaeclipse 三个站点；前两者是真实缺陷修复，",
        "1. **能可靠下载的站点从 24 增加到 29**（本轮新增 leercapitulo、rizz、mangaeclipse、fanfox、mangaball 五个站点；前两者是真实缺陷修复，",
    ),
    (
        '   后者证明"零代码 + 正确的适配器顺序判断"也能交付）。累计从最初的 1 个（mangadex 结构验证）到 27 个有 CBZ 证据。',
        '   后三者分别证明"零代码 + 正确的适配器顺序判断"、"现有适配器的错误真实性加固"与"整站 API 迁移重写"都能交付）。累计从最初的 1 个（mangadex 结构验证）到 29 个有 CBZ 证据。',
    ),
]

for old, new in pairs:
    if old not in s:
        raise SystemExit(f"missing: {old[:70]}")
    s = s.replace(old, new, 1)

p.write_text(s, encoding="utf-8")
print("stats updated")
