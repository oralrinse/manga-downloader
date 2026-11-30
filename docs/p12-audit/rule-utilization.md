# P12C · 4,802 条规则的利用率审计

审计日期：2026-11-29
数据源（只读）：`MangaResources\database\manga.db`（`source_rules` 4802 行 / `website_sources` 29985 行 / `websites` 3627 行）、`MangaResources\repositories\sources\`（25378 个文件）、`MangaResources\catalog\profiles-meta.json`、`MangaResources\scripts\build_profiles.py`、`manga-downloader\profile\data\profiles-v1.json.gz`
逐条清单：`docs/p12-audit/rule-utilization.csv`（4802 行 × 17 列）

标签：**VERIFIED** 有实测证据 · **PARTIAL** 部分证据 · **BLOCKED** 外部条件不可验证 · **UNVERIFIED** 无可靠证据 · **FAILED** 实测失败

---

## 1. 先解决"4802 / 677 / 682 各是什么"

这是本轮最容易被误读的一组数字。实测结论：

| 数字 | 真实含义 | 单位 | 标签 |
|---|---|---|---|
| **4802** | `source_rules` 表的**行数**，一行 = 一个规则文件（按 `repo`+`path` 唯一） | 规则文件 | VERIFIED |
| **29985** | `website_sources` 表的行数，一行 = 一个"站点 ↔ 来源路径"关联 | 关联 | VERIFIED |
| **9099** | 其中带 `rule_id`（能落到 `source_rules` 某一行）的关联 | 关联 | VERIFIED |
| **20886** | 其中 `rule_id IS NULL`（只知道仓库路径，未匹配到规则行） | 关联 | VERIFIED |
| **1134** | 4802 行中，能被识别为 4 个已实现家族（madara/mangareader/mangathemesia/foolslide）的规则文件 | 规则文件 | VERIFIED |
| **1124** | 这 1134 个文件展开到站点后的 (规则,站点) 对 | 关联 | VERIFIED |
| **947** | 上述 (规则,站点) 对里的**不同规范域名**数（`build_profiles.py` 把它写成 `sites_seen`，命名有误；不同站点数为 **963**） | 域名 | VERIFIED |
| **782** | 去掉 NSFW（330）、原生已覆盖（12）、无域名（0）后剩下的 (规则,站点) 对 | 关联 | VERIFIED |
| **682** | 782 个对按域名去重后的**不同域名数** = 生成的 Profile 数（每个合格域名恰好 1 个 Profile） | Profile | VERIFIED |
| **677** | 682 个 Profile 的 `provenance.files` 并集大小（5 个 Profile 与他人共用文件） | 规则文件 | VERIFIED |
| **457** | 1134 − 677，即所属家族受支持、但**没有**进入任何 Profile 的规则文件 | 规则文件 | VERIFIED |

**因此"677 / 4802 = 14.1%"这个比例在算术上成立，在语义上不成立**：分子是"4 个家族里胜出的规则文件"，分母是"全部生态全部形式的规则行（含索引 JSON、Rust、TypeScript、JS）"。两个数不同量纲。

P11 自己的文档也承认 677 是文件数（`docs/p11-source-utilization.md:14`、`docs/p11-final-report.md:93`），但把它的商当作"资源利用率"（`docs/p11-source-utilization.md:101`、`docs/fusion-progress.md:168`），这是口径错误。**FAILED（仅统计表述）**。

### 1.1 正确的替代口径

| 口径 | 值 | 含义 |
|---|---|---|
| 4802 行中被识别出受支持家族 | **1134 / 4802 = 23.6%** | "有多少规则属于我们已实现的 4 个家族" |
| 受支持家族中真正产出 Profile 的文件 | **677 / 1134 = 59.7%** | "属于 4 家族的规则，有多少被用上" |
| 受支持家族中被主动丢弃的文件 | **457 / 1134 = 40.3%** | 见 §3 的逐因分解 |
| 4802 行中完全没有站点关联 | **1312 / 4802 = 27.3%** | 规则存在但 KB 里没有对应站点 |
| 4802 行中磁盘上找不到 | **45 / 4802 = 0.9%** | 仓库未同步 |

---

## 2. 4802 行的构成（按生态 / 格式）

| 生态 | 行数 | 主要格式 | 磁盘存在 | 归属真实站点 | 说明 |
|---|---|---|---|---|---|
| Mihon | 1998 | `gradle-kts` 1988、`mihon-index-json` 9、`gradle` 1 | 1998 | 1720 不同 path | 1988 个 `build.gradle.kts` 是**构建脚本**，不是规则本体；真正的中文源清单在 9 个 `index.json` 里（`r00007` 一个文件声明 2815 个源） |
| Kotatsu | 1267 | `kotatsu-kt` 1261、`kotatsu-json` 6 | 1267 | 1364 站 | 每站点一个 Kotlin 类；含 `/site/<theme>/<lang>/` 路径提示 |
| Aidoku | 598 | `aidoku-rust` 309、`aidoku-manifest` 289 | 598 | 173 站 | Rust 是 WASM ABI，不可在 Go 执行；manifest 只含元数据 |
| Paperback | 394 | `paperback-ts` 394 | 394 | — | TypeScript，需 JS 运行时 |
| Venera | 275 | `venera-js` 275 | 275 | 189 不同 path / 86 重复 | JS 类，需 JS 运行时 |
| Legado | 161 | `legado-xbs` 155、json 4、txt 2 | 161 | 196 站 | **中文资源最大真实池**，项目无任何适配器 |
| Others | 56 | `index-json` 43、`crawl-report-json` 11、`mangayomi-index-json` 2 | 13 | — | 43 个索引 JSON 磁盘缺失 |
| Cimoc | 53 | `cimoc-js` 51、`cimoc-java` 2 | 51 | 0 | **无任何站点关联**；2 个 java 缺失 |
| **合计** | **4802** | | **4757** | | |

**重复与失效**：
- Venera 275 行只有 189 个不同 `path`，**86 行是同路径重复登记**（sha256 也重复）。
- Mihon 1998 行只有 1720 个不同 `path`。
- **45 行磁盘缺失**：43 个 `Others` 索引 JSON + 2 个 `Haleydu/Cimoc` java。
- **1312 行没有任何 `website_sources` 关联**（27.3%），即规则在库、站点不在库。

---

## 3. 1134 → 682 的精确对账（每一分钱都对上）

### 3.1 关联级恒等式

```
1124  原始 (规则,站点) 对
 -330  站点 nsfw=1
 - 12  站点域名已被原生适配器覆盖
 -  0  站点无域名
