# mvp2 — 执行情况报告（失败子任务恢复轮）

本文件回应本轮指令：核验 `90d2544` 的真实状态，对每个失败子任务做出处置
（已集成 / 已完成 / 恢复重派 / 已放弃），执行优先级最高的恢复工作，并在改动后
完成验收。所有数字都取自磁盘上的生成器（`tools/mvp2/report_numbers.py`、
`tools/site-matrix/gen_matrix.py`、`tools/mvp2/ledger.py`）而非手写。

## 1. 起始状态核验

| 项目 | 结果 |
|---|---|
| HEAD | `90d2544` "docs(mvp2): record the final gate and the shipped-tree provenance" |
| 工作树 | 干净（`git status --porcelain` 空） |
| 分支 / 推送 | `ai/rework`，未推送（本轮仍未推送） |
| 发布候选 | `mvp2-dist-af36414`（5 个产物，可复现：两次独立构建 5/5 同哈希） |
| 规范矩阵 | 277 行 / 210 LIVE / 203 L8（本轮开工时） |
| 台账 | 3,379 行，0 未处理 |
| 队列 | 1,668 个可测行全部有结果，无「有资格但无结论」的行 |

## 2. 失败子任务处置

九个 agent 在 17:32 前后同时死亡。逐个核对其落盘产物后的处置：

| 子任务 | 落盘状态 | 处置 | 依据 |
|---|---|---|---|
| `data-identity` | `docs/mvp2/data/*` 完整，`verify_claims.py` 全过 | **已集成**（无重跑必要） | 快照/清单/重对齐/身份/stats 全部可复现 |
| `integrity-qa` | 已提交 `04f8756`；flat-card 规则由我回滚 | **已完成** | 短章注释、resume、隔离、transform 校验全部在树内 |
| `product-cli` | 已提交 `a19d84e` | **已完成** | 站点目录、`--config`、退出码、错误分类 |
| `hard-sites` | jjmhw + MANWA 两个适配器已注册并 L8 | **已完成** | 证据在 `docs/site-integration/raw/downloads-mvp2-*.jsonl` |
| `sweep-probe-a` | 90/90 已测 | **已完成** | 结果行全部在 `agents/sweep-probe-a/results.jsonl` |
| `sweep-probe-b` | 停在 59 行，余 11 个候选未测 | **已由覆盖关闭**（不重跑） | 那 11 个在 Lead 全量扫描里已有结论；队列 0 行无结果 |
| `unrecognised-triage` | 只有 scratch，无结论 | **恢复重派 → 已由 Lead 完成** | 见 §3 的三分类器与 `triage.csv` |
| `verify-l8-final` 之外的两个小队（madara / nextflight） | 本轮新派 | **已重派并交付** | 见 §4 |

结论：九个失败者中，**四个已完成、一个已集成、一个由覆盖关闭、一个由 Lead 亲手补完**，
真正需要重派的只有两条「簇」研究线（madara、nextflight）。

## 3. 补完的 triage（原 `unrecognised-triage` 的职责）

新增永久工具 `tools/mvp2/triage_unrecognised.py`（只读、确定性），把每个没有归档
下载的站点按**已记录证据**分类，而不是给判定：

| bucket | sites | 含义 |
|---|---:|---|
| `no-series` | 1,119 | 首页应答但未发现系列链接（多为规则库碎屑） |
| `wall` | 250 | 403/429/Cloudflare 等外部阻断，不绕过 |
| `unknown` | 159 | 证据不足，保持未定 |
| `next-flight` | 40 | Next.js/Nuxt 载荷，需共享解码能力 |
| `reader` | 29 | 章节可列、阅读页失败 |
| `wordpress` | 20 | WordPress 模板，但不是股票 Madara 系列页 |
| `chapter-list` | 15 | 系列页可读、章节列表为空 |

`docs/mvp2/agents/unrecognised/triage.{md,csv}` 记录了分类口径、复现命令与后续分派，
并明确写了「这是分类器，不是判定」。这条线从「无结论」变成「可执行的三条后续」。

