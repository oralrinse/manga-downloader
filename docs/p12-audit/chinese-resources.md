# P12B · 313 条中文资源的独立审计

审计日期：2026-11-29
数据源（只读）：`H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db`、`H:\PersonalComputerSoftware\Code\MangaResources\repositories\sources\`、`H:\PersonalComputerSoftware\Code\repository\manga-downloader\grabber\registry.go`、`grabber\keyoapp.go`
逐条清单：`docs/p12-audit/chinese-resources.csv`（313 行 × 27 列）

标签：**VERIFIED** 有实测证据 · **PARTIAL** 部分证据 · **BLOCKED** 外部条件不可验证 · **UNVERIFIED** 无可靠证据 · **FAILED** 实测失败

---

## 1. 定义与口径（先固定分母）

| 定义 | SQL | 行数 | 标签 |
|---|---|---|---|
| 本项目口径的中文记录 | `websites.language IN ('zh-Hans','zh-Hant')` | **313**（zh-Hans 307 + zh-Hant 6） | VERIFIED |
| 任何字段出现 zh | `websites.languages LIKE '%zh%'` | 359 | VERIFIED |
| 二者差集（zh 只出现在复数 `languages` 数组里，主语言是别的） | — | **46** | VERIFIED |

**结论 1：P11 的"313"分母是可复现的，且 313 统计的是 `websites` 表的唯一站点记录（`website_id`），不是域名、不是规则文件。**
- 313 条对应 313 个不同 `domain`；
- 277 个不同 `base_domain`（36 条与其他记录共用可注册域 = 镜像站）；
- 251 个不同 `name`（62 条重名 = 同一作品站的多域名/镜像）；
- `raw_records` 求和 917（上游原始条目数，去重前）。

**结论 2：P11 的"46 条语言污染"是 313 的补集，不是 313 的内部子集。** 这 46 条里只有 1 条的规则路径落在 `src/zh/`，43 条另有非中文规则；把它们排除在"中文资源"之外是正确的。**把 46 当作 313 的一个子类在算术上必然导致超算** —— 这正是 P11 数字自相矛盾的第一个来源。

---

## 2. 逐条映射（可追溯性）

### 2.1 主键选择

以 `websites.website_id`（`w00001`…`w03627`）为唯一键，通过 `website_sources.website_id → rule_id → source_rules.rule_id` 关联到规则文件，再以 `source_rules.repo` 的 basename 映射到 `repositories/sources/<name>/<path>` 定位磁盘文件。

- 313 条**全部**至少有 1 行带 `rule_id` 的 `website_sources` 记录（0 条无关联）。
- 313 条的关联生态是**单生态**的：`index` 209 条、`mihon` 90 条、`aidoku` 13 条、`mangayomi` 1 条（合计 313）—— 即每条记录只属于一个生态，不存在"一个站点横跨两生态"的多义性。
- 所有 198 条"有真实规则"的记录，其规则文件在磁盘上**均存在且非空**。

CSV 关键列：`website_id, name, domain, base_domain, url, language, languages, lang_verified_by, primary_class, rule_ecosystems, rule_formats, rule_files_n, rule_files_on_disk, index_links, null_rule_links, repos, rule_paths, family, generic_potential, native_adapters, check_status, http_status, final_url, domain_moved, nsfw, reuse_grade, blockers`。

### 2.2 "真实规则"的判定

`index-json` / `crawl-report-json` / `mihon-index-json` / `mangayomi-index-json` 四种格式是**索引文件**（一个 JSON 里列几百个站点），不是某站点的可执行规则。把它们计为"该站有规则"会显著高估覆盖率。

按此判定：

| 类别 | 条数 |
|---|---|
| 有真实规则（非索引格式） | **198** |
| 只有索引 | **115** |
| 完全无规则关联 | **0** |
| 真实规则文件缺失于磁盘 | **0** |

---

## 3. 统计矛盾的解决（P11 的 5 个数字为何相加超过 313）

### 3.1 P11 的每个数字都能被一个"重叠谓词"复现

| P11 说法 | 我复现出的谓词 | 我的实测值 | P11 值 | 偏差 |
|---|---|---|---|---|
| 118 条只有索引清单 | 无任何非索引格式规则 | **115** | 118 | −3 |
| 约 150 条逐站 Kotlin | 存在任一 `gradle-kts`/`gradle` 规则 | **146** | ~150 | −4 |
| 89 条属 Legado/Venera/Aidoku 脚本或 Rust | 存在任一 `legado-*`/`venera-js`/`aidoku-*`/`kotatsu-*` | **91** | 89 | +2 |
| 13 条已被原生适配器支持 | 域命中 83 个原生域名之一 | **13** | 13 | 0 |
| 46 条主语言被上游合并污染 | zh 在 `languages` 但不在 `language` | **46** | 46 | 0 |

### 3.2 为什么它们不可能相加

- **Kotlin 与脚本高度交叉**：146 条有 gradle 规则中，有 **39 条同时**有 legado/venera/aidoku 规则。所以"Kotlin"与"脚本"不是互斥类。
- **13 条原生支持完全嵌在别的类里**：这 13 条同时属于"有 Kotlin"或"有脚本"或"只有索引"。
- **46 条根本不在 313 内**。

因此 `118+150+89+13+46`（=416）或 `115+146+91+13+46`（=411）都是**重叠集合求和**，没有任何一种算法能让它等于 313。**P11 没有做互斥化处理，这是统计方法的错误，不是数据错误。**

### 3.3 正确的互斥主分类（合计严格等于 313）

以"该站是否持有真实规则、规则的语言生态"为唯一判据，构造互斥划分：

| 主分类 | 定义 | 条数 | 占 313 |
|---|---|---|---|
| `INDEX_ONLY` | 只有索引文件，无逐站规则 | **115** | 36.7% |
| `KOTLIN_ONLY` | 只有 Kotlin（Mihon gradle / Kotatsu kt）规则 | **107** | 34.2% |
| `KOTLIN_PLUS_SCRIPT` | 同时有 Kotlin 与脚本类规则 | **39** | 12.5% |
| `SCRIPT_ONLY` | 只有脚本类规则（Legado/Venera/Aidoku/Kotatsu-json） | **52** | 16.6% |
| **合计** | | **313** | 100% |

辅助标签（与主分类正交、可叠加，不参与求和）：`has_kotlin` 146、`has_script` 91、`native_covered` 13、`nsfw` 24、`domain_moved` 213、`site_not_ok` 129、`lang_unconfirmed` 160。

### 3.4 四个问题的直接回答

1. **118 与 150 是否交叉？** 是。115（索引）与 146（Kotlin）之和 261 < 313，说明存在既非索引也非 Kotlin 的站点（纯脚本 52 条的一部分）；而"只有索引"与"有 Kotlin"在定义上互斥，交叉发生在我复现的近似值上——P11 的 118/150 显然用了不同谓词，实际重叠区是"Kotlin+脚本"的 39 条。**VERIFIED**
2. **89 是否包含在 150 中？** 部分。91 条脚本类中，39 条同时有 Kotlin，52 条没有。所以"89 包含于 150"只对 39 条成立。**VERIFIED**
3. **13 是否独立分类？** 不是。它是"域已被原生适配器覆盖"的属性，13 条同时落在上述四类之中。**VERIFIED**
4. **46 是否交叉属性？** 不是 313 的属性，它是 313 的**补集**。**VERIFIED**
5. **313 统计的是唯一网站、域名还是记录？** 唯一 `website_id` 记录（同时等于唯一 `domain` 数 313，但不等于唯一 `base_domain` 277）。**VERIFIED**
6. **同一网站是否有多来源/多规则？** 每条记录只有 1 个生态，但可以有多个规则文件（KOTLIN_PLUS_SCRIPT 39 条即 2+ 文件）；198 条真实规则记录中，`rule_files_on_disk < rule_files_n` 的"部分规则文件缺失"为 **0**。**VERIFIED**

---

## 4. 逐站 Kotlin 规则的复用价值（重点调查）

"逐站 Kotlin 没有统一声明式契约，所以没有复用价值"是错误推论。逐站规则里既有**不可共享的业务逻辑**，也有**高度重复的传输层与解析骨架**。以下是实测。

### 4.1 基类谱系（82 个 `src/zh/` 模块）

| 基类 | 模块数 | 性质 |
|---|---|---|
| `KeiSource` | **63** | 仅传输层：base-URL 自动探测、Cloudflare 拦截器、限速拦截器、浏览器头、Gzip/Deflate/Brotli/Zstd 压缩。**没有页面契约** |
| `MCCMSWeb` | 5 | MAC-CMS（苹果CMS）网页版，有共同页面结构 |
| `MCCMS` | 2 | MAC-CMS JSON API 版 |
| `Dm5` | 2 | 共同主题 |
| `MMLook` | 2 | 共同主题 |
| `SinMH` | 2 | 共同主题 |
| `Madara` | 1 | WordPress Madara |
| `GoDa` | 1 | 共同主题 |
| `Manga18` | 1 | 共同主题 |
| `MangabzTheme` | 1 | 共同主题 |
| 无基类（直接 `HttpSource`） | 2 | 完全独立实现 |

关键事实：`KeiSource.kt:62` 是 `abstract class KeiSource : HttpSource()`，开放的钩子只有 `configureClient`、`fetchableBaseUrl`、`supportsFilterFetching`、`supportRelatedMangasBySearch`、`imageFetch`。**子类必须自己写搜索、列表、详情、章节、图片五段解析**。所以"KeiSource 是框架"只在传输意义上成立。

### 4.2 规模与复杂度分布

- 合计 **23,349 行 Kotlin**，中位 240 行/模块（最小 7，最大 980）。
- 分级：≤100 行 14 个、101–300 行 40 个、301–600 行 21 个、>600 行 7 个。
- 即 **54 个模块（66%）在 300 行以内** —— 这批是"一个搜索 + 一个列表 + 一个章节 + 一个图片正则"的薄适配器，正是最适合重写的部分。

### 4.3 请求与解析方式统计（82 模块）

| 特征 | 模块数 | Go 侧可复用性 |
|---|---|---|
| 需要浏览器头 | **71** | 直接可复用（现有 `http` 包已有 UA/Referer 注入） |
| jsoup HTML 解析 | 54 | 对应 goquery，**选择器可机械翻译** |
| JSON API | 51 | 对应 `encoding/json`，**结构可声明化** |
| `Fetch.(XHR/DOCUMENT/IMAGE/API)` 区分 | 71 | 对应"同一 Transport + 不同 Accept/Referer"，可复用 |
| 正则抽取 | 31 | 可复用，但需逐站搬正则 |
| base64 编码 | 23 | 可复用（`encoding/base64`） |
| POST 请求 | 19 | 可复用（现有 `http.RequestParams` 已支持） |
| 加密（AES/自定义） | 12 | **需逐站实现** |
| WebView 渲染 | 10 | **Go 侧不可直接复用**（需浏览器模式） |
| sha256/md5 派生路径 | 8 | 可复用 |
| canvas/blob 取图 | 4 | **不可复用** |
| Cloudflare | 3 | 现有 Cloudflare 处理不足 |
| `__NEXT_DATA__`/`__NUXT__` | 1 | 可复用（JSON 内嵌） |
| WordPress `wp/v2` REST | 1 | 可复用（已有 Madara 家族） |

**组合形态**：jsoup+JSON 双通道 32 个、纯 jsoup 22 个、纯 JSON 19 个、都不是（纯正则/图片流）9 个。
**需要运行时（WebView/加解密/canvas/base64 链路）32 个（39%）** —— 这部分在 Go 里要么重写算法，要么放弃。

### 4.4 共享层实际存在，且很薄

`extensions-source/lib/` 有 86 个文件（38 个 `.kt`），子目录：`aessiv`、`clipstudioreader`、`cronet`、`dataimage`、`e4p`、`ece`、`i18n`、`imagedecoder`、`lzstring`、`publus`、`secretstream`、`speedbinb`、`synchrony`、`textinterceptor`、`unpacker`、`webviewpatch`。

中文模块对这些共享层的 import 频次（前 20）：

```
104  eu.kanade.tachiyomi.source.model.SManga
100  eu.kanade.tachiyomi.source.model.SChapter
 87  eu.kanade.tachiyomi.source.model.FilterList
 82  keiyoushi.annotation.Source
 79  eu.kanade.tachiyomi.source.model.Filter
 76  eu.kanade.tachiyomi.source.model.Page
 74  eu.kanade.tachiyomi.source.model.MangasPage
 72  keiyoushi.network.Fetch
 70  keiyoushi.network.get
 66  keiyoushi.source.SMangaUpdate
 64  keiyoushi.source.KeiSource
 60  keiyoushi.utils.parseAs
 50  keiyoushi.utils.asJsoup
 26  keiyoushi.utils.tryParseDate
 23  keiyoushi.utils.MarkdownDescription
 22  keiyoushi.utils.firstInstanceOrNull
 21  eu.kanade.tachiyomi.source.ConfigurableSource
 20  keiyoushi.network.rateLimit
