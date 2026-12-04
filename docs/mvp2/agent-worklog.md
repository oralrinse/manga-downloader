
## 恢复轮（2026-12-03 21:0x–21:5x）

两条只读小队把扫描只描述过、从未验证的簇做完了。

`madara-squad`（`docs/mvp2/agents/madara2/`）抽样 25 个「站点未被识别」的主机，股票 `tcb`
适配器 **0/25** 命中：1 个是股票 Madara、被 `Test()` 的技术细节挡住（`zazamanga.com`），
7 个是章节列表只存在于 `window.getChaptersUrl` + `data.last_page` 之后的 Madara，
6 个是 WordPress 但不是股票 Madara 系列页，10 个不是 WordPress 或已停，1 个在 Cloudflare 后。
它用 `-overlay` 补丁构建（未改任何共享文件）证明了三份可下载档案——正是这些证据使
slug 正则修法值得落地，而不是猜测。

`nextflight-squad`（`docs/mvp2/agents/nextflight/`）两处推翻了任务假设：簇是 40 个主机而不是
31 个；且 `grabber/flight.go` **没有章节列表解码器**，只有 `nextFlightStream`、
`extractBalancedJSON`、`FlightImages`。40 个今天全部不可用；20 个在解码器存在后可解，
14 个需要 `__NEXT_DATA__.pageProps` 或锚点推导，6 个纯 JS 或被墙。它用自带静态 harness
证明 `asuratoons.info`、`yaoiflix.fit` 可下载——这是未来写解码器时优先适配的对象，
不是「当前二进制能下载」的说法。

## 重启记录（2026-12-03 20:0x，按用户指示）

上一轮的九个并发 agent 在 17:32 前后集体失败（data-identity、unrecognised-triage、sweep-probe-b、hard-sites、integrity-qa、product-cli、sweep-probe-a）。其中 integrity-qa 与 product-cli 的产出经 Lead 审查后已经并入 `04f8756` / `a19d84e`；sweep-probe-b 的剩余任务被 Lead 自己跑的 `sweep2.py` 全量扫描（1,312 行）取代；data-identity 的产物由审计核对后进入 `docs/mvp2/data/`。

**仍未完成、本轮重启的三条线**（每条一个 agent，文件所有权互不重叠，Lead 保留 `grabber/registry.go`）：

| 线 | agent | 目标 | 文件所有权 |
|---|---|---|---|
| A | `plainhtml-clusters` | `w-number` 单系列 WP 网络（`w85.thetowerofgod.com` 等）+ `hentaireader.org` | `grabber/plainhtml.go`、`grabber/plainhtml_*_test.go` |
| B | `readfairy-adapter` | `readfairytail` / `read7deadlysins` / `readjujutsukaisen` / `readkingdom` 网络 | 新文件 `grabber/readfairy*.go` |
| C | `heavy-unrecognised` | `webtoonoku.org`(3841 章锚点)、`tonarinoyj.jp`(919)、`dashumanhua.com`、`pie.co.jp` | 新文件 `grabber/<site>.go` |

依据来自 `docs/mvp2/agents/unrecognised/_work/signals*.jsonl` 的 89 行指纹：63 行是 Cloudflare（不追）、2 行需要 JS、剩下 13 行的首页能直接看到章节链接。四条线都只允许新增文件/只追加 selector，不允许改共享引擎，不允许绕过任何访问控制。

### 重启线的结果（`mvp2b-20261203`）

| 线 | agent | 结果 |
|---|---|---|
| A | `plainhtml-clusters` | `w-number` 网络：新增 1 个选择器项 + `isLazyPlaceholderSrc`，`w85.thetowerofgod.com` 113 页、`w14.maid-sama.com` 30 页，均 L8。`hentaireader.org` 判为 blocked-by-runtime（`#readerarea` 空、画廊由 `reader-blob.js` 生成）。`w22…`/`w5…` 明确不纳入并写明原因。 |
| B | `readfairy-adapter` | 新增 `readfairy` 适配器，覆盖 4 域名；Fairy Tail 551 话、47 页 L8，Kingdom 937 话、21 页 L8，Nanatsu 402 话、20 页 L8。第 1 话因站点本身第 2 页是纯白图被占位图校验拒收——未绕过。 |
| C | `heavy-unrecognised` | 新增 `webtoonoku`（3,839 话）与 `tonarinoyj`（prev-chain JSON）两个适配器，均 L8；`dashumanhua`/`manhuagui` 判为需 JS，`pie.co.jp` 外链付费，`matogrosso.jp` 已停更。 |

三个 agent 都只写自己的文件；`grabber/registry.go` 与两个 golden 测试由 Lead 改（原生适配器数 55 → 58）。7 条证据由 Lead 自己用 `/tmp/md11` 跑了两轮（独立目录、独立进程）后经 `tools/mvp2/promote_pair.py` 落盘，未直接采信 agent 的单次结果。

### 交接轮（`mvp2d-20261204`）

实现会话的 PowerShell 无法启动 WSL（`Wsl/Service/CreateInstance/E_ACCESSDENIED`），所以它只写了代码、做了 HTTP 预检，`go build`、双跑下载与 `verify-cbz` 全部由 Lead 接手执行。链路记录如下。

| 环节 | 谁做的 | 证据 |
|---|---|---|
| Flight 章节解码 + `nextflight` 适配器 + Tcb 章节分页 + 2 条 PlainHTML 选择器 | 交接方写代码，Lead 审阅并格式化 | `grabber/flight.go`、`grabber/nextflight.go`、`grabber/tcb.go`、`grabber/plainhtml.go`；README 原生适配器数 55 → 59 |
| SQL/站点识别 | Lead | `tools/mvp2/identify` 跑 23 个候选主机；`clanmanhwa.com`/`kunmanga.co.uk`/`zinmanga.net` 的 403 是 apex 探测假象，`www.` 正常；`yaoflix.fit` 无 DNS，可用入口是 `yaoflix.nl` |
| 双跑 + 校验 | Lead | 6 站各两轮独立进程/独立目录，页名与页数一致、整包 sha256 一致、`verify-cbz` 双双 exit 0；199 页 / 63,316,530 字节 |
| 拒绝而非降标 | Lead | `rocksmanga.com` 真实 2 页（低于 3 页门槛）、`toongrab.com` 载荷 20 条对 32 个可见锚点（适配器报"不完整"并中止） |
| 矩阵/台账/派生数据/文档/校验清单 | Lead | 285 行 / 218 LIVE / 211 L8；台账 3,379 行、0 未处理；`verify_claims` 全过；`make_sums` 重生成 |

该轮的两条自我修正也记在这里：`grabber/nextflight.go` 需要 `gofmt`（当时未格式化）；`docs/mvp2/SHA256SUMS.txt` 原先引用 206 个未纳入 Git 的路径，现由 `make_sums.py` 的 Windows 路径读取逻辑 + 归档目录一并覆盖。
