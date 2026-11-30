# 融合工程进度（P00–P10）

更新：2026-11-29
主项目：`H:\PersonalComputerSoftware\Code\repository\manga-downloader`
研究库：`H:\PersonalComputerSoftware\Code\MangaResources`

## 1. 阶段状态

| 阶段 | 状态 | 主要产物 | 验证 |
| --- | --- | --- | --- |
| P00 基线 | 完成 | `docs/baseline.md`、`MangaResources/backups/manga-downloader-p00/` | 9 个用户改动逐字节保留；测试/构建哈希 |
| P01 目录 | 完成 | `export_catalog.py`、`catalog/`、`cmd/catalog*.go` | 3,627/4,802/65 加载；`catalog validate --sha256` |
| P02 注册表 | 完成 | `grabber/registry.go`、`registry_test.go`、`cmd/sites.go` | 52 项顺序 golden（48 原生 + 4 家族） |
| P03A 聚类 | 完成 | `analyze_adapters.py`、`_meta/adapter_clusters.json`、`docs/adapter-analysis.md` | 4,802 规则 → 42 组 |
| P03B 通用适配器 | 完成 | `profile/`、`grabber/generic.go`、`internal/integration/` | 3 家族；fixture 全链路 |
| P03C 候选清单 | 完成（live 验证受授权阻断） | `build_profiles.py`、`catalog/profiles-v1.*` | 568 候选；0 授权/0 验证 |
| P04 搜索 | 完成（P10 扩展） | `grabber/search.go`、`grabber/search_native.go`、`cmd/search.go` | 单元/fixture + 真实再漫画搜索 |
| P05 CLI | 完成 | `profiles`/`status`/`sites`/`search`/`catalog` | 全命令实测 |
| P06 快照 | 完成 | `catalog/store.go`、`cmd/catalog_store.go` | install/rollback/history |
| P07 回归 | 完成 | `docs/testing.md`、`dist/` | vet/test/race/覆盖率/fuzz/三平台构建 |
| P08 审计 | 完成 | `docs/final-audit.md` | A01–A15 |
| P09 修复 | 完成 | 修复 A01/A02/A03/A05/A06/A11/A12/A14 | 回归测试通过 |
| P10A 基线复核 | 完成 | 本文件 §2 | 9 文件哈希、47 适配器顺序、二进制对应源码 |
| P10B 启用阻碍 | 完成（外部授权 BLOCKED） | `profile/store.go`、`cmd/profiles_store.go`、`docs/authorization-workflow.md` | 状态机、证据链、CLI 往返 |
| P10C 候选筛选 | 完成 | `docs/p10-site-validation.md`、`MangaResources/reports/p10/` | 568 行 A–H 分类 + 可访问性探测 |
| P10D 通用适配器扩展 | 完成 | `grabber/generic.go`、`grabber/search.go`、`grabber/search_native.go` | 选择器/分页/图片/重试/搜索测试 |
| P10E 业务链路 | 完成（离线 4 家族；真实站 1） | `internal/integration/p10_chain_test.go` | 标题→章节→页→下载→CBZ→raw→重复→错误 |
| P10F 搜索 | 完成（1 个原生 provider） | `grabber/search_native.go`、`cmd/search.go`、`cmd/search_test.go` | 多 provider 隔离/超时/中文/JSON/下载衔接 |
| P10G 其他生态 | 完成（FoolSlide；Genkan 不可得） | `grabber/generic.go` FoolSlide、`grabber/foolslide_live_test.go` | 离线全链路 + 只读结构验证 |
| P10H 持久化 | 完成 | `profile/store.go`、`cmd/profiles_store.go`、`authorize_profile.py` | enable/disable/备份恢复/上游 decisions |
| P10I 审查 | 完成 | `docs/final-audit.md` A16–A27 | 新增 12 项：7 修复、5 记录 |
| P10J 构建验收 | 完成 | `dist/p10/`、`docs/p10-final-report.md` | vet/test/race/覆盖/fuzz/三平台 |

## 2. P10A 基线复核（关键事实）

- Git HEAD `35fbfa897e464701dcd24f5e469f7c39e0100524`；工作区无 stash。
- P10 开始时 9 个用户文件全部与 `MangaResources/backups/manga-downloader-p00/files/` 逐字节一致：
  `.gitignore`、`AGENTS.md`、`README.md`、`SUPPORTED_SITES.md`、`grabber/baozimh.go`、
  `grabber/baozimh_test.go`、`grabber/mangadex.go`、`packer/pack.go`、`packer/cbz_test.go`。
  最终 8 个仍逐字节一致；README 为满足“更新 README”只追加 P10 小节，删除该小节后
  与 P00 备份逐字节相同（原文未改）。
