# 逐站端到端打通：最终报告（2026-11-29，squad-per-site 模式）

> **当前权威数字（2026-12-01，P19 执行轮）**
>
> 本目录的 `inventory/site-test-matrix.csv` 是唯一权威矩阵，由
> `tools/site-matrix/gen_matrix.py` 从 `raw/downloads-*.jsonl` 与
> `raw/regression-*.jsonl` 生成（汇总见 `inventory/matrix-summary.txt`），
> 请勿手工编辑或另立第二套统计。生成器的 `--check` 在 CSV 过期时失败。
>
> 当前 114 行：**LIVE_DOWNLOAD_VERIFIED 39 / LIVE_HISTORICAL_2026-11-29 28 /
> BLOCKED 19 / UNREACHABLE 21 / IDENTIFIED 1**；
> **L8 = 37**；L7 行对应 36 个不同 CBZ 哈希（guya.moe 与 guya.cubari.moe、
> twbzmg.com 与 twmanga.com、genztoons.org 与 genzupdates.com 各为同字节镜像对）。
>
> 39 个 LIVE 的轮次拆分：**p19（本轮）14 个**、p18 22 个、p16 2 个、p15 1 个。矩阵的
> `round` 与 `evidence_date` 列记录每行证据来自哪一轮，`matrix-summary.txt`
> 也按轮次拆分——早轮证据仍是真实能力，但不算作本轮的成果。
>
> P19 轮（2026-12-01）的变化：
> - **flamecomics.xyz 复活**：矩阵此前把它标成 UNREACHABLE 且写着“没有适配器
>   匹配”，但原生 `grabber/flamecomics.go` 一直存在，读页面里的 `__NEXT_DATA__`，
>   不需要浏览器。第 1 章 29 页直连下载、`verify-cbz` 通过——旧结论是探测口径
>   错了，不是站点坏了。
> - **四个 Profile 家族站点首次进矩阵**（都是既有 plain-html 适配器直接吃下，
>   零代码改动）：anikiga.com（Madara，47 页）、animeshinigami.com（Madara，25 页）、
>   beyondtheataraxia.com（Madara，21 页，需代理）、en-thunderscans.com
>   （MangaThemesia，26 页）。它们的 Profile 一直躺在 682 条里，只是从没人验证过。
> - **mgeko.cc 重新回到当前 LIVE**：上一轮它是 `LIVE_HISTORICAL_2026-11-29`
>   （P13 时期的证据），本轮在当前代码上重跑第 1 章 21 页并通过校验。
> - **sushiscan.net 与 setsuscans.com 记为 BLOCKED 并写明原因**：前者浏览器能渲染、
>   CLI 也能解析 406 页，但图片主机对 Go 客户端一律 403（Chrome 能取到是因为持有
>   Cloudflare clearance cookie）；后者 headless 过不去，CLI 会打开可见浏览器等
>   人工处理，最终被 150s 超时终止。两者都没有做任何挑战绕过。
>
> P18 轮（2026-12-01）相对 P16 的变化（保留为历史）：
> - 22 个 LIVE 在**当前代码**上重跑真实章节并通过独立 CBZ 校验
>   （`raw/downloads-2026-12-01.jsonl`）。其中 **5 个首次拿到第二个独立
>   批次**（`raw/regression-2026-12-01.jsonl`）而升入 L8：
>   komikstation.org、madarascans.net、mangahot.org、manhua.zaimanhua.com、
>   genztoons.org；其余 L8 站是早轮已经达成的，本轮只是复跑确认。
> - `genztoons.org` 作为新行进入矩阵：这是 genzupdates.com 现在的规范域名
>   （同一内容源、同一批图片字节）。原生适配器在 P18 接受新域名后可直接
>   直连下载，不再需要代理，也不再依赖通用 plain-html 兜底。
> - `bluesolo.org` 保留 LIVE（P15 有归档），但本轮直连与代理都返回
>   `523`（Cloudflare origin unreachable）；矩阵新增的 `latest_result` 列
>   把这一行标成 `blocked @ p18-2026-12-01`，汇总里单列
>   "LIVE but last attempt failed"，不允许用旧证据冒充当前可用。
> - 仍停在 L7 的两组：`renrensm.com` / `renrensm.org`（两个 CDN 镜像随机
>   重编码，页名相同但字节不同，不做像素容差就不宣称 L8）、
>   `mangaread.org`（本轮只拿到一个批次：站点按请求的 `Accept` 返回 webp
>   并重新编码，同一章两次下载字节不同。它的 L8 标记来自更早的批次，
>   当时字节确实相同——那个 L8 是历史事实，不代表现在还能逐字节复现）。
>
> 证据分级（全仓统一口径）：
> - **L7 = `LIVE_DOWNLOAD_VERIFIED`**：CLI 走完 网站 → 详情 → 完整目录 →
>   章节 → 图片真实性校验 → CBZ 打包，且 `tools/verify-cbz` 独立校验
>   `exit 0`；本轮有 JSONL 记录且 CBZ 可复查（`cbz_on_disk=yes|archived`）。
> - **L8**：同一站点**不同批次**再跑一次，`raw/regression-*.jsonl` 记录页名
>   集合与逐页 sha256 全同（zip 时间戳使整包字节不可比）。
> - **`LIVE_HISTORICAL_2026-11-29`**：11-29 矩阵遗留行，本轮未复跑，
>   **不计入当前能力**；不得并入 LIVE 数。
> - **`ALIAS`**：域名本身不提供内容，全部路径 301 到另一个域名；不计入
>   LIVE，也不当作独立内容源。
> - `BLOCKED` 表示有明确外部阻断（Cloudflare/验证码/停车页/站点停运），
>   `IDENTIFIED` 表示已知域名但仅有首页级证据。
> - `latest_result` 列记录该域名**最新一次**尝试的结果与轮次；它不改变
>   L7/L8 的历史含义，但能立刻看出哪一行的最近一次尝试已经失败。
>

