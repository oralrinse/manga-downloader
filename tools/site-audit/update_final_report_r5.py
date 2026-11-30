#!/usr/bin/env python3
"""Update docs/site-integration/final-report.md to the round-5 (33 LIVE) state.

Idempotent-ish: every replacement asserts its match count so a silent drift fails loudly.
Run from the repo root.
"""
from pathlib import Path

P = Path("docs/site-integration/final-report.md")
text = P.read_text(encoding="utf-8")


def sub(old: str, new: str, count: int = 1) -> None:
    global text
    got = text.count(old)
    if got != count:
        raise SystemExit(f"expected {count} occurrence(s), found {got}: {old[:70]!r}")
    text = text.replace(old, new)


# --- section 2: 15 statistics -------------------------------------------------
sub("| 7 | 适配器识别成功 | 60 |", "| 7 | 适配器识别成功 | 59 |")
sub("| 9 | 章节目录完整解析 | 29 |", "| 9 | 章节目录完整解析 | 33 |")
sub("| 10 | 图片解析成功 | 29 |", "| 10 | 图片解析成功 | 33 |")
sub("| 11 | 实际图片下载成功（退出码 0） | 29 |", "| 11 | 实际图片下载成功（退出码 0） | 33 |")
sub("| 12 | CBZ 完整验证（独立 verify-cbz） | 29 |", "| 12 | CBZ 完整验证（独立 verify-cbz） | 33 |")
sub("| 13 | **LIVE_DOWNLOAD_VERIFIED** | **29** |", "| 13 | **LIVE_DOWNLOAD_VERIFIED** | **33** |")
sub(
    "状态分布：`LIVE_DOWNLOAD_VERIFIED 29 / PARTIAL 1 / IDENTIFIED 39 / UNREACHABLE 19`",
    "状态分布：`LIVE_DOWNLOAD_VERIFIED 33 / PARTIAL 1 / IDENTIFIED 35 / UNREACHABLE 19`",
)

# --- section 3: new LIVE rows -------------------------------------------------
anchor = "| danke.moe | Guya（矩阵原判为探针假象） | 2 / 5 | 1,569,048 | `d64f49f93adf` |\n"
new_rows = (
    "| vortexscans.org | Vortexscans（FIX-13，TanStack API） | 5 / 30（ch1） | 9,026,262 | `548073fe5995` |\n"
    "| roliascan.com | Roliascan（FIX-14，标题/去重/分页） | 0 / 11（ch10） | 20,603,763 | `2bfabee97f35` |\n"
    "| mangabats.com | Manganelo（传输层结论，需 `-x`） | 13 / 36（ch1） | 8,926,352 | `ec828881cb8e` |\n"
    "| natomanga.com | Manganelo（需 `-x`） | 106 / 106（Naruto ch1） | 8,832,840 | `92e911338452` |\n"
)
sub(anchor, anchor + new_rows)

sub("**35 条回归记录**", "**40 条回归记录**")

# --- section 4: squad table ---------------------------------------------------
sub("## 四、本轮完成的 squad（11 个站点）", "## 四、本轮完成的 squad（13 个站点）")
squad_anchor = (
    "| **LEAD-RECHECK danke.moe** | 矩阵纠错 | LIVE | 原 E07 是探针喂了 `/series/` 列表页；真实作品页 2 章 5 页 |\n"
)
squad_rows = (
    "| **S-VORTEX** | 原生适配器重写（Astro→TanStack） | LIVE，评审 APPROVE_WITH_MINORS → F2 已补测试 | "
    "`/api/post`+`/api/chapters`；60-frames 5 章（数组为准，非 totalChapterCount）；ch1 30 页 9,026,262 B `548073fe…`；锁定章 exit 1 |\n"
    "| **S-ROLIASCAN** | 原生适配器修复（标题/去重/分页） | LIVE，评审 APPROVE_WITH_MINORS → F1/F2 已补测试 | "
    "服务端 `N/A` 占位符 43.8%；ch10 文件名 `Chapter 10`、11 页 20,603,763 B `2bfabee9…`；One Piece 500→498；分页 200 页硬上限 |\n"
    "| **S-MANGABATS** | 传输层归因（零代码） | LIVE（需 `-x`；直连 301→死镜像） | "
    "`ww3.mangabats.com` NXDOMAIN，不是适配器缺陷；13 章 36 页 8,926,352 B `ec828881…`；Referer 必须精确为 `https://www.mangabats.com/` |\n"
)
sub(squad_anchor, squad_anchor + squad_rows)