## 4. 恢复执行的两条线

### 4.1 Madara 簇（`madara-squad`，只读）

抽样 25 个「站点未被识别」的主机，股票二进制 **0/25** 命中（说明台账并未过期）：

| 桶 | n | 代表 |
|---|---:|---|
| a 股票 Madara，适配器本应命中 | 1 | `zazamanga.com` |
| b Madara，章节列表只在 JS/JSON 之后 | 7 | `clanmanhwa.com`、`harimanga.*`、`kunmanga.*`、`zinmanga.*`、`diamondfansub` |
| c WordPress，但不是股票 Madara 系列页 | 6 | `bacakomik`、`razure`、`scantrad-union`、`shirodoujin`、`woopread`、`heavenmanga.com`（存疑） |
| d 非 WordPress / 已停 | 10 | `9grid`、`toon-hub`、`ycscan` 等 |
| e 被墙 | 1 | `webtoonlib.to`（Cloudflare 403，未绕过） |

它用 `-overlay` 补丁构建（**未改任何共享文件**）证明了三份档案可下载，这就是
a 桶修法的成本依据。

### 4.2 Next.js 簇（`nextflight-squad`，只读）

两处推翻了任务前提：簇是 **40** 个主机而不是 31 个；`grabber/flight.go` **没有**
章节列表解码器（只有 `nextFlightStream`、`extractBalancedJSON`、`FlightImages`）。
40/40 今天不可用；**20 个**在解码器存在后可解，14 个需要 `__NEXT_DATA__.pageProps`
或锚点推导，6 个纯 JS/被墙。它用自带静态 harness 证明 `asuratoons.info`、
`yaoiflix.fit` 可下载——按「共享原语优先」规则，这是一个**能力缺口**，不是 40 个站点
各自的问题，因此本轮不写，记入剩余问题第 23 条。

## 5. 本轮的生产修复

| 提交 | 变更 | 为什么 |
|---|---|---|
| `f9af988` | `cmd/root.go`：进度条改走 `lockedWriter`，与日志行共用 `progressMu` | 审计 S4 第 19 条：mpb 直写 `barOutput` 会切断日志行；新增 `cmd/progress_writer_test.go` 用「重入即失败」的 writer 证明 |
| `cfcdf01` | `tools/mvp2/triage_unrecognised.py` + triage 文档 | 补完死掉的 triage 子任务 |
| `8f68284` | `packer/filename.go`：`* < > \|` 及 Windows 保留设备名处理、空名回落 `untitled` | 输出名在 Windows 上会失败；已核对所有已记录档案名不含这些字符，历史哈希不受影响 |
| `1459c96` | `cmd/catalog.go`：`catalog stats` 说明快照的 `nsfw` 是上游标签 | 快照 3039/588 与矩阵评级并存会让用户困惑 |
| `1534841` | `grabber/tcb.go` slug 正则（可选尾斜杠、单段）；章节行接受 `div.wp-manga-chapter`；`grabber/plainhtml.go` 丢弃属性碎片候选并新增 `joinImageURL` | 两个**通用**解析缺陷，见 §4.1 与 `oremanga.net` 证据；不是为单个站点放宽标准 |

`1534841` 的效果（同一提交构建的二进制 `/tmp/md17`，两次独立运行、独立目录）：

| 站点 | 结果 | pages | bytes | sha256 |
|---|---|---:|---:|---|
| `zazamanga.com` | L8 | 152 | 10,726,030 | `4419cfeb7456e594…`（与小队的补丁构建一致） |
| `oremanga.net` | L8 | 120 | 24,783,352 | `6ea731861158f825…` |

两次运行整包同哈希，`verify-cbz` 均 exit 0。

## 6. 当前数字（由生成器输出）