> 本文以下内容为 **2026-11-29 23:00 的历史快照**，保留以追溯当时的统计口径
> （当时把 33 站 CBZ 记为 LIVE，与今日口径不同，勿混用）。

本轮的工作方式：**一个站点 = 一个 Agent 小队（squad）**。每个 squad 走完整链路：
源码调查 → 站点复勘 → 适配器设计 → Lead 冻结 `site-spec.md` → 实现 + QA 并行 → 独立评审 → Lead 集成回归。
结论只认一种证据：**真实 URL、真实字节、真实 CBZ、独立 `verify-cbz` 校验**。

- 计数单位是**有真实下载证据的站点**，不是模块数、适配器数、Profile 数。
- 没有真实证据的一律计入 `PARTIAL` / `BLOCKED`，不允许计入通过。
- 每个 squad 的产物在 `docs/site-integration/squads/<domain>/`：`source-analysis.md`、`website-analysis.md`、
  `adapter-design.md`、`site-spec.md`（Lead 冻结）、`test-report.md`（QA）、`review-report.md`（独立评审）。

## 一、判定标准（先写清楚，再看数字）

一个站点只有同时满足下面全部条件，才记为 `LIVE_DOWNLOAD_VERIFIED`：

1. 真实 URL 识别出预期适配器（不是 PlainHTML 兜底误中）；
2. 解析出**完整**章节目录（数量与站点实际条目数一致，不是"至少一章"）；
3. 解析出真实图片 URL 列表（顺序、数量、去重正确）；
4. 真实下载图片字节（HTTP 状态、Content-Type、magic、解码、完整性）；
5. 打包为 CBZ，ZIP 结构、CRC、条目数、解码全部正确；
6. 由**独立**工具 `tools/verify-cbz` 复核通过，退出码 0。

`PARTIAL` = 链路跑通但存在未解释的缺口；`BLOCKED` = 站点侧原因（域名迁移、WAF、验证码、登录、付费墙、
纯 JS 无数据端点）—— 不绕过、不伪造，如实记录。

## 二、15 项统计（`tools/site-audit/build_stats.py` 从 CSV 生成，不手填）

