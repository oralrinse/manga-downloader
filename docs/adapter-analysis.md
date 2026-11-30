# P03A — 规则聚类与通用适配器可行性分析

> **历史文档（P03A/P10）**：文中 568 个候选、48 个原生适配器、66 个 FoolSlide
> 站点等数字是当时的实测快照。P11 修复了生成器 glob 缺陷与 FoolSlide 家族识别，
> 当前口径为 **682 个候选、49 个原生适配器、10 个 FoolSlide 候选**；
> 最新数据以 `docs/p11-final-report.md` 与 `docs/p11-adapter-coverage.md` 为准。

数据源：`MangaResources/database/manga.db`（`source_rules` 4,802 条、`website_sources` 29,985 条、`repositories` 65 个），
分析脚本：`MangaResources/scripts/analyze_adapters.py`，机读结果：`MangaResources/_meta/adapter_clusters.json`（42 组）。

本阶段只做**静态结构分类**：读取规则文件的文本/类声明，不执行、不加载、不移植第三方运行时代码。

## 1. 结论摘要

1. 4,802 个规则文件分属 8 个生态，但真正形成“共享基类 + 子类配置”的只有 **Kotatsu**（1,261 个 Kotlin 文件）与 **Mihon**（1,988 个 Gradle 模块）。
2. Kotatsu 的 **MadaraParser（548 文件 / 533 站）** 与 **MangaReaderParser（262 / 253）**、Mihon 的 **Madara（189 / 177）**、**MangaThemesia（108 / 102）** 构成四个同构家族；把 Madara 的无 AJAX 分支（52 / 47）一并计入，五组合计 **1,112 个站点关联**，是声明式适配的唯一现实入口。
3. 最大的单一家族其实是 Mihon 的 **KeiSource（1,159 文件 / 964 站）**，但它是“每个站点一个 Kotlin 类 + 手写选择器”的集合，不是可配置框架；逐个移植等于重写 1,159 个适配器，不可行。
4. **Aidoku（309 Rust + 289 manifest）、Venera（275 JS）、Paperback（356 TS）、Legado（155 个加密 .xbs）、Cimoc（51 JS）** 都是“每站一份代码/数据”，没有可安全解释的声明层；`.xbs` 还是加密容器，静态不可读。
5. 因此 P03B 应实现**有限的声明式家族适配**（Madara / MangaReader / MangaThemesia 先行），而不是“通用脚本引擎”；未验证的目录条目只保留元数据，不自动变成下载器。

## 2. 总量与方法

| 生态 | 规则文件 | 站点关联 | 主要格式 | 许可证 |
| --- | ---: | ---: | --- | --- |
| Mihon | 1,998 | 1,845 | gradle-kts 1,988 + mihon-index-json 9 | Apache-2.0 |
| Kotatsu | 1,267 | 1,364 | kotatsu-kt 1,261 + kotatsu-json 6 | GPL-3.0 |
| Aidoku | 598 | 173 | aidoku-rust 309 + aidoku-manifest 289 | Apache-2.0 / unknown |
| Paperback | 394 | 222 | paperback-ts 394 | MIT / unknown |
| Venera | 275 | 43 | venera-js 275 | unknown / MIT |
| Legado | 161 | 196 | xbs 155 + json 4 + txt 2 | unknown |
| Cimoc | 53 | 0 | cimoc-js 51 + java 2 | unknown / GPL-3.0 |
| Others | 56 | 1,768 | index-json / mangayomi-index-json / crawl-report | 混合 |

分类方法（`scripts/analyze_adapters.py`）：

