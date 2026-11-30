# P12K · P13 技术路线

编制日期：2026-11-29
依据：P12A–P12J 的实测证据（`baseline.md` / `chinese-resources.md` / `rule-utilization.md` / `profile-quality.md` / `native-adapters.md` / `generic-adapters.md` / `search-download.md` / `security-review.md` / `test-quality.md` / `final-audit.md`）
原则：**不为增加适配器数量而新增架构。** 每一项任务都必须能回答"它让多少个站点从不可用变成可用"或"它让验收从不可信变成可信"。

---

## 1. 先回答任务书的 14 个问题

### Q1. 313 条中文资源中，究竟有多少值得继续研究？

**直接答案：约 60–80 条，不是 313。**

- 313 条里 **115 条只有索引清单**（无任何真实规则），研究价值为 0。
- 198 条有真实规则，其中按复用潜力分：
  - **52 条 script-only**：41 条 Legado（声明式 JSON，可被解释器一次性覆盖）、其余 Venera/Aidoku 为 JS/WASM（需逐站重写）。
  - **39 条 Kotlin+脚本混合**、**107 条 Kotlin-only**：其中 117 个站点的 Mihon 父类是 `KeiSource`（**只有传输层，无页面契约**），意味着每个站点都得手写解析器。
- **更关键的是分母错了**：真正的中文资源池是 **Legado 196 个站点**（其中 151 个 `language='unknown'`，完全不在 313 里）和 **Venera 43 个站点（31 个中文）**。313 这个口径把最大的一块漏掉了。
- **建议**：废弃"313"作为 KPI，改用以规则生态为准的口径——"Legado 196 + Venera 43 + Mihon 中文 155 + Aidoku 中文 13"。值得投入的是 Legado（一次解释器覆盖）与 Venera 的头部站点。

### Q2. 逐站 Kotlin 规则能否提炼为通用 Go 组件？

**能提炼传输层，不能提炼页面契约。**

- **可以共享**（实测 import 普查）：数据模型（`SManga` 104 / `SChapter` 100 / `Page` 76 次引用）、网络层（`Fetch` 72 / `network.get` 70 / `rateLimit` 20）、JSON 与 jsoup 转换器（`parseAs` 60 / `asJsoup` 50）、日期解析（`tryParseDate` 26）。
- **不能共享**：search/popular/latest/details/chapters/pages 五段解析逻辑——82 个模块的 LOC 中位数 240 行，几乎全是站点特有的选择器与分支。
- **硬约束**：**32/82 个模块（39%）需要运行时能力**（WebView 10、AES/crypto 12、canvas/blob 4、sha256 解密 8、base64 变体 23），Go 侧无法等价实现。
- **结论**：不要把精力花在"Kotlin → Go 转译器"上。可以做的是一件小事：把 `KeiSource` 的 5 个拦截器语义（base-URL 探测、Cloudflare、限速、浏览器头、压缩）与项目 `http/` 包对齐——项目已经实现了大部分。

### Q3. Mihon KeiSource 是否存在公共结构？

**有，但是"传输层公共结构"，不是"页面公共结构"。**

`extensions-source/core/src/main/kotlin/keiyoushi/source/KeiSource.kt:62` `abstract class KeiSource : HttpSource()` 只提供：`fetchableBaseUrl`/`fetchBaseUrlsBlocking`（域名自动探测）、Cloudflare 拦截器、`RateLimitInterceptor`、`BrowserCallInterceptor`、`CompressionInterceptor(Gzip/Deflate/Brotli/Zstd)`；开放钩子仅 `configureClient`、`fetchableBaseUrl`、`supportsFilterFetching`、`supportRelatedMangasBySearch`、`imageFetch`。
**这纠正了一个常见误解**：不能用"KeiSource 有 120 个中文子类"推出"移植 KeiSource 就能覆盖 120 站"。

### Q4. Venera 的规则中有多少可以转化为 Go 适配器？

- 275 个规则行 / **189 个不同路径**（86 行是同路径重复）/ **43 个站点，31 个中文**。
- 全部是 JS 类（`class X extends ComicSource`），需要 JS 运行时。**不能批量转化**。
- **可转化的是头部站点**：建议先做 3–5 个（PoC 验证"读取 JS 声明的 baseUrl + 请求模板 + 解析正则"这条路径是否值得工程化），不要先建 JS 引擎。

