# BAC × manga-downloader 独立架构评审

评审日期：2026-11-30
评审对象：ChatGPT 提出的「BAC 作为 manga-downloader 可选浏览器与资源采集后端」方案
评审方式：源码审计（两项目只读）+ 真实站点证据复核 + 隔离环境 PoC（BAC v0.5.0，端口 8791）
结论先行：**RESEARCH_ONLY** —— BAC 只作为开发期站点调查 / 夹具生成工具，不进入 manga-downloader 运行时依赖。理由与证据见下文。

---

## A. 两项目实际源码与基线

| 项目 | 路径 | HEAD / 版本 | 工作区状态 |
|---|---|---|---|
| manga-downloader | `H:\PersonalComputerSoftware\Code\repository\manga-downloader` | `ai/rework` @ `35fbfa897e464701dcd24f5e469f7c39e0100524` | 40 个已跟踪文件修改 + 83 个未跟踪文件（本轮未触碰） |
| BAC 开发树 | `H:\PersonalComputerSoftware\Code\bac-hh` | `feat/handoff-human-input` @ `33bcd6020c084d79a81cec1e15bd9ffe4da6a8f0` | v0.5.0，schema v7，Node 24，Playwright 1.65.1 |
| BAC 生产树 | `H:\PersonalComputerSoftware\Code\browserAutomation` | `1309bb5` | v0.3.2，daemon 占用 8790，本轮未动 |
| M1 RC 候选 | `H:\PersonalComputerSoftware\Code\bac-m1-rc` | 非 git 仓库 | E/E2/E3 是否已进 33bcd60 未能确认，记为本轮未决项 |

manga-downloader 关键基线：
- Go 仅存在于 WSL（`/home/larva/.local/go/bin/go`，1.26.5），仓库在 `/mnt/h/...`；根目录旧 `manga-downloader.exe`（2026-08-16）不可用于本轮结论。
- 适配器 53 个：49 native + 4 declarative profile；Mode 分布 http 35 / api 8 / browser 5 / generic 1 / declarative 4。
- 测试：90 个 `_test.go`、470 个 `func Test`、102 个 `httptest.NewServer`；唯一 env-gated live test 是 `grabber/foolslide_live_test.go:19-22`（`P10_LIVE_FOOLSLIDE=1`）。
- 证据体系：`docs/site-integration/inventory/site-test-matrix.csv`（88 行，2026-11-29 23:01）、`raw/regression.jsonl`（42 行，22:57）、`raw/downloads.jsonl`（47 行，22:57）、`errors/site-errors.csv`（54 行）。

站点计数（以矩阵和 csv 为准，而非报告叙述）：

| 指标 | 用户口径 | 实测 | 说明 |
|---|---|---|---|
| LIVE_DOWNLOAD_VERIFIED | 34 | 矩阵 34 行，其中 **33 行有章节+CBZ 证据** | 第 34 行是 `mangadex.org` 结构验证行：`chapters/pages` 为空、9,319,683 B |
| PARTIAL | 1 | 1（`kenscans.com`，E08 "no chapter list found"） | 见 C 节 PoC |
| IDENTIFIED | 34 | 矩阵 34、`site-errors.csv` E18 34 | `final-report.md` 写 35，是旧值 |
| UNREACHABLE | 19 | 19（全部 E03） | 其中 4 真 403、1 DNS、13 "no adapter matched" |
| 回归 | 42/42 | `regression.jsonl` 42 条、36 个唯一域名 | 无任何文档写 "42/42"；`final-report.md` 写 40/40，`regression.md` 写 17 站/19 次 |

证据新鲜度：所有产物为 2026-11-29 16:34–23:03；`final-report.md`（22:48）早于矩阵（23:01）与 regression（22:57），其 33/35/40 数字已被自身引用的文件取代。`downloads.jsonl` 无 status 字段，47 行中 45 行 `0/0`、1 行 `0/1`（mangataro 单页章节 verify 失败，属真值）、1 行 `1/-1`。

---

## B. 功能重合度矩阵

