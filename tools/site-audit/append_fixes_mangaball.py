#!/usr/bin/env python3
"""Append the S-MANGABALL and S-FANFOX-hardening FIX entries to fixes.md."""
from pathlib import Path

fixes = Path("/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader/docs/site-integration/fixes/fixes.md")

text = """
---
## FIX-11 Mangaball：站点从 Laravel 迁到 Next.js + 换域名，CSRF 已消失（S-MANGABALL，E02/E07）

**现象**：`manga-downloader -o out https://mangaball.net/title-detail/<id>-<slug>` → `could not find csrf token on the series page`，exit 1。

**根因**（source/web/arch 三份独立分析一致）：
- 域名迁移：`mangaball.net` **301 → `mangaball.com`**（API 也一起迁；`.net` + 尾斜杠的 POST 被重放成 GET → 405）。
- 后端从 Laravel 换成 Next.js App Router + 公开 JSON API；旧代码的 `<meta name="csrf-token">` + `X-CSRF-TOKEN` 表单 POST（`grabber/mangaball.go:76-85`）在今日站点**逐字节失去对象**：页面里 `csrf` 出现 0 次，无 `Set-Cookie`，伪造 token 也被忽略；Mihon `MangaBall.kt:230`、Aidoku `lib.rs:99-104` 都只发 JSON。
- 章节接口：`POST https://mangaball.com/api/v1/chapter/chapter-listing-by-title-id`，body `{"title_id":"<24-hex>","user_id":"demo_user"}`，`Content-Type: application/json`；旧表单 → `400 Missing title_id`。
- 响应从 `ALL_CHAPTERS`/`translations` 变成扁平 `data[]`（同一作品多语言多行；一个标题可有 2,337 行 / 1,148 英文行 / 365 个不同英文号），必须按数字 `number` 去重。
- 阅读页图片不再内联，改为 `GET /api/v1/chapter-detail?chapter_id=<id>` → `data.chapter.pages`；旧 `chapterImages` 正则永不再命中。

**修改**：`grabber/mangaball.go` 重写 315 行（无 token、JSON POST、语言过滤、`map[float64]bool` 去重 + 升序、`data.chapter.pages` 顺序解析 + 相对路径解析 + 仅去连续重复、零页/业务失败均报错）；`grabber/mangaball_test.go` 627 行 9 个测试；`grabber/testdata/mangaball/` 4 个真实 fixture + MANIFEST；`grabber/registry.go:96-98` 域名加 `mangaball.com`；`makefile:134` smoke URL 改到 `.com`。

**验证**：Baki Gaiden（`6a5ffe5d…`）6 原始行中 3 行英文且 `number` 全为 1 → **1 章**，ch1 **34 页** 9,156,988 B sha `9447bb2522bdb1459a03e9cdbdaa25f070a0838d722977adc9b7f79021c70b7d`，`verify-cbz OK`，重跑字节一致；`.net` URL 同一 sha（301 平权）；Tears（`685155e6…`）1,148 行 / 366 英文 / **140** 个英文去重号，CLI 报 140；God of Blackfield（`6851548e…`）2,337 行 / 1,148 英文 / **365** 号，用作去重 fixture；akemi（`6b0a92f8…`）**0 章** → exit 1、无 CBZ、报 `mangaball api returned no chapters`。Referer A/B：有/无都 200 且同 sha（`curl` 才会被 Cloudflare 挡）。回归 mangaread/rokaricomics/violetmanga sha 与基线逐字节一致。

**Spec 勘误**：spec §4 初稿把 Baki 的 6 行当 6 章、把 1148→365 记在 Tears 名下；已按 QA 实测改成 Baki 1 章 / Tears 140 / God of Blackfield 365，并写入 spec 的 Errata 段。适配器无需为此改动。

---
## FIX-12 Fanfox：直连落停放页 + 空结果静默 + 域名正则未锚定（S-FANFOX，E08/E02）

**现象**：直连 `https://fanfox.net/manga/one_piece/` → `empty chapter list`；同一构建加代理 → 466 章、真实页图。`m.fanfox.net/manga/<slug>/` 被同一个正则命中却是另一种无 `#chapterlist` 的移动页（第二次静默零）。

**根因**：
- 网络层：直连出口被 `302 → http://parking.fanfox.net/`，落地 1,606 B 宣传页（HTTP 200、`<title>MangaFox</title>`、0 个 `#chapterlist`）——**不是选择器坏**；代理下同一代码 466 章（`#list-1` 1 章 + `#list-2` 465 章）。
- `FetchChapters` 空列表返回 `nil, nil`、`FetchTitle` 空标题返回 `"", nil`，于是停放页/年龄门/移动页/版权下架全部塌缩成 `No chapters found`。
- 域名正则 `fanfox\\.net` 未锚定：命中 `m.fanfox.net`，又不匹配同内容的 `mangafox.me`。
- 年龄门是**按作品生效**（`world_s_end_harem` 无 `isAdult` 时 0 章、有时 1 章）——cookie 不能删。

**修改**（Lead 直接改，改动小于一个 squad）：`grabber/fanfox.go` 正则锚定 `^https?://(?:www\\.)?(?:fanfox\\.net|mangafox\\.me)(?:$|[/?#])`；`Test()` 对两个域名都写 `isAdult`；新增 `fanfoxUnusablePageError(kind, uri)`，标题为空/章节为空时返回明确错误（点名 parked/geo-blocked/age-gated/removed）；新增 `grabber/fanfox_page_test.go`（12 条 host 锚定、真实 Tomie 目录解析 32+ 章、停放页两类错误）与 `grabber/testdata/fanfox/{series.html,parked.html,MANIFEST.md}`（真实抓取，sha 记录在 MANIFEST）。

**验证**：`go vet ./grabber/` 0、`go test ./grabber -run Fanfox` ok、全量 `go test ./...` 0；代理下 `mangafox.me` 别名与 `fanfox.net` 下载同一 CBZ（54 页 12,895,266 B sha `c976d77f64dd004d9a75f1a44ebe1fa114f73bcfe731340aa204fe74a761ecd3`），`verify-cbz OK`；停放页现在得到错误而不是"0 章"。
"""

with fixes.open("a", encoding="utf-8") as fh:
    fh.write(text)

print(f"fixes.md now {len(fixes.read_text(encoding='utf-8').splitlines())} lines")