### Q5. Paperback 和 Aidoku 是否存在可复用的结构？

- **Paperback（394 个 TS）**：`website_sources` 中没有任何站点关联到 Paperback 规则 → 连"哪些站"都不知道。只能作设计参考。**价值：0（当前口径下）**。
- **Aidoku（309 Rust + 289 manifest）**：Rust 是 `#![no_std]` WASM，不可执行；但 **289 个 manifest 是纯元数据**（baseUrl、语言、nsfw、图标），可以**反向补全 `websites` 表的语言与 nsfw 字段**——这正好能修 §P12B 发现的"160/313 语言无规则侧确认"问题。**这是 Aidoku 唯一可低成本利用的部分。**

### Q6. FoolSlide 是否值得继续扩大支持？

**不值得。**

- P10 声称 FoolSlide 覆盖 **66 个站点**（`docs/p10-final-report.md:103`）——**FAILED**。实测 Mihon `lib-multisrc/foolslide/` 只有 **1 个基类**（`FoolSlide.kt`，11,889 B）+ **10 个 `build.gradle.kts` 消费方**；Kotatsu 侧 `/site/foolslide/` 只有 **9 个站点类 + 1 个基类**。两生态合计 **12 个不同站点**。
- 已生成 **10 个 Profile**，其中 `check_status=ok` 的 3–4 个**全部跳到了无关站点**（`sankaku.app`、`schlockmercenary.com`、`seraphmanga.com`、`seraphic-deviltry.com`），即 **0 个站点仍在原域名服务 FoolSlide**；唯一仍有真实 FoolSlide DOM 的是 `deathtollscans.net`（本轮 opt-in 实测 `chapters=37` 通过），而它在库里标的是 `captcha`。
- FoolSlide 是 2010 年代的自建阅读器模板，站点在持续消失。**建议冻结**：保留已实现的适配器与 10 个 Profile，文档标注"遗留家族，不再扩展"。
- 另注：P10 的 66 已完整复现为 **10 个真 FoolSlide + 56 个只因文件里出现 `/read/` 被误计**（`analyze_adapters.py:71` 的 `foolslide` 信号含裸 `/read/`）。

### Q7. 682 个 Profile 中有多少真正具备解析价值？

按"零 flag"（站点 `ok` **且** 域名未跨域迁走）交集统计：**15 个**。
放宽到"站点 ok"：**390 个**，但其中 375 个域名已迁走（`final_url` 指向另一个可注册域名），选择器仍按老家族写，解析成功率高度可疑；真正"可达且未迁移"的只有 **15 个**。
**建议**：不要按 682 做计划。先挑 **20–30 个 `check_status=ok` 且 `domain_moved=no` 的站点**做真实 fixture 验证，用结果反推"家族 spec 到底能不能解析"，再决定是否扩大。

### Q8. 677 条可利用规则的统计是否正确？

**数字对，口径错。**

- 677 = `sum(len(provenance.files))` = 682 个 Profile 引用的**不同规则文件数**（只有 2 个文件产出 >1 Profile）。**VERIFIED**。
- 但 **677 / 4802 = 14.1% 不是利用率**：分子是"4 个已实现家族里胜出的文件"，分母是"全部生态全部格式的规则行（含索引 JSON、Rust、TS、JS）"。
- **正确表述**：`1134` 个规则文件属于 4 个已实现家族，其中 `677` 个（**59.7%**）产出了 Profile；`457` 个（40.3%）被丢弃，逐因分解为 `326 全站 NSFW + 12 全站原生覆盖 + 99 域名竞争失败 + 20 无站点关联`。
- 另：`profiles-meta.json` 的 `excluded_duplicate_domain` **结构上恒为 0**（`build_profiles.py:242`），真实的 100 次域名折叠从未被报告。

### Q9. 是否需要增加通用适配器家族？

**需要，但优先级低于"修好现有四个家族"。**

- 值得新增的只有两类：
  1. **Legado 规则引擎**（不是"家族"，是可执行 JSON 规则的解释器）：161 文件 / 196 站 / 365 bookSource / 244 不同 URL，**是唯一能一次性覆盖大量中文站的路径**。
  2. **再多 1 个 multisrc spec（ZeistManga 风格）**：86 个规则文件，边际成本与现有家族同构。