| 功能 | manga-downloader 当前实现 | BAC 当前实现 | 重复程度 | 是否适合复用 | 原因 |
|---|---|---|---|---|---|
| 浏览器生命周期 | `browser/` chromedp，共享一个 Chrome，全局互斥 | Playwright + CDP，持久化 profile，多标签 | 中 | 否 | md 的实现已够用；BAC 更强但引入第二运行时 |
| 持久化 Profile | 无（每次临时） | 有 | 无 | 有条件 | 唯一独有能力之一；但 0 个已验证站点需要登录 |
| JS 渲染 | comix / mkissa / mangafire / plainhtmlbrowser 真渲染 | 任意页面 | 高 | 否 | md 已有，且 mangapark 已有 CF 挑战 fallback（`mangapark.go:202`） |
| CF/JS 挑战 | `browser.GetHTML` fallback 已实现 | 真实 Chrome | 高 | 否 | 同一 egress 下 Chrome 也过不了 WAF（PoC：comix.to 403） |
| Cookie 抽取给 HTTP 层 | 有（`browser/browser.go:769-784` 抽 cookie + UA 给 http 包） | **无导出命令**（65 个命令无 cookie） | 低（md 更强） | — | 说明"浏览器引导 + 原生下载"在 md 内已具备雏形 |
| 人工接管 / Human Input | 无 | 有 | 无 | 暂不 | 15 个 login 站点无凭据，接入也无内容可下 |
| 网络请求/响应监听 | `GetAPIResponses`（按 URL 正则抓 JSON） | captures 全量 + body 归档 | 中 | 调查期可用 | 运行时不需要 |
| 响应体归档 | 无 | 有（8MB/16MB 上限） | 无 | 调查期可用 | 对漫画生产是额外复杂度 |
| Blob 存储/去重 | 无 | SHA-256 BlobStore | 无 | 否 | 图片字节由 Go 直接下载即可，去重收益低 |
| HLS/DASH 解析 | 无 | 有 | 无 | 否 | 与漫画图片无关 |
| DOM 快照 / 选择器扫描 | 各适配器自写选择器 | snapshot + css-scan | 中 | 调查期可用 | 生产排序仍需站点规则 |
| 站点识别/搜索/详情/章节 | 有（53 适配器 + 家族 + profile） | 无 | 无 | — | 不应融合 |
| 图片归属/顺序/完整性 | 有（适配器 + 校验 + 真值证据） | 无 | 无 | — | 不应融合 |
| 图片校验/打包/CRC/退出码 | 有（`validateImage`、`ArchiveCBZ`、exitcode 测试） | 无 | 无 | — | 不应融合 |

结论：真正重复的是"浏览器 + 渲染 + 网络观察"这一层，而这一层在 md 中已有可用实现（chromedp），且已验证站点对它零依赖。BAC 的独有能力（持久 profile、人工接管、响应体归档、BlobStore）恰好对应 md 当前**没有需求证据**的场景。

---

## C. 未完成站点根因矩阵

34 个 IDENTIFIED 的根因分布（逐条来自 `raw/discover-identified.jsonl` 与 `site-errors.csv`）：

| 根因类 | 数量 | 站点 |
|---|---|---|
| 发现启发式失败（首页 200 但抽不出 series URL） | 10 | agrcomics, anteikuscan, arvencomics, astrames, bluesolo, guya×2, mangahere, reaper-scans, taiyo |
| 403 / WAF / 反爬（含 comix 的 CF 硬阻断） | 16 | baozimh×4, bigsolo, genzupdates, hivetoons, kewnscans, mangalib, mangapark×2, mangitto×2, stonescape, team-shadowi, comix |
| DNS | 5 | edscanlation, laidbackscans, necroscans, rezoscans, starboundscans |
| TCP RST | 2 | renrensm.com / .org |
| TLS 拦截（本机环境） | 1 | 4uscans |
| HTML 解析缺陷 | **0** | — |

关键纠正：`kenscans.com` 是唯一的 PARTIAL，原先被归为"JS 渲染"，但 2026-11-30 的实测（见 F 节）表明其新域名 `kencomics.com` 的**章节列表与全部图片 URL 都在服务端 HTML 里**。它属于旧域名/旧选择器问题，不是浏览器问题。另：61 章里 61–67 为 K-Coins 锁定（price 100），适配器只取公开的 7–60（54 章），不碰付费内容。

### C.1 403/WAF 组代理复测（2026-11-30 13:25）

同一组 16 个 403 站点改用现有 `-x http://127.0.0.1:10808` 复测（`curl -L`，Chrome 141 UA，仅首页）：

| 站点 | 直连（11-29） | 经代理（11-30） | 结论 |
|---|---|---|---|
| twbzmg.com | 403 | **200** | 代理可解，待验证章节/图片 |
| twmanga.com | 403 | **200** | 代理可解 |
| genzupdates.com | 403 | **200** → genztoons.org | 已有 GenzToon 原生适配器 |
| hivetoons.org | 403 | **200** | 已有 Hivetoons 原生适配器 |
| kewnscans.org | 403 | **200** | Keyoapp HTML，`#chapters` 是否命中待验证 |
| mangalib.me | 403 | **200** | 已有 Mangalib api 适配器 |
| stonescape.xyz | 403 | **200** | 已有 Stonescape 原生适配器 |
| baozimh.com / cn.bzmgcn.com | 403 | 301/302 → www.baozimh.com **403** | 门禁需浏览器 PoW |
| mangapark.page | 403 | 403（→ mangapark1.com） | 仍阻断 |
| mangapark.to | 403 | **523**（源站 CF 523） | 站点侧故障 |
| bigsolo / mangitto / mangtto / team-shadowi / comix.to | 403 | **403** | 硬 WAF，浏览器同样不通（comix 已证） |

