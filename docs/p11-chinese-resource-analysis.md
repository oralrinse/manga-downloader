# P11B 中文资源专项分析

本文件回答一个问题：目录里有 313 条中文站点记录，为什么候选 Profile 是 0。
结论基于 `MangaResources/database/manga.db`、`MangaResources/catalog/profiles-candidates.csv`
与 `tools/p11/zh_records.json`（逐条展开 359 条 `languages` 含 zh 的记录），
不修改任何上游数据，不虚构语言、关联或验证结果。

## 1. 口径修正：313 是被低估的数字

- `websites.language`（去重后的主语言）为 `zh-Hans` 307 条、`zh-Hant` 6 条，合计 **313**。
- 但 `websites.languages`（合并前各仓库声明的语言集合）含 zh 的记录有 **359 条**。
- 另外 **46 条**记录 `languages` 含 zh，主语言却被写成 `ab`/`af`/`de`/`ja`/`en` 等：
  `mangadot.net`=`ab`、`mangadex.org`=`af`、`xcomic.me`=`ab`、`mangamillion.shueisha`=`af`、
  `webtoons.com`=`de`、`dlsite.com`=`ja`、`pixiv.net`=`en`。

根因在上游 `MangaResources/scripts/deduplicate.py`：合并多仓库记录时
`language = langs[0]`，取的是"首次出现的仓库声明"，而不是按站点实际内容判定。
同一个站点被英文索引仓库和中文仓库同时收录时，主语言就可能被英文覆盖。
因此"313 条中文记录"只能作为下界使用，不能当作中文资源总量。

## 2. 313 条记录逐条分类

分类标准（`tools/p11/zh_analysis.py`）：

- **REAL+INDEX**：既有真实适配器源码，又出现在索引清单里。
- **REAL_ONLY**：只有真实适配器源码。
- **INDEX_ONLY**：只有索引清单（`index-json`、`mihon-index-json`、`*-index` 等），
  没有任何可解析的适配器实现。索引清单不是适配器，不能据此生成 Profile。
- **NATIVE_OVERLAP**：已有原生适配器覆盖，但目录里没有标记。

| 类别 | 数量 | 含义 |
|---|---:|---|
| REAL+INDEX | 121 | 有真实规则，可研究复用 |
| REAL_ONLY | 61 | 有真实规则，可研究复用 |
| INDEX_ONLY | 118 | 只有清单，无实现，不可生成 Profile |
| NATIVE_OVERLAP | 13 | 已支持，只是未标记 |
| **合计** | **313** | |

真实规则的格式分布（313 条中，按记录内真实来源计数）：

| 格式 | 记录数 | 可声明式复用 |
|---|---:|---|
| gradle-kts（Kotlin/Mihon） | 146 | 否（逐站 Kotlin） |
| legado-json | 41 | 部分（字段可读，运行时要 JS/HTTP 语义） |
| venera-js | 31 | 否（任意 JS，禁止执行） |
| aidoku-rust | 17 | 否（Rust/WASM） |
| legado-txt | 8 | 部分（纯文本规则，需解析器） |
| kotatsu-kt | 7 | 否（逐站 Kotlin） |

基类/家族分布（同一条记录可能命中多个家族）：

| 家族 | 记录数 | 说明 |
|---|---:|---|
| KeiSource | 120 | 每站一个 Kotlin 类，共享少量工具方法 |
| legado-json | 41 | 中文 Legado 规则 |
| venera-js | 31 | JS 规则 |
| aidoku-rust | 17 | Rust 源 |
| legado-txt | 8 | 文本规则 |
| GoDa | 7 | KeiSource 子类 |
| unknown | 7 | 未分类 |
| MCCMSWeb | 5 | 定制 CMS |
| Dm5 / SinMH / MangabzTheme | 3 / 3 / 3 | 中文定制 CMS |
| MCCMS / MMLook | 2 / 2 | 中文定制 CMS |
| Manga18 | 1 | 中文定制 CMS |

**没有任何一条中文记录落在 Madara / MangaReader / MangaThemesia / FoolSlide 这四个
已实现的通用家族上。** 唯一的中文 Madara 站点是 `bakamh.com`（`zh.bakamh`，w00280），
而它在目录中 `nsfw=1`，被候选生成器的 nsfw 过滤排除。

可达性现状（`check_results`）：ok 184、error 80、captcha 28、http_403 10、
parked 3、login 3、http_404 3、http_410 1、http_503 1。

## 3. 为什么候选 Profile 仍然是 0

按影响从大到小：

1. **技术栈不匹配（约 190 条）**。120 条 KeiSource、7 条 kotatsu-kt、7 条 GoDa、
   5 条 MCCMSWeb、3 条 Dm5、3 条 SinMH、3 条 MangabzTheme、2 条 MCCMS、2 条 MMLook、
   1 条 Manga18，全部是**逐站 Kotlin 类**，没有统一的选择器契约。把它们变成
   Profile 只能靠"读一个类、写一份选择器"，这既不是通用框架能力，也无法用
   fixture 证明结构普适性。
