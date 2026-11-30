# P11 最终报告：资源融合专项

本报告只使用本轮实测数据。所有"支持"均指有代码 + 测试证据；候选 Profile、
目录条目、schema 通过数都不算支持。

## 1. P10 → P11 对比

| 指标 | P10 | P11 | 增量 |
|---|---:|---:|---:|
| 原生适配器 | 48 | **49** | +1（Keyoapp） |
| 通用适配器家族 | 4 | 4 | 0 |
| 候选 Profile | 568 | **682** | +114 |
| 中文候选 Profile | 0 | **0** | 0 |
| 静态验证通过（schema） | 568 | **682** | +114 |
| 离线业务验证通过 | 4 个家族 | **4 个家族 + Keyoapp** | +1 个解析器 |
| 新增真实站点结构验证 | 1（FoolSlide） | **0** | -1（原站点失效） |
| 新增授权内容下载验证 | 0 | **0** | 0 |
| 实际启用 Profile | 0 | **0** | 0 |
| 聚合搜索 Provider（注册） | 1 | **1** | 0 |
| 原生适配器功能回归 | 不完整 | **49 项矩阵（8 fixture / 26 unit / 19 static）** | 结构化 |
| 测试函数 | 220 | **241** | +21 |
| 测试覆盖率 | 35.4% | **38.0%** | +2.6pp |
| 遗留安全缺陷（已修） | A24/A26/A27 未修 | **A24/A26/A27 已修** | -3 |

需要强调的三点：

1. **中文候选仍是 0**，而且是数据结论，不是遗漏（见第 4 节）。
2. **新增真实站点为 0**。Keyoapp 的 14 个域名全部探测失败（停站/易主/改版），
   FoolSlide 的 10 个候选当前也全部不可达；P11 不把 fixture 验证包装成真实覆盖。
3. **启用数仍是 0**。682 个候选全部 `authorization=unknown`、`verification=unverified`、
   `enabled=false`，这是刻意的安全边界。

## 2. 本轮实际交付

### 2.1 修复的真实缺陷

| 编号 | 内容 | 证据 |
|---|---|---|
| A24 | DNS-rebinding TOCTOU：解析结果不再"先检查、后再解析"，直连时对已校验 IP 字面量建连 | `http/dial.go`、`http/dial_test.go`（私有字面量/主机名拒绝、回环 fixture 放行） |
| A26 | FoolSlide POST 搜索 page>1 不再重复第一页，明确返回 `ErrSearchNoPagination` | `grabber/search.go`、`cmd/search.go`、`TestProfileAdapterFoolSlideSearchPathOverride` |
| A27 | CBZ 原子发布：临时文件 + link/rename，不覆盖、不残留；Ctrl+C 上下文取消，不再留下半个 `.cbz` | `packer/cbz.go`、`packer/cbz_atomic_test.go`、`downloader/fetch_context_test.go`、`cmd/root.go` |
| 路径穿越 | zip 条目名规范化，拒绝绝对路径与 `..`；文件名清洗控制字符/尾点/分隔符 | `TestArchiveCBZRejectsUnsafeEntryNames`、`TestSanitizeFilenameIndependent` |
| 原生重定向 | 原生适配器图片重定向接入统一 hop 策略（默认 `http.ValidatePublicRedirect`），只拦私网/凭据/非 http，合法 CDN 跳转不受影响 | `http/redirect.go`、`TestFetchChapterRejectsPrivateRedirect`、`TestFetchChapterAllowsLoopbackRedirect` |
| 生成器 | Mihon 模块非递归 glob 导致 0 候选；FoolSlide 未进族；`org.es` 公共后缀误当域名 | `MangaResources/scripts/build_profiles.py` |

### 2.2 新增能力

- **Keyoapp 原生适配器**（14 域名，fixture 4 测试，搜索单页）。真实站点 0/14。
- **FoolSlide 搜索路径覆盖**（`selectors.search_path`）：支持 `slide/search/`、`read/search/`
  这类前缀不同的站点，并带 schema 校验（拒绝绝对路径/`..`/`:`）。
- **Profile bundle 682 条**：431 madara / 170 mangareader / 71 mangathemesia / 10 foolslide；
  189 条来自此前被 glob bug 丢弃的 Mihon 规则。
- **回归矩阵测试**：域名形状/重复声明/域无关白名单/构造器完整性/域名总数下限。
- **Bundle 不变量测试**：682 条、0 启用、0 重复域名、家族分布固定，防止静默截断。
- **搜索命令**：`no_pagination` 明确计数，不再把"单页"当失败；中文查询原样编码。
- **搜索口径**：实现 2（再漫画 JSON API + Keyoapp HTML）、离线验证 2、真实验证 1
  （再漫画，P10 证据）、聚合注册/启用 1。Keyoapp 不注册为 provider：站点不可达，
  注册只会增加失败数。

### 2.3 验证与构建