结论：16 个 403 中 7 个经代理首页 200，其中 4 个已有原生适配器，只剩 twbzmg/twmanga/kewnscans 三个候选；也就是说这一类的"最低成本方案"首先是 `-x`，不是 BAC。注意首页 200 不等于章节/图片可下，需逐站 0.25 pd 验证后才能改矩阵。

| 站点 | 当前失败根因 | BAC 能否解决 | 仍需开发内容 | 最低成本方案 | 证据 |
|---|---|---|---|---|---|
| agrcomics.com | 首页 200、0 个 series 链接：列表选择器/正则未命中 | 未知（无 SPA 证据） | 抓首页确认列表容器，补 family 规则 | 0.25–0.5 pd | discover-identified count=0、无 error |
| anteikuscan.fr | 同上 | 未知 | 同上 | 0.25–0.5 pd | count=0 |
| arvencomics.com | 同上 | 未知 | 同上 | 0.25–0.5 pd | count=0 |
| astrames.fr | 同上 | 未知 | 同上 | 0.25–0.5 pd | count=0 |
| bluesolo.org | 同上 | 未知 | 同上 | 0.25–0.5 pd | count=0 |
| mangahere.cc | 同上 | 未知 | 同上 | 0.25–0.5 pd | count=0 |
| reaper-scans.fr | 同上 | 未知 | 同上 | 0.25–0.5 pd | count=0 |
| taiyo.moe | 同上 | 未知 | 同上 | 0.25–0.5 pd | count=0 |
| guya.moe / guya.cubari.moe | 探测脚本把 `/series/` 列表页当详情页；适配器本身正确 | 不需要 | 修探测脚本 | 0 pd | api-series-kaguya.json 200 |
| baozimh.com | 跳 cn.bzmgcn.com 403；真实 Chrome 过 `__gatekeeper_challenge` | 部分（过门禁 ✓，取图 ✗） | cookie 导出、4 段分页、CDN 顺序 | 浏览器过门禁 + 原生下载，1–2 pd | Chrome 200 / 287,357 B；Go 403 |
| cn.bzmgcn.com | 同 baozimh 镜像，403 | 同上 | 同上 | 同上 | 403 |
| twbzmg.com | 跳 cn.cnbzmg.com 403 | 同上 | 同上 | 同上 | 403 |
| twmanga.com | 跳 cn.dzmanga.com 403 | 同上 | 同上 | 同上 | 403 |
| bigsolo.org | 403 | 未测；大概率 WAF | 代理/egress 复测 | 0.25 pd | 403 text/html |
| genzupdates.com | 403 | 未测 | 代理复测 | 0.25 pd | 403 |
| hivetoons.org | 403 | 未测 | 代理复测 | 0.25 pd | 403 |
| kewnscans.org | CF TLS 指纹，Go 403；代理 200，37 页已验证 | 不需要 | 无 | `-x` 代理，0 pd | 403 → proxy 200 |
| mangalib.me | 403 | 未测 | 代理复测 | 0.25 pd | 403 |
| mangapark.page | 跳 mangapark1.com 403；代码已有浏览器 fallback | 部分 | 无（fallback 已在） | 复用现有 fallback | `grabber/mangapark.go:202` |
| mangapark.to | 403，域名已停泊到 comicpark.org | 不能 | 无 | 标记 DEAD | 403 + 跳转 |
| mangitto.com | 跳 mangtto.com 403 | 未测 | 代理复测 | 0.25 pd | 403 |
| mangtto.com | 403 | 未测 | 代理复测 | 0.25 pd | 403 |
| stonescape.xyz | 403 | 未测 | 代理复测 | 0.25 pd | 403 |
| team-shadowi.com | 403 | 未测 | 代理复测 | 0.25 pd | 403 |
| comix.to | SPA；Chrome 仍 CF 403 硬阻断 | 不能 | 无 | 无（换 egress 也未必） | Chrome "Sorry, you have been blocked" |
| edscanlation.fr | NXDOMAIN（10.255.255.254:53） | 不能 | 换 resolver/egress 复测 | 0 pd | no such host |
| laidbackscans.org | NXDOMAIN | 不能 | 同上 | 0 pd | no such host |
| necroscans.com | resolver "server misbehaving" | 不能 | 同上 | 0 pd | server misbehaving |
| rezoscans.com | NXDOMAIN | 不能 | 同上 | 0 pd | no such host |
| starboundscans.com | NXDOMAIN | 不能 | 同上 | 0 pd | no such host |
| renrensm.com | TCP RST（104.21.86.71:443） | 不能 | 换 egress | 0 pd | connection reset |
| renrensm.org | TCP RST（172.67.181.32:443） | 不能 | 换 egress | 0 pd | connection reset |
| 4uscans.com | 本机 TLS 拦截（x509 unknown authority） | 不能 | 装 MITM CA 或换出口 | 0 pd | x509 error |

