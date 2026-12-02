# 剩余工作计划（2026-11-30 重基线）

> **状态（2026-12-01，P19 执行轮之后）**：本文是 11-30 15:30 的计划快照，其中的
> "34 LIVE""40 LIVE / 6 PARTIAL / 89 行"等数字已被 P14–P19 实测取代，**不要再引用**。
> 当前唯一权威数字见 `docs/site-integration/inventory/site-test-matrix.csv`
> （由 `tools/site-matrix/gen_matrix.py` 生成，汇总见同目录 `matrix-summary.txt`）：
> **84 LIVE（p19 39 个、p18 22 个、p16 2 个、p15 1 个）/ 28 LIVE_HISTORICAL_2026-11-29 /
> 24 BLOCKED / 1 IDENTIFIED / 20 UNREACHABLE**，L8 = 82（p19 的 39 个 LIVE 站点全部完成了第二次独立复跑）。
> 矩阵的 `latest_result` 列记录每行最新一次尝试：目前唯一被标红的是
> `bluesolo.org`（P15 有归档，P18 直连与代理均 523）。
> W0–W5 与 G1/G2 门禁的结论仍然成立：G1 因 PARTIAL≠0 未达标，G2 pilot 4/20 = 20%
> 低于 60% 门槛，因此 M2 全量激活与 M3 保持关闭。

> 本文取代 P13 计划里"下一步直接进 M2"的默认假设。基线来自 2026-11-30 15:30 的实测，
> 不是文档里的旧数字。所有估算单位为 pd（1 人日），口径与 `docs/p13-plan/` 一致。

## 0. 一页结论

**先收口已有资产，再决定要不要投家族运行时。**

1. 未来约 **6.75 pd** 做 W0–W5：冻结基线、补 kencomics 最后一步、把"适配器已写好但没 LIVE 验证"的
   8 个站跑成 LIVE、把 34 个 IDENTIFIED 分诊干净、重建矩阵真值。
2. 然后用 **2 pd 的 M2.0 实验**回答一个问题：682 个未激活 profile 里，活着的站点到底能不能
   用现有 ProfileAdapter 解析成功？成功率 ≥60% 才投 10.5 pd 的 M2；否则停。
3. **不要**先开 M2 全量，也**不要**再逐个手写新适配器——这两条都已被现有数据证伪为低性价比。

近期目标（W0–W5 完成时）：

| 指标 | 现在 | 目标 |
|---|---|---|
| LIVE_DOWNLOAD_VERIFIED | 34 | 38–42 |
| PARTIAL | 1（kenscans.com） | 0 |
| IDENTIFIED | 34 | ≤15，且每条都有归因 |
| 未归因的 UNREACHABLE | 19（全是 E03） | 19（分类为 DEAD/BLOCKED 后可接受） |
| 矩阵与文档一致 | 否（多处漂移） | 是，脚本生成 |

## 1. 基线（2026-11-30 实测）

### 1.1 代码与测试

- HEAD `35fbfa8`，分支 `ai/rework`，领先 origin 26 个提交；**130 项未提交改动**
  （40 项 tracked 修改 + 90 项 untracked）。
- 适配器总数 **54**：native 50 + profile 4（madara / mangareader / mangathemesia / foolslide）。
  682 个 profile 仍未激活（M1 的刻意决定）。
- `go test ./... -count=1` **全绿**（2026-11-30 15:31，WSL Go 1.26.5）：
  catalog / cmd / downloader / grabber(7.6s) / http / internal/integration / packer /
  packer/imgfmt / profile / ranges / tools/verify-cbz 全 ok。
- 备份存在：`H:\PersonalComputerSoftware\Code\backups\manga-downloader-p13-m1-20261129` 与
  `...-p13-site-20261129`。

### 1.2 站点矩阵 `docs/site-integration/inventory/site-test-matrix.csv`

88 行 = 88 个不同域名，无重复行；状态：