- Mihon：解析 `build.gradle.kts` 模块内的 `*.kt`，用 `class X(...) : Base` 的基类名匹配已知家族；一个模块最多读 12 个 Kotlin 文件（≤256 KB）。
- Kotatsu：读 `src/main/kotlin/**/site/**/*.kt`，按 `class X : YParser` 的基类名归族。
- Aidoku / Venera / Paperback：按 `impl Source` / `ComicSource` / `SourceInfo` 的 SDK 标记区分“SDK 源”与“自定义源”。
- Legado / Cimoc：按 JSON/TXT/XBS/JS/Java 的文件形态归类；加密 `.xbs` 只登记，不尝试解密。
- 列表型（`index-json`、`mihon-index-json`、`kotatsu-json`、`mangayomi-index-json`）单列为 `list:*`，**不计入可执行适配器**。

“站点关联”是 `website_sources` 按 `rule_id` 关联到该生态的**去重站点数**；同一站点可被多个生态关联（全库仅 3,444 站有规则关联），故各表不可直接相加。Kotatsu/Mihon 的生态总计包含 `list:*` 组，因此大于下方家族表的分项之和；Others 的 1,768 主要来自 `index-json` 列表，不是可执行规则。

## 3. Kotatsu 家族（1,261 文件）

| 家族 | 文件 | 站点 | 许可证 | 共同结构 |
| --- | ---: | ---: | --- | --- |
| MadaraParser | 548 | 533 | GPL-3.0 | WordPress + wp-manga：`/manga/{slug}/`、章节 AJAX、`div.reading-content img` |
| MangaReaderParser | 262 | 253 | GPL-3.0 | `/{slug}/` 目录 + `/read-{slug}/...` 分页图片；主题变体多 |
| custom | 143 | 92 | GPL-3.0 | 单站 API/加密/登录逻辑，无共享基类 |
| PagedMangaParser | 107 | 93 | GPL-3.0 | 自定义分页，仍逐站写选择器 |
| ZeistMangaParser | 50 | 50 | GPL-3.0 | `ts_reader.run({...})` 注入的图片 JSON |
| OneMangaParser | 24 | 24 | GPL-3.0 | 单页阅读器布局 |
| WpComicsParser | 17 | 12 | GPL-3.0 | 另一套 WordPress 漫画主题 |
| SinglePageMangaParser | 16 | 16 | GPL-3.0 | 全页单图 |
| KeyoappParser | 16 | 16 | GPL-3.0 | Keyoapp 托管模板 |
| MmrcmsParser | 16 | 16 | GPL-3.0 | MMRCMS 模板 |
| GalleryAdultsParser | 13 | 2 | GPL-3.0 | 图库型（NSFW 为主） |
| HotComicsParser | 13 | 0 | GPL-3.0 | 图库型（当前无目录关联） |
| MadthemeParser | 11 | 11 | GPL-3.0 | MadTheme 主题 |
| FoolSlideParser | 9 | 9 | GPL-3.0 | FoolSlide 阅读器 |
| PizzaReaderParser | 8 | 8 | GPL-3.0 | PizzaReader 模板 |
| AbstractMangaParser | 7 | 6 | GPL-3.0 | 抽象基类，无直接站点 |
| MangaPlusParser | 1 | 1 | GPL-3.0 | 官方 API |

**共享实现证据**：`repositories/sources/kotatsu-parsers/src/main/kotlin/org/koitharu/kotatsu/parsers/site/madara/MadaraParser.kt`

```kotlin
internal abstract class MadaraParser(
    context: MangaLoaderContext,
    source: MangaParserSource,
    domain: String,
    pageSize: Int = 12,
) : PagedMangaParser(context, source, pageSize), MangaParserAuthProvider {
    override val configKeyDomain = ConfigKey.Domain(domain)
    protected open val withoutAjax = false
    protected open val authorSearchSupported = false
}
```

子类通常只传 `domain` 并覆写 1–2 个开关，说明 **Madara 家族的差异是“域名 + 少量布尔/选择器覆盖”**，天然适合声明式描述。
`withoutAjax` 也解释了为什么同一家族内仍有 AJAX / 非 AJAX 两种章节列表路径。

## 4. Mihon 家族（1,988 文件）

