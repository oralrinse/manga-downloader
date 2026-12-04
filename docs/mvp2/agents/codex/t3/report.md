# T3 HISTORICAL 复验记录

日期 2026-12-04（北京时间）。起始提交 `db2e784ff5df679e7c519dbd397ae5465027b120`。

**状态未完成。** Windows PowerShell 能启动 `wsl.exe`，但 WSL 服务返回 `Wsl/Service/CreateInstance/E_ACCESSDENIED`。22 站的第 1 章 CLI 复验均待执行，本轮尚无 L8、DEAD 或正式 ALIAS 入库记录。

## 入口预检

通过 `http://127.0.0.1:10808` 发出 GET 请求。系列 URL 取自旧原始台账或仓库 smoke 用例。旧记录仅用于选址。

系列入口终态为 HTTP 200 共 2 个、403 共 20 个。403 仅表明此次请求被拒绝。两条跨域 301 同时在首页复现，目标域的章节下载仍待验证。

| 域名 | 第 1 章复验候选入口 | 本次 HTTP 预检 |
|---|---|---|
| danke.moe | `https://danke.moe/read/manga/100-girlfriends/` | `HTTP 200` |
| en-hijala.com | `https://en-hijala.com/series/fog-land` | `HTTP 403` |
| ezmanga.org | `https://ezmanga.org/series/a-despicable-marriage` | `HTTP 403` |
| fanfox.net | `https://fanfox.net/manga/boku_no_hero_academia/` | `HTTP 403` |
| inmanga.com | `https://inmanga.com/ver/manga/Solo-nosotras-dos/d50934d1-0b30-4499-99f4-d0be440244e9` | `HTTP 403` |
| jestful.net | `https://jestful.net/hwms-ao-ashi-raw.html` | `HTTP 403` |
| kaynscan.org | `https://kaynscan.org/series/comic/madness-in-the-martial-world` | `301` → `kaynscans.com/series/comic/comic/madness-in-the-martial-world` → `HTTP 403` |
| ksgroupscans.com | `https://ksgroupscans.com/manga/buta-kizoku-wa-mirai-wo-kiri-hiraku-you-desu/` | `HTTP 403` |
| leercapitulo.co | `https://www.leercapitulo.co/manga/6ielisg7jn/0-zero/` | `HTTP 403` |
| luacomic.org | `https://luacomic.org/series/behind-his-kind-mask` | `HTTP 403` |
| mangaball.com | `https://mangaball.com/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu` | `301` → `mangaball.net/title-detail/6a5ffe5d90273b5b995225d2-baki-gaiden-shin-chiharu` → `HTTP 403` |
| mangabats.com | `https://www.mangabats.com/manga/hook` | `HTTP 403` |
| mangadex.org | `https://mangadex.org/title/d4748f4c-72f5-4b53-81a5-038c8fd7e013` | `HTTP 200` |
| mangaeclipse.com | `https://mangaeclipse.com/manga/peculiar-tales-of-swords-and-blades/` | `HTTP 403` |
| mangak.io | `https://mangak.io/nano-machine` | `HTTP 403` |
| mangataro.org | `https://mangataro.org/manga/one-piece` | `HTTP 403` |
| natomanga.com | `https://www.natomanga.com/manga/naruto` | `HTTP 403`，响应带 `cf-mitigated: challenge` |
| projectsuki.com | `https://projectsuki.com/book/159270` | `HTTP 403` |
| roliascan.com | `https://roliascan.com/manga/no-marriage/` | `HTTP 403` |
| sacachispa.site | `https://sacachispa.site/manga/ae6ecebb-6d0b-442b-9ffa-0713a15b2264/boku-no-seito-wa-otona-gal` | `HTTP 403` |
| vortexscans.org | `https://vortexscans.org/series/60-frames-ahead` | `HTTP 403` |
| weebcentral.com | `https://weebcentral.com/series/01JXQ88TG8XXRQ1Q8CRJEN6K26/sentai-taboo` | `HTTP 403` |

`kaynscan.org` 的旧 `/series/comic/` 路径被重定向为重复的 `/series/comic/comic/`。另测旧 `/series/madness-in-the-martial-world`，它 301 到 `https://kaynscans.com/series/comic/madness-in-the-martial-world`，终态 403。

## 基线生成器输出

在起始提交的独立副本中重跑矩阵、台账、数字和数据生成器。副本使用 Windows 下的实际归档目录及只读上游数据库。数据断言通过。以下是既有证据的基线，统计范围沿用生成器定义。

round: `mvp2c-20261203`

| metric | value |
|---|---:|
| canonical matrix rows | 279 |
| LIVE_DOWNLOAD_VERIFIED (all rounds) | 212 |
| ... GENERAL / ADULT / UNKNOWN | 170 / 38 / 4 |
| L8 (two independent runs) | 205 |
| distinct CBZ sha256 in the matrix | 228 |
| BLOCKED / HISTORICAL / UNREACHABLE / ALIAS | 24 / 22 / 20 / 1 |
| remaining-site ledger rows | 3379 |
| queue rows / tiers | 3379 / {'C2_RULES': 1461, 'C1_FAMILY_PROFILE': 200, 'C0_ADAPTER': 7} |
| promoted download rows this round | 2 |
| L8 rerun records this round | 2 |
| new independent sources this round | 2 |
| pages / bytes across those sources | 272 / 35509382 |
| archives on disk this round | 2 |

## 发布和回归

- 当前 HEAD 的 Go 构建、gofmt、vet、普通测试、race、默认在线回归和 RC7 安装文档更新均待 WSL 恢复。RC7 暂无可报告的 SHA-256。
- `py_compile` 检查了起始工作区中 Git 跟踪的 328 个 Python 文件，均通过。
- 起始提交的 `SHA256SUMS.txt` 引用了 206 个未纳入 Git 的路径，包括 78 个 Python 字节码、52 个日志和 76 个其他文件。其余 520 个 Git 文件与 41 份归档的哈希相符。
- 使用 RC6 的 Windows 版 `verify-cbz` 按默认门槛扫描全部 267 份存量 CBZ，266 份通过。唯一失败是 `p19-20261201/mangawow-org-973f4186ecdf.cbz`，只有 2 个图片条目，默认门槛为 3。发现的失败保留在回归结果中。