- 其余 42 组（galleryadults 38、wpcomics 29、onemanga 25、mmrcms 23、hotcomics 14、madtheme 12、manga18 11、mangahub 11…）中，**wpcomics / onemanga / mmrcms 合计 77 个文件**可考虑作为第二梯队。

### Q10. 是否应该扩展现有四个家族，而不是增加新家族？

**应该，而且这是 P13 的最高性价比动作。**

现有 682 个 Profile 的共同缺口，**首先是"spec 与上游数据不符"（3 个 P1），其次才是缺两个字段**：

- **MangaReader 整套选择器失配**（D-44）：170 条数据里 168 条来自 Kotatsu `MangaReaderParser.kt`，真实选择器是 `#chapterlist > ul > li` + `div#readerarea img`；Go 用的 `.chapter-list li` + `.reading-content img` 在这两个上游实现里都不存在 → 启用即 0 章。
- **Madara 分页语义取反**（D-45）：标准流程是"有 `#single-pager` → 用 `?style=list` 重取整章"，Go 却把 `#single-pager option[data-redirect]` 当多页列表 → 只下第 1 页或把别的章节当页。
- **`plain-html` 会先抢走家族站**（D-46）：它在注册表第 36 位、无条件 GET、硬编码表里已有 Madara/MangaThemesia/FoolSlide 行，且不支持 `?style=list`/`/ajax/chapters/`。
- **缺章节列表 AJAX**（D-08）：Madara 站点普遍只输出最近 10–20 章，完整目录要走 `admin-ajax.php?action=manga_get_chapters`；MangaReader 类似。当前 `genericSpec` 结构体里连字段都没有 → **静默截断章节**。
- **缺 `ts_reader.run()` JSON 解析**（D-12）：MangaThemesia 现代模板把图片塞在 `<script>ts_reader.run({...})</script>` 里，`#readerarea img` 取不到；而 `grabber/plainhtml.go:531` **已经有这个正则**，只是没被家族 spec 复用。

这些改动的收益是"让已有的 682 个 Profile 从结构完整变成可能真能解析"，远大于新增十个家族；**但顺序必须是先 T0-8（对齐）再 T1-1/T1-2（补能力）**，否则补了 AJAX 也解析不出章节。

### Q11. 49 个原生适配器中哪些已经过时？

| 适配器 | 判定 | 依据 |
|---|---|---|
| `witchtoons` | **过时/失效** | 注册域名 `witchscans.com` DNS 无记录；`Test()` 匹配的 `witchtoons.net` 已 301 到 `drakecomic.net` |
| `manganelo` | **过时** | 注册表两个域名都死；`Test()` 正则与注册表不一致 |
| `genztoon` | **过时** | `Test()` 精确主机已被 `genztoons.org` 取代 |
| `keyoapp` | **基本失效** | 14 域名：6 DNS 死 / 1 停放 / 1 迁移 / 5 返回 429·403·405 / 1 返回 4 字节 JS 壳 → 0/14 可用；且搜索是死代码 |
| `plain-html`、`plain-html-browser`、`tcb` | **非站点适配器** | 无域名表，是通用兜底，不应计入"49 个站点" |

**建议**：在 `SUPPORTED_SITES.md` 与 registry 注释里标 `historical / unusable`，**但不要删除代码**——它们的页面结构参考仍有价值，且删除会破坏 `grabber/registry_test.go` 的顺序 golden test。

### Q12. 哪些站点具有明确授权依据，可以进行实际验证？

| 站点 | 依据 | 可做的事 |
|---|---|---|
| 再漫画（zaimanhua） | 项目已有开放的 `v4api` 接口，P8/P9 已长期使用 | 完整链路（搜索→章节→图片），可作基准站 |
| MangaDex | 官方公开 API + 明确的内容政策 | 元数据/章节/图源 API，**避免正文批量下载** |
| 包子漫画（baozimh/twmanga） | 项目自带适配器，长期使用 | 结构验证（首页/详情/章节），正文需自行判断 ToS |
| 其余 682 个 Profile 站点 | **无任何授权声明**（`authorization_status=unknown` 682/682，`license_status=unknown` 3627/3627） | **BLOCKED** |

### Q13. 哪些功能可以完全通过离线 fixture 验证？