| 家族 | 文件 | 站点 | 许可证 | 说明 |
| --- | ---: | ---: | --- | --- |
| KeiSource | 1,159 | 964 | Apache-2.0 | 凯爷系扩展：每站一个 Kotlin 类，手写 `chapterListSelector`/`pageListSelector` |
| custom | 384 | 314 | Apache-2.0 | 直接继承 `ParsedHttpSource`/`HttpSource`，无共享主题 |
| Madara | 189 | 177 | Apache-2.0 | `MangaThemesia` 之外的 wp-manga 变体 |
| MangaThemesia | 108 | 102 | Apache-2.0 | `ts_reader.run(...)` + 主题选择器 |
| MadaraNoAjax | 52 | 47 | Apache-2.0 | Madara 的无 AJAX 分支 |
| ZeistManga | 35 | 35 | Apache-2.0 | Zeist 模板 |
| ComiciViewer | 30 | 29 | Apache-2.0 | Comici 阅读器 |
| GalleryAdults | 24 | 16 | Apache-2.0 | 图库型（NSFW） |
| Guya | 5 | 4 | Apache-2.0 | Guya 自托管模板 |
| MangaReader | 3 | 2 | Apache-2.0 | MangaReader 主题 |

KeiSource 的 1,159 个类共享同一个 `KeiSource` 基类，但**每个类仍写自己的 URL 规则和选择器**；把它当成“一个框架”会低估移植成本。它更适合作为**站点清单/验证语料**，而不是 P03B 的实现目标。

## 5. 非家族生态

| 生态 | 形态 | 可复用性 |
| --- | --- | --- |
| Aidoku | 309 个 `src/lib.rs`（Rust/WASM ABI）+ 289 个 `res/source.json` | manifest 可读（name/url/languages），Rust 逻辑不可在 Go 内安全执行；只能提取元数据 |
| Venera | 275 个 `*.js`，`extends ComicSource`，含 `baseUrl`/`webBase` | JS 不可执行；`baseUrl` 可提取，选择器逻辑不可信 |
| Paperback | 394 个 TS，`SourceInfo` + `DOMAIN`，356 个为自定义 | 同上；TS 需转译，不引入运行时 |
| Legado | 155 个加密 `.xbs` + 4 JSON + 2 TXT | `.xbs` 无法静态审计；JSON/TXT 可读但规则是 JSONPath/CSS 混合 DSL，需专门解释器 |
| Cimoc | 51 个 JS + 2 个 Java | JS/Java 不可执行；只能登记 |

这些生态的目录价值在于**站点发现、语言/地区标注、许可证溯源**，而不是直接驱动下载。

## 6. 与现有引擎的复用映射

| 现有能力 | 位置 | 可复用点 | 缺口 |
| --- | --- | --- | --- |
| `PlainHTML` 选择器表 | `grabber/plainhtml.go:58-315` | `SiteSelector{Title,Rows,Link,Chapter,ChapterTitle,Image}` 已是声明式结构 | 表是编译期常量，无域名绑定；`Test()` 会真实 GET 再试全部选择器 |
| `PlainHTMLBrowser` | `grabber/plainhtmlbrowser.go:38-161` | `Domains` 精确匹配 + 等待/滚动参数 | 仅 7 组；Cloudflare 站点需要浏览器 |
| TCB（Madara） | `grabber/tcb.go` | 已实现 `POST {base}/manga/{slug}/ajax/chapters` 与 Madara 选择器 | `Test()` 依赖 `manga/(.*)/$` URL 形态，不能泛化到所有 Madara 站 |
| 章节/页并发 | `cmd/root.go:194`、`downloader/fetch.go:31` | 不动 | — |
| 重试/代理/打包 | `http`、`packer` | 不动 | — |

P03B 的正确做法不是“再加 1,000 个 `Site` 实现”，而是把 `PlainHTML` 的 `SiteSelector` 提升为**可配置的家族 profile**，由注册表按域名选择 profile，并保留现有专用适配器的优先级。

## 7. 声明式 vs 必须单站开发