**需要浏览器的站点数结论**：34 个 IDENTIFIED 中，浏览器只对 Baozimh 4 行有实证价值（且只是"过门禁"），mangapark 2 行已有 fallback，comix 实测失败；其余 26 行是 DNS/RST/TLS/发现启发式/egress 403，浏览器无法改变。已通的 33 个站点中，**没有一个依赖 browser-mode 适配器**（comix/mkissa/mangafire/plainhtmlbrowser 均不在 LIVE 名单；leercapitulo 标着 browser 但代码从不调用浏览器）。

---

## D. 接口可行性

manga-downloader 的数据模型（源码）：
- `grabber/chapter.go:31-40`：`type Page struct { Number int64; URL string; Transform func([]byte) ([]byte, error) }`；`Chapter.Pages []Page`。
- `FetchChapter` 只返回 URL 列表；真正的字节在 `downloader/fetch.go:202` `fetchFileOnce` 里由 `http.Get` 取得，`validateImage` 在 `:232` 把关，产出 `downloader.File{Data []byte; Page uint}`。
- `packer.ArchiveCBZ(ctx, filename, []packer.File, progress)`（`packer/cbz.go:19,40`）是导出的，新增一个 `cmd` 子命令"目录 → CBZ"约 100 行、零核心改动。

BAC 实际契约（v0.5.0）：
- 10 条 HTTP 路由，其余全部是 `POST /api/commands/:name`；**没有二进制端点、没有 Range、没有流式下载**。
- `resource.blob` 把整个文件 base64 进 JSON（不给 `maxBytes` 时不设上限）；`resource.blob_export` 由 BAC 侧 `copyTo` 到 `data/exports`（`gateway.ts:1041-1101`）。
- `resource_captures` 行带 `page_id/session_id/frame_id/request_id`，但没有"本次导航"边界；`resources` 按 `sha256(method+url)` 去重、`resource_pages` 只追加，`resource.list?pageId=` 是生命周期过滤而非导航过滤。唯一正确的章节隔离是 `captures WHERE page_id=? AND id > watermark`。
- 没有 DOM ↔ capture 的关联 API；同一 URL 多次返回内容时 `latestSha256` 取最后一条；重定向按最终 URL 记录。

对 7.2 的逐条回答：

1. **按章节隔离 capture**：能，但必须客户端维护 `watermark`（capture id）；API 本身不提供导航边界。
2. **同 URL 多次不同内容**：不能自动判定，`latestSha256` 会选错；必须按 capture id 区间取。
3. **重定向后 DOM URL ↔ 响应**：无映射 API；且 PoC 中 DOM 的 `public//upload` 与 capture 的 `public/upload` 已不一致，naive 匹配必失败。
4. **缓存 / Service Worker**：304 被跳过、SW 命中常 `failed`，拿不到字节；没有重取机制（只能 `resource.body source=refetch` 单条重取）。
5. **预算**：单响应 8MB 上限（长条 webtoon 可能超）、总盘 2GB 且**无 GC**，超预算后所有 capture 永久 `disk-budget-exceeded`；4 个 CDP body reader 全局共享。
6. **导出拷贝**：`read` 全量进内存 + `copyTo` readFile+writeFile，Go 再读一次 = 3 份拷贝；base64 更差。
7. **全局 lease**：整个 daemon 一个 AI 会话，TTL 120s，Go 必须周期 heartbeat；多章并发会被串行化。
8. **Go 中断清理**：`dispatch` 无 abort signal，客户端断开不取消导航，无 page TTL/孤儿回收；只能靠人工 `page.close`。

可连接的三条路径：
- **P1（最低侵入）**：BAC `blob_export` → 共享临时目录 → 新增 `md import` 子命令 → `ArchiveCBZ`。约 100–200 行，不动核心；但没有章节/顺序/完整性语义，等于把站点逻辑留在外部。
- **P2（中等）**：给 `Page` 增加可选字节来源（`fetch.go:70-95` 处判断），保留 `validateImage` 闸门，约 20–40 行 + 全部适配器回归。
- **P3（完整后端）**：新增 `backend` 抽象（URL / bytes / headers / 顺序 / 完整性 / 取消 / 错误分类），需要改 `FetchChapter` 契约与进度、退出码、测试。