2. **只有索引清单（118 条）**。这些记录的 `website_sources` 只有
   `kuiti/manga-source-index`、`mihon-index-json`、`achui1980/comic-reader` 之类的
   清单文件。清单只告诉目录"这个站存在"，不提供解析实现。
3. **脚本/运行时家族（89 条）**。legado-json 41、venera-js 31、aidoku-rust 17。
   项目明确禁止引入任意脚本执行引擎；Aidoku 是 Rust/WASM，需要可信 Go 重写，
   不是配置问题。
4. **nsfw 过滤**。生成器全局排除 nsfw（本轮统计 excluded_nsfw=330），
   中文成人站（`bakamh.com`、`18comic.vip` 系）因此全部出局。
5. **数据关联错误**。抽查发现站点与规则文件存在错配：`177pica.com` 唯一真实来源是
   `keiyoushi/extensions-source:src/zh/yiqiqimanhua/build.gradle.kts`，
   而 `yiqiqimanhua` 对应的是另一个域名。这来自 `deduplicate.py` 的域名别名归并，
   需要在生成 Profile 前人工复核，不能直接采信。
6. **语言字段污染（46 条）**。见第 1 节。污染不会产生假候选，但会让中文资源被
   统计成别的语言，导致"中文候选=0"的结论看起来比实际更绝对。

## 4. 13 条已支持但未标记的中文记录

| 站点 | website_id | 现有支持 |
|---|---|---|
| baozimh.com / appcn / appgb / cn / static-tw / tw | w00190, w00191, w00290, w00443, w03018, w03244 | `grabber/baozimh.go` |
| twmanga.com / cn / tw | w00449, w03249, w03254 | `grabber/baozimh.go` |
| zaimanhua.com / manhua. / v4api. | w02095, w03313, w03592 | `grabber/zaimanhua.go`（含搜索） |
| mycomic.com | w02369 | `grabber/mycomic.go` |
| mangadex.org | w01829 | `grabber/mangadex.go`（多语言） |

另有 `qimanga.com`（目录里被记为 `en`）由 `grabber/qimanga.go` 支持。
也就是说，**中文头部站点基本已经在原生适配器里**；剩下的 300 条是长尾聚合站，
以 captcha/403/失效域名为主。这不是"中文资源没做"，而是"中文长尾不适配声明式框架"。

## 5. 可复用的部分

虽然不能生成候选，这批规则仍有明确的复用价值：

1. **Kotatsu 的 8 个中文解析器**是现成的行为规范（不是可直接运行的代码）：
   `BaozimhParser`、`ManhuaguiParser`、`KomiicParser`、`GufengmhParser`、
   `YkmhParser`、`Hanman18Parser`、`XiutakuParser`、`BakamhParser`。
   其中 baozimh/zaimanhua 已自研，其余可作为新增原生适配器的需求文档。
2. **KeiSource 的公共结构**：`fetchPopularManga`/`fetchLatestUpdates`/章节列表
   全部走同一套 `Request`/`Page`/`Manga` 模型，差异在 URL 与选择器。若要做
   "第 5 个通用家族"，KeiSource 是候选，但需要先有 3~5 个可公开验证的站点，
   否则就是用新框架包装不可验证的规则。
3. **Legado JSON 的字段字典**（`ruleUrl`、`ruleSearch`、`ruleBookInfo`、
   `ruleToc`、`ruleContent`）可作为"声明式规则"的参考，但其表达式含 JS，
   只能人工翻译成 Go，不能解释执行。
4. **Aidoku Rust 的 `source.json` 元数据**可用于补全语言/域名/作者信息，
   代码本身不复用。

本轮**没有**为了凑数而生成中文候选：0 条中文候选是数据决定的，不是遗漏。

## 6. 本轮对生成器的修复与它带来的变化

`MangaResources/scripts/build_profiles.py` 修复了两个 P10 缺陷：

1. `module_family()` 原来用 `mod_dir.glob("*.kt")`（非递归），而 Mihon 模块的源码在
   `src/<lang>/<name>/src/` 下，导致 Mihon 分支**静默产出 0 条**候选。
   改为 `rglob` 后，本轮新增 189 条 Mihon 候选。
2. `KOTATSU_RE` 原来不认 `/site/foolslide/`，且 `base_domain` 为公共后缀
   （如 `org.es`）时直接用后缀当域名。现在 FoolSlide 进入候选，且
   `canonical_domain()` 会回退到真实 host。

修复后候选从 568 增至 **682**，但中文候选仍是 **0**：新增的 114 条全部来自
英文/土耳其语/西班牙语等 Madara/MangaReader/MangaThemesia/FoolSlide 站点，
与第 3 节的结论一致。

## 7. 后续建议（按性价比排序）

1. 上游先修 `deduplicate.py` 的语言判定（多数投票或按站点内容判定），再重跑目录；
   否则任何"中文资源统计"都不可信。
2. 对 13 条 native overlap 在目录里补 `supported_by` 标记，避免重复研究。
3. 中文长尾不建议做通用家族；若要做，选 3~5 个**可公开验证结构**的站点做原生适配器，
   并在 `docs/p11-adapter-coverage.md` 中逐站记录证据等级。
4. `177pica.com` 这类"站点↔规则"错配需要别名图复核，本轮只登记，不修数据。