= 782  合格对
 -100  同域名被更高优先级家族/规则占据（域名级去重）
= 682  → 682 个 Profile（每个合格域名恰好 1 个）
```

`682 = 合格域名数`，实测确认：`distinct eligible domains = 682`、`profiles = 682`，两者完全相等，没有"一个域名产出多个 Profile"的情况。

### 3.2 文件级恒等式（解释 677 与 457）

```
1134  受支持家族的规则文件
 -677  最终成为某个 Profile 的 provenance（并集恰为 677 个文件）
 -326  该规则关联的所有站点都是 NSFW
 - 12  该规则关联的所有站点都已被原生适配器覆盖
 - 99  该规则关联的域名被更高优先级家族抢走
 - 20  该规则没有任何站点关联（site_links = 0）
=  0
```

677 + 326 + 12 + 99 + 20 = **1134** ✓（与 `profiles-v1.json.gz` 的 677 个不同 provenance 文件完全吻合）

**677 不是"从 4802 里挑出 677"，而是"1134 个家族规则里胜出 677 个"。** 这才是 P11 那句"677 条真正参与候选生成"的准确表述。

### 3.3 `profiles-meta.json` 的三个统计缺陷

| 字段 | 值 | 实测 | 判定 |
|---|---|---|---|
| `raw_rule_family_pairs` | 1124 | **1124** | 一致 |
| `rules_with_family` 之和 | 1134（foolslide 22 / madara 738 / mangathemesia 108 / mangareader 266） | **1134** | 一致（注意它与 1124 是两个不同量，不是矛盾） |
| `sites_seen` | 947 | 947 = **不同域名数**；不同**站点**数是 963 | **命名错误**（P3） |
| `excluded_nsfw` | 330 | 330 | 一致 |
| `excluded_native` | 12 | 12 | 一致 |
| `excluded_duplicate_domain` | **0** | 真实被域名去重丢弃的对是 **100** | **计数器恒为 0（代码缺陷，P3）** |

缺陷根因（`MangaResources\scripts\build_profiles.py:242`）：

```python
stats["excluded_duplicate_domain"] = len(eligible_domains - set(best))
```

`best` 以域名为键，且对**每个**合格域名都会写入一次，所以 `eligible_domains - set(best)` **恒为空集**，该计数器**结构上不可能非零**。真实的 100 次域名折叠从未被报告，导致"1124 − 330 − 12 = 782 ≠ 682"的缺口在元数据里无法自我解释。

---

## 4. 全部规则家族的逐族审计（重点家族）

### 4.1 Mihon `KeiSource`（117 条中文站点 / 63 个模块）

- **性质**：`KeiSource` 是 `HttpSource` 的传输层子类（base-URL 探测、Cloudflare、限速、浏览器头、gzip/br/zstd），**不含页面契约**。子类必须自己实现 search/popular/latest/details/chapters/pages 五段解析。
- 因此 Mihon 侧**只有 17 个"共享主题"模块**（MCCMS 2、MCCMSWeb 5、Dm5 2、MMLook 2、SinMH 2、Madara 1、GoDa 1、Manga18 1、MangabzTheme 1）具备"改一处惠及多站"的性质；其余 63 个是逐站手写。
- **不能**把 KeiSource 当成"一个框架、移植一次就覆盖 117 站"。`docs/adapter-analysis.md:99` 对这一点表述正确。
- 可用性：以"页面结构参考 + 选择器语料"为主，代码层面只值 17 个共享主题。

### 4.2 Mihon `Madara` / `MangaThemesia` / `MangaReader`（738 / 108 / 266 个规则文件）

这三族是项目已实现的家族，也是 682 个 Profile 的全部来源。实测它们的规则文件形态：

- Madara：738 个 `build.gradle.kts` 中，模块源码含 `: Madara` 的识别为 Madara。**其中 481 个 (规则,站点) 对通过 NSFW/原生过滤，贡献 431 个 Profile。**
- MangaReader：266 个文件 → 208 个合格对 → **170 个 Profile**。
- MangaThemesia：108 个文件 → 76 个合格对 → **71 个 Profile**。

**结论**：这三族的"规则文件"其实是 Mihon 扩展的构建脚本 + 一个 Kotlin 类，**项目并没有读 Kotlin 类里的选择器**，只用它判定家族名。所以 Profile 里的"规则来源"是**家族归属的证据**，不是"选择器已被提取"的证据。这一点在 `profile-quality.md` 里会再次强调：**682 个 Profile 的 `selectors` 字段 100% 为空**。

### 4.3 Kotatsu `Madara` / `MangaReader`（路径含 `/site/madara/`、`/site/mangareader/`）

- 1261 个 `kotatsu-kt` 文件，其中 **822 个**命中 4 个受支持主题（`/site/madara|mangareader|foolslide/`），228 个命中其他主题，204 个是完全逐站手写，3 个无法归类。
- Kotatsu 的路径本身携带语言段（`/site/madara/en/Foo.kt`），这是 Profile 语言字段的**唯一可靠来源**（实测 682 个 Profile 的语言与路径语言**零冲突**）。

### 4.4 FoolSlide（22 个规则文件 → 10 个 Profile）

- P10 曾列 66 个候选站点，P11 改为"9+1"。实测：FoolSlide 家族规则文件 **22 个**，合格对 17 个，最终 **10 个 Profile**（域名去重后）。
- 逐条见 `generic-adapters.md`（P12F 专项）。本报告只确认数量：**10，不是 66，也不是 9+1 的 10 之外的任何数**。

### 4.5 Venera（275 行 / 189 路径）

- 全部是 JS 类文件，需要 JS 运行时；Go 侧只能"读结构、重写请求"。
- 与 43 个站点关联，其中 31 个中文 —— 是中文侧第二大真实池，但项目无适配器。

### 4.6 Paperback（394）/ Aidoku（598）

- Paperback：394 个 TS 文件，**0 个站点关联**（`website_sources` 中无 Paperback 路径的 site 链接被解析为真实规则），只能作设计参考。
- Aidoku：309 Rust（`#![no_std]` WASM）+ 289 manifest。manifest 可读、可提取站点元数据；Rust 不可执行。
- 两者在 A–H 分级里几乎全部落 E（只能提取设计/页面结构事实）：Aidoku E 572 + A 26，Paperback E 377 + A 17。