- CRLF→LF 事故已完全恢复：`git diff --stat` 只有 13 个 tracked 文件，行数正常；
  没有整仓库格式化。只对新增文件使用 gofmt。
- 48 个原生适配器顺序与 P00 `adapter-order.txt` 一致；P10 在末尾追加
  `profile-foolslide` 后共 52 项，`registry_test.go` 冻结顺序。
- P09 声称的二进制与当前源码重建结果逐字节一致（P10 开始时的 `dist/` 三平台）。
- 568 个候选：360/190/18；568 个唯一域名；全部来自
  `KotatsuApp/kotatsu-parsers`，全部 `GPL-3.0`、`authorization=unknown`、
  `verification=unverified`、`enabled=false`、`nsfw=false`；**没有 zh/zh-Hans/zh-Hant**。
- 基线测试函数实测 186（P09 文档写 182），P10 结束 220。

## 3. P10B：为什么站点无法启用

568 个候选全部没有授权与验证证据，这是**外部授权缺失**，不是解析器全部失效。

- 启用硬条件：`enabled=true` 必须 `authorization != unknown` 且
  `verification != unverified`；校验失败使整包 fail closed。
- P09 的状态机存在死循环：`Test()` 只在已启用集合里匹配，而启用又要求先验证。
  P10 允许“未绑定集合的直接 profile”做只读验证（校验 host/family），
  验证不再要求先启用。启用仍受原硬条件约束。
- 新增运行时 store（`profile/store.go`）：不重编译即可记录授权/验证/启用，
  启用决策必须同时有授权证据与验证证据的路径与 SHA-256；未知 ID 直接失败。
- `profiles verify` 只做只读解析 + 合法测试图下载，写证据 JSON；
  `profiles enable` 要求证据文件存在、验证 JSON 的 `result=pass` 且 profile/家族匹配；
  `profiles disable` 保留状态；`profiles store --restore-backup` 可回滚。
- 真实站点上的验证/启用仍为 0：没有本站授权文件，未伪造状态、未删除检查、
  未绕过登录/付费/验证码。

## 4. P10C：候选筛选结果

| 类别 | 数量 | 含义 |
| --- | ---: | --- |
| A 原生已支持 | 10 | 候选域名与原生适配器重叠，应去重 |
| B 通用适配器可支持 | 292 | 静态可选择器适配；未授权/未验证 |
| C 少量配置调整 | 0 | 无静态证据要求 |
| D 扩展通用适配器 | 0 | 现有家族静态结构足够 |
| E 独立 Go 适配器 | 0 | 无静态证据要求 |
| F 失效/信息不足 | 200 | DNS 失败、404/410、5xx 或不可达 |
| G 授权/访问限制 | 66 | 401/402/403/407/451 |
| H 安全风险 | 0 | 未发现需拒绝的明确风险 |

可访问性探测（`MangaResources/scripts/p10_probe.py`，每域一次只读 GET）：
568 域中 DNS 成功 449、可达 385、HTTP 200 258、受限 66、404/410 3、5xx 14、
DNS 失败 119。HTTP 200 不等于已适配、已授权或可下载。

其他数据事实：550 个候选有 catalog/DB 记录，18 个没有；568 个域名无重复；
规则来源单仓；中文候选为 0。完整逐站表见 `docs/p10-site-validation.md`。

## 5. P10D：通用适配器扩展

- 新增 `max_images`（默认 300，0–2000），不再复用 `max_pages` 限制图片数。
- 图片属性顺序 `data-src`、`data-lazy-src`、`data-original`、`data-cfsrc`、
  `data-url`、`src`，跳过 `data:`/`blob:`/`about:`/`#` 占位符；支持
  `srcset` 第一项。
- 图片和分页 URL 每跳复检 scheme/userinfo/私网；新增 DNS 解析检查
  （loopback/private/link-local/multicast/unspecified）。
- 元数据请求 2 次有界重试、250ms 退避；4xx、超时、私网、体超限不重试。
- 章节列表按 URL 去重；编号解析失败用序号；重复图片去重。
- 搜索：HTML 家族 GET；FoolSlide 使用受限 POST `/search/`；结果 host 必须
  属于 profile，站外链接跳过。