| 状态 | 数量 | 说明 |
|---|---|---|
| LIVE_DOWNLOAD_VERIFIED | 34 | 有章节+CBZ+verify 证据 |
| PARTIAL | 1 | kenscans.com（S1249，E08；适配器已被 Kencomics 取代，矩阵未更新） |
| IDENTIFIED | 34 | 10 发现启发式 + 16 403/WAF + 5 DNS + 2 RST + 1 TLS |
| UNREACHABLE | 19 | 全 E03 |

注意：`docs/site-integration/final-report.md` 的"33/35/19"是 11-29 的历史快照，已过期；
以 CSV 的 34/1/34/19 为准。CSV 的 `site_id` 列有空值（如 `manhua.zaimanhua.com`），但域名唯一。

### 1.3 网络（今天 15:30，Chrome 141 UA，直连 | 代理 127.0.0.1:10808）

| 站点 | 直连 | 代理 | 结论 |
|---|---|---|---|
| kencomics.com | 403（5,663 B CF 拦截页） | 403 | 硬阻塞未解除 |
| kenscans.com | 301 | 301 | 跳 kencomics.com，同样 403 |
| twbzmg.com | 301 | 301 | 有 Baozimh 适配器 |
| twmanga.com | 301 | 301 | 有 Baozimh 适配器 |
| kewnscans.org | **200**（243,638 B） | 200 | 直连已恢复，可做 LIVE 验证 |

### 1.4 三个工作线的真实状态

| 工作线 | 已完成 | 未完成 |
|---|---|---|
| P13 主线 | M1 真值基线（321 tests、8 硬门槛） | M2 家族运行时（10.5 pd）、M2.5（3）、M3（6.5，条件）、M4（3.5） |
| 站点集成 | 34 LIVE、54 适配器、13 个 squad 修复 | 1 PARTIAL、34 IDENTIFIED 未归零、矩阵/文档漂移 |
| BAC 评审 | 报告 A–I、RESEARCH_ONLY 决策、PoC 字节证据、C.1 代理复测 | 阶段 2 分诊（部分做）、阶段 3 Baozimh spike、阶段 4 配方 |

## 2. 未完成工作的重新归因

### 2.1 为什么 34 个 IDENTIFIED 比看上去值钱得少

| 桶 | 数量 | 真实剩余动作 |
|---|---|---|
| 发现启发式失败 | 10 | 先修**探针**再谈适配器；guya 已确认是探针喂错页面（列表页当详情页），适配器本身正确 |
| 403/WAF | 16 | 代理复测后 7 个首页 200：twbzmg、twmanga（Baozimh）、kewnscans（Keyoapp）、genzupdates（GenzToon）、hivetoons、mangalib、stonescape —— **全部已有 native 适配器**，只差 LIVE 验证 |
| DNS | 5 | edscanlation、laidbackscans、necroscans、rezoscans、starboundscans：标记 DEAD，不修 |
| TCP RST | 2 | renrensm.com/.org：同上 |
| TLS | 1 | 4uscans：同上 |

**结论**：新增适配器代码的需求几乎为零。剩下的是"验证 + 归因 + 记账"，不是"再写 34 个适配器"。

### 2.2 2 个适配器已写好但没进 LIVE 的典型

- `kewnscans.org`：Keyoapp 家族，直连今天已 200。priority.csv 记 ch1 Bootstrap 37 页
  （sha 前缀 `e05aedcb`），只差一次端到端 CBZ。
- `kenscans.com` / `kencomics.com`：`grabber/kencomics.go` 已解析 React Flight payload
  （61 章 → 公开 54 章，14 图），合成单测 + 真实 HTML 回放都 PASS；只差真机下载。
  注意 registry 里 Kencomics 已接管，矩阵仍写 Keyoapp/E08，是旧账。

### 2.3 P13 M2 的前提没有被验证