### 4.7 Legado（161 行 / 365 个 bookSource）

- 161 个 `legado-xbs` 等文件里共 **365 个 bookSource、244 个不同 `bookSourceUrl`**，关联 **196 个站点**（其中 151 个 `language='unknown'`）。
- Legado 规则是 JSON 声明式（`searchUrl`/`ruleSearch`/`ruleBookInfo`/`ruleToc`/`ruleContent`，内含 JSONPath 与 XPath 子集），**是唯一"基本可以纯 Go 解释执行"的生态**。
- 目前 **0 个 Legado 适配器**，全部 161 个文件落 D 级（需写解释器）。

### 4.8 Cimoc（53 行）

- 51 个 JS + 2 个 Java（缺失）。**`website_sources` 中没有任何一行指向 Cimoc 规则**（0 站点关联）。
- 因此 53 条规则的实际利用率是 **0**，且不在任何 Profile 的考虑范围内。

---

## 5. 逐条等级分布（A–H）

`rule-utilization.csv` 对 4802 行逐条给等级。**技术等级 `tech_grade`**（不含政策过滤）：

| 等级 | 条数 | 判定条件 |
|---|---|---|
| A 已被原生适配器利用 | **104** | 该规则关联的站点域名被 83 个原生域名之一覆盖 |
| B 已被通用适配器利用 | **1134** | 属于 madara/mangareader/mangathemesia/foolslide |
| C 可声明式配置利用 | **369** | 其他 multisrc 共享主题（zeistmanga 86、galleryadults 38、keyoapp 29、wpcomics 29、onemanga 25、mmrcms 23 …） |
| D 可有限 Go 代码重写 | **2125** | 逐站 Kotlin / Legado / Venera |
| E 只能提取设计事实 | **1000** | Aidoku Rust/manifest、Paperback TS、Cimoc |
| F 仅有索引/元数据 | **22** | 索引与爬取报告 |
| G 来源不完整/失效 | **48** | 磁盘缺失（45）+ 未分类（3） |
| H 许可证或政策暂不接入 | **0**（技术等级） | — |
| **合计** | **4802** | |