| 指标 | 值 |
|---|---:|
| 规范矩阵行数 | 279 |
| LIVE_DOWNLOAD_VERIFIED | 212（GENERAL 170 / ADULT 38 / UNKNOWN 4） |
| L8 | 204 |
| LIVE 行中的不同 CBZ 哈希 | 205 |
| BLOCKED / HISTORICAL / UNREACHABLE / ALIAS | 24 / 22 / 20 / 1 |
| 本轮新独立源（`mvp2c-20261203`） | **2**（272 页 / 35,509,382 B） |
| 台账 | 3,379 行，**0 未处理**；LIVE 221（42 早期 + 119 L7 + 60 L8）；UNRECOGNISED 202 |

## 7. 验收

- `gofmt -l`：干净（仅一个历史遗留的 `docs/site-integration/squads/…/selcheck.go`，非本项目源码）。
- `go vet ./...`：干净。
- `CGO_ENABLED=0 go test ./... -count=1`、`CGO_ENABLED=1 go test -race ./... -count=1`：全绿（见最终答复的实测输出）。
- 真实站点回归（`tools/mvp2/regress.sh`，用本轮二进制）：**9 个站点全部 SAME**，
  包括所有走改过的 `Tcb.Test()` 的站点（flash-manga、hentai1、mangadrama…）与两条新源。
- `verify-cbz`：两份新档案 + 前述回归档案全部 OK。
- 归档：`artifacts/manga-downloader-cbz/mvp2c-20261203/`（2 个 CBZ）。
- 校验清单：`docs/mvp2/SHA256SUMS.txt` 由 `tools/mvp2/make_sums.py` 重新生成并 `--check` 干净。
- 发布候选：在本轮最终提交上重建（见 `docs/mvp2/install/`）。

## 8. 被放弃 / 判定不投入

| 对象 | 判定 | 原因 |
|---|---|---|
| `mangaball.net`、`webtoonlib.to` 及各 Cloudflare 站点（252 个 `wall`） | 放弃 | 外部阻断，按规则不绕过 |
| `manhuagui.com` / `dashumanhua.com` | 放弃 | 阅读器是打包 `eval(...)`，零 `<img>`，需要 JS 运行时；单站收益不足 |
| `hentaireader.org` | 放弃 | 阅读页图集由混淆脚本生成，`SiteSelector` 无此能力 |
| `pie.co.jp` / `matogrosso.jp` | 放弃 | 内容外链亚马逊 / 站点自行公告停止更新 |
| `w22.thebeginningaftertheendmanga.com`、`w5.theexiledheavyknight.com` | 暂不纳入 | 前者章节列 102/259、无分页能力，纳入即截断；后者模板不同 |
| Next.js 解码器 | 本轮不写 | 需新共享原语（约 20 站），按「共享能力优先、单站不放宽」规则留作下一轮 |
| Madara b 桶分页（7 站） | 本轮不写 | 需要读 `window.getChaptersUrl` 并翻页，属独立改动；证据已记录 |

## 9. 仍需用户决定

1. 是否安装 938 个已生成但未安装的 profile（会改变 `profiles list` 的体积与语义）。
2. 是否授权修正 `MangaResources` 上游数据（`check_results.final_url` 错位、`nsfw` 标签）。
3. 公开发布策略（未签名、arm64 未在硬件上执行、fixtures/CBZ 仅限本地）。

## 10. 剃除之后还剩多少站点

按 §8 的判定把「无价值 / 外部阻断 / 明确放弃」的行剃掉，剩余需要决策或加工的行数如下
（`tools/mvp2/remaining_after_strike.py`，数据来自 `remaining-ledger.csv` 与
`agents/unrecognised/triage.csv`）：

| 分组 | 行数 |
|---|---:|
| 全库（台账） | 3,379 |
| 已 LIVE（含 11 个别名行，独立源 210） | 221 |
| 无需再碰：DEAD 1,237 + NO_SERIES 1,057 + BLOCKED 252 + BROKEN 213 + UNREACHABLE 81 + NOT_REACHABLE 21 + OTHER 2 | 2,863 |
| 仍需决策/加工 | **284** |
| 按证据明确剃除（§8 的 7 个） | 7 |
| **剃除后剩余** | **277** |