P13 的 M2 预算 10.5 pd，理由是 431 Madara + 170 MangaReader + 71 MangaThemesia = 672 profiles，
按 ≤0.25 pd/站摊薄。但：

- 672 个 profile 里有多少站点**今天还活着**？没有数据。
- 88 个已盘点站点里 34 个 IDENTIFIED / 19 个 UNREACHABLE，16 个卡 WAF；
  可达性才是瓶颈，不是解析。
- M1 刻意没激活 profile；现在激活等于把 682 个未验证配置直接暴露给用户。

所以先做一次 **2 pd 的抽样实验**（W5），用数据决定 M2 去留；这比直接承诺 10.5 pd 诚实。

## 3. 工作分解（WBS）

### W0 · 冻结与基线（0.5 pd，无依赖）

**动作**
1. 把 130 项未提交改动按逻辑分 3 个 commit（不要一个巨型 commit）：
   - `p13-m1: truth baseline`（T1–T6/E1 + 报告）
   - `site-integration: 13 squads + adapters + matrix`（含本轮 34 LIVE 证据）
   - `kencomics: react-flight adapter + bac review`
2. 提交前重跑：`go build ./... && go test ./... -count=1 && go vet ./...`。
3. 记录 `git rev-parse HEAD` 与 `porcelain` 计数到 `docs/p13-plan/baseline-snapshot.md` 的续页。
4. 推不推 origin 由用户决定（26 个旧提交 + 新提交都在本地）。

**产出**：干净的 `git status`，或至少"未提交清单已冻结 + 哈希已记录"。
**验收**：`git status --porcelain | wc -l` 从 130 降到 0；测试仍全绿。

> 风险提示：R01 触发条件就是"工作区未提交且丢失"。这一步是所有后续工作的前提。

### W1 · kencomics 收尾（0.25 pd，外部阻塞）

**前置**：egress 恢复（直连或代理至少一条对 kencomics 返回 200）。
**动作**
```bash
# 构建（WSL）
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader
CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md .
CGO_ENABLED=0 go build -o /tmp/verify-cbz ./tools/verify-cbz

# 下载（先 1 章试水，再全量）
mkdir -p /tmp/kencomics
/tmp/md -u https://kencomics.com/series/liberal-arts-x-natural-sciences \
  -o /tmp/kencomics --format cbz -r 2
/tmp/verify-cbz /tmp/kencomics/*.cbz
```
**验收**：exit 0；`verify-cbz` 输出 OK；CBZ 页数与章节页 14 图一致；
矩阵 S1249 从 PARTIAL 改 LIVE（adapter 改 Kencomics，补 chapters/pages/sha256）。
**失败处理**：仍 403 → 保持 PARTIAL，记录"站点侧 WAF"，不绕过、不猜 API。

### W2 · 已写好适配器的 8 站 LIVE 验证（2 pd）

目标站点（全部已有 native 适配器，矩阵仍是 IDENTIFIED）：

| 站点 | 适配器 | 备注 |
|---|---|---|
| S0265 baozimh.com | Baozimh | 可能要 cookie/gatekeeper，见 W7 |
| S0831 genzupdates.com | GenzToon | 代理 200 |
| S1053 hivetoons.org | Hivetoons | 代理 200 |
| S1252 kewnscans.org | Keyoapp | 直连 200，ch1 37 页已探 |
| S1750 mangalib.me | Mangalib | API 模式 |
| S2843 stonescape.xyz | Stonescape | 代理 200 |
| S3078 twbzmg.com | Baozimh | 301，可能跳到可读域 |
| S3080 twmanga.com | Baozimh | 同上 |

**步骤（每站 ≤0.25 pd）**
1. 找一部 3–10 章的短篇作为样本（站点列表页 / catalog）。
2. `go run ./tools/site-probe -url <series> -proxy http://127.0.0.1:10808 -out /tmp/probe.jsonl`
   —— 只读探针，确认 adapter/chapters/pages 与 page_hosts。