可以完全离线：
1. 4 个家族的**解析链路**（用一次授权抓取保存的真实 HTML 快照作为 `testdata/`）。
2. **Legado 解释器**（规则 JSON + 页面快照，纯数据驱动，天然可离线）。
3. 文件名/packer/CBZ 语义、CLI 退出码、A24/A26/A27 安全行为（已在本轮全部离线复现）。
4. Profile 的 schema 与 provenance 一致性。

必须真实站点：只有"选择器是否仍然匹配当前线上结构"这一项。**因此 P13 应把"离线 fixture 覆盖率"当作主 KPI，而不是"真实站点验证数"。**

### Q14. 当前系统距离真正具备大规模漫画源支持能力还有多远？

**三个硬缺口，不在适配器数量上：**

| 缺口 | 现状 | 补齐后能到哪 |
|---|---|---|
| ① 下载语义不可信（D-02/D-03/D-04：内容不校验、失败不报错、无续传） | 产物可能损坏却显示成功 | 有了它，"支持 100 站"才是可验收的陈述 |
| ② 中文生态无引擎（Legado 196 站 / 0 适配器） | 最大池完全未接 | 一次性打开上百个中文站 |
| ③ 家族 spec 不完整（D-08 章节 AJAX / D-12 ts_reader） | 682 个 Profile 可能全部截断章节 | 让已有资产真正可用 |

**工程量估计（1 人）**：① 1–2 周；③ 3–5 天；② 3–4 周（MVP）。**达到"100+ 站点可信可用"约需 2–3 个月**，且必须建立在 ① 之上。

---

## 2. P13 任务清单

工作量单位：人日（1 人）。"外部依赖"一栏写"是"的表示需要授权/真实站点才能验收，否则可离线完成。

### P0 · 阻塞项（必须先做，否则后续一切验收不可信）

| ID | 任务 | 预期收益 | 涉及文件 | 技术方案 | 工作量 | 风险 | 验收标准 | 外部依赖 |
|---|---|---|---|---|---|---|---|---|
| **T0-1** | 图片内容校验 | 消除"HTML 验证码页存成 jpg"的静默损坏 | `downloader/fetch.go:191-208` | `http.DetectContentType` 白名单（jpeg/png/gif/webp/avif）+ 最小字节数（如 1KB）+ 可选 `image.DecodeConfig`；失败进重试 | 1 | 少数站点返回 `application/octet-stream` 需放行魔数；会暴露一批"原本静默成功"的失败 | 单测：伪装成 200 的 HTML / 空体 / 截断 JPEG 全部返回错误；真实站点抽样 50 页无回归 | 否 |
| **T0-2** | 退出码语义 | 让"失败"对脚本可见 | `cmd/root.go:360-367,414-421,453-456` | 累计 `chapterErr`；非 bundle 也按失败数 `exit 1`；新增 `--strict`（缺章即失败） | 1 | 改变既有退出码，可能影响用户脚本；用 `--strict` 做默认关闭的强校验 | CLI 测试：全章失败 → exit 1；部分失败 → exit 1 且 stderr 列明 | 否 |
| **T0-3** | `verify-cbz` 校验 CRC | 验收工具才可信 | `tools/verify-cbz/main.go:69-98` | 用 `zip.OpenReader` 逐 entry 读到 EOF（或至少读全 entry 并比对 CRC32） | 0.5 | 大包耗时增加 | 翻转任意字节 → 报 `CRC mismatch` | 否 |
| **T0-4** | 首跳 URL 校验（D-01） | 关掉 SSRF | `http/dial.go:34-39`、`downloader/fetch.go:70-96` | 去掉环回例外；首跳走 `ValidateURL`，`origin` 用用户输入站点 URL | 1 | 自建本地图床的用户会受影响（可给 `--allow-loopback`） | 复现脚本：公网 origin + 环回图片 → 拒绝；正常 CDN 不受影响 | 否 |
| **T0-5** | `pack()` 上限 | 关掉死循环 | `packer/pack.go:104-131` | `parts.Version` 上限 999 后返回错误；或模板缺 `{{.Version}}` 时提前拒绝 | 0.5 | 无 | 单测：模板无 `{{.Version}}` + 目标存在 → 快速返回错误 | 否 |
| **T0-6** | 统计脚本化 | 杜绝 P11 的三类口径错误 | 新增 `tools/p12/` 或 `tools/audit/` | 每个面向用户的数字由脚本产出，脚本同时打印分子/分母定义与恒等式校验 | 2 | 无 | 三条恒等式（1124 / 1134 / 677）自动断言 | 否 |
| **T0-7** | 现状文档纠偏 | 避免下一轮继承错误结论 | `SUPPORTED_SITES.md`、`docs/p11-*.md` 增补勘误节 | 标注：49 原生中 4 个过时 + 3 个非站点；682 Profile 0 个有选择器；真实站点证据只有 mangadex；`239/38.2%` → `241/38.0%`；FoolSlide 66 → 12 | 1 | 无 | 勘误节可逐条对应本报告编号 | 否 |
| **T0-8** | 家族选择器与上游对齐（D-44/D-45/D-46） | **解锁 682 个 Profile 的全部价值**：现在的 MangaReader spec 对 168 条 Kotatsu 数据完全失配，Madara 分页语义取反，且 `plain-html` 会先抢走家族站点 | `grabber/generic.go:48-92,255-320,523-547`、`grabber/registry.go:141` | ① MangaReader 改用 `#chapterlist > ul > li` + `div#readerarea img`（Kotatsu 版）并保留 KeiSource 变体作为 `selectors` 覆盖；② Madara 改为"检测 `#single-pager` → 追加 `?style=list` 重取"，删除把 `option[data-redirect]` 当分页的逻辑；③ `plain-html` 增加"家族标记优先"判定：命中 Madara/MangaThemesia/FoolSlide 特征时让位给家族适配器（或把它移到注册表末尾）；④ 同步修 D-47/D-48（四路 chapterSel、`data-lzl-src`/`data-manga-src`、srcset 取最大） | 4 | 改选择器会打破现有 19 个合成 fixture 的断言，需同步更新测试；`?style=list` 会让请求数翻倍（可做 302 缓存） | 用 madara/mangareader/mangathemesia 三份**真实结构快照**（T1-3）各跑通 series→chapter→pages；`plain-html` 不再认领带 `li.wp-manga-chapter` 的家族站 | 部分（需快照） |