真正做成"可选后端"是 P3，工作量见 E 节；P1 只是"外部导入"，不能算 BAC 后端。

---

## E. 五种方案对比

评分：低=1，中=2，高=3（"成本/复杂度/耦合"越低越好；"能力"越高越好）。

| 维度 | A 现状 | B 仅迁移浏览器适配器 | C 可选后端 + Generic Adapter | D BAC 仅调查 | E 外部 Skill 编排 |
|---|---|---|---|---|---|
| 初始开发成本 | 0 | 6–9 pd | 29–44 pd | 1–2 pd | 2–3 pd |
| 单站适配成本 | 0.1–3 pd | 同 A | 同 A + BAC 规则 | 同 A（更快定位 API） | 同 A + 胶水 |
| 长期维护成本 | 中 | 高（双运行时） | 很高（双运行时 + 协议 + 版本） | 低 | 中 |
| 新增站点速度 | 中 | 中 | 不快（先补 BAC 缺口） | 快（调查提速） | 中 |
| 真实下载成功率 | 高（33 站有证据） | 高 | 未证明（13 个部分体无截断标记） | 高 | 高（人工把关） |
| 下载性能 | 高（Go 并发） | 高 | 低（单 Chrome + 4 reader） | 高 | 中 |
| 并发能力 | 高 | 高 | 低（全局 lease） | 高 | 低 |
| 跨平台 | 好（单二进制） | 好 | 差（Node + Chrome + daemon） | 好 | 中 |
| 部署复杂度 | 低 | 中 | 高 | 低（仅开发机） | 中 |
| 可测试性 | 高（470 测试/httptest） | 中 | 低（daemon + 真 Chrome） | 高 | 低 |
| 可维护性 | 高（单语言） | 中 | 低（双语言 + 协议） | 高 | 中 |
| 对现有代码侵入 | 无 | 中 | 高 | 无 | 无 |
| BAC 版本耦合 | 无 | 高 | 高 | 低（工具） | 低 |
| 无人值守能力 | 高 | 高 | 中（handoff/lease） | — | 低 |
| 对人工参与需求 | 无 | 无 | 可能 | 开发期 | 每次运行 |

依据要点：
- "29–44 pd"= BAC 通用缺口 9–12 + Go client 4–6 + 接入 3–5 + Generic Adapter 6–10 + 迁移 2–3 + 测试/部署 4–6（详见 G/I）。
- 方案 B 的 6–9 pd 里，迁移收益接近零：4 个 browser 适配器贡献 0 个已验证站点，其中 3 个（comix/mkissa/mangafire）当前不可达。
- 方案 D 的 1–2 pd 是"把 BAC 当抓包/快照工具"的学习与脚本成本，换来的是 API 发现速度，不改变运行时。
- 方案 E 的胶水成本低，但每次运行都要人和 AI 在场，不能作为下载器的常规能力。

---

## F. PoC 结果（2026-11-30，隔离环境）

环境：`BAC_DATA_DIR=%TEMP%\bac-poc-data`、`BAC_PORT=8791`、`BAC_PROFILE=%TEMP%\bac-poc-profile`、`BAC_ALLOW_EVAL=1`；health 返回 v0.5.0，token 48 字符；生产 daemon（8790）未触碰。网络经系统代理 `127.0.0.1:10808`。

站点选择：对照组 kencomics.com（原 PARTIAL）；动态组 comix.to；反爬组 baozimh.com。

| 站点 | 链路 | 结果 | 页/图数 | 顺序 | 字节/哈希 | 耗时 | 请求数 | 人工 |
|---|---|---|---|---|---|---|---|---|
| kencomics 系列页 | 原生 curl | 200 | 61 章（7–67；61–67 为 K-Coins 锁定 → 公开 54 章） | 有（URL 编号） | 251,007 B | <2 s | 1 | 无 |
| kencomics 章节页 | 原生 curl | 200 | 14 图（01–14） | 有 | 120,172 B | <2 s | 1 | 无 |
| 单图 01.webp | curl | 200，但 30s 超时 | 1 | — | 1,284,636 B 声明；实收 868,352 B | >30 s | 1 | 无 |
| kencomics 系列页 | BAC page.new | **TIMEOUT**（goto 30s），页面卡 loading；但文档 capture 完整 | — | — | 251,374 B，sha256 `b3d2c73d912470ee4c684e5d3f5fa542f8ef7808acfbf7a45a21a5673d8173b1` | 30 s+ | 多 | 无 |
| kencomics 章节页 | BAC 滚动 120 次 | 14/14 图已加载 | DB 27 capture / 14 URL；13 个 idle-finish 部分体 + 13 个 playwright 完整体 + 1 完整体 | 可按 URL 编号推 | 部分体 `truncated=0`，RIFF 声明 1,284,636 B 实际 98,304 B | ~40 s | 250 captures / 33.1 MB | 无 |
| baozimh.com | BAC Chrome | **200，PoW 通过** | 首页 287,357 B | — | 标题「包子漫畫」 | ~20 s | 多 | 无 |
| comix.to | BAC Chrome | **403 CF 硬阻断** | 0 | — | "Sorry, you have been blocked" | ~10 s | 多 | 无 |