**A 类：声明式可覆盖（建议 P03B 首批）**

- Madara（Kotatsu 533 + Mihon 177 + Mihon NoAjax 47 = 757 站点关联）
- MangaReader（Kotatsu 253 + Mihon 2 = 255）
- MangaThemesia（Mihon 102）
- 合计约 **1,114 个站点关联**（跨生态去重后约 900–1,000）。

**B 类：配置 + 少量代码钩子**

- ZeistManga（85）、WpComics（12）、Keyoapp（16）、Mmrcms（16）、FoolSlide（9）、Madtheme（11）、OneManga（24）、SinglePage（16）、Pizza（8）——需要各自的 URL/JSON 提取器，但可共用“列表→章节→图片”三阶段接口。

**C 类：必须单站开发或只保留元数据**

- KeiSource 964 站、Kotatsu custom 92 站、Mihon custom 314 站；
- Aidoku 309 个 Rust 源（173 站）、Venera 275 个 JS、Paperback 394 个 TS、Cimoc 53、Legado 161；
- 所有 NSFW 图库型（默认排除）。

## 8. 许可证与安全风险

| 风险 | 证据 | 处理 |
| --- | --- | --- |
| GPL-3.0 传染性 | Kotatsu 1,261 个文件全部 GPL-3.0；MadaraParser/MangaReaderParser 是 GPL 代码 | **不复制 Kotatsu 源码**；只提炼公开的 HTML 结构事实，独立实现 Go 选择器；在 `THIRD_PARTY_NOTICES` 记录“结构参考、无代码复制” |
| 许可证未知 | 规则 475 条 unknown（Venera/Legado/Cimoc 为主），仓库 24 个无许可证 | 目录保留 `license=unknown`；不纳入可分发二进制；不默认启用 |
| 加密规则不可审计 | 155 个 `.xbs` | 只登记元数据，不解密、不执行 |
| 动态执行历史 | work_crawler `eval(eval(...))`、hakuneko 混淆连接器、10Comic eval | 这些仓库不在下载路径；P03B 不引入 JS/脚本解释器 |
| 供应链 | 65 仓中 9 个含 apk/jar/so 二进制 | 不链接、不加载；仅哈希登记 |
| 站点授权 | 3,627 站 `license_status` 全 unknown | 仅对“公开、无需登录、robots/条款允许”的站点做试点；试点清单单独审批 |

## 9. P03B 建议（基于以上数据）

1. **只做三个家族**：Madara、MangaReader、MangaThemesia；先覆盖 SFW、`status=ok`、`license_status` 可确认的站点（当前可用候选约 200–300，需逐站复核条款）。
2. **profile 数据模型**：`family`、`domains[]`、`urlPatterns`（列表/章节/图片）、`selectors`、`ajax`（是否 POST `/ajax/chapters`）、`wait`（浏览器）、`limits`（最大页数/字段长度/超时）。全部是纯数据，禁止表达式、脚本、模板函数。
3. **执行边界**：只允许 `http/https`、仅 profile 声明的域名、无 userinfo、无自定义 Header 注入、无文件系统访问、无 Shell；响应体上限、图片数上限、重定向次数上限。
4. **验证方式**：为每个家族选 2–3 个有明确授权依据的站点，保存**本地 HTML fixture**（一次性抓取、脱敏、只含结构），用 `httptest` 回放；不把 fixture 提交为第三方内容。
5. **不做的**：不移植 KeiSource、不解释 Venera JS、不加载 Aidoku WASM、不解密 `.xbs`、不为 4,802 条规则做“全自动转换”。

## 10. 复现

```powershell
cd H:\PersonalComputerSoftware\Code\MangaResources
$env:PYTHONIOENCODING='utf-8'
python scripts\analyze_adapters.py
# -> _meta/adapter_clusters.json (42 groups)
```

脚本只读 `source_rules`/`repositories` 与本地规则文件，不联网、不执行规则。

## 11. P03C — 候选清单与接入分类（实测）