**P0 合计：11 人日。** 完成后"任何一次下载的结果是否可信"这个问题才有确定答案；其中 T0-8 决定 682 个 Profile 是"能解析"还是"永远只能静态验证"。

### P1 · 高价值资源融合

| ID | 任务 | 预期收益 | 涉及文件 | 技术方案 | 工作量 | 风险 | 验收标准 | 外部依赖 |
|---|---|---|---|---|---|---|---|---|
| **T1-1** | 家族章节列表 AJAX（D-08） | 682 Profile 的章节表不再被截断 | `grabber/generic.go:28-92,485-520` | `genericSpec` 增 `chaptersAJAX{Path, Action, IDParam}`；Madara → `/wp-admin/admin-ajax.php` `action=manga_get_chapters`；MangaReader → `/ajax/chapters` POST | 3 | 各站参数名不一，需按站覆盖（正好用上已有的 `applyOverrides`） | fixture：只输出 10 章的页面 + AJAX 返回 120 章 → 最终得到 120 章 | 否（用快照） |
| **T1-2** | MangaThemesia `ts_reader`（D-12） | 71 个 MangaThemesia Profile 的图片可解析 | `grabber/generic.go:69-78` | 复用 `grabber/plainhtml.go:530-531` 的 `ts_reader\.run\(.*?"images":\s*\[(.*?)\]` 正则，抽成 `extractPageManifest` 的一个 marker（如 `pageJSON: "ts_reader.run("`） | 1.5 | 需要处理 `\u002F` 等 JSON 转义 | fixture：`ts_reader.run` 页面 → 得到 12 个 image URL | 否 |
| **T1-3** | `testdata/` fixture 体系 | 把"解析验证"从 0 变成可测量 | 新增 `grabber/testdata/<family>/<site>/{series,chapter}.html` | 每家族先做 5 站 = 20 个快照；用授权站点（再漫画/MangaDex/包子）与用户本地保存的页面 | 4 | 快照含版权内容，只能存"结构骨架"（保留标签层级、去掉图片地址与正文） | `go test ./grabber -run TestFamilyFixtures` 覆盖 20 个快照，且断言章节数与图片数 | 是（首次抓取需授权站点） |
| **T1-4** | Legado 规则引擎 MVP | **一次性打开 196 个站点 / 244 个不同 bookSource** | 新增 `grabber/legado.go` + `internal/rule/` | 解析 bookSource JSON；实现 `searchUrl`/`exploreUrl`/`ruleSearch`/`ruleBookInfo`/`ruleToc`/`ruleContent` 的 JSONPath(XPath 子集) 求值；`{{key}}`/`{{page}}` 模板；`@js:` 一律拒绝执行 | 15–20 | 规则质量参差（10 条自带"付费不能看"标记）；XPath 子集可能覆盖不全 | 用 `legado-comic-sources.json` 的 102 条规则对 20 个快照跑通 search+chapters；`@js:` 规则显式报 `unsupported` | 部分（快照） |
| **T1-5** | 章节级断点续传（D-04） | 大范围下载可恢复 | `cmd/root.go:294-403`、`packer/` | 每章写 `<out>/.parts/<chapter>/` + 清单；重启按清单跳过；bundle 临时文件 + `rename` | 4 | 与"中断不留半成品"的既有承诺冲突，需改文档语义 | CLI 测试：下载 5 章中途 SIGINT → 重跑只下剩余 2 章 | 否 |
| **T1-6** | Profile 生成器加"活跃度门" | 682 里剔除 465 个已迁走域名 + 216 个 `@Broken` | `build_profiles.py` | 用 `final_url` 主机重算 `base_url`/`domain`；`check_status != ok` 的标 `blocked_reason`；**新增 `@Broken` 注解过滤**（命中即排除，或在 metadata 里标 `upstream_broken=true`）；修 `excluded_duplicate_domain` 与 `sites_seen` | 2 | 会大幅减少 Profile 数量（682 → 约 150–200），需要产品决策 | 新 bundle 的 `domain_moved` 比例为 0、`@Broken` 比例为 0；统计三字段自洽 | 否 |