```

**读法**：中文模块共享的是**数据模型 + 网络工具 + JSON/jsoup 转换工具**，而不是页面结构。这与"KeiSource 只是传输层"完全一致。**可移植的是这层工具，不是站点适配器本身。**

### 4.5 四个层级的切分（回答"能否提炼为通用 Go 组件"）

| 层级 | 内容 | 判定 | 证据 |
|---|---|---|---|
| **A. 已经可共享（无需新代码）** | 浏览器头、gzip/br/zstd、限速、重试、POST、base64、JSON 解码、jsoup→goquery | 现有 `http` + `grabber/generic.go` 已覆盖 | 71/82 需要浏览器头；19 个用 POST；51 个用 JSON |
| **B. 可声明式表达** | 分页参数名（`page`/`paged`/`offset`）、列表 JSON 路径（`data.list`）、图片属性（`src`/`data-src`/`uid`）、章节 URL 模板 | **可做成 profile 扩展字段** | 19 个纯 JSON 模块的分页/列表形态高度相似 |
| **C. 可有限 Go 重写** | 逐站选择器、正则、ID 编码、图片 URL 拼接 | 一模块 ≈ 60–150 行 Go | 54 个模块 ≤300 行 |
| **D. 只能作技术参考** | AES/自定义加密（12）、WebView（10）、canvas（4）、cloudflare（3）、sha256 派生（8） | 需独立算法移植或浏览器模式 | 32 个模块（39%）落在此层 |

**结论：可以，但不是"提炼一个框架"，而是"扩展已有通用组件的声明式字段 + 为 C 层建一个逐站适配器模板"。** 直接照搬"把 155 个站点都写成 Go 适配器"是不现实的（约 1.2–2.3 万行 Go，且维护成本随站点改版线性上升）。

### 4.6 必须逐站实现 vs 可共享（明确清单）

**必须逐站实现**：
- 搜索结果页的 DOM 结构或 JSON 字段（54 个 jsoup + 51 个 JSON，几乎没有两个站完全相同）
- 图片真实地址的组装规则（`/uploads/<uid>`、CDN 前缀、`data-original`）
- 章节 ID 的编解码（部分站点把 chapter id base64 或加密）
- 站点特有的反爬（429 `Retry-After`、cookie 预热、token）

**可以共享**：
- 传输层（现有 `http` 包）
- "搜索→列表→章节→图片"四段式骨架（现有 `generic.go` 的 `genericSpec` 就是这个骨架）
- JSON 内嵌解析（`__NEXT_DATA__`）、WordPress REST
- 分页推进与上限（现有 `MaxPages/MaxChapters` 已实现）

**可以声明式表达**：分页参数、列表容器选择器、图片属性、章节链接选择器 —— 也就是把 `genericSpec` 从"4 个固定家族"扩展成"可由 profile 覆盖的 8–10 个字段"。**代码里已经有 `applyOverrides(genericSpecs[p.Family], p.Selectors)`（`grabber/generic.go:177`），但目前 682 个 Profile 的 `selectors` 字段 100% 为空** —— 声明式能力已存在但从未被使用。

**只能作技术参考**：AES/WebView/canvas/Cloudflare 类（32 个模块），以及全部 Aidoku Rust（`#![no_std]` WASM ABI）与 Paperback TS（需 JS 运行时）。