| # | 指标 | 数量 | 依据 |
|---|---|---:|---|
| 1 | 总网站数（上游去重） | 3378 | `site-inventory.csv`，registrable domain 去重，含 682 Profile + 83 原生域名 + 上游库 |
| 2 | 实际去重网站数（参与测试） | 88 | `site-test-matrix.csv`（apex 与 www 归一后同一站点不重复计数） |
| 3 | 已测试网站数 | 88 | 矩阵中 status 非空 |
| 4 | DNS 不可达 | 1 | identify 阶段 `no such host` |
| 5 | HTTP 层不可达（403/5xx/429） | 4 | identify 阶段被拒绝或服务器错误 |
| 6 | 其他识别失败（无适配器匹配/证书失效） | 14 | 适配器未匹配或 TLS 证书错误 |
| 7 | 适配器识别成功 | 59 | `home_status=OK` |
| 8 | 搜索成功 | 1 | 再漫画：`search 火影` 返回 3 条真实结果（唯一 CLI 可达 provider） |
| 9 | 章节目录完整解析 | 33 | `chapters>0` 或已验证下载 |
| 10 | 图片解析成功 | 33 | `pages>0` 或已验证下载 |
| 11 | 实际图片下载成功（退出码 0） | 33 | `download_exit=0` |
| 12 | CBZ 完整验证（独立 verify-cbz） | 33 | `verify_exit=0` |
| 13 | **LIVE_DOWNLOAD_VERIFIED** | **33** | 识别→章节→图片→下载→校验→CBZ 全链路 |
| 14 | 仍有代码缺口的网站 | 1 | 矩阵 PARTIAL（kenscans.com，BLOCKED_E10） |
| 15 | 识别阶段被 HTTP 拒绝（403/5xx，计为不可用） | 4 | 不得伪造成功 |

状态分布：`LIVE_DOWNLOAD_VERIFIED 33 / PARTIAL 1 / IDENTIFIED 35 / UNREACHABLE 19`；
错误分布：`E18 35 / E03 19 / E08 1`；回归：**40/40 通过**；可测候选池 320（A 53 / B 174 / C 56 / D 35 / E 2）。

## 三、通过的站点（33 个去重站点，矩阵直接生成）

| 站点 | 适配器 | 章节 / 页 | CBZ 字节 | sha256 前 12 位 |
|---|---|---:|---:|---|
| mangak.io | Mangak | 738 / 102 | 216,443,271 | `5db49df2c8ce` |
| rokaricomics.com | ProfileAdapter（MangaReader，FIX-03） | 60 / 8 | 31,172,792 | `461f44402a5e` |
| rizzfables.com | PlainHTML（FIX-10） | 165 / 29（ch1） | 9,429,257 | `a145dafdd3bf` |
| mangaread.org | ProfileAdapter（Madara，FIX-04） | 30 / 33 | 19,232,957 | `24343f730877` |
| jestful.net | Jestful（FIX-07） | 261 / 28 | 18,227,964 | `fc28e1354594` |
| inmanga.com | Inmanga（FIX-06） | 3 / 32 | 16,629,493 | `a3cba8f6d770` |
| rackusreads.com | ProfileAdapter（激活，零代码） | 348 / 20 | 14,289,451 | `651a5bfc08a3` |
| luacomic.org | Luascans | 103 / 13 | 14,185,987 | `5e71839df11c` |
| leercapitulo.co | LeerCapitulo（FIX-09） | 4 / 11（0-zero ch1） | 3,352,916 | `50490d8d83ae` |
| violetmanga.com | ProfileAdapter（ts_reader，FIX-08） | 169 / 6 | 12,797,620 | `f69f3e46a0af` |
| fanfox.net | Fanfox（FIX-12 加固；需 `-x socks5h`） | 466 / 54（ch1） | 12,895,266 | `c976d77f64dd` |
| mangaball.com | Mangaball（FIX-11） | 1 / 34（Baki） | 9,156,988 | `9447bb2522bd` |
| mangadenizi.net | Mangadenizi | 7 / 33 | 12,029,063 | `a3699c0ba294` |
| drakecomic.net | Drakecomic | 31 / 14 | 11,919,543 | `333bd249abde` |
| mangaeclipse.com | Tcb（零代码） | 14 / 30 | 11,247,125 | `7a83bb5f5ce3` |
| utoon.us | Utoon | 100 / 10 | 10,436,206 | `83bd46b33250` |
| en-hijala.com | Hijala | 66 / 36 | 10,071,749 | `0a207579c570` |
| kaynscan.org | Kaynscan | 169 / 15 | 9,509,131 | `53b2569ecacd` |
| weebcentral.com | WeebCentral | 351 / 22 | 8,981,069 | `5bf1c017ef77` |
| qimanga.com | Qimanga | 223 / 21 | 6,839,356 | `dab0640ec097` |
| mangataro.org | Mangataro | 79 / 24 | 6,302,272 | `53b970135b47` |
| projectsuki.com | Projectsuki（FIX-01） | 148 / 27 | 5,074,808 | `0a30d66672fc` |
| ksgroupscans.com | Tcb（零代码） | 25 / 17 | 4,695,529 | `9b6d58b04063` |
| ezmanga.org | Keyoapp→Ezmanga | 71 / 6 | 3,663,040 | `e1ae510cdece` |
| sacachispa.site | Sacachispa | 29 / 23 | 3,631,801 | `591be3958c2c` |
| gdscans.com | Tcb（零代码） | 13 / 18 | 2,925,511 | `667cd81bdbe0` |
| mgeko.cc | Mgeko | 20 / 116 | 2,370,910 | `496fb16990e3` |
| manhua.zaimanhua.com | Zaimanhua（唯一 CLI 搜索 provider） | 32 / 15 | 1,719,871 | `45ee11cb0b47` |
| danke.moe | Guya（矩阵原判为探针假象） | 2 / 5 | 1,569,048 | `d64f49f93adf` |
| vortexscans.org | Vortexscans（FIX-13，TanStack API） | 5 / 30（ch1） | 9,026,262 | `548073fe5995` |
| roliascan.com | Roliascan（FIX-14，标题/去重/分页） | 0 / 11（ch10） | 20,603,763 | `2bfabee97f35` |
| mangabats.com | Manganelo（传输层结论，需 `-x`） | 13 / 36（ch1） | 8,926,352 | `ec828881cb8e` |
| natomanga.com | Manganelo（需 `-x`） | 106 / 106（Naruto ch1） | 8,832,840 | `92e911338452` |