**P1 合计：约 30–36 人日。**

### P2 · 一般适配能力扩展

| ID | 任务 | 预期收益 | 涉及文件 | 技术方案 | 工作量 | 风险 | 验收标准 | 外部依赖 |
|---|---|---|---|---|---|---|---|---|
| T2-1 | 第 5 个家族 spec（ZeistManga 风格） | +86 个规则文件 | `grabber/generic.go`、`profile/` | 新 `genericSpec` + `FamilyZeistManga`；注意 `build_profiles.py` 当前**故意**把 ZeistManga 排除在 MangaThemesia 之外 | 3 | 家族判定必须准确，否则误匹配 | 86 个文件中 ≥70 个正确归类 | 否 |
| T2-2 | wpcomics / onemanga / mmrcms spec | +77 个规则文件 | 同上 | 同 T2-1，三个 spec | 5 | 同上 | 同上 | 否 |
| T2-3 | Venera 头部站点 PoC | 验证 JS 规则重写是否值得工程化 | 新增 `grabber/venera_*.go` | 只挑 3–5 个高价值中文站，读 JS 声明的 baseUrl/请求模板，手写 Go | 6 | 可能结论是"不值得"，但这是必要的负结论 | 3 个站点 search+chapters+pages 跑通 | 是 |
| T2-4 | 原生适配器状态标注与清理 | 让 SUPPORTED_SITES 不再虚高 | `registry.go` 注释、`SUPPORTED_SITES.md` | 加 `Status: historical/active` 字段（不删代码） | 1.5 | 破坏 golden test 需同步更新 | `registry_test.go` 通过且新字段有单测 | 否 |
| T2-5 | 搜索 provider 接通 | 从 1 个可搜站点到 N 个 | `grabber/search.go:46-48`、`cmd/search.go:169` | `NativeSearchers()` 纳入所有实现了 `Searcher` 的适配器（含 keyoapp，若复活） | 1 | 单站失败需要隔离（已有 `--delay` 与错误隔离） | `search` 输出的 provider 数 == 实现 `Searcher` 的适配器数 | 否 |
| T2-6 | `plain-html` 位置与缓存（D-11） | 去掉 12 次多余整页抓取 | `grabber/registry.go`、`plainhtml.go:45-55` | 移到注册表末尾；或对 `Test()` 结果做 per-host 缓存 | 1 | 顺序变更影响 golden test | 注册表顺序测试更新；`search`/`download` 的 GET 次数下降 | 否 |