关键观察：
1. kencomics 的"JS 渲染"结论是错的：章节列表与图片 URL 全在静态 HTML。P13 的 `#chapters` 假设（`grabber/keyoapp.go:152`）只适用于旧域名/旧模板。系列页可见列表只有 26 个链接（7、43–67），完整 61 章只在 React Flight payload 的 `initialChapters` 里——只抓 DOM 会静默漏章。
2. BAC 能渲染、能抓到全部 14 张，但**字节不可信**：13 个 idle-finish capture 是部分体（2.5s idle 定时器在响应结束前触发），`truncated` 仍为 0；同一 URL 的完整体来自 1.5s 后的 playwright fallback。客户端若取第一条/最新一条，可能拿到截断的 webp。`resource.captures` API 只返回 229 行 / 20 图行 / 10 URL，而 DB 是 250 行 / 27 图行 / 14 URL——不能用该 API 判断完整性。
3. URL 归一化：DOM `public//upload` vs capture `public/upload`，naive 匹配失败；必须归一化或按 resource id 关联。
4. 同一图片 capture ×2（preload + img），去重逻辑必须放在"页面顺序"之外，否则会改页数。
5. lease 在 120s 后过期，PoC 中途返回 `LEASE_NOT_AI`，需重新 `lease.begin`。
6. baozimh 是 BAC 唯一有实证价值的场景：真实 Chrome 解掉了 `__gatekeeper_challenge`；但 BAC **没有 cookie 导出命令**（65 个命令里没有），HttpOnly cookie 无法交给 Go；章节还是 4 段分页。
7. comix.to 证明：对硬 WAF，浏览器不是银弹。

**字节证据（DB 直查，page `9ae594c2-9893-4b64-be8a-28f2e5f59489`）**：250 captures / 33,109,111 B；图片 14 URL / 27 capture。13 个 idle-finish 部分体（示例 01：98,304 B，sha256 `db9fae2e205f3ba105cf59ef09bf3f75ca2251f370ac1de86de5be1ad4298b94`，RIFF 声明 1,284,636 B，`truncated=0`）+ 13 个 playwright-fallback 完整体 + 14 号单行完整体。完整体 sha256（可直接用于回归）：

```
01 1,284,636 ae0bf4248b60caf34bf601a4b0ca1939d9c7c25c4e5d0b9c160da03260878506
02   829,088 3b04c84e1ed664cac23b08f23ee779231fe0d12393600c5a61c91ff6ce5c9edf
03 1,075,342 6bfce0912600eff79a2ca913520e89a2d7de9bb7cc1b1c3a94ae940138b3d818
04 1,036,166 ff6e3940e9e61c85dc5565af8d675ab0fa0bb36a57eb33f1027f60fd4134d233
05 1,301,436 7dcd701e1dcd8622ac6794c5919ddd16c433ced89712cfa36a52712287567106
06   913,754 1bb381d44607fb2df4e77ec730dc1aebfe485c34ece90cbb57f97590e7cab776
07 1,177,992 23a44bbc6693586ba495a633fd49ec335bbfb957fd2398aeca782da932ae3b6a
08   925,266 0e33f94384121c8958b191d9b67a97fe21bd9f591823a3ffc647855c33277e2c
09   702,820 cd2f2c5614e0c7e91b3d47d55daa522a94ef43bc22a9be8267b560b1630c3824
10 1,040,334 177bf9bc0d01702deddab6a25d4a3800619459a40ffeac5e7d3bb1b2a5c0e863
11   952,838 78d847884461fe1f831ce444f29099f13d02ea5402d205f44245b47b0df65dea
12 1,154,516 ff61b939730871abac68421003f777ea3c28d3c0d9fb8cc98270516105b33a45
13   922,308 a3e88d969889c05ff1a4c2cf98fe0fa0b798b4de64b5f0472f18e2821f886583
14   418,790 36a8c837828b8fc5747269758e1b0379f93bedc375e28d57d8256e498dc9e0b3
```

BlobStore 共 288 文件 / 36,225,558 B（含 baozimh/comix 页面的文档与 JS，不只漫画图）。

未测：登录态站点、多章并发、长篇（200+ 章）磁盘/内存曲线、断点续传、人类接管。相关结论按"未验证"处理。