---

## 5. 各生态的实际价值

### 5.1 Mihon（90 条记录，146 条有 gradle 规则）

- 有 **82 个 `src/zh/` 模块**、23,349 行代码，是中文规则的最大单一实现体。
- 架构上分两类：共享主题（MCCMS/MCCMSWeb/Dm5/MMLook/SinMH/MangabzTheme/Manga18/GoDa/Madara，共 17 个模块）与逐站手写（KeiSource 63 + 无基类 2）。
- **共享主题的 17 个模块才是"可立即复用"的部分**：它们和现有 4 个家族同构，理论上一两天可各写一个 Go spec。但它们对应的站点数少（每主题 1–5 站），收益有限。

### 5.2 Legado（中文规则的最大真实池，但被 313 口径完全漏掉）

**这是本轮最重要的发现之一。**

- `website_sources` 中 Legado 关联 **196 个站点**，其中 **151 个 `language='unknown'`**，只有 41 个被标为中文。
- 313 条中文记录里只有 54 条链到 Legado，且主要由 **3 个 bundle 文件**承载：`legado-comic-sources.json`（102 源 / 36 中文站）、`legado-comic-sources-merged.json`（104 源 / 15 中文站）、`manhuadaquan/All.json`（25 源 / 3 中文站）。
- 161 个 Legado 规则文件里共 **365 个 bookSource、244 个不同 `bookSourceUrl`**，分组标签显示生态活跃：`异次元` 50、`💯【稳定】` 35、`👍优质` 16、`🎉精选` 15、`📖轻文` 12、`💰【付费不能看】` 10。
- 逐站可追溯性成立：全部 70 个 Legado 站点链接都能在 bundle 内找到匹配的 `bookSourceUrl`。**VERIFIED**
- **项目目前没有任何 Legado 适配器**（`grabber/registry.go` 无 legado 条目）。

