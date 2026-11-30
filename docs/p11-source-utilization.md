# P11C 全生态规则利用率

对象：`MangaResources` 的 65 个仓库、4,802 个规则文件、3,627 条站点记录。
本文件回答三个问题：哪些规则**真的转化成了能力**、哪些只能作为目录保留、
每个家族还缺什么。

## 1. 总体利用情况

| 口径 | 数量 | 说明 |
|---|---:|---|
| 规则文件总数 | 4,802 | `source_rules` |
| 有规则文件的仓库 | 34 / 65 | 其余 31 个是索引、阅读器、下载器、服务端 |
| 生成候选时读取的"站点↔规则"对 | 1,124 | 本轮生成器统计 |
| 实际产出候选 Profile 的去重规则文件 | 677 | 682 个 Profile |
| 已落地为原生适配器的家族 | 5 个技术栈 | Zaimanhua API、Bato/HTML、Madara/Reader/Themesia 等 |
| 仍为"目录保留"的规则 | 约 4,125 | 索引清单、加密容器、脚本运行时、逐站 Kotlin/Rust |

"677 个规则文件被有效利用"的准确含义是：**它们被解析出域名与语言，生成了
禁用状态的候选 Profile**，不代表这些站点可下载。候选的验证状态全部是
`unverified`，启用数是 0。

## 2. 各家族利用率

| 家族/簇 | 规则文件 | 关联站点 | 313 条中文记录命中 | 与现有支持重合 | 公共结构 | 适配复杂度 | 许可证 | 安全风险 | 建议 |
|---|---:|---:|---:|---|---|---|---|---|---|
| Mihon KeiSource | 1,159 | 964 | 120 | 0 | `Request`/`Page`/`Manga` 模型；少量工具函数 | 高（逐站 Kotlin） | Apache-2.0 | 低（只读源码） | 保留为需求文档；抽 3~5 站做原生 |
| Mihon custom | 384 | 314 | ~26 | 0 | 无统一基类 | 高 | Apache-2.0 | 低 | 目录保留 |
| Mihon Madara | 189 | 177 | 1（nsfw） | 已有 Madara 家族 | WordPress 选择器 | 低 | Apache-2.0 | 低 | 已由 `profile-madara` 覆盖候选 |
| Mihon MangaThemesia | 108 | 102 | 0 | 已有家族 | `#chapterlist`/`#readerarea` | 低 | Apache-2.0 | 低 | 已覆盖候选 |
| Mihon MadaraNoAjax | 52 | 47 | 0 | 部分 | 与 Madara 同构 | 低 | Apache-2.0 | 低 | 可合并进 Madara 家族 |
| Mihon ZeistManga | 35 | 35 | 0 | 无 | Blogger JSON API | 中 | Apache-2.0 | 低 | 值得做第 5 个家族，但需可公开验证站点 |
| Kotatsu MadaraParser | 548 | 533 | 1 | 已有家族 | 同上 | 低 | GPL-3.0 | 低 | 候选主体（360 条） |
| Kotatsu MangaReaderParser | 262 | 253 | 0 | 已有家族 | `chapter-list`/`pagination` | 低 | GPL-3.0 | 低 | 候选（190 条） |
| Kotatsu custom | 143 | 92 | 7 | 0 | 逐站 | 高 | GPL-3.0 | 低 | 目录保留 |
| Kotatsu 其余解析器 | ~250 | ~230 | 0 | Keyoapp 已自研 | Zeist/OneManga/WpComics/Keyoapp/FoolSlide 等 | 中 | GPL-3.0 | 低 | Keyoapp 见 P11E；FoolSlide 见 P11D |
| Aidoku SDK/manifest | 598 | 176 | 17 | 0 | Rust + `source.json` | 高（需 Go 重写） | Apache-2.0（部分未知） | 中（WASM 运行时） | 只用元数据，不执行 |
| Paperback | 394 | 222 | 0 | 0 | TS 抽象基类 | 高（TS 运行时） | MIT | 中（运行时） | 目录保留 |
| Venera | 275 | 43 | 31 | 0 | 每站一个 JS 对象 | 高（任意 JS） | 未知 171 / MIT 104 | 高（禁执行） | 只登记，不执行 |
| Legado xbs（加密） | 155 | 0 | 0 | 0 | 加密容器 | — | 未知 | 高 | 不解密、不执行 |
| Legado json/txt | 6 | ~247 | 49 | 0 | 字段字典 + JS 表达式 | 中 | 未知 | 中 | 人工翻译，不解释执行 |
| Cimoc | 53 | 0 | 未知 | 0 | JS | 高 | 未知/GPL-3.0 | 高 | 目录保留 |
| 其他索引/爬虫报告 | 56 | 1,862 | 118 | 13 | 索引清单 | — | MIT/未知 | 低 | 只用于发现站点，不生成 Profile |

## 3. 65 个仓库分别贡献了什么