---

## G. 对 ChatGPT 方案的批评

**判断正确的：**
1. 不合并项目、不把漫画业务放进 BAC、保留 md 独立运行——方向正确。
2. 用本地 HTTP API 而不是 MCP/直读 SQLite——进程隔离正确。
3. 避免大量图片走 Base64 JSON——正确，PoC 也证明 blob 走 JSON 很重。
4. "已能 HTTP/API 下载的站点不迁移"——正确，且应是硬约束。
5. "不假定一个通用 Adapter 能适配所有站点"——这句自我限定是对的，但后面仍低估了它需要的站点规则量。

**缺少源码依据的：**
1. "减少浏览器控制、认证状态、二次请求的重复开发"——md 已有 chromedp、已有 CF fallback、已有 cookie→HTTP 抽取；重复量远小于假设。
2. "BAC 捕获成功 = 拿到漫画正文"——PoC 直接反例：13 个 idle-finish 部分体被标记为 captured，`truncated=0`，同 URL 另有完整体。
3. "resource.captures 可按章节隔离"——API 没有导航边界，必须客户端 watermark。
4. "Blob 去重不影响页序"——物理去重确实不影响，但当前没有"逻辑页列表"概念，实现时极易把 ×2 的 preload 当重复页删掉。

**高估 BAC 的地方：**
- 捕获完整性（缓存/晚到/304/SW 全部缺口）；
- 通用 Adapter 的可行性（图片归属、顺序、完整性仍需站点规则）；
- 并发（全局 lease + 单 Chrome + 4 reader）；
- 反爬（comix 实测 403）；
- 可运维性（无 GC、2GB 永久熔断、无取消/回收）。

**低估 manga-downloader 的地方：**
- 470 个测试、102 个 httptest、exitcode 端到端测试、真值证据链；
- 53 个适配器 + 家族 + profile 的边际成本模型（0.1–0.25 pd/站）；
- 现有浏览器层已经能"渲染 + 抽 cookie + 交给 HTTP"；
- 已通 33 站中 0 站依赖 browser-mode。

**过度设计：**
- 为 ≤6 个（实际可能 1–4 个）浏览器必需站点引入一整套 BlobStore/lease/capture 协议；
- HLS/DASH、WebSocket、iframe 覆盖对漫画图片下载基本无用；
- Generic BAC Adapter 的 YAML 只覆盖"选择器"，覆盖不了滚动策略、分页、虚拟列表、总页数、失败重试——这些才是成本大头。

**不应该融合的模块：** packer、validate、图片顺序、完整性判定、去重语义、退出码、站点注册表、证据/验收体系。

**更便宜的路径（按优先级）：**
1. 先修 kencomics（0.5–1 pd，纯 HTTP）。
2. 对 16 个 403/反爬站点先试 `-x` 代理/换 egress（2026-11-30 复测：7/16 经代理首页 200，其中 4 站已有原生适配器），再谈浏览器。
3. 对 Baozimh：用现有 chromedp 过一次 PoW，导出 cookie（需要给 browser 包加 cookie 导出，约 0.5 pd），走原生 HTTP；不引入 BAC 运行时。
4. BAC 只用来抓 API JSON / 生成 fixture。

---

## H. 最终架构决策：RESEARCH_ONLY

**决策：不把 BAC 接入 manga-downloader 运行时。** BAC 定位为开发期调查工具（抓包、快照、API 发现、夹具生成），并以 EXTERNAL_WORKFLOW 的轻量形态使用（人/AI 用 BAC 调查，用原生 Go 实现并验收）。明确拒绝 OPTIONAL_BACKEND / FULL_INTEGRATION；LIMITED_INTEGRATION 保留为未来选项，触发条件见下。

理由（按权重）：
1. **需求不成立**：33 个已验证站点 0 个依赖浏览器；34 个未完成里浏览器只对 Baozimh 4 行有实证价值，comix 实测失败，mangapark 已有 fallback。
2. **成本不对称**：完整接入 29–44 pd ≈ 整个 P13 预算（33.75 pd，80% CI 29–41），而节省最多 1.5–6 pd；净负 25–40 pd。
3. **正确性不达标**：BAC 不能保证"全部页、正确序、无漏页、字节完整"（PoC 13 个部分体无截断标记、同 URL 双体、URL 归一化差异、无导航隔离），而这些恰是 P13 的真值门槛。
4. **反爬不成立**：同 egress 的 Chrome 过不了 CF 硬阻断；能过的 PoW 场景也缺 cookie 导出。
5. **维护面翻倍**：双语言、双进程、daemon 生命周期、schema 版本、lease/heartbeat、无 GC 的磁盘预算。