3. 下载 1 章 → CBZ → `verify-cbz`；通过后再下全样本。
4. 把 chapters/pages/bytes/sha256/exit/verify_exit 写回矩阵；error_code 清空。

**验收**：每站 `download_exit=0` 且 `verify_exit=0`；页数与探针一致。
**预期**：+4–8 LIVE。Baozimh 三域若卡在 JS cookie，转入 W7，不硬啃。

### W3 · 34 个 IDENTIFIED 分诊（1.5 pd）

3a. **10 个发现启发式**（0.75 pd）
- 名单：agrcomics、anteikuscan、arvencomics、astrames、bluesolo、guya×2、mangahere、
  reaper-scans、taiyo。
- 先用 `-discover` 让探针自己找详情页；区分三类：探针 bug（喂错页面）、适配器缺 selector、
  站点改版。guya 已知是探针 artifact，修探针脚本即可。
- 验收：每站落到 LIVE / DEAD / NEEDS_ADAPTER 三态之一，不允许"未知"。

3b. **8 个 DNS/RST/TLS**（0.25 pd）
- 5 DNS + 2 RST + 1 TLS 统一标 `DEAD`，写 `errors/site-errors.csv`，从 IDENTIFIED 移出。
- 停止条件：不修死域名（P13 已 DROP）。

3c. **16 个 403/WAF 收口**（0.5 pd）
- 已有 C.1 复测数据；补一次今天的复测（WAF 会变），把 7 个 200 的推进 W2；
- 剩下 9 个标 `BLOCKED_WAF`，注明直连/代理/浏览器三路证据，不再逐站折腾。

### W4 · 真值同步（0.5 pd）

1. 用 `tools/site-audit/build_matrix.py` / `build_stats.py` 从 raw JSONL **重新生成**矩阵，
   不手改 CSV。
2. 修 `docs/site-integration/final-report.md` 的过期数字（33/35/19、40/40），
   或加"历史快照，真值见 CSV"的横幅。
3. 同步 `architecture.md` 的 profile/适配器数、`testing.md` 的测试数（M1 遗留漂移）。
4. 给矩阵加 `last_verified_at` 列（若脚本允许），否则在报告里写死验证日期。

**验收**：`build_stats.py` 重跑结果与 CSV 一致；文档里不再出现互相矛盾的数字。

### W5 · M2.0 可行性实测（2 pd，决策门）

**问题**：682 个未激活 profile 中，活着的站用现有 ProfileAdapter 能解析成功的比例是多少？

**方法**
1. 从 catalog 分层抽样 20 个未激活 profile（Madara 10 / MangaReader 5 / MangaThemesia 5），
   避开已知死域名。
2. 对每个：`md catalog show <id>` 拿 base_url → `site-probe -identify-only` 判可达 →
   可达的跑 `profiles verify --id <id> --chapters 1 --images 2`（或探针等价路径）。
3. 记录四列：可达 / 章节解析 / 图片解析 / 失败归因（selector、JS 门禁、403、DOM 改版）。
4. 写 `docs/p13-m2/pilot-report.md`，附 20 行原始记录。

**决策规则（写死）**

| 可达样本解析成功率 | 决定 |
|---|---|
| ≥60% | 进 M2 全量（10.5 pd），先做 F1–F4 + 章节身份（float64）设计 |
| 30–60% | 只修 F1–F4 服务已激活家族，不批量激活 profile；M2 降级为 5 pd（只做 F1–F4） |
| <30% | 关闭 M2/M3；保留 native 路线 + M4 的 H1 账本 |

**注意**：M2 的 10.5 pd 里必须包含"章节号 float64 冲突"（`250.1` vs `250.10`）的
URL/UUID 身份设计，否则 431 个 Madara profile 激活后会出现静默去重错误。

### W6 · 条件工作（只有 W5 放行才做）