- 下载器对声明式站点注入逐跳重定向校验（`downloader/fetch.go`），
  原生适配器保持原行为（记录为残余）。

## 6. P10G：新家族 FoolSlide

- 归档源码：`KeiSource/lib-multisrc/foolslide/FoolSlide.kt`，Apache-2.0，
  规则聚类中 66 个站点；未执行第三方代码，只按结构重写选择器。
- 约束实现：HTML 章节列表 + 阅读页 `var pages = [{...}]` JSON 数组提取，
  不执行 JS；字段只取 `url`；POST 搜索无结果分页。
- 只读 live 结构验证：`Alice or Alice`，37 章，首章
  `Chapter 36: Yamiry's secret plot!?`；不下载正文图片（内容授权未知）。
- 该家族当前没有随包 profile，启用数为 0；不自动启用。

## 7. 测试与构建（P10 最终）

| 项 | 结果 |
| --- | --- |
| `go vet ./...` | 通过 |
| `go test ./...` | 全绿（10 个有测试的包） |
| `go test -race ./...` | 0 FAIL |
| 测试函数 | 220（P10 新增 34，按实测基线 186 计） |
| 总覆盖率 | 35.4% |
| catalog / profile / packer / ranges | 71.8% / 75.2% / 83.6% / 86.4% |
| cmd / grabber / downloader / http | 16.8% / 31.4% / 38.9% / 44.2% |
| fuzz `FuzzParse` | 10 s / 691,021 次 / 无 panic |
| Windows amd64 | 19,721,216 B `a9faa64cacd7c7d17842ac900450367aaef55c340574cf98a4838b34750815ea` |
| Linux amd64 | 19,034,274 B `817db817008987f82b439eee6249b71aca9f9100ee8af5d02d2255789971f0b2` |
| Linux arm64 | 18,022,562 B `19af6d24eff141017bd1796236f90c7fc666ff642b7f7ea4818ad8046f424071` |

构建参数：`CGO_ENABLED=0 -tags nodynamic -trimpath -ldflags "-s -w"`；
产物在 `dist/p10/`，未覆盖 P09 的 `dist/` 正式文件。ARM64 仅交叉编译，
未接触平板。

## 8. 工作区与 Git 保护

- 13 个 tracked 修改：8 个用户文件（内容未动）+ `README.md`（仅追加 P10 小节）+
  `grabber/site.go`、`http/request.go`、`cmd/root.go`、`downloader/fetch.go`。
- 新增未跟踪：`catalog/`、`profile/`、`docs/`、`internal/`、`dist/`、`cmd/` 与
  `grabber/` 下新文件、`http/bytes*.go` 等。
- 未提交、未推送、未执行 `reset --hard`/`clean -fd`、未删除 P00 备份。

## 9. 未决问题

1. **授权缺失（BLOCKED）**：568 个候选全部 unknown；无授权证据不能启用。
   需要逐站确认条款/授权并保留证据文件。
2. 可访问性：119 域 DNS 失败、200 个 F 类；这些站不能靠改代码恢复。
3. 中文候选为 0：中文资源在 Aidoku/Legado/Venera 等生态，需另建家族
   （本轮未实现，避免引入未审查运行时）。
4. FoolSlide 的 66 个站点没有随包 profile，只有结构验证；未做正文下载。
5. A07 锁 2 分钟陈旧判定、A10 目录滞后、A13 `sites --json` 形状仍保留。
6. A24 DNS-rebinding TOCTOU、A26 POST 搜索无分页；原生适配器图片重定向
   未逐跳校验。
7. 原生 48 站未逐站线上回归；真实站只验证了再漫画的搜索→下载。
8. Ctrl+C 中途取消没有上下文取消机制，可能在写 CBZ 时留下半个文件
   （未在 P10 修复，见 final-audit A27）。

> 以下 P11 章节为最新状态；上文 P10 数字（568 候选、48 原生、A24/A26/A27 未修）
> 保留为阶段快照，不再代表当前代码。

## 10. P11：资源融合专项（A–K）

### 10.1 阶段结论