结论：**"中文候选 Profile 0 条"在技术上正确，在业务上是误导** —— 真正的中文资源池（Legado 196 站）从未进入候选生成流程，因为 `build_profiles.py` 只认 4 个 Madara 系家族。

### 5.3 Venera（43 站，31 中文）

- 275 个 `venera-js` 文件（仅 189 个不同路径、221 个 sha → 86 个重复路径）。
- 规则是 `class XXX extends ComicSource { get baseUrl() {...} }` 形式的 JS，**需要 JS 运行时**才能执行。
- 75 个站点链接全部能在对应 JS 中找到域名 —— 可追溯性成立。
- 与 Mihon 相比，Venera 规则更短（多为 100–300 行），但有 JS 求值依赖。

### 5.4 Aidoku（13 条记录）

- 309 个 `aidoku-rust` + 289 个 `aidoku-manifest`。Rust 源是 `#![no_std]` WASM ABI，**无法在 Go 内安全执行**。
- manifest（`res/source.json`）可读，只能提取 name/url/languages 元数据。
- 13 条 Aidoku 中文记录里，部分站点另有 Mihon 规则（`KOTLIN_PLUS_SCRIPT`），价值主要在交叉验证。

---

## 6. 数据可靠性（这决定了 313 能否作为决策依据）