- `go vet ./...`：无输出。
- `go test ./...`：13 个包全部 ok。
- `go test -race ./...`：全部 ok。
- 覆盖率：**38.0%**（`go tool cover -func` 总计）。
- 有界 fuzz：`FuzzParse` 15s，357,405 execs，无 panic。
- Python：`MangaResources/scripts` 与 `tools/p11` 全部通过 `compileall`。
- SQLite：`pragma integrity_check` = ok；3,627 sites / 4,802 rules。
- catalog 安装/增量更新/回滚：3627 → 3628（注入 fixture）→ 回滚 3627，摘要恢复。
- profile 决策持久化/备份恢复：disable 写入 → restore 回到上一条决策；
  `enable` 在无授权证据时被拒绝（`--authorization must be documented...`）。
- CLI 合法 fixture 全链路：本地 HTTP 服务器 → 下载 → CBZ（2 张 PNG，70 B/张）→
  解包校验通过；目录中无 `.part` 残留。
- 构建（`CGO_ENABLED=0 -tags nodynamic -trimpath -ldflags "-s -w"`）：

| 目标 | 大小 | SHA-256 |
|---|---:|---|
| Windows amd64 | 19,789,824 B | `e916348c061fa1a09ca15c502c08478252a2ee41135f95462f86def2705b6be3` |
| Linux amd64 | 19,099,810 B | `40b34e6d51fb5d4d2ab93e26240f97efa94c93fc853ca20ff132798338f2b45b` |
| Linux arm64 | 18,088,098 B | `039e8c8383e6728def0e45b4d661295e82b4dba91d1138821c1d50ca57460444` |

产物在 `dist/p11/`，含 `SHA256SUMS.txt`；未覆盖 `dist/p10/`。ARM64 仅交叉编译，
未在平板或真机运行。

## 2.4 独立审计自查（P11J，18 项）

以审查者身份重跑源码与数据，不只看开发期测试。结论：

| # | 检查项 | 结果 | 证据/处理 |
|---:|---|---|---|
| 1 | 用户原有 13 个 tracked 修改 | 保留 | `git status` 仅新增 P11 修改；未 reset/clean |
| 2 | 新适配器真实可用 | 部分 | Keyoapp fixture 通过；真实站 0/14，已如实标注 |
| 3 | 候选数量虚高 | 否 | 682 条全部有 repo+file+license 来源，677 个不同规则文件 |
| 4 | 中文分类准确 | 是 | 313 条逐条归因，见 `p11-chinese-resource-analysis.md` |
| 5 | 错误合并不同站点 | 否 | 以 `canonical_domain` 去重；`org.es` 公共后缀已修 |
| 6 | 虚构适配能力 | 否 | 未新增"只有域名"的适配器；文档区分 fixture 与 live |
| 7 | 错误启用未验证 Profile | 否 | 682 条 `enabled=false`；`enable` 无授权证据被拒 |
| 8 | 搜索结果交给正确适配器 | 是 | 结果 URL 仍需 `IdentifySite`；搜索不承诺可下载 |
| 9 | 增量更新丢验证状态 | 否 | 运行时 store 覆盖层保留决策；bundle 更新有测试 |
| 10 | SSRF / 重定向 | 已修 A24 | 直连 dial 固定 IP；代理模式文档说明信任边界 |
| 11 | 路径穿越 | 已修 | zip 条目名 + `SanitizeFilename`（控制字符/尾点/分隔符） |
| 12 | 文件名冲突 | 是 | `O_EXCL` + 版本号递增；不覆盖旧文件 |
| 13 | 中断后文件完整性 | 已修 A27 | 临时文件 + link 发布；取消不打包、退出 130 |
| 14 | 并发竞争/泄漏 | 未发现 | `go test -race ./...` 全绿 |
| 15 | 许可证/第三方复用 | 合规 | 只复用 schema/选择器语义，未复制 GPL/Apache 代码 |
| 16 | 测试假阳性 | 已处理 | 断言具体错误/字节/条数；bundle 条数被冻结 |
| 17 | 文档与源码一致 | 修正 3 处 | 自查发现"第 2 个 provider"实为 1 个（Keyoapp 未注册）；测试数 234→241 |
| 18 | CLI 兼容性 | 是 | 既有命令/参数未删；`status`/`sites` 仅计数变化 |

审计新增的测试：`TestSanitizeFilenameIndependent`、`TestAdapterDomainMatrix`、
`TestEmbeddedBundleInvariants`、`TestArchiveCBZ*`、`TestFetchChapterContext*`、
`TestSafeDialContext*`。
## 3. 65 个仓库的贡献

- **2 个仓库贡献了全部 682 条候选**：`KotatsuApp/kotatsu-parsers`（493）、
  `keiyoushi/extensions-source`（189）。其余仓库没有可声明式表达的 Madara 系规则。
- **34 个仓库有规则文件**；其中 `yuzono/tachiyomi-extensions`（271）主要是镜像重复，
  Aidoku（397+67+64+44）、Paperback（356）、Venera（104+64+34+27+23+23+11）提供的是
  Rust/TS/JS 实现，只能作为行为参考。
