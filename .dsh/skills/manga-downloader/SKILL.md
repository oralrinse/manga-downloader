---
name: manga-downloader
description: 用 H:\PersonalComputerSoftware\Code\repository\manga-downloader（Go CLI）找漫并下载成 CBZ —— 站点检索配方（再漫画开放 API、人人涩漫首页/分类、包子漫画 JS 门禁现状、我的漫画 JS 搜索）、WSL 构建（Windows 无 Go）、--bundle 参数与并发、CBZ 完整性审计（逐章页数与站点对比）、无编号最终话补录、CDN 内容与扩展名不符的纠正
version: 1.0.0
author: lerve
---

# manga-downloader · 找漫 + 下载 + 验收

## 触发条件

- 「下载这部漫画 / 找一下有没有 / 下成 CBZ / 合并成一个文件」
- 提到 `manga-downloader`、包子漫画、人人涩漫、再漫画、我的漫画
- 需要判断某站点「能不能抓」「要不要代理」

## 0. 仓库与工具链事实（先记住，别踩）

| 项 | 事实 |
| --- | --- |
| 仓库 | `H:\PersonalComputerSoftware\Code\repository\manga-downloader`（Go + cobra，模块 `github.com/elboletaire/manga-downloader`） |
| Go | **Windows 没有 Go**；Go 在 WSL：`/home/larva/.local/go/bin/go`（实测 1.26.5），仓库在 WSL 侧是 `/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader` |
| 旧二进制 | 仓库根 `manga-downloader.exe` 是 **2026-08-16（e486c18）** 的，缺 `-v` 和多数中文站支持 → 别用它跑新站 |
| 文档 | `AGENTS.md`（架构 + 各 grabber 的站点差异，真正的 playbook）、`SUPPORTED_SITES.md`（站点清单）、`README.md`（选项表） |

构建（带 AVIF 解码 tag，与 makefile 的 `GOTAGS` 一致）：

```bash
wsl -e bash -lc 'cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader \
  && CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md .'
```

实测冷构建 ~8s（模块缓存已热）。

## 1. 流程总览

```
定位系列页 URL  →  /tmp/md -b ... "<系列页>" 1-9999  →  verify-cbz + 逐章页数审计  →  （补录无编号章节）
```

**找 URL 是外部动作，CLI 不搜索**（`cmd` 里没有 search 子命令）。所以第 2 步永远是「先站点检索，再喂系列页」。

## 2. 站点检索配方（2026-10 实测）

| 站点 | 机制 | 怎么搜 | 实测状态 |
| --- | --- | --- | --- |
| 再漫画 zaimanhua | 开放 JSON API，纯 HTTP，境内直连 | `https://v4api.zaimanhua.com/api/v1/comic2/search?keyword=<kw>` → `data.comicList[]`（`id`/`name`）；系列页 `/details/{id}` | ✅ 可用，但库内**没有成人向韩漫**，只有 1 条模糊命中 |
| 人人涩漫 renrensm | 纯 HTML，JS 只做懒加载，境内直连 | 首页「最新更新」直接列书名+链接；站内搜索是 **`POST /cata.php`，字段名 `key`**（`/search?q=` 会 404） | ✅ 本作命中：`/man-hua-yu-edu/655250.html` |
| 包子漫画 baozimh | 原为纯 SSR | `https://www.baozimh.com/search?q=`（会 302 到 `cn.bzmgcn.com`） | ❌ **2026-10 起全站 JS 门禁**：`403 {"error":"challenge_required"}` → `<title>正在验证浏览器</title>` 的 gatekeeper PoW。curl 直连 / 走本机代理 / Go 客户端三种方式均被挡，纯 HTTP 下不可下载 |
| 我的漫画 mycomic | 系列页 SSR，搜索页 Alpine 客户端渲染 | `https://mycomic.com/comics?q=<kw>` | ⚠️ 首次 200、结果区是 JS 注入（HTML 里只有 `<template x-for>`），二次请求 403（CF 随机性）→ 需浏览器，暂不推荐 |
| 其它 | — | 见 `SUPPORTED_SITES.md` | 先看清单再动手 |

判定「站点能不能抓」的廉价探针：`curl -sS -o N -w "%{http_code}" -A "<Chrome UA>"` 打系列页，看 `<title>` 是不是 `Just a moment...` / `正在验证浏览器`。注意 **curl 通过不等于 Go 通过**（TLS 指纹不同），关键站点用项目自己的客户端（或 `/tmp/md` 试跑 3 话）复核。

代理：项目 `-x http://127.0.0.1:10808`（本机 v2rayN HTTP 口；SOCKS 是 10809，写 `socks5h://` 可远端 DNS）。
**默认直连**——`http/transport.go` 只在显式 `SetProxy` 时才走代理，不读 `HTTP_PROXY` 环境变量（WSL 里那个 env 只影响 curl）。境内站（再漫画/人人涩漫）不要挂代理，境外站（mangadex/atsu.moe 等）才挂。

## 3. 下载