- M2 全量：F1–F7，10.5 pd；门禁见 `docs/p13-plan/final-plan.md:219`。
- M2.5 证据门：20 站记录 + 图片成功率，3 pd。
- M3 Legado 转换：仅当 M2.5 图片成功率 ≥60%，6.5 pd。
- M4 规模化：H1 `md status --sites` 四态账本、H2 变更检测、H3 准入，3.5 pd。

### W7 · BAC 收尾（1 pd，可选，不阻塞主线）

- 阶段 4 配方（1 pd）：`capture-api` + `snapshot-fixture` 两条调查配方，只上开发机，
  不接运行时（决策见 `docs/bac-fusion-review.md` H 节）。
- 阶段 3 Baozimh cookie-bootstrap（2 pd，**仅当** W2 证明三个 Baozimh 域只差 JS cookie 才启动）：
  chromedp 过 `__gatekeeper_challenge` → 导出 cookie → 原生 HTTP。失败即停。

## 4. 顺序与时间线（1 人）

| 天 | 内容 | 产出 |
|---|---|---|
| D1 | W0 commit + W2 探针批跑（8 站） | 干净基线 + 8 份 probe JSONL |
| D2–D3 | W2 逐站下载/verify + W1（若恢复） | +4–8 LIVE，PARTIAL 归零 |
| D4 | W3 分诊（10 启发式 + 8 死站 + 16 WAF） | IDENTIFIED 降到 ≤15 |
| D5 | W4 矩阵重建 + 文档同步 | 真值一致 |
| D6–D7 | W5 抽样 20 profile + pilot 报告 | M2 go/no-go |
| D8+ | W6 或 W7，按决策 | — |

并行建议：W2 的 8 站可以 2 个 worker 并行（互不写同一文件）；W3 的调查类可与 W2 并行；
W0 的 commit 必须串行在一切之前。

## 5. 决策门

| 门 | 时点 | 通过条件 | 不通过 |
|---|---|---|---|
| G0 | W0 后 | 测试全绿 + 工作区干净 + 备份可恢复 | 停，先修 R01 |
| G1 | W2/W3 后 | LIVE ≥38，PARTIAL=0，IDENTIFIED 全部有归因 | 降级：只保留已验证站点，不再追数量 |
| G2 | W5 后 | 抽样解析成功率 ≥60%，且单站成本 ≤0.5 pd | 关闭 M2/M3，转 native + H1 |

## 6. 停止条件（继承 P13，新增两条）

1. 任一任务超估算 2 倍 → 记录不修，进 backlog 尾部。
2. 需要登录 / 付费 / 绕过授权才能继续 → 停。
3. 为接入一个站点需要给 BAC 加 >2 pd 的新 API → 停（BAC 只读决策不变）。
4. 站点侧 WAF 三路（直连/代理/真实浏览器）都 403 → 标 BLOCKED，不猜 API、不逆向。
5. **新增**：为凑站点数而放宽 NSFW/授权过滤 → 直接否决。
6. **新增**：M2 抽样 <30% 仍有人提议"先全量激活再修" → 否决，按 G2 执行。

## 7. 风险

| ID | 风险 | 触发信号 | 缓解 |
|---|---|---|---|
| R1 | 130 项未提交改动丢失 | `git status` 异常 / 磁盘故障 | W0 先 commit；已有两份备份 |
| R2 | kencomics 的 WAF 长期不解除 | 连续 3 天 403 | 保持 PARTIAL，不阻塞其他工作 |
| R3 | 矩阵继续漂移 | 文档数字与 CSV 不一致 | W4 改为脚本生成，禁止手改 |
| R4 | M2 投入后 profile 大面积失效 | pilot 成功率低 | G2 前置，先花 2 pd 再决定 10.5 pd |
| R5 | Baozimh 三域只差 cookie，但 cookie 方案不稳 | 下载 302 到 challenge | 只在 W2 证据充分时做 W7 阶段 3 |
| R6 | 站点在验证后改版 | 1 周内复测失败 | 矩阵记 `last_verified_at`，H2 变更检测（M4） |