- **31 个仓库没有规则文件**：索引（`kuiti/manga-source-index` 等）、阅读器
  （mihon、Suwayomi、komga、komikku、yokai、mangayomi）、下载器（copymanga/jmcomic/
  hakuneko 等）、服务端。它们贡献的是站点发现与接口参考，不是适配器源码。
- 完整清单见 `docs/p11-source-utilization.md`。

## 4. 313 条中文记录的处理

| 处置 | 数量 | 原因 |
|---|---:|---|
| 生成中文候选 | **0** | 见下 |
| 仅索引清单 | 118 | 没有适配器实现，只有 index JSON |
| KeiSource 等逐站 Kotlin | ~150 | 无统一选择器契约，逐站手写 |
| Legado/Venera/Aidoku 脚本或 Rust | 89 | 禁止脚本执行；Rust 需重写 |
| 已由原生适配器支持 | 13 | baozimh/twmanga/zaimanhua/mycomic/mangadex，只是目录未标记 |
| 主语言被上游合并污染 | 46 | `deduplicate.py` 取 `langs[0]`，主语言可能是 ab/af/de 等 |

唯一的中文 Madara 站点 `bakamh.com` 是 nsfw，被生成器策略排除。
结论：中文候选为 0 不是"生成器又漏了"，而是中文生态集中在通用家族无法表达的
技术栈上。详见 `docs/p11-chinese-resource-analysis.md`。

## 5. FoolSlide 66 个关联站点的处理

P10 的"66"来自 `/read/` 启发式，不是框架事实。本轮核实：

- KeiSource 中真正 `extends FoolSlide` 的站点：**9 个**（Kotatsu 解析器）+ 1 个 Mihon 模块。
- 生成候选：**10 条**（全部 disabled/unverified）。
- 真实结构：P10 唯一可读的 `reader.deathtollscans.net` 现已 403；其余域名
  多数停站或跳转到无关站点。因此 **0 条可启用**。
- 没有因为"使用 FoolSlide"就宣称任何站点受支持。

## 6. 新增覆盖的真实证据（以及不是什么）

- Keyoapp：4 个 fixture 测试 + 1 个域名匹配测试；`go test ./grabber -run Keyoapp` 通过。
  真实站点 0/14（见 `docs/p11-adapter-coverage.md` 的探测表）。
- FoolSlide：`TestProfileAdapterFoolSlideSearchPathOverride` 证明中文查询、
  POST 表单、前缀路径、单页语义都正确；`TestProfileFullChainAllFamilies` 证明
  标题→章节→图片→CBZ 全链路。
- 682 条候选：全部通过 `profile.Validate()`，全部 `unverified`。这是
  CONFIG_VALIDATED，不是能力验证。

## 7. 只能作为目录保留的资源

- 索引清单（约 3,100 条 `website_sources`）：发现站点用，不能生成 Profile。
- Legado `.xbs` 加密容器（155 文件）：未解密。
- Venera/Paperback/Cimoc 脚本（约 720 文件）：禁止执行，只登记价值与阻碍。
- KeiSource 逐站 Kotlin（1,159 文件）：行为规范，不是可加载配置。

## 8. 因外部条件无法验证的资源

- 682 个候选全部缺"授权 + 真实验证"；这是外部条件（需要逐站授权证据）。
- Keyoapp 14 域名、FoolSlide 10 域名当前不可用（停站/易主/captcha/改版）。
- 原生适配器中 19 个只有静态注册，真实公开结构验证需要站点可访问且允许只读访问。

## 9. 未完全修复的问题（按严重度）

| 级别 | 问题 | 原因 |
|---|---|---|
| 中 | 19 个原生适配器无专属测试 | 需要可访问站点或合法样本，属于外部条件 |
| 低 | `profiles store --restore-backup` 在从未写过 store 时报底层 `open ... no such file` | 行为正确（无备份可恢复），错误信息可更友好，未改 |
| 低 | A07 锁陈旧判定、A10 目录滞后、A13 `sites --json` 形状 | P10 已登记，本轮未触碰 |
| 低 | 上游语言字段污染（46 条） | 需改 `deduplicate.py` 的合并策略并全量重跑，超出本轮范围 |

## 10. 是否还需要继续开发

需要，但方向不是"再加候选"：

1. **授权**是唯一能把 682 条候选变成可用资源的路径；没有授权，代码再多也只能停在
   CONFIG_VALIDATED。
2. 中文资源若要做，建议选 3~5 个可公开验证的站点做原生适配器（baozimh/zaimanhua
   已经做了），而不是为长尾聚合站造新家族。
3. KeiSource 的公共结构确实存在，但要做成第 5 个家族，前提是找到 3 个以上
   结构一致且可验证的站点；否则只是把不可验证的规则包装成配置。
4. 原生适配器重定向统一，应与"逐站 fixture 化"一起做，否则无法证明不破坏合法行为。