| 阶段 | 结论 |
|---|---|
| P11A 基线 | Git/DB/dist/P00 备份核实；13 tracked 修改保留；未 reset/clean/commit |
| P11B 中文 | 313 条逐类归因：0 条可生成中文候选，根因是技术栈与授权，不是漏筛 |
| P11C 规则价值 | 4,802 条规则中 677 条（14.1%）被有效利用；其余登记为目录/行为参考 |
| P11D FoolSlide | "66 站"证伪，真实 9+1 站，生成 10 条候选；当前 0 条可达 |
| P11E 适配器 | 新增 Keyoapp 原生适配器（14 域名）；FoolSlide 增加 `search_path` |
| P11F 数据质量 | 682 条候选全部 CONFIG_VALIDATED；0 条 FIXTURE/LIVE/ENABLED 之外的新增 |
| P11G 搜索 | 实现 2（再漫画 JSON + Keyoapp HTML），聚合注册 1；POST 单页语义显式化 |
| P11H 回归 | 53 行矩阵：8 FIXTURE / 26 UNIT / 19 STATIC / 0 LIVE |
| P11I 缺陷 | A24（DNS TOCTOU + 原生图片重定向）、A26、A27 修复；路径穿越、文件名清洗、生成器 glob、公共后缀域名修复 |
| P11J 审计 | 新增独立测试（原子打包、dial、取消、bundle 不变量、域名矩阵） |
| P11K 验收 | vet/test/race/fuzz/覆盖率/三平台构建/CLI 全链路全部执行 |

### 10.2 当前关键数字

- 原生适配器 **49**（+Keyoapp）；通用家族 **4**。
- 候选 Profile **682**（madara 431 / mangareader 170 / mangathemesia 71 / foolslide 10）；
  启用 **0**；verified **0**；中文候选 **0**。
- 搜索实现 **2**（再漫画 + Keyoapp），聚合 Provider **1**（Keyoapp 因站点不可达未注册）；
  下载目标仍为"原生适配器 + 已启用 Profile"。
- 测试函数 **241**；覆盖率 **38.0%**；`go test -race ./...` 通过；
  `FuzzParse` 15s 357,405 execs 无 panic。

### 10.3 构建（`dist/p11/`，未覆盖 `dist/p10/`）

| 目标 | 大小 | SHA-256 |
|---|---:|---|
| Windows amd64 | 19,789,824 B | `e916348c061fa1a09ca15c502c08478252a2ee41135f95462f86def2705b6be3` |
| Linux amd64 | 19,099,810 B | `40b34e6d51fb5d4d2ab93e26240f97efa94c93fc853ca20ff132798338f2b45b` |
| Linux arm64 | 18,088,098 B | `039e8c8383e6728def0e45b4d661295e82b4dba91d1138821c1d50ca57460444` |

### 10.4 工作区

- 新增：`docs/p11-*.md`（5 篇）、`grabber/keyoapp.go`、`grabber/keyoapp_test.go`、
  `grabber/regression_matrix_test.go`、`http/dial.go`、`http/dial_test.go`、
  `packer/cbz_atomic_test.go`、`downloader/fetch_context_test.go`、
  `profile/bundle_invariants_test.go`、`tools/p11/*`、`dist/p11/*`。
- 修改：`grabber/generic.go`、`grabber/search.go`、`grabber/registry.go`、
  `grabber/registry_test.go`、`grabber/generic_test.go`、`cmd/root.go`、
  `cmd/search.go`、`http/request.go`、`http/proxy.go`、`downloader/fetch.go`、
  `packer/cbz.go`、`profile/profile.go`、`profile/data/profiles-v1.json.gz`（682 条）。
- 上游修改：`MangaResources/scripts/build_profiles.py`（glob/家族/公共后缀修复）、
  `MangaResources/catalog/profiles-*`（重新生成，P10 版备份在 `catalog/p10-backup/`）。
- 未提交、未推送；未执行 `reset --hard`/`clean -fd`；未覆盖 `dist/p10/`。

### 10.5 P11 之后的未决问题

1. **授权**仍是最大阻碍：682 条候选全部 `unknown`，启用必须逐站证据（外部 BLOCKED）。
2. Keyoapp 14 域名、FoolSlide 10 域名当前均不可达（停站/易主/改版/captcha）。
3. 原生适配器图片重定向已接入统一默认 hop 策略（`http/redirect.go`），合法 CDN 跳转保留；
4. 49 个原生适配器中 19 个仅静态注册，缺 fixture 或可访问站点。
5. 上游语言字段污染（46 条）需改 `deduplicate.py` 合并策略后全量重跑。