应用 NSFW 政策后（把 NSFW 站点的 A/B/C 降为 H）：A 97、B 806、C 315、D 2125、E 1000、F 22、G 48、**H 389**。

**交叉校验**：`tech_grade B = 1134`，与 `profiles-meta.json` 的 `rules_with_family` 之和 1134 **完全相等** —— 说明本轮独立实现的家族识别与 P11 生成器一致。**VERIFIED**

生态 × 技术等级：

| 生态 | A | B | C | D | E | F | G |
|---|---|---|---|---|---|---|---|
| Mihon | 45 | 312 | 141 | 1491 | 0 | 9 | 0 |
| Kotatsu | 10 | 822 | 228 | 204 | 0 | 0 | 3 |
| Aidoku | 26 | 0 | 0 | 0 | 572 | 0 | 0 |
| Paperback | 17 | 0 | 0 | 0 | 377 | 0 | 0 |
| Venera | 5 | 0 | 0 | 270 | 0 | 0 | 0 |
| Legado | 1 | 0 | 0 | 160 | 0 | 0 | 0 |
| Cimoc | 0 | 0 | 0 | 0 | 51 | 0 | 2 |
| Others | 0 | 0 | 0 | 0 | 0 | 13 | 43 |

**注意 Mihon 的 B=312 与 Kotatsu 的 B=822**：Mihon 侧 1988 个 gradle 文件里只有 312 个被判定为 4 家族之一，而 Kotatsu 侧 1261 个文件里有 822 个（65%）落在 `/site/<theme>/` 路径下。**Kotatsu 才是"声明式可复用"的主力，Mihon 不是。**