补充（同一站点、不同章节，均为 exit 0 + verify OK）：
- `fanfox.net` ch430.6：8 页 1,498,110 B `f84326a0fe00`；`mangafox.me` 别名与 `fanfox.net` 下载同一 CBZ（sha 一致）。
- `mangaball.com`：`.net` URL 301 后与 `.com` 同一 sha；Tears 140 章、God of Blackfield 365 章（去重后）。
- `rizzfables.com` ch163：16 页 27,936,230 B `e5b111fd0876`（修复前该章因横幅 526 直接失败）。
- `leercapitulo.co` 100 ch1：34 页 18,157,022 B `d3c71039`；Kingdom 895：21 页 13,201,090 B `8f5791cb`；
  One Piece 1276 章（无 1000 上限）。

镜像去重：`aurorascans.com` 与 `qimanhwa.com` 是 `qimanga.com` 的同字节镜像；`www.` 与 apex 视为同一站点。
所有 sha256 全值与命令见 `raw/downloads.jsonl`；**40 条回归记录**见 `raw/regression.jsonl`。

## 四、本轮完成的 squad（13 个站点）

| squad | 类型 | 结论 | 关键证据 |
|---|---|---|---|
| **S-INMANGA** | 原生适配器重写 | LIVE，评审 CHANGES_REQUIRED → spec rev 3 解决（代码未改） | ch1 32 页 16,629,493 B `a3cba8f6…`；ch3 + bundle 1-2；旧 CDN 依赖被证伪后降级为加固 |
| **S-VIOLET** | mangathemesia 家族能力（`ts_reader`） | LIVE，评审 APPROVE | `grabber/generic_tsreader.go` + `genericSpec.tsReader`；169 章；ch152 6 页 `f69f3e46…` |
| **S-RACKUS** | 零代码激活（已有 profile） | LIVE，评审 APPROVE_WITH_MINORS | `profiles activate` 走真实验证；348 章；ch100 20 页 `651a5bfc…`；A/B 隔离证明走 family 路径 |
| **S-JESTFUL** | 原生适配器修复 | LIVE，评审 APPROVE_WITH_MINORS → F1/F2/F3 已修 | 261 章；ch410 28 页 `fc28e135…`；列表页不再误判；www 不再被劫持 |
| **S-ECLIPSE** | 家族/顺序判断 | LIVE（Tcb，零代码，不启用 profile） | 14 章；ch14 30 页 11,247,125 B `7a83bb5f…`；两个家族级问题记入 backlog 而非硬修 |
| **S-LEERCAPITULO** | 原生适配器重写 + 去浏览器 | LIVE，评审 APPROVE_WITH_MINORS → F1/F3 已修 | 章节数 4/1/884/1276；11/34/21 页；`50490d8d…`/`d3c71039…`/`8f5791cb…`；无 Chrome 进程 |
| **S-RIZZ** | PlainHTML 页图过滤（跨站） | LIVE，评审 APPROVE_WITH_MINORS | 修复前横幅 526 导致整章 exit 1；修复后 29/16 页 `a145dafd…`/`e5b111fd…`；6 站回归零差异 |
| **S-FANFOX** | 现有适配器 + 错误真实性加固 | LIVE（无功能缺陷：直连停放页才是根因）+ FIX-12 | 466 章；ch1 54 页、ch430.6 8 页；`mangafox.me` 别名同 sha；空标题/空目录不再是静默 0 章 |
| **S-MANGABALL** | 原生适配器整站重写（域名 + API 迁移） | LIVE，评审 APPROVE_WITH_MINORS | `.net`→`.com`、无 CSRF 的 JSON API；Baki 1 章 34 页 `9447bb25…`；Tears 140、God of Blackfield 365；0 章标题 exit 1 |
| **LEAD-RECHECK gdscans / ksgroupscans** | 零代码（Tcb） | LIVE | DOM 0 章、`/ajax/chapters/` 13 / 25 章；Tcb 本就 POST 该端点 |
| **LEAD-RECHECK danke.moe** | 矩阵纠错 | LIVE | 原 E07 是探针喂了 `/series/` 列表页；真实作品页 2 章 5 页 |
| **S-VORTEX** | 原生适配器重写（Astro→TanStack） | LIVE，评审 APPROVE_WITH_MINORS → F2 已补测试 | `/api/post`+`/api/chapters`；60-frames 5 章（数组为准，非 totalChapterCount）；ch1 30 页 9,026,262 B `548073fe…`；锁定章 exit 1 |
| **S-ROLIASCAN** | 原生适配器修复（标题/去重/分页） | LIVE，评审 APPROVE_WITH_MINORS → F1/F2 已补测试 | 服务端 `N/A` 占位符 43.8%；ch10 文件名 `Chapter 10`、11 页 20,603,763 B `2bfabee9…`；One Piece 500→498；分页 200 页硬上限 |
| **S-MANGABATS** | 传输层归因（零代码） | LIVE（需 `-x`；直连 301→死镜像） | `ww3.mangabats.com` NXDOMAIN，不是适配器缺陷；13 章 36 页 8,926,352 B `ec828881…`；Referer 必须精确为 `https://www.mangabats.com/` |