## 8. 明确不做

- 不把 BAC 接成运行时后端（RESEARCH_ONLY 不变）。
- 不做 Legado 解释器 / JS 引擎 / Mihon/Venera 运行时。
- 不修死域名（DNS/RST/TLS 8 站）。
- 不为"100+ 站点"目标放宽准入。
- 不在 W5 决策前开 M2 全量。
- 不碰 M1 RC 补丁核对与安全加固（原 P13 范围外）。

## 9. 完成定义（DoD）

- [ ] `git status --porcelain` 为空；HEAD 哈希记入 baseline。
- [ ] `go test ./... -count=1` 全绿（含 kencomics 测试）。
- [ ] 矩阵：LIVE ≥38、PARTIAL=0、每条 IDENTIFIED 有桶和归因、`last_verified_at` 有值。
- [ ] kencomics 真机 CBZ + `verify-cbz` OK（或明确记录"WAF 阻塞"并保持 PARTIAL）。
- [ ] `docs/p13-m2/pilot-report.md` 存在，20 行原始记录 + G2 结论。
- [ ] `docs/site-integration/final-report.md` 数字与 CSV 一致。
- [ ] 本文档的 W0–W5 全部关闭，W6/W7 有明确的"做/不做"决定记录。

## 10. 执行记录（2026-11-30 15:30–16:00）

### W0 冻结 — ✅ 完成

- commit `4eedcaf`（parent `35fbfa8`，branch `ai/rework`）：P13-M1 真值基线 + 站点集成 + kencomics 适配器。
- `.gitignore` 补了本地 scratch（`dist/`、`squads/`、`.codex/`、`.dsh/*` 但保留 `.dsh/skills/`），`git status --porcelain` 为空。
- `go test ./... -count=1` 全绿；`gofmt -l grabber/` 只剩既有的 `mangadex.go`（本会话未碰）。

### W2 适配器站点 LIVE 验证 — ✅ 完成 6/8

| 站点 | 结果 | 证据 |
|---|---|---|
| kewnscans.org | LIVE | Keyoapp，16 章；ch1 = 80 页，CBZ 239,789,431 B，verify-cbz 0；直连可下 |
| genzupdates.com | LIVE | GenzToon，17 章；ch1 = 26 页 AVIF，35,998,944 B，verify-cbz -allow-avif 0；走代理 |
| hivetoons.org | LIVE（适配器重写） | 站点迁到 vcomics React 主题，原 astro-island 解析器报 `could not find the astro-island tag holding totalChapterCount`；改写为 Flight payload 解析（同 kencomics 手法），34 公开章（35 章 K-Coins 锁定），ch34 = 37 页，18,419,854 B，verify-cbz 0 |
| stonescape.xyz | LIVE | 开放 JSON API，41 章；ch40 = 13 页 webp，35,961,455 B，verify-cbz 0 |
| twbzmg.com | LIVE | Baozimh，3 章；ch1000 = 18 页，1,441,475 B，verify-cbz 0；301 → www，走代理 |
| twmanga.com | LIVE | 与 twbzmg 同一目录/同一 CBZ（sha 相同），verify-cbz 0 |
| mangalib.me | ❌ CDN 403 | API + 章列表正常（One Piece 1206 章，17 页/章）；但 img2.imglib.info 对直连/代理/带不带 Referer 全部 403（GCS bucket 拒绝），下载无法完成 |
| kencomics.com | ❌ WAF 403 | 直连/代理/真实 Chrome 全 403（"Attention Required!"），保持 PARTIAL |

### W3 分诊 — ✅ 完成（10 个"发现启发式"站）