# --- section 5: fixes table ---------------------------------------------------
fix_anchor = (
    "| FIX-12 | fanfox | 停放页/移动页/空目录塌缩成 `No chapters found`；正则未锚定 | "
    "已修，空标题/空目录报明确错误；`mangafox.me` 别名同 sha |\n"
)
fix_rows = (
    "| FIX-13 | vortexscans | Astro→TanStack 迁移，`astro-island` 标记消失导致标题解析失败 | "
    "已修，改走 `/api/post` + `/api/chapters`；30 页 `548073fe…`；直接 403 给出可诊断错误 |\n"
    "| FIX-14 | roliascan | 服务端 `N/A` 标题、静默丢章号、无去重、空图不报错、分页可无限循环 | "
    "已修，`Chapter <n>` 占位、typed error、去重、200 页硬上限；11 页 `2bfabee9…` |\n"
)
sub(fix_anchor, fix_anchor + fix_rows)

# --- section 7: honest conclusions -------------------------------------------
sub(
    "1. **能可靠下载的站点从 24 增加到 29**（本轮新增 leercapitulo、rizz、mangaeclipse、fanfox、mangaball 五个站点；前两者是真实缺陷修复，\n"
    "   后三者分别证明\"零代码 + 正确的适配器顺序判断\"、\"现有适配器的错误真实性加固\"与\"整站 API 迁移重写\"都能交付）。累计从最初的 1 个（mangadex 结构验证）到 29 个有 CBZ 证据。",
    "1. **能可靠下载的站点从 29 增加到 33**（本轮新增 vortexscans、roliascan、mangabats，并把 natomanga 的\n"
    "   传输层结论计入证据；三者分别证明\"框架迁移后改走 JSON API\"、\"服务端脏数据 + 无界分页的防御\"、\n"
    "   \"把 301 归因到传输层而不是硬改适配器\"都能交付）。累计从最初的 1 个（mangadex 结构验证）到 33 个有 CBZ 证据。",
)
sub(
    "   FIX-09 只改 leercapitulo 一个文件。这轮没有把\"家族级改动\"伪装成\"站点级修复\"。",
    "   FIX-09 只改 leercapitulo 一个文件；FIX-13 只改 vortexscans 一个文件；FIX-14 只改 roliascan 一个文件。\n"
    "   这轮没有把\"家族级改动\"伪装成\"站点级修复\"，也没有把\"需要代理\"伪装成代码缺陷（mangabats 结论即 0 行改动）。",
)
sub(
    "4. **三次 spec 口径错误 + 三次探针/矩阵错误都被如实记录**",
    "4. **五次 spec 口径错误 + 三次探针/矩阵错误都被如实记录**（新增 rackus 之外：vortex 的 `totalChapterCount=5`\n"
    "   与数组 5 条、roliascan 的 One Piece 500 上限）",
)

# --- section 9: command errors ------------------------------------------------
cmd_anchor = (
    "| 无输出/预期非零：`grep` 无匹配、`unzip` 不存在（改用 `verify-cbz`）、WSL `wsl2.autoMemoryReclaim` stderr | "
    "环境或工具缺失 | 已用等价工具替代，不影响结论 |\n"
)
cmd_rows = (
    "| `go test ./...` 卡死 120 s（roliascan） | QA fixture 的 `has_more:true` + stub 每个 offset 返回同一页，生产分页无限循环 | "
    "QA 改成按 offset 切片 + 终止页；Lead 加 200 页硬上限与 replay 检测；新增 3 个分页测试 |\n"
    "| `roli-impl` 与 `roli-qa` 同时改 `grabber/roliascan.go` 导致测试抖动 | 两个代理写同一核心文件 | "
    "Lead 裁定最终版本（impl replay 检测 + Lead EOF/total 语义），QA 只写 fixtures/测试 |\n"
    "| `undefined: maxRoliascanPages` | 常量错放到函数体内 | 移到类型上方包级 const |\n"
    "| `\"sync/atomic\" imported and not used` 等 | 并发写文件时读到中间态 | 等代理落盘后重跑，未改代码迎合编译 |\n"
    "| `TestRoliascanFetchChaptersAcceptsEmptyTerminalPage` 只发 1 个请求 | 首页 `total:2` 已满足停止条件，第二页是死代码 | "
    "改为首页 `has_more:true,total:5` + 空终止页 `has_more:false`，断言恰好 2 个请求 |\n"
)
sub(cmd_anchor, cmd_rows + cmd_anchor)

# --- section 8: next steps ----------------------------------------------------
sub(
    "4. 继续按 `inventory/priority.csv` 排队；每站仍走 6 角色 squad，不超过 8 个并发子代理。",
    "4. 继续按 `inventory/priority.csv` 排队（IDENTIFIED 35）；每站仍走 6 角色 squad，不超过 8 个并发子代理。\n"
    "5. `mangabats`/`natomanga` 这类\"必须代理\"的站点在矩阵里保留 `LIVE_DOWNLOAD_VERIFIED`，但报告必须注明网络前提；\n"
    "   `http` 层把 301→死镜像诊断成\"不可解析主机\"属于可选 P1，未在本轮纳入。",
)

P.write_text(text, encoding="utf-8")
print("final-report.md rewritten")