有规则文件的 34 个仓库（按规则数）：

| 仓库 | 规则文件 | 贡献类型 |
|---|---:|---|
| keiyoushi/extensions-source | 1,717 | 主体：Madara/Themesia/KeiSource/FoolSlide/Keyoapp 规则；本轮 189 条候选 |
| KotatsuApp/kotatsu-parsers | 1,261 | 主体：Madara/MangaReader/Zeist/FoolSlide/Keyoapp；本轮 493 条候选 |
| Aidoku-Community/sources | 397 | Rust 源，仅元数据可用 |
| Nicartjay/PaperbackExt | 356 | TS 源，目录保留 |
| yuzono/tachiyomi-extensions | 271 | Mihon 镜像，与 extensions-source 大量重复 |
| haitang-blossoms/xiangsesource | 155 | 中文 Legado 规则（加密/未知许可） |
| weihanlong267-spec/Venera-Next-sources | 104 | JS 源，禁执行 |
| Aidoku-Community/legacy-sources | 67 | Rust 旧源 |
| handahao666-boop/venera_comic_source | 64 | JS 源 |
| suiyuran/aidoku-zh-sources | 64 | 中文 Rust 源 |
| diandianmi77/cimoc-sources | 51 | Cimoc JS |
| 0BlueYan0/aidoku-new-zh-sources | 44 | 中文 Rust 源 |
| kuiti/manga-source-index | 43 | **索引清单**，不是适配器 |
| 其余 22 个仓库 | 各 1–38 | 垂直语种/镜像/索引；其中 7 个仅提供索引 |

无规则文件的 31 个仓库：`mihonapp/mihon`、`Suwayomi/Suwayomi-Server`、`gotson/komga`、
`stumpapp/stump`、`komikku-app/komikku`、`null2264/yokai`、`kodjodevf/mangayomi`、
`venera-app/venera`、`CyrilPeng/Venera-Next`、`Kyosee/VeneraX`、`Venera-Works/Venera-Plus`、
`MapoMagpie/comic-looms`、`breeze-project-org/Breeze`、`XIU2/Yuedu`、`ZGQ-inc/source`、
`Archettu6755/manga-source`、`Xonshiz/comic-dl`、`iworldtong/manga-dl`、
`jasoneri/ComicGUISpider`、`journey3510/10Comic`、`kanasimi/work_crawler`、
`lanyeeee/copymanga-downloader`、`lanyeeee/jmcomic-downloader`、`manga-download/hakuneko`、
`meellm/MeManga`、`venera-app/venera-prime`、`achui1980/comic-reader`、
`davidcralph/mangapages`、`farwang/awesome-manga`、`otakulogy/manga-platform`、
`elboletaire/manga-downloader`（本项目自身，作为上游对照）。

它们的价值是"发现站点/确认语言/提供搜索接口参考"，不是规则来源。

## 4. 只能作为目录保留的资源

- **索引清单**：`kuiti/manga-source-index`、`mihon-index-json`、`index-json` 类共约 3,100 条
  `website_sources`。它们解释了 118 条中文记录为什么"有记录、无实现"。
- **加密容器**：Legado `.xbs` 155 个文件，零可读规则；按任务要求不解密。
- **脚本运行时**：Venera JS 275、Cimoc JS 53、Paperback TS 394。项目禁止任意脚本执行，
  这些规则只能人工翻译。
- **逐站 Kotlin/Rust**：KeiSource 1,159、Aidoku 598。语言不同不等于无价值，
  但其价值是"行为规范"，不是"可直接加载的配置"。

## 5. 本轮的实际增量

- 修复生成器后新增 114 条候选（189 条来自 Mihon，扣除与 Kotatsu 去重后的净增）。
- 从 KeiSource 的 66 条 `/read/` 启发式"FoolSlide 站点"里，核实出**真正 9 个**
  Kotatsu `FoolSlideParser` 站点 + 1 个 Mihon FoolSlide 模块，写入候选（P11D）。
- 从 Keyoapp 的 16 条 Kotatsu + 12 条 Mihon 规则中，新增 1 个原生适配器
  （14 个域名，见 `docs/p11-adapter-coverage.md`）。该家族的 14 个域名当前
  全部无法通过真实结构验证（停站/跳转到无关站点/改版），因此只算
  "fixture 验证"，不算真实覆盖。
- 没有把任何索引清单、加密规则或 JS 规则当作适配器启用。

## 6. 结论

4,802 条规则里，**677 条（14.1%）真正参与了候选生成**，其余是索引、加密、
脚本或逐站实现的"研究材料"。这个比例偏低不是流程问题，而是上游生态的形态：
可声明式表达的站点集中在 Madara/MangaReader/MangaThemesia/FoolSlide 四个家族，
中文长尾与 KeiSource 生态必须逐站实现。P11 没有用候选数量掩盖这一点。