其余站点（mangaread.org、rokaricomics.com、en-hijala.com、sacachispa.site、ezmanga.org、luacomic.org、
utoon、mangataro、zaimanhua、mangadenizi、mangak、kaynscan、weebcentral、drakecomic、mgeko、qimanga、
projectsuki 等）在上一批完成，证据同样在 `raw/downloads.jsonl`。

## 五、修复清单（详见 `fixes/fixes.md`）

| ID | 站点/家族 | 缺陷 | 结论 |
|---|---|---|---|
| FIX-01 | projectsuki | 章节号正则拒绝 `Ch. 51` | 已修，148 章可下 |
| FIX-02 | CLI | 拒绝"下载全部"仍退出 0 | 已修，改 130 |
| FIX-03 | MangaReader 家族 | 选择器与 Kotatsu 规则不符（D-44） | 已修，rokaricomics 60 章 |
| FIX-04 | Madara 家族 | 分页语义取反（D-45） | 已修，mangaread 33 页 |
| FIX-05 | profile | 启用死锁（authorization/verify） | 已修，`profiles activate` 走真验证 |
| FIX-06 | inmanga | 200+空 `result` 吞没、识别过宽、旧 CDN | 已修（旧 CDN 证据被证伪，降级为加固） |
| FIX-07 | jestful | 标题选择器过期、空 feed 静默、阅读页选择器错、列表页误识别 | 已修；评审 F1/F2/F3 由 Lead 补齐 |
| FIX-08 | mangathemesia 家族 | 阅读页无图时不会读 `ts_reader` | 已修，violet 169 章 |
| FIX-09 | leercapitulo | 全站选择器过期、标题失效、浏览器路径是死重 | 已修，1276 章无上限；F1/F3 由 Lead 补齐 |
| FIX-10 | PlainHTML | 页图收集把跨站横幅当页面（且该 URL 526） | 已修，rizz 29/16 页，6 站回归零差异 |
| FIX-11 | mangaball | 域名迁移 + Laravel→Next.js，旧 CSRF/表单/图片正则全部失效 | 已修，Baki 1 章 34 页、Tears 140 章、0 章标题 exit 1 |
| FIX-12 | fanfox | 停放页/移动页/空目录塌缩成 `No chapters found`；正则未锚定 | 已修，空标题/空目录报明确错误；`mangafox.me` 别名同 sha |
| FIX-13 | vortexscans | Astro→TanStack 迁移，`astro-island` 标记消失导致标题解析失败 | 已修，改走 `/api/post` + `/api/chapters`；30 页 `548073fe…`；直接 403 给出可诊断错误 |
| FIX-14 | roliascan | 服务端 `N/A` 标题、静默丢章号、无去重、空图不报错、分页可无限循环 | 已修，`Chapter <n>` 占位、typed error、去重、200 页硬上限；11 页 `2bfabee9…` |