---

## 6. 哪些"没被利用"其实是可以利用的（价值排序）

| 待开发项 | 涉及规则文件 | 潜在站点 | 需要的 Go 工作量 | 优先级建议 |
|---|---|---|---|---|
| **Legado 解释器**（JSONPath/XPath 子集） | 161 | 196（151 个未被标为中文） | 大（1 个解释器 + 1 个适配器） | **P1**：唯一能一次性覆盖上百中文站的路 |
| **C 级共享主题**（zeistmanga/galleryadults/wpcomics/onemanga/mmrcms…） | 369 | 数百 | 中（每主题 1 个 spec ≈ 80–150 行） | **P1**：与现有 4 家族同构，边际成本最低 |
| **Venera JS 规则重写** | 275（189 路径） | 43 | 中大（需逐站重写 + JS 语义） | P2 |
| **逐站 Mihon Kotlin 重写** | 1491 | 数百 | 大（60–150 行/站，需逐站维护） | P2，只挑授权明确且高价值的 |
| **Aidoku/Paperback/Cimoc** | 1651 | — | 不可行（需 WASM/JS 运行时） | P3：仅作设计参考 |
| **1312 条无站点关联的规则** | 1312 | 0 | 先补 KB 站点数据才谈得上 | P3 |

---

## 7. 结论

1. **4802 是规则文件行数，677 是"4 家族里胜出的规则文件数"，682 是"合格域名数"。三个数值都被用对过，但被组合成了一个无意义的 14.1%。** P11 的结论"资源利用率极低"方向正确，但数字表达错误；真实情况是 **23.6% 的规则属于已实现家族，其中 59.7% 被用上**。
2. **1134 = 677 + 326(nsfw) + 12(native) + 99(域名竞争) + 20(无站点关联)，逐项闭合；1124 = 330 + 12 + 682 + 100，逐项闭合。** 两条恒等式是本报告的核心证据。
3. **`profiles-meta.json` 有一个恒定失效的计数器**（`excluded_duplicate_domain` 永为 0），并把域名数标成 `sites_seen`。数据本身没错，元数据自述错。
4. **最大的一块可利用资源不在 4802 的分布中心**：Legado（161 文件 / 196 站）与 C 级共享主题（369 文件）合计 530 个规则文件、数百个站点，是边际成本最低的扩展方向。
5. **Kotatsu 的声明式程度远高于 Mihon**（65% vs 16% 落在共享主题路径下），后续若只做一个生态的批量支持，应选 Kotatsu。

---

## 8. 复现方式

| 脚本 | 作用 |
|---|---|
| `c2_rules.py` | 生成 `rule-utilization.csv`（4802 行逐条分级） |
| `d1_repro.py` | 忠实重放 `build_profiles.py` 流水线，复现 682 与 family 分布（431/170/71/10） |
| `e2_arith.py` | 关联级恒等式 1124 = 330+12+682+100，并验证 `excluded_duplicate_domain` 恒为 0 |
| `e3_files.py` | 文件级恒等式 1134 = 677+326+12+99+20 |