| 检查 | 结果 | 标签 |
|---|---|---|
| 语言标签有规则侧佐证 | **144** 条有 `src/zh/` 模块，9 条有 `aidoku sources/zh.*`；**160 条（51%）无任何规则侧确认** | VERIFIED |
| `final_url` 主机 ≠ 记录 `domain` | **213/313（68%）** | VERIFIED |
| `final_url` 指向完全无关站点 | 例：`w00023` "MH360"（`100fanwo.com`，zh-Hans）现解析到 `https://s1.shinigami.mx/`，`title` 变成 "Shinigami" | VERIFIED |
| `check_status` | ok 184、error 80、captcha 28、http_403 10、parked 3、login 3、http_404 3、http_410 1、http_503 1 → **129 条不可用** | VERIFIED |
| `nsfw` | 24 条 | VERIFIED |
| `license_status` | **313 条全部为 `unknown`**（事实上全库 3627 条都是 unknown） | VERIFIED |
| 可对站点做真实结构验证 | **BLOCKED** — 本轮禁止对未授权站点批量访问 | BLOCKED |

**213/313 的域名漂移是硬伤**：它意味着用 `websites.domain` 建出来的任何 Profile，其 `base_url` 有约 2/3 概率已经不是该站当前地址。这一点同样适用于 682 个 Profile（见 `profile-quality.md`：465/682 的 `final_url` 主机与 Profile 域完全不同）。

---

## 7. 复用等级（与 CSV 一致）