## 六、PARTIAL / BLOCKED（诚实记录，不计入通过）

**PARTIAL（1）**
- `kenscans.com`：vcomics React 主题，13 个章节链接无数据端点（猜测 `api.kencomics.com` 404），BLOCKED_E10。
  现有 `Keyoapp` 适配器能识别站点但拿不到章节，不属于"可修的选择器问题"。

**BLOCKED（站点侧原因，不绕过）**
- `asurascans.us`：301 → 无关站点；真站 `.com` 为 Cloudflare 403 + 自定义 API。
- `cosmic-scans.com`：已变为成人站重定向；上游 `@Broken`。
- `mycomic.com`、`baozimh.com`/`twbzmg.com`：Cloudflare/网关 403。
- `comix.to`（SPA）、`mangafire.to`（`window.__config` 客户端签名 API）。
- `en-hijala.to` 已死，`en-hijala.com` 是活镜像。
- `utoon` 130/131：CDN 文件名双空格 404（站点自身缺陷），100 已验证。

## 七、诚实结论

1. **能可靠下载的站点从 29 增加到 33**（本轮新增 vortexscans、roliascan、mangabats，并把 natomanga 的
   传输层结论计入证据；三者分别证明"框架迁移后改走 JSON API"、"服务端脏数据 + 无界分页的防御"、
   "把 301 归因到传输层而不是硬改适配器"都能交付）。累计从最初的 1 个（mangadex 结构验证）到 33 个有 CBZ 证据。
2. **一个修复可以服务多个站点，但必须证明**：FIX-10 是 PlainHTML 的跨站过滤（rizz 修好、utoon 严格不变、6 站回归零差异）；
   FIX-09 只改 leercapitulo 一个文件；FIX-13 只改 vortexscans 一个文件；FIX-14 只改 roliascan 一个文件。
   这轮没有把"家族级改动"伪装成"站点级修复"，也没有把"需要代理"伪装成代码缺陷（mangabats 结论即 0 行改动）。
3. **两次"家族级缺口"被如实拒绝**：Madara 的 tcb-vs-profile 顺序问题影响 431 个 profile，章节号 float64 冲突需要
   以 URL/UUID 作章节身份——两者都超出单站 squad 的范围，记入 backlog，没有借一个站点顺手改全局。
4. **五次 spec 口径错误 + 三次探针/矩阵错误都被如实记录**（新增 rackus 之外：vortex 的 `totalChapterCount=5`
   与数组 5 条、roliascan 的 One Piece 500 上限）（rackus 283-284、jestful 149-150、mangaball 把原始行数当章节数；danke.moe 喂了列表页、jestful 喂了 `/manga-list.html`、leercapitulo 的 apex/www 重复计数），没有把结论错误算成下载器缺陷；矩阵脚本已加 apex/www 与 `mangafox.me`/`mangaball.net` 镜像归一。
5. **已知未修**：章节号 float64 冲突（`250.1` 与 `250.10` 撞车）；chapter 标题污染（`.chapternum` + 日期）；
   `--dry-run` 仍写验证证据；Madara `ProfileAdapter` 缺 AJAX 章节回退；`#chapter-protector-data` AES 未实现。