```bash
wsl -e bash -lc 'cd /mnt/h/.../manga-downloader && mkdir -p downloads \
  && /tmp/md -b -r 2 -c 5 -C 10 -o /mnt/h/.../manga-downloader/downloads \
     "https://renrensm.org/man-hua-yu-edu/655250.html" 1-9999 > /tmp/dl.log 2>&1'
```

- `-b/--bundle`：全部章节**下完才落盘**成一个 CBZ（中途杀掉不留半成品，也不占磁盘临时目录）
- `-r/--retry` 上限 3，`-c` 章节并发上限 5，`-C` 页并发上限 10
- `-o` **目录必须已存在**，否则最后一步 `saving file` 报 `no such file or directory`
- `--convert-images avif`（默认）把 AVIF 转 JPEG；`webp` 需显式加，`none` 全保留
- 进度只在 TTY 下好看；重定向到文件时日志是 0 字节缓冲，**别拿日志判活**，看 `/proc/<pid>/io` 的 `rchar` 增速
- 全量规模参考：221 话 / 约 9500 页 / ~950MB，用时约 10 分钟（本机直连）

## 4. 验收（必做，别信进度条）

```bash
wsl -e bash -lc 'cd .../manga-downloader && go run ./tools/verify-cbz "downloads/<名>.cbz"'
```

`verify-cbz` 会查：条目非空、图片魔数合法、**扩展名与内容一致**（AVIF 需 `-allow-avif`）。

再跑逐章审计（这是发现「静默缺页」的唯一可靠手段）：

```python
# 逐章对比：站点 data-original 图片数 vs CBZ 内该章条目数
# 站点侧：re.findall(r'data-original="https?://[^"]+\.(?:jpg|jpeg|png|webp)"', chapter_html)
# CBZ 侧：Counter(n.split("/")[0] for n in z.namelist() if "/" in n)
# 结论要写成「checked=217 failed=0 mismatches=0」这种可核对的句子
```

判读规则：
- **连接数多 ≠ 缺页**。renrensm 全量跑时 `ss` 里能看到 ~950 条 ESTABLISHED（每页短连接），但逐章审计 0 mismatch，就是正常现象。
- 服务器返回 `RemoteDisconnected` 是限速/瞬断，审计脚本要带 3~4 次指数退避重试，否则会把网络错误误报成缺页。
- 页数少的章节先查站点是不是本来就短（如 132 话只有 13 页），不要直接判定下载失败。

## 5. 坑：无编号章节会被丢弃

grabber 靠标题里的数字编号过滤（`renrensmChapterNumber`），所以 `最終話`、`停刊公告`、`休刊公告` 这类**没有数字的条目不会进 CBZ**。番外/公告可以不要，**最终话必须补**：

1. 从系列页取 `最終話` 的 URL，抓页面里所有 `data-original` 图片；
2. 追加到 CBZ 的 `Chapter 0221/`（编号取最大+1），排序自然在最后；
3. **扩展名按内容魔数定**：CDN 的 URL 后缀不可信（实测 `.webp` 链接返回的是 JPEG 字节），否则 `verify-cbz` 直接报 `entry "..." is named "webp" but its content is jpg`。

修正已追加的错误条目：`zipfile` 不能改名，只能整包重写（9664 条 / 915MB 约 66s）：

```python
zi = zipfile.ZipInfo(new_name, date_time=info.date_time); zi.compress_type = info.compress_type
zout.writestr(zi, data)   # data[:3]==b"\xff\xd8\xff" → .jpg / b"RIFF" → .webp / b"\x89PNG" → .png
```

## 6. 已核实样本（2026-10-23）

- 目标：《社团学姊》→ `https://renrensm.org/man-hua-yu-edu/655250.html`
- 站点侧：221 个带标题链接（1–220，其中 198–200 站方本身就跳号）+ `最終話` + 3 条停刊/休刊公告
- 下载：`-b -r 2 -c 5 -C 10`，217 话 / 9565 页 WebP
- 补录：`最終話` 99 页 → `Chapter 0221`（重写修正扩展名后 99 张 .jpg）
- 终态：`downloads/社团学姊 1-9999 - bundle.cbz`，**218 话 / 9664 页 / 915MB**，`verify-cbz` OK，`testzip()=None`，逐章审计 `checked=217 mismatches=0`

## 7. 命令报错对照表

| 报错 | 原因 | 处理 |
| --- | --- | --- |
| `Site not recognised` | 域名没进对应 grabber 的 `Test()`（如 `cn.bzmgcn.com` 曾漏） | 改 `grabber/<site>.go` 的域名枚举，别怀疑 URL |
| `error saving file ... no such file or directory` | `-o` 目录不存在 | `mkdir -p` |
| `named "webp" but its content is jpg` | 追加/转码时按 URL 后缀命名 | 按魔数重命名并重写 zip |
| `unknown flag: --version` | 用了 8/16 的旧 exe | 用 WSL 重新构建 |
| `RemoteDisconnected` | 站点限速 | 退避重试，别并发拉满 |