这 277 行按「工作性质」拆分：

| 性质 | 行数 | 说明 |
|---|---:|---|
| `unknown` | 136 | 只有一次探测结论，需要逐个再看；历史探测命中率约 0.6%（8/1,312），预期产出低 |
| `next-flight` | 39 | Next.js/Nuxt 载荷；其中 20 站载荷已证实可解，写一个共享 Flight 章节解码器即可覆盖 |
| `reader` | 27 | 章节列表可读、阅读页失败，多为选择器/JSON 端点问题 |
| `wall` | 20 | 证据显示 403/429/Cloudflare，按规则应一并剃除（剃后 257） |
| `wordpress` | 19 | Madara 但章节列表走 JS；其中 7 站已由小队证实「读 `window.getChaptersUrl` + 翻页」可解 |
| `chapter-list` | 14 | 系列页可读、章节列表为空，多为选择器或模板差异 |
| `HISTORICAL` | 22 | 历史 LIVE，需要复验而非新适配 |

结论：**真正有具体证据、值得下一轮投入的是 39（Next.js）+ 19（Madara JS 分页）+ 14（章节列表）
+ 27（阅读页）≈ 99 行**；把 20 个已证实被墙的行也剃掉，则「待决策」为 257 行。注意这仍是
**域名行**数，其中含镜像；按别名折叠后的独立内容源会少于这个数。

## 11. 交接轮（`mvp2d-20261204`）收口

这一轮由另一会话写代码、由 Lead 接手验证（该会话的 PowerShell 无法启动 WSL）。

### 三线状态

| 线 | 交接时的状态 | 收口状态 |
|---|---|---|
| T1 共享能力 | Flight 解码器、`nextflight` 适配器（20 域名）、Tcb 章节分页、2 条 PlainHTML 选择器已写；Go 构建/双跑/校验全部被 WSL 阻断 | **完成**：6 个独立源两次独立下载、整包 sha256 一致、`verify-cbz` 双双通过（199 页 / 63,316,530 字节）；`clanmanhwa.com` 归档与早期 overlay 补丁构建逐字节相同 |
| T2 阅读页/章节列表批量 | 44 个目标已逐站记录、19 份阅读页 HTML 留档、2 条选择器已写但未验证 | **部分完成**：`hentaimanga.me` 已验证为 L8；`fliptru.com.br` 的系列页现在 404（站点改版），选择器保留但无证据，其余目标见第 23 条 |
| T3 历史复验与发布收口 | 22 站代理预检完成；`kaynscan.org`/`mangaball.com` 复现跨域 301；RC6 扫描 267 套存量归档，266 通过（`mangawow` 旧归档 2 页） | **收口**：48 个 Tcb LIVE 站点回归——41 逐字节相同、3 站自身内容变化（页数不变；`rdscans.com` 用改动前二进制同样得到新哈希）、4 项环境性失败（2 个第 1 话已不在列表、1 个 429、1 个传输 EOF）；默认 6 站回归 6/6 相同 |

### 数字

矩阵 285 行 / 218 LIVE（175 GENERAL、39 ADULT、4 UNKNOWN）/ 211 L8 / 212 个不同 CBZ；
台账 3,379 行、**0 未处理**、227 LIVE（其中 66 个 L8）；
`verify_claims.py` 全过；`make_sums.py` 807 项、0 问题。

### 发布候选

`v1.9.6-mvp2`，从 `9e4a74a` 构建：linux/amd64、linux/arm64、windows/amd64 与两个
`verify-cbz`。干净环境（空 `HOME`、`env -i`）在 Linux 与原生 Windows 上均通过
`--version` / `sites` / 真实章节下载（归档哈希与证据一致）/ `verify-cbz` / 不写配置；
arm64 仍为仅构建、未执行。

### 未做

`fliptru.com.br`（系列页 404）、`rocksmanga.com`（真实 2 页章节）、`toongrab.com`（载荷与可见
锚点不一致）、以及第 23 条列出的阅读页/路由缺口；这些都有记录，没有被降标吸收。