6. **一致性口径**：`PagesCount*2` 进度分母、镜像只计一次、`verify-cbz OK` ≠ 章节目录完整，三条已写进
   `errors/common-errors.md`，后续统计不得回退。

## 八、下一步（按优先级）

1. **Madara `ProfileAdapter` AJAX 章节回退**（asura-arch 设计）：一个实现者，先用有 profile 的站点做 QA；
   同时把 registry 中 tcb 与 profile-madara 的顺序问题作为一次独立的 Lead-owned 变更（含 golden-order 测试）。
   fanfox 的 P2 加固（host 锚定 + 空结果错误 + 别名）本轮已由 Lead 落地（FIX-12），不再挂起。
2. **章节号 float64 冲突**：需要以 URL/UUID 作章节身份，属于 M2 规模，先写设计再改。
3. `kenscans.com` 暂留 PARTIAL；若要继续，只能按"站点侧 BLOCKED"处理。
4. 继续按 `inventory/priority.csv` 排队（IDENTIFIED 35）；每站仍走 6 角色 squad，不超过 8 个并发子代理。
5. `mangabats`/`natomanga` 这类"必须代理"的站点在矩阵里保留 `LIVE_DOWNLOAD_VERIFIED`，但报告必须注明网络前提；
   `http` 层把 301→死镜像诊断成"不可解析主机"属于可选 P1，未在本轮纳入。

## 九、命令报错回顾（本轮）

| 报错 | 原因 | 处理 |
|---|---|---|
| `tail: cannot open 'docs/site-integration/fixes.md'` | 文档重组后路径变为 `fixes/fixes.md` | 用 `ls` 定位后按新路径读取 |
| `ValueError: dict contains fields not in fieldnames: 'note'` | 写 `priority.csv` 时用了不存在的列 | 按真实表头 `site_id,domain,family,adapter,bucket,priority,status,queue_reason` 重写 |
| `FetchChapter(slug="") returned no error` | 新测试把"空 slug"当非法值，但代码会回退到数字 | 删除该用例（空 slug + 数字是合法回退），保留 4 个真正会重定向请求的非法值 |
| PowerShell `ParserError`（`adapter's` 里的单引号） | bash 脚本被包在 PS 单引号字符串里，正文的 ASCII 单引号提前收尾 | 把追加文本写入临时文件，再用 Python 追加，避免在 PS 字符串里出现单引号 |
| `SyntaxError: unexpected character after line continuation` | 在 python heredoc 里对 f-string 套了转义引号 | 改用 `%` 格式化重写该行 |
| `_selcheck.go: no Go files` | 文件名以下划线开头，Go 忽略该文件 | 改为 `selcheck.go`（探针脚本，未进产品树） |
| `gofmt -l grabber/ \| grep jestful` 无输出 | 已格式化，grep 无匹配（退出码 1 属正常） | 忽略 |
| `go test ./...` 卡死 120 s（roliascan） | QA fixture 的 `has_more:true` + stub 每个 offset 返回同一页，生产分页无限循环 | QA 改成按 offset 切片 + 终止页；Lead 加 200 页硬上限与 replay 检测；新增 3 个分页测试 |
| `roli-impl` 与 `roli-qa` 同时改 `grabber/roliascan.go` 导致测试抖动 | 两个代理写同一核心文件 | Lead 裁定最终版本（impl replay 检测 + Lead EOF/total 语义），QA 只写 fixtures/测试 |
| `undefined: maxRoliascanPages` | 常量错放到函数体内 | 移到类型上方包级 const |
| `"sync/atomic" imported and not used` 等 | 并发写文件时读到中间态 | 等代理落盘后重跑，未改代码迎合编译 |
| `TestRoliascanFetchChaptersAcceptsEmptyTerminalPage` 只发 1 个请求 | 首页 `total:2` 已满足停止条件，第二页是死代码 | 改为首页 `has_more:true,total:5` + 空终止页 `has_more:false`，断言恰好 2 个请求 |
| 无输出/预期非零：`grep` 无匹配、`unzip` 不存在（改用 `verify-cbz`）、WSL `wsl2.autoMemoryReclaim` stderr | 环境或工具缺失 | 已用等价工具替代，不影响结论 |