适用条件（满足任一再重新评估）：
- 连续 5 个以上站点在 HTTP/代理/现有 chromedp 全部失败且 BAC 能过；
- BAC 补齐：二进制导出、导航 id、DOM↔capture join、cookie 导出、GC/配额、取消/回收（≤ 9–12 dev-days 内完成且有测试）；
- 有真实登录需求且用户提供凭据（当前 0 个）。

主要风险：把"调查工具"误当"生产后端"；Baozimh 类站点被反复重做；BAC 版本升级破坏协议。

---

## I. 后续开发计划（不改架构）

阶段 1（已完成，0.5–1 pd）：kencomics.com 原生适配器
- 新增 `grabber/kencomics.go`、`grabber/kencomics_test.go`；注册表新增 `kencomics`（排在 `keyoapp` 之前），`kenscans.com` 由 Kencomics 接管（从 keyoapp 域名列表移除，registry/keyoapp/ezmanga/矩阵测试同步更新，native 计数 50）。
- 解析 React Flight payload 的 `initialChapters`：全量 61 章（7–67），跳过 `isPermanentlyLocked`/`isLockedByCoins` 等锁定标记，只保留公开 54 章（7–60）；图片取 `storage.<host>/public/upload/series/<slug>/<nn>.<ext>`，按文件名编号排序并去重。
- 验证：单元测试（合成 payload）+ 真实抓取 HTML 回放（BAC PoC 捕获的 251,374 B 系列页与 120,539 B 章节页，`KENCOMICS_*_HTML` 触发）→ 54 章、7..60、14 图、顺序 1..14，PASS；`go test ./...` 全绿。
- 未完成：真机下载 → CBZ → `verify-cbz` 尚未执行——2026-11-30 13:10 起该站对本机 egress（直连与 `-x 127.0.0.1:10808` 相同）返回 Cloudflare "Attention Required!" 403，真实 Chrome 同样被拦。矩阵暂维持 PARTIAL，待 egress 恢复后补 LIVE 证据（约 0.25 pd）。
- 停止条件：若章节列表在别的作品页不完整（分页/懒加载），只补该站规则，不引入浏览器。

阶段 2（1–2 pd）：未完成站点分诊
- 16 个 403/反爬：先 `-x` 代理复测（kewnscans 已 200），再决定是否值得浏览器；
- 10 个发现启发式：修探测脚本的 series URL 抽取，不写适配器；
- DNS/RST/TLS：标记 DEAD/BLOCKED，不计入适配器缺陷；
- 每站 timebox 0.5 pd。

阶段 3（可选，≤2 pd）：Baozimh cookie-bootstrap spike
- 用现有 chromedp 过 PoW → 导出 cookie（给 `browser` 包加 `Cookies()`）→ 原生 HTTP 抓章节；
- 若图片 CDN 不需要 cookie 或可从 HTML 拿到，则 1 pd 内完成；否则停止，标记 BLOCKED。
- 不做 BAC 运行时依赖。

阶段 4（调查工具化，1 pd）
- 固定两条 BAC 配方：`capture-api`（抓 JSON 响应找接口）与 `snapshot-fixture`（保存 DOM/HTML 做测试夹具）；
- 只在开发机使用，不进 CI、不进发布包。

停止条件（全局）：
- 任一任务 >2× 估算即停；
- 需要登录/付费/绕过访问控制即停（P13 既有约束）；
- BAC 需要 >2 pd 的新通用 API 才能服务单个站点即停，改原生。

BAC 降低 P13 工作量的正确方式：**调查提速，而不是运行时替代**。用它把"这个站到底有没有 JSON API / 图片 URL 从哪来"从半天缩到十分钟，然后仍用 Go 写适配器、跑 470 个测试、留真值证据。这样既不增加运行时依赖，也能吃到 BAC 的真正长处。

---

## 附：证据位置

- `docs/site-integration/inventory/site-test-matrix.csv`（88 行）
- `docs/site-integration/raw/discover-identified.jsonl`（41 行）
- `docs/site-integration/errors/site-errors.csv`（54 行）
- `docs/site-integration/raw/regression.jsonl`（42 行）、`raw/downloads.jsonl`（47 行）
- `docs/site-integration/final-report.md`（22:48，旧值）
- PoC 现场：`%TEMP%\kencomics-series2.html`、`%TEMP%\kencomics-ch7.html`、`%TEMP%\bac-poc-data`、`%TEMP%\bac-poc-profile`
- 源码：`grabber/keyoapp.go:144-175`、`grabber/chapter.go:31-40`、`downloader/fetch.go:202-232`、`packer/cbz.go:19,40`、`src/api/server.ts:42-197`、`src/core/gateway.ts:748-1101`、`src/core/collector.ts:34-79,309-366,771-776`