P03B 完成后，用 `MangaResources/scripts/build_profiles.py` 把静态聚类落成候选清单。脚本只读
`source_rules`、`website_sources` 与 `repositories.local_path`，按家族优先级
（madara > mangathemesia > mangareader）以 `base_domain` 去重，**排除 NSFW 与已被原生适配器覆盖的域名**，
所有候选一律 `authorization=unknown`、`verification=unverified`、`enabled=false`。

| 指标 | 数值 |
| --- | ---: |
| 读取规则文件 | 4,802 |
| 解析出三个家族的规则文件 | 863（madara 549 / mangareader 263 / mangathemesia 51） |
| 涉及的站点记录 | 796 |
| 原始候选（未去重） | 796 |
| 去重后 Profile 候选 | **568**（madara 360 / mangareader 190 / mangathemesia 18） |
| 因 NSFW 排除 | 235 |
| 因原生适配器已覆盖排除 | 8 |
| 无域名 / 重复 | 0 / 0 |

产出：`MangaResources/catalog/profiles-v1.json.gz`（17,569 B，sha256 `993334a78de88ee620939e0e5643d65293f48bc7f87e2c81b368ebcb32a08a63`）、
`profiles-candidates.csv`（逐站明细）、`profiles-meta.json`（统计）。gz 同步到 `profile/data/profiles-v1.json.gz` 并嵌入二进制。

### 11.1 全部规则的接入分类

| 类别 | 站点/规则量（估算） | 处理 |
| --- | ---: | --- |
| 已由原生 48 适配器支持 | 91 个源码域名（文档 90） | 不重复接入，保持识别顺序 |
| 可由通用 Profile 支持 | 568 个 base_domain（三家族、SFW、非原生） | 生成候选，默认禁用 |
| 需要独立 Go 适配器 | 约 1,600–2,000 个站点（KeiSource 964、Mihon custom 314、Kotatsu custom 92、Zeist/WpComics/Keyoapp 等小家族） | 只登记，不批量生成；按实际需求逐个开发 |
| 仅适合源码参考 | Aidoku 309 Rust、Venera 275 JS、Paperback 394 TS、Cimoc 53、Legado 161 | 只提取元数据，不执行、不转译 |
| 授权不明确 | 全部 3,627 站（license_status=unknown）、475 条规则 license=unknown | 保留元数据；不启用 |
| 存在安全风险 | work_crawler / hakuneko / Cimoc 等 107 条审计发现 | 不进入下载路径 |
| 当前无法验证 | 列表型规则（`list:*`，约 1,600 站仅索引） | 仅目录展示 |

> 说明：站点可同时属于“原生支持”和“某生态规则”，各分类不可相加；KeiSource 等数字来自
> `_meta/adapter_clusters.json` 的站点关联统计，是上限而非可直接接入数。

### 11.2 实际验证方式（无授权站点不下真实请求）

- 三家族各构造本地 `httptest` 站点（列表页 / 章节页 / 分页图片 / 搜索结果），用 `ProfileAdapter` 走完
  `Test → FetchTitle → FetchChapters → FetchChapter → downloader.FetchChapter → packer.PackSingle`，
  再打开 CBZ 校验条目字节（`internal/integration/fusion_test.go`）。
- 单元测试覆盖缺字段、重复章节、空列表、错误选择器、分页上限、body 上限、超时、重定向上限、
  私网地址拒绝、NSFW 拒绝、未验证 profile 拒绝启用（`grabber/generic_test.go`、`profile/load_test.go`、`http/bytes_test.go`）。
- 未对任何真实站点发起批量下载；live 验证需逐站记录授权依据后再开启（`verification=live-verified` 且 `authorization != unknown`）。

### 11.3 复现

```powershell
cd H:\PersonalComputerSoftware\Code\MangaResources
$env:PYTHONIOENCODING='utf-8'
python scripts\build_profiles.py
# -> catalog/profiles-v1.json.gz, profiles-candidates.csv, profiles-meta.json
```