CSV 的 `reuse_grade` 采用任务书的 A–H 分级，判定顺序为：
`原生域名命中 → A`；`属于 4 个已实现家族 → B`；`只有索引 → F`；`站点当前不可达 → G`；`有脚本规则 → D`；`有 Kotlin 规则 → D`；`其余 → G`；NSFW 且原为 A/B → `H`。

| 等级 | 条数 | 含义 |
|---|---|---|
| A | **13** | 已被原生适配器覆盖（实际只是 baozimh ×10 镜像 + zaimanhua ×3 镜像 + mycomic ×1） |
| B | **0** | 4 个家族在中文侧没有任何可用站点 |
| D | **105** | 有真实规则，可用有限 Go 代码重写 |
| F | **113** | 只有索引/元数据 |
| G | **82** | 站点当前不可达或来源不完整 |
| H | **0** | 无（24 个 NSFW 站点因已落在 G/F 而未被提升为 H） |

主分类 × 等级交叉表：

| | A | D | F | G |
|---|---|---|---|---|
| INDEX_ONLY (115) | 2 | 0 | 113 | 0 |
| KOTLIN_ONLY (107) | 7 | 53 | 0 | 47 |
| KOTLIN_PLUS_SCRIPT (39) | 3 | 23 | 0 | 13 |
| SCRIPT_ONLY (52) | 1 | 29 | 0 | 22 |

**注意 B=0 的因果链**：313 条中唯一落在 Madara 系的是 `w00280 zh.bakamh bakamh.com`（`KotatsuApp/kotatsu-parsers/.../site/madara/zh/Bakamh.kt`），但它 `nsfw=1`、`check_status=captcha`、已迁移到 `batcave.biz`，被 `build_profiles.py` 的 NSFW 过滤排除。**这就是"0 个中文 Profile"的完整原因，不是"没有中文资源"，而是"中文资源不在 4 个家族里 + 唯一的例外是 NSFW"**。

---

## 8. 结论

1. **313 这个分母本身没错，但它度量的是"上游把它标成中文的站点记录"，不是"项目能支持的中文站点"。** 用它评估中文支持度会系统性低估：Legado 的 196 站里 151 站因 `language=unknown` 被漏掉。
2. **P11 的分类是重叠集合求和，416 > 313 是方法论错误。** 正确的互斥划分是 115 / 107 / 39 / 52。
3. **逐站 Kotlin 有真实复用价值，但不是"提炼成框架"**：可共享的是传输层与四段式骨架（项目已有），可声明式化的是 8–10 个选择器/参数（项目已有 `selectors` 字段但 682 个 Profile 全为空），真正必须逐站写的约占 105 条 × 60–150 行 Go。
4. **最值得继续研究的是 105 条 D 级**，其中 Kotlin-only 53 条 + Kotlin+script 23 条 + script-only 29 条。按 39% 需运行时的比例估算，**约 64 条可在纯 Go 内完成，约 41 条需要 JS/算法支持**。
5. **数据可靠性必须先修**：213/313 域名漂移、160/313 语言无佐证、313/313 许可证 unknown。任何基于当前 `websites` 表的 Profile 生成都会继承这些错误。
6. **BLOCKED 项**：无法对 313 条中的任何一条做真实站点结构验证（未授权 + 禁止批量访问）。因此本轮所有"可用性"结论都止于静态与数据层。

---

## 9. 复现方式

所有统计均可用下列脚本在只读模式下重放（脚本位于临时目录，未写入工程）：

| 脚本 | 作用 |
|---|---|
| `b1_probe.py` | 各生态 `source_rules.path` 前缀分布 |
| `b2_resolve.py` | `repo` → 本地目录映射与磁盘存在性 |
| `b5_facts.py` → `facts313.json` | 313 条全字段快照 |
| `b6_super.py` → `supers.json` | 每站 Mihon 基类判定 |
| `b7_mods.py` → `zhmods.json` | 82 个模块的特征挖掘 |
| `b9_trace.py` → `trace.json` | 站点↔规则内容级追溯 |
| `b11_rev.py` | 反推 P11 五类数字的谓词 |
| `b12_part.py` | 构造互斥四分类 |
| `b13_csv.py` | 生成 `chinese-resources.csv` |
| `b16_legado_health.py` | Legado corpus 健康度 |
| `e1_kotlin.py` | Kotlin 模块聚合（本文第 4 节） |