**P2 合计：约 17.5 人日。**

### P3 · 低优先级优化

| ID | 任务 | 预期收益 | 涉及文件 | 工作量 | 风险 | 验收标准 | 外部依赖 |
|---|---|---|---|---|---|---|---|
| T3-1 | 文件名保留名/零宽/RTL/长度（D-35） | Windows 兼容 | `packer/filename.go:74-95` | 1 | 过度清洗可能改变用户文件名预期 | `CON`→`_CON`、零宽剥离、≤200 字 | 否 |
| T3-2 | 公共后缀完整表（D-36） | 消除 `co.uk` 类误配 | `profile/profile.go:51,271` | 1 | 引入 PSL 数据（可内嵌精简版） | `Validate("co.uk")` 报错 | 否 |
| T3-3 | HTML/JSON 解析器 fuzz（D-42） | 覆盖真正的解析盲区 | `grabber/fuzz_test.go`（新增） | 2 | 无 | 3 个 fuzz target（plainhtml/mangahere/devalue）连跑 60 s 无 crash | 否 |
| T3-4 | 仓库卫生（D-40） | 4.6GB 产物移出版本目录 | 仓库根 | 0.5 | **移动用户文件前必须确认**（本轮未动） | 根目录无 `*.cbz` | 否 |
| T3-5 | `docs/`、`profile/`、`catalog/` 纳入版本控制（D-28） | 可复现 | `.gitignore`、`git add` | 1 | 会把 4.6GB 产物一起提交（须先做 T3-4） | `git status` 里 docs/tools 为空 | 否 |
| T3-6 | bundle 内存优化（D-20） | 峰值内存 | `cmd/root.go:248-259,398`、`packer/pack.go` | 3 | 改动集中在核心路径 | 100 章 bundle 峰值 RSS < 200MB | 否 |
| T3-7 | 适配器页号基准统一（D-22） | 页序正确 | 3 个适配器 | 1.5 | 可能改变已下载包的命名 | 3 个适配器单测断言 `Page.Number` 从 1 开始 | 否 |
| T3-8 | 章节号去重（D-23） | 重复章不再重复下 | 7+ 适配器 | 2 | 低 | 重复章号只保留一个 | 否 |

**P3 合计：约 12 人日。**

---

## 3. 明确不做的事

| 不做 | 原因 |
|---|---|
| Kotlin → Go 转译器 / 通用 JVM 规则解释器 | 39% 的模块需要 WebView/AES/canvas，Go 无法等价实现；收益远低于成本 |
| Venera / Paperback / Aidoku 通用 JS/WASM 运行时 | 引入运行时依赖，且 394 个 Paperback 规则**连站点关联都没有** |
| 继续扩大 FoolSlide | 真实 12 个站点、**0 个仍在原域名服务 FoolSlide**（3 个 `ok` 全跳到无关站；唯一结构可用的 deathtollscans 是 captcha） |
| 新增更多"域名列表式"原生适配器（如 Keyoapp 的 14 域名） | Keyoapp 实证 0/14 可用；硬编码域名列表的维护成本 > 收益 |
| 为了 Profile 数量而放宽 NSFW / 原生排除规则 | 会把不可用与不合规的站点混进"候选"，重演 682 的虚高 |
| 在 T0-1/T0-2 完成前评估"支持站点数" | 没有可信失败信号之前，任何站点数都是估计值 |

---

## 4. 里程碑

| 里程碑 | 包含 | 预计 | 判定标准 |
|---|---|---|---|
| **M1 可信基线** | T0-1…T0-8 | 11 人日 | 失败可见、产物可校验、统计可复现、家族选择器与上游一致 |
| **M2 现有资产激活** | T1-1、T1-2、T1-3、T1-6 | 10.5 人日 | ≥20 个 Profile 有 fixture 全链路证据，候选池无 `@Broken`/无迁移域名 |
| **M3 中文破局** | T1-4（Legado MVP） | 15–20 人日 | ≥20 个中文站 search+chapters 跑通 |
| **M4 规模化** | T1-5、T2-*、T3-* | 30 人日 | ≥100 个站点"可下载且失败可见" |

**M1 是硬前置。** 在 M1 完成前，任何"支持 N 个站点"的结论都不具备验收基础——这正是 P10/P11 反复出现口径问题的结构性原因。