| 站点 | 结论 | 证据 |
|---|---|---|
| mangahere.cc | PARTIAL/E08 | 标题能取到，章列表为空；系列页 162 B 反爬页 → 需选择器/API 重做 |
| guya.moe / guya.cubari.moe | PARTIAL/E08 | `/api/series/Kaguya-sama/` 404；首页是 JS 应用，需真实 slug 才能判断 |
| taiyo.moe | 仍 IDENTIFIED（JS SPA） | 133 KB 页面全是 Rune 资源图，目录客户端渲染；需 API 路由 |
| bluesolo.org | 仍 IDENTIFIED（SPA） | 7.3 KB 壳，目录客户端渲染 |
| agrcomics.com | UNREACHABLE | 401 反爬跳 `ww547.agrcomics.com/?tkn=` |
| anteikuscan.fr | UNREACHABLE | TLS x509 错误（channelpl.com 停放跳转） |
| arvencomics.com | UNREACHABLE | 首页 477 B 占位 |
| astrames.fr | UNREACHABLE | 302 跳走，body 70 B |
| reaper-scans.fr | UNREACHABLE | 首页 4 B |
| 4uscans.com | UNREACHABLE | TLS 握手失败（原 E03） |

### W4 真值同步 — ✅ 完成

- 矩阵 CSV 更新为 **40 LIVE / 6 PARTIAL / 18 IDENTIFIED / 25 UNREACHABLE**（89 行；新增 kencomics.com 行，保留 kenscans.com 历史行）。
- 6 个新 LIVE 行都填了 series_url/title/chapters/pages/download_exit/verify_exit/cbz_bytes/完整 sha256，notes 记录日期与代理。
- `site-errors.csv` 未手改：本次结论以矩阵为准（下一步应由 `build_errors.py` 重新生成，避免两套真值）。
- `docs/site-integration/final-report.md` 顶部加了"历史快照"横幅，指向矩阵 CSV；正文旧数字保留作 11-29 截面，不再当作当前值。

### W5 抽样 pilot（决策门 G2） — ✅ 完成，G2 不通过

- 方法：682 profile 分族等距抽 90 个候选 → 代理实测 38 个可达 → 按 10/5/3/2 取 20 个 →
  首页发现系列链接 → `profiles verify --proxy`（本轮给 verify 新增 `--proxy`）。
- 结果：**4/20 = 20%**（madara 2/10、mangathemesia 2/3、mangareader 0/5、foolslide 0/2）。
- 失败归因：4 个首页无系列链接；2 个系列页域名迁移（verify 域名锁拒绝）；
  10 个"章列表为空"——实测 gdscans/cartoonporn/lavascans 页面都有章节链接，只是不再用
  Madara 的 `li.wp-manga-chapter` 结构（gdscans 的 ajax/chapters 与 admin-ajax 也都试过，前者返回整页、后者 HTTP 400）。
- 判定：20% < 60% → **M2 全量激活 682 profile 的路线关闭，M3 一并关闭**；保留 4 个已验证 profile 和 verify 工具链。
- 产出：`docs/p13-m2/pilot-report.md`（20 行原始记录 + 归因 + 决策）。

### H1 首次回归抽样（native 主线） — 完成 15 站

- 对矩阵里 40 个 LIVE 中带 `series_url` 的 15 个站跑 `tools/site-probe`（代理、3 worker、60 s）：
  **14/15 解析通过**（章节数与页数均 >0）。
- 唯一失败：kewnscans.org 末章探测 `no pages found`；该站 ch1 已实测 80 页并可下载，属探测目标问题，不是适配器回归。

### 下一步

- **主线转 native + H1**：对 54 个已启用适配器做定期复验，替代"扩大 profile 数量"。
- **W1**：等 kencomics WAF 恢复，补真机 CBZ（0.25 pd）。
- **W7（Baozimh cookie）不做**：twbzmg/twmanga 经代理已能直接下载，没有证据表明需要 cookie。