## 12. P10 复审：生态与候选的真实边界

### 12.1 568 个候选并不是 65 个仓库的抽样

- 568 条全部来自 `KotatsuApp/kotatsu-parsers` 一个仓库，全部 GPL-3.0；
- 568 个唯一域名，但 10 个与原生适配器域重叠、18 个没有 catalog/DB 记录；
- 全部 `authorization=unknown`、`verification=unverified`、`enabled=false`、`nsfw=false`；
- 语言分布：en 175、tr 88、es 72、pt 64、id 49、ar 42、fr 24、th 22、
  pt-br 10、ja 6、vi 6、ru 3、it 3、pl 2、multi 1、de 1；
- **zh / zh-Hans / zh-Hant 为 0**。中文目录条目（307 zh-Hans + 6 zh-Hant）在
  Aidoku/Legado/Venera 等生态，不在三家族的可声明结构里。

### 12.2 可访问性 ≠ 可适配

`MangaResources/scripts/p10_probe.py` 对 568 域各做一次只读 GET：

| 结果 | 数量 |
| --- | ---: |
| DNS 成功 | 449 |
| 可达（任意响应） | 385 |
| HTTP 200 | 258 |
| 401/402/403/407/451 | 66 |
| 404/410 | 3 |
| 5xx | 14 |
| DNS 失败 | 119 |

分类：A10 / B292 / C0 / D0 / E0 / F200 / G66 / H0。B 只表示“静态上可选择器
适配”，不等于已验证；F/G 不能靠改解析器恢复。

### 12.3 新家族：FoolSlide

- 聚类 25（KeiSource）含 66 个 FoolSlide 站点；归档源码
  `lib-multisrc/foolslide/.../FoolSlide.kt`（Apache-2.0）给出结构：
  章节 `div.group div.element, div.list div.element`、链接 `a[title]`、
  搜索 POST `/search/`、阅读页 `var pages = [{url}]` JSON；
- 新增受限 `foolslide` 家族：HTML 章节列表 + 平衡括号截取 JSON 数组，
  不执行 JS；`url` 字段解析后逐跳复检；POST 搜索无分页；
- 只读 live 结构验证 `reader.deathtollscans.net/series/alice_or_alice/`：
  37 章，标题 `Alice or Alice`；未下载正文图片；
- 该家族**没有随包 profile**，启用数 0；66 个站点仍需逐站授权与 profile。

### 12.4 未能实现：Genkan

- `adapter_clusters.json` 的 KeiSource `cms_signals.genkan=33`；
- 归档中不存在 `Genkan.kt`/genkan 目录；GitHub raw 404；Komikku 镜像被
  Anubis bot 门禁阻断；
- 结论：无法从可靠源码确认选择器，本轮**不实现、不猜测**，记录为未研究。

### 12.5 其他生态的判断

| 生态 | 规模（文件/站） | 判断 |
| --- | --- | --- |
| KeiSource | 1,159 / 964 | 单站 Kotlin 类集合，不是声明层；只可按家族抽样 |
| Mihon Madara/MangaThemesia | 189/177 + 108/102 | 与现有家族同构，可作为选择器差异参考 |
| Paperback | 356 / 184 | TS 单站代码；无安全解释器，不引入 |
| Aidoku | 309 / 160 | Rust SDK；中文资源多，但需独立运行时 |
| Venera | 275 / 43 | JS；许可 unknown 171，不复制 |
| Legado | 161 / 196 | 加密 .xbs 不可静态读；JSON 规则可作以后参考 |
| ZeistManga/Keyoapp/FoolSlide | 50/16/66 | 结构明确，FoolSlide 已实现；其余待评估 |

优先结论：继续用“受约束 HTML/JSON 配置 + 通用 Go 组件”，不引入第三方
JS/Kotlin/Rust 运行时；每新增一个家族必须有离线全链路与至少一个只读 live
结构证据。

