# P12F · 四个通用适配器家族审计

审计日期：2026-11-29
对象：`H:\PersonalComputerSoftware\Code\repository\manga-downloader\grabber\generic.go`（750 行）、`grabber/registry.go` 末尾 4 个 `Ecosystem:"profile"` 条目、`grabber/plainhtml.go`、`grabber/plainhtmlbrowser.go`、`profile/` 包
方法：静态逐行 + 运行既有测试（含 opt-in 真实结构检查）+ 本地 httptest 复现。**未修改任何业务代码。**

标签：**VERIFIED** · **PARTIAL** · **BLOCKED** · **UNVERIFIED** · **FAILED**

---

## 1. 四个家族的声明式契约（`grabber/generic.go:48-92`，原文）

```go
var genericSpecs = map[string]genericSpec{
	profile.FamilyMadara: {
		titleSel:   "h1",
		chapterSel: "li.wp-manga-chapter",
		linkSel:    "a[href]",
		imageSel:   "div.reading-content img",
		pageSel:    "#single-pager option[data-redirect]",
		pageAttr:   "data-redirect",
		searchItem: ".c-tabs-item__content",
		searchLink: "h3 a, a[href]",
	},
	profile.FamilyMangaReader: {
		titleSel:   "h1",
		chapterSel: ".chapter-list li, .listing-chapters_wrap li",
		linkSel:    "a[href]",
		imageSel:   ".reading-content img",
		pageSel:    ".pagination a[href]",
		pageAttr:   "href",
		searchItem: ".manga-item, .listupd .bs",
		searchLink: "a[href]",
	},
	profile.FamilyMangaThemesia: {
		titleSel:   "h1.entry-title, h1",
		chapterSel: "#chapterlist li",
		linkSel:    "a[href]",
		imageSel:   "#readerarea img",
		pageSel:    "",
		pageAttr:   "",
		searchItem: ".listupd .bs .bsx",
		searchLink: "a[href]",
	},
	profile.FamilyFoolSlide: {
		titleSel:        "h1.title, h1",
		chapterSel:      "div.list div.element, div.group div.element",
		linkSel:         ".title a, a[title]",
		imageSel:        "",
		pageSel:         "",
		pageAttr:        "",
		searchItem:      "div.list div.group, div.group",
		searchLink:      ".title a, a[title]",
		pageJSON:        "var pages =",
		searchPostField: "search",
		searchPath:      "search/",
	},
}
```

结构体字段全集（`generic.go:28-45`）：`titleSel, chapterSel, linkSel, imageSel, pageSel, pageAttr, searchItem, searchLink, pageJSON, searchPostField, searchPath`。
**注意这份字段清单本身就是一个结论：家族契约里没有"章节列表翻页/AJAX"字段，也没有"搜索翻页"字段。**

---

## 2. 框架识别链是否可靠

`grabber/generic.go:147-200` `ProfileAdapter.Test()`：

1. `a.loadErr != nil` → 直接返回错误（profile bundle 解析失败会让四个家族全部失效，这是正确的 fail-closed）。
2. 解析 `a.URL`，取 `u.Hostname()`；空则 false。
3. 若绑定了 profile set（`a.set != nil`）：`a.set.Match(a.family, host)`；不命中 → false。
   - `Set.Match`（`profile/profile.go:361-368`）只遍历 `s.Enabled()`，而 `Enabled()`（`:339-348`）要求 `Enabled && auth != unknown && verify != unverified`。
   - **因此出厂状态（0 启用）下四个家族永远不命中**——这是双重保险，也是"0 个 Family 站点可用"的机制原因。
4. 拒绝 `p.Metadata.NSFW`（`:166-168` 附近）。
5. `checkAllowedURL(u, p.Limits.AllowPrivateHosts)`。
6. `a.spec = applyOverrides(genericSpecs[p.Family], p.Selectors)`。
7. **抓页面并要求至少解析出 1 章**（错误文案 `"profile %s: no chapters found on %s"`）。

**判定：识别链本身是可靠的（fail-closed、双层门、抓页面二次确认、拒绝 NSFW、私网校验齐全）。VERIFIED**

### 2.1 误匹配风险

| 风险 | 评估 |
|---|---|
| Madara vs MangaThemesia 都含裸 `h1` | `titleSel` 不作为识别依据（只用于 `FetchTitle`），所以**不会**导致家族误判；误判只可能来自 `chapterSel` 命中 |
| Madara `li.wp-manga-chapter` | Madara 的标准类名，误匹配概率低 |
| MangaReader `.chapter-list li, .listing-chapters_wrap li` | `.chapter-list li` 是**通用类名**，很多非 MangaReader 站点（含 Madara 的某些皮肤、自定义主题）也用它 → **存在跨家族误命中的可能** |
| MangaThemesia `#chapterlist li` | 类名专有，风险低 |
| FoolSlide `div.list div.element` | 高度通用（任意列表容器），**误匹配风险最高的一个** |
| 顺序影响 | 注册表顺序 madara → mangareader → mangathemesia → foolslide。若同一 host 同时命中多家族（理论上每个 profile 只有一个 family，不会发生），顺序才有意义 |
| 真实误匹配 | 每个 profile 只绑定一个 family，**不存在"同一站点被两个家族抢"的路径** |

**结论：识别逻辑可靠，但选择器本身对 MangaReader / FoolSlide 偏宽——这两族的 `chapterSel` 可能在没有真实页面的情况下"碰巧命中"，从而让 `Test()` 假阳性。** 由于 profile 未启用，当前不构成实际风险；一旦批量启用，这会变成"识别成功但解析出错"的隐蔽故障源。**PARTIAL**

---

## 3. 逐族分析

### 3.1 Madara（431 个 Profile）

| 环节 | 选择器 | 评价 |
|---|---|---|
| 标题 | `h1` | 过宽（任何 `h1` 都算），但只影响标题文本 |
| 章节 | `li.wp-manga-chapter` | 正确：这是 Madara 标准章节类名 |
| 链接 | `a[href]` | 过宽但可用（每章一个 `a`） |
| 图片 | `div.reading-content img` | 正确：Madara 阅读区标准容器；`imageAttrs` 已覆盖 `data-src/data-lazy-src/data-original/data-cfsrc/data-url/src` + `srcset` 回退（`generic.go:523-540`），**懒加载处理完整** |
| 图片分页 | `#single-pager option[data-redirect]` + `data-redirect` | 正确：Madara 的单页阅读器分页 |
| 搜索 | `.c-tabs-item__content` / `h3 a, a[href]` | 与 Madara 主题搜索结果结构一致 |

**最大缺口：章节列表不分页。** Madara 站点的作品页默认只输出**最近 N 章**（常见 10–20），完整目录必须 POST `wp-admin/admin-ajax.php`（`action=manga_get_chapters`，带 `manga_id`）。`genericSpec` 连字段都没有，`parseChapters`（`:485-520`）只解析单页 DOM。
→ **对"下载整部作品"的场景，这是静默截断：拿到 20 章而不是 300 章，且没有任何错误。**（章节数是否被截断未逐站验证 = 站点侧 BLOCKED，但结构缺失是 VERIFIED）

### 3.2 MangaReader（170 个 Profile）

| 环节 | 选择器 | 评价 |
|---|---|---|
| 章节 | `.chapter-list li, .listing-chapters_wrap li` | 同时覆盖新旧两种 MangaReader 模板，设计正确 |
| 图片 | `.reading-content img` | 正确 |
| 图片分页 | `.pagination a[href]` | **有缺陷**：`.pagination` 在详情页也常用于"章节目录分页"，用同一选择器取图片分页会把章节分页链接当成图片页 → 需要 `Test()` 阶段的章节数断言兜底（实际可能产生"图片数 = 1，且是错误 URL"） |
| 搜索 | `.manga-item, .listupd .bs` | 宽泛但可用 |

**缺口同 Madara**：MangaReader 的完整章节列表也常走 `/ajax/chapters` POST。

### 3.3 MangaThemesia（71 个 Profile）

| 环节 | 选择器 | 评价 |
|---|---|---|
| 标题 | `h1.entry-title, h1` | 正确（MangaThemesia 用 `h1.entry-title`） |
| 章节 | `#chapterlist li` | 正确 |
| 图片 | `#readerarea img` | **严重不足** |
| 图片分页 | 空 | 现代模板用 `ts_reader`，无静态分页 |

**核心缺陷（D-12）**：现代 MangaThemesia 模板把图片放在

```html
<div id="readerarea"><script>ts_reader.run({"sources":[{"source":"Server 1","images":["...","..."]}]});</script></div>
```

`#readerarea img` **取不到任何 `<img>`**（图片由 JS 注入），因此 `FetchPages` 返回 0 张或报错。

**而项目里已经有这段解析器**——`grabber/plainhtml.go:530-531`：

```go
// of the chapter in a ts_reader javascript call
re = regexp.MustCompile(`(?s)ts_reader\.run\(.*?"images":\s*\[(.*?)\]`)
```

且有对应单测（`grabber/plainhtml_test.go:114-116`，"ts_reader javascript call (sushiscan)"）。
**但家族 spec 没有复用它**：`genericSpec.pageJSON` 目前只被 FoolSlide 的 `"var pages ="` 使用（`generic.go:88`、`:258`、`:331-340`、`:365-380`）。

→ **同一份能力在兜底适配器里有、在正式家族里没有。这是"能力存在但没接上"的典型，修复成本约 1.5 人日（见 `p13-roadmap.md` T1-2）。** **VERIFIED**

### 3.4 FoolSlide（10 个 Profile）

| 环节 | 选择器 | 评价 |
|---|---|---|
| 标题 | `h1.title, h1` | 正确 |
| 章节 | `div.list div.element, div.group div.element` | 与 FoolSlide 结构一致，但**类名极通用** |
| 链接 | `.title a, a[title]` | 正确（FoolSlide 用 `title` 属性存章节名） |
| 图片 | 空（走 `pageJSON`） | 正确：FoolSlide 在 `var pages = [...]` 里给页数组 |
| 分页 | 空 | 正确（FoolSlide 无图片分页） |
| 搜索 | POST `search/`，字段 `search` | 正确；无结果分页（见 §5） |

---

## 4. 既有测试与真实结构验证

### 4.1 单元/fixture 链路（本地，全部通过）

```
go test ./grabber -run "Profile|Family|Generic|Madara|MangaReader|MangaThemesia|FoolSlide" -v -count=1
```

结果（较宽过滤 `-run "Generic|Profile|FoolSlide|Matrix"`）：**19 个测试，18 PASS + 1 SKIP，0 FAIL**。
（较窄过滤 `-run "Profile|Family|Generic|Madara|MangaReader|MangaThemesia|FoolSlide"` 得到 18 个 = 17 PASS + 1 SKIP；差额是多出的 `TestAdapterDomainMatrix`。两个数字都对，区别只在过滤式。）覆盖：

| 测试 | 覆盖内容 | 性质 |
|---|---|---|
| `TestProfileAdapterMadara` | Madara 详情→章节→图片 | httptest 内联 HTML（合成） |
| `TestProfileAdapterMangaReaderPagination` | MangaReader 图片分页 | 合成 |
| `TestProfileAdapterMangaThemesia` | MangaThemesia 章节+图片 | 合成 |
| `TestProfileAdapterFoolSlidePagesJSON` / `SearchPOST` / `SearchPathOverride` / `MissingManifest` / `MalformedManifest` / `MaxImages` | FoolSlide 全链路 + 6 个负例 | 合成 |
| `TestProfileAdapterRejectsNSFW` | NSFW 拒绝 | 合成 |
| `TestProfileAdapterBodyLimit` / `Timeout` / `PaginationCap` | 资源上限（8MB / 15s / 300 页） | 合成 |
| `TestProfileAdapterEmptyListing` | 空章节表 | 合成 |
| `TestProfileAdapterRelativeImageUsesPageURL` / `ImageRedirectPolicy` | 相对 URL 与重定向策略 | 合成 |
| `TestProfileAdapterSearch` | 家族搜索 | 合成 |
| `TestFoolSlideLiveStructure` | **真实站点结构** | opt-in，默认 SKIP |

**关键判断**：这些测试全部使用**内联合成 HTML**，仓库内**没有任何 `testdata/` 目录**。因此它们证明的是"解析器按规范工作"，不是"选择器匹配真实站点"。**按任务定义，四个家族的 `FIXTURE_VERIFIED` = 0。** **VERIFIED**

### 4.2 真实结构验证（本轮实测）

`grabber/foolslide_live_test.go` 是唯一的 opt-in 真实结构检查（`P10_LIVE_FOOLSLIDE=1`），目标 `https://reader.deathtollscans.net/series/alice_or_alice/`，只读结构、**明确不下载任何图片**（文件头注释：*"deliberately does not download any page image: the archived FoolSlide sources do not carry a content license we can assert"*）。

本轮实际执行：

```
P10_LIVE_FOOLSLIDE=1 go test ./grabber -run TestFoolSlideLiveStructure -v -count=1
--- PASS: TestFoolSlideLiveStructure (1.85s)
    foolslide_live_test.go:66: live structure ok: title="Alice or Alice" chapters=37 first="Chapter 36: Yamiry's secret plot!?"
PASS
```

→ **FoolSlide 家族对 `deathtollscans.net` 的真实结构验证：PASS（标题、37 章、章节 URL 形态全部正确）。这是本轮唯一一个亲自复现的通用家族真实站点证据。** **VERIFIED**

- Madara / MangaReader / MangaThemesia 的**真实结构验证：0**，仓库内无对应 opt-in 测试 → **UNVERIFIED**。
- 结论修正：P11 报告"真实站点结构验证新增 0"在 Profile 层面成立，但**遗留了一个 FoolSlide 结构测试**，且该测试今天仍能通过。四个家族的真实证据应为 **1（FoolSlide/deathtollscans）**，不是 0。

---

## 5. FoolSlide 资源核验（重点，任务书第 9 项）

### 5.1 P10 的"66 站"是错的

`docs/p10-final-report.md:103`：

> 归档依据：KeiSource `lib-multisrc/foolslide/.../FoolSlide.kt`（Apache-2.0），**66 个站点**；

实测（`repositories\sources\extensions-source\lib-multisrc\foolslide\`）：

- 目录里只有 **1 个 Kotlin 文件**：`src/eu/kanade/tachiyomi/multisrc/foolslide/FoolSlide.kt`（11,889 B），是**抽象基类**，不含任何站点。
- 全仓库 `src/**/build.gradle.kts` 中引用 foolslide 的**恰好 10 个**：

| # | 模块 | 语言 |
|---|---|---|
| 1 | `src/all/foolslidecustomizable` | all（可配置模板，无自有站点） |
| 2 | `src/all/seinagi` | all |
| 3 | `src/en/deathtollscans` | en |
| 4 | `src/en/mangatellers` | en |
| 5 | `src/es/lolivault` | es |
| 6 | `src/es/menudofansub` | es |
| 7 | `src/es/noranofansub` | es |
| 8 | `src/es/pzykosis666hfansub` | es |
| 9 | `src/it/juinjutsuteamreader` | it |
| 10 | `src/it/nifteam` | it |

- Kotatsu 侧：`source_rules` 中路径含 `/site/foolslide/` 的规则 **10 行 = 1 个基类 `FoolSlideParser.kt` + 9 个站点类**（deathtollscans, mangatellers, seinagi, menudofansub, pzykosis666hfansub, seinagiadulto, powermanga, ramareader, readnifteam）。
- 两生态去重后的**不同站点约 12 个**。

→ **P10 的 "66" 在源码树上不可复现。FAILED。**
（"66"很可能来自另一处统计——`docs/p10-final-report.md:27,75,93` 里 **66 同时也是"G 授权/访问限制 401/402/403/407/451 的站点数"**。同一份文档里同一个数字被赋予两个无关含义，本身就是统计污染的实例。）

### 5.2 实际生成的 Profile

bundled `profiles-v1.json.gz` 中 family=foolslide 的 **10 个**：

| profile_id | 站点 | base_url | provenance 规则文件 | 站点当前状态 |
|---|---|---|---|---|
| `auto-foolslide-deathtollscans.net` | deathtollscans.net | reader.deathtollscans.net | `src/en/deathtollscans/build.gradle.kts` | **ok** |
| `auto-foolslide-mangatellers.gr` | mangatellers.gr | reader.mangatellers.gr | `src/en/mangatellers/build.gradle.kts` | **ok** |
| `auto-foolslide-ramareader.it` | ramareader.it | ramareader.it | Kotatsu `site/foolslide/it/Ramareader.kt` | **ok** |
| `auto-foolslide-reader.seinagi.org.es` | reader.seinagi.org.es | reader.seinagi.org.es | `src/all/seinagi/build.gradle.kts` | 非 ok |
| `auto-foolslide-online.seinagi.org.es` | online.seinagi.org.es | online.seinagi.org.es | `src/all/seinagi/build.gradle.kts`（**同一文件**） | 非 ok |
| `auto-foolslide-juinjutsureader.ovh` | juinjutsureader.ovh | juinjutsureader.ovh | `src/it/juinjutsuteamreader/build.gradle.kts` | 非 ok |
| `auto-foolslide-menudo-fansub.com` | menudo-fansub.com | menudo-fansub.com | `src/es/menudofansub/build.gradle.kts` | 非 ok |
| `auto-foolslide-noranofansub.com` | noranofansub.com | noranofansub.com | `src/es/noranofansub/build.gradle.kts` | 非 ok |
| `auto-foolslide-powermanga.org` | powermanga.org | reader.powermanga.org | Kotatsu `site/foolslide/it/PowerManga.kt` | 非 ok |
| `auto-foolslide-read-nifteam.info` | read-nifteam.info | read-nifteam.info | `src/it/nifteam/build.gradle.kts` | 非 ok |

**3 个可达 / 10 个。** 两个 `seinagi.org.es` 条目共享同一个规则文件、指向同一站点的两个主机 → 属于**重复配置**（也是全库唯一的"1 个文件产出 2 个 Profile"案例，占 682 → 677 差额的 1 个）。

未进入 Profile 的 FoolSlide 站点：`lolivault`（nsfw）、`pzykosis666hfansub`（nsfw）、`foolslidecustomizable`（无自有站点，是"可配置模板"）。**这三者的排除是正确的。**

### 5.3 FoolSlide 结论

- **数量**：真实 12 个站点，10 个 Profile，3 个可达。**P10 的 66 = FAILED；P11 的"9+1"方向正确（9 个 Kotatsu 站点类派生 + 其余来自 Mihon 模块，正好凑成 10）。**
- **质量**：结构解析真实可用（实测 deathtollscans 37 章通过）。
- **是否值得扩大**：**不值得**。FoolSlide 是 2010 年代自建阅读器模板，站点持续消失，已有 10 个里 7 个不可达。建议冻结并在 `SUPPORTED_SITES.md` 标"遗留家族，不再扩展"。

---

## 6. 家族层缺陷清单

| 编号 | 等级 | 缺陷 | 位置 | 证据 |
|---|---|---|---|---|
| F-01 | **P1** | 家族契约无"章节列表翻页/AJAX"能力 → Madara/MangaReader 站点的章节目录被静默截断 | `generic.go:28-45,485-520` | 结构体无字段（VERIFIED）；站点侧截断 BLOCKED |
| F-02 | **P1** | MangaThemesia 无法解析 `ts_reader.run()` 图片 JSON；同一能力已在 `plainhtml.go` 实现却未复用 | `generic.go:69-78` vs `plainhtml.go:530-531` | 正则与单测均存在（VERIFIED） |
| F-03 | P2 | MangaReader 的 `pageSel: ".pagination a[href]"` 会把章节分页链接误当图片分页 | `generic.go:64` | 选择器重叠（PARTIAL） |
| F-04 | P2 | FoolSlide / MangaReader 的 `chapterSel` 类名过于通用，`Test()` 可能假阳性 | `generic.go:61,81` | 选择器分析（PARTIAL） |
| F-05 | P2 | 四家族 `FIXTURE_VERIFIED` 实为 0：无 `testdata/`，18 个测试全部用内联合成 HTML | `grabber/*_test.go` | `ls testdata` 无结果（VERIFIED） |
| F-06 | P2 | 只有 FoolSlide 有 opt-in 真实结构测试；Madara/MangaReader/MangaThemesia 无 | `grabber/foolslide_live_test.go` 是唯一一个 | VERIFIED |
| F-07 | P2 | 家族搜索无结果翻页（FoolSlide page≥2 显式报错，GET 家族靠 `paged=N` 但未验证真实站点是否接受） | `grabber/generic.go`、`search-download.md` | PARTIAL |
| F-08 | P3 | `titleSel` 在 Madara/MangaReader 用裸 `h1`，MangaThemesia/FoolSlide 用 `h1.entry-title, h1` / `h1.title, h1`——不一致 | `generic.go:50,60,70,80` | VERIFIED |
| F-09 | P3 | `applyOverrides`（`generic.go:438`）允许 profile 覆盖 `imageSel`/`searchPath`，但 682 个 Profile **无一使用**，覆盖机制从未被生产数据验证 | `generic.go:430-445` | profiles 中 `selectors` 键不存在（VERIFIED） |
| F-10 | **P1** | **MangaReader 家族 spec 与它自己的 170 条数据不匹配**：168 条来自 Kotatsu `MangaReaderParser.kt`（`#chapterlist > ul > li`、`div#readerarea img`、`ts_reader`），2 条来自 KeiSource `MangaReader.kt`（`#en-chapters > li.chapter-item`、`.container-reader-chapter > div > img`、`/ajax/image/list/<id>?mode=vertical`）；Go 用的是 `.chapter-list li, .listing-chapters_wrap li` + `.reading-content img` | `grabber/generic.go:59-67` vs 上述两个上游文件 | 三处选择器逐条比对（VERIFIED）；`listing-chapters_wrap` 在 `lib-multisrc` 全库 0 命中，`chapter-list` 只出现在无关的 yiimanga 主题 |
| F-11 | **P1** | **Madara 分页语义搞反了**：标准 Madara 是"页面存在 `#single-pager` → 用 `?style=list` 重取整章"，Go 却把 `#single-pager option[data-redirect]` 当作"多页列表" | `grabber/generic.go:54-55` vs `MadaraBase.kt:379-381` | `data-redirect` 在 upstream 全库仅 kotatsu `madara/pt/Manhastro.kt:60` 出现，且那里是**章节下拉框**（`select.single-chapter-select option`，label 是章节名）→ 取不到就静默只下第 1 页（`generic.go:265` 以 `c.URL` 作首页），取到则可能把别的章节当页 |
| F-12 | **P1** | **`plain-html` 会抢占三类家族站点**：它在注册表第 36 位（profiles 在最后），且 `Test()` 对任意主机无条件 GET；其硬编码选择器表里已有 Madara 行（`li.wp-manga-chapter` + `div.reading-content img`）、MangaThemesia 行（`#chapterlist li:has(.chapternum)`）、FoolSlide deathtoll 行（`.list .element` + `.title a`） | `grabber/plainhtml.go:45-55,162-169,184-191,223-230`；`grabber/registry.go:141` | 文件自注 "no ajax pagination whatsoever"、全文件无 `?style=list`/`/ajax/chapters/` → 多页 Madara 站被它认领后只下第 1 页（VERIFIED 静态） |
| F-13 | P2 | MangaThemesia 章节目录上游有**四路**选择器，Go 只实现一路；搜索选择器也少了两个模板 | `generic.go:71,76` vs `MangaThemesia.kt:343,145` | `div.bxcl li, div.cl li, #chapterlist li, ul li:has(div.chbox):has(div.eph-num)`；搜索 `.utao .uta .imgu, .listupd .bs .bsx, .listo .bs .bsx` |
| F-14 | P2 | `imageAttr` 缺 Madara 的 `data-lzl-src`/`data-manga-src`；`src` 排在 `srcset` 之前；srcset 只取**第一个**候选而非最大描述符 | `generic.go:523,529-545` vs `MadaraBase.kt:471-489` | 属性表与顺序逐项比对（VERIFIED）；`isPlaceholderImageURL` 只挡 `data:`/`blob:`/`about:`/`#`，挡不住"真实占位缩略图 URL" |
| F-15 | P2 | Madara 章内加密（`#chapter-protector-data` 的 AES-CBC/MD5）无任何对应实现 | `MadaraBase.kt:427`；Go 侧无 | 该类站点会走到 `generic.go:312` `no page images found` |

---

## 7. 结论

1. **四个家族的实现质量高于其使用状况。** 识别链 fail-closed、双层门、拒绝 NSFW、私网校验、资源上限（8MB/15s/300 页）、懒加载属性全覆盖、FoolSlide 的 JSON 分页与 POST 搜索都实现得正确且带负例测试。**VERIFIED**
2. **但它从未被真实站点规模性地验证过。** 19 个测试全是内联合成 HTML；唯一的真实结构证据是 FoolSlide/deathtollscans，本轮亲自复现通过。**四家族的真实结构覆盖 = 1/4。**
3. **两个结构性缺口让 682 个 Profile 的价值被高估**：F-01（章节列表截断）与 F-02（MangaThemesia 图片取不到）。这两个都不是"新功能"，是"已有能力的接线"，合计约 4.5 人日，却决定 682 里大部分能否真的解析。**这是 P13 的 T1-1 / T1-2。**
4. **FoolSlide 应当冻结。** P10 的 66 是错数，机制已在本轮完整复现（见 §9.1：56 个模块只因为文件里出现 `/read/` 就被算成 FoolSlide）；真实 12 站 / 10 Profile / 0 个站点仍在原域名服务 FoolSlide。
5. **选择器不是"总体上对"**：Madara 的分页语义与 MangaReader 的整套选择器都与其上游来源不符（F-10/F-11，均 P1）。当前因 0 启用而无害，一旦批量启用就分两种坏法：**F-11（Madara）是**"`Test()` 成功、产物错误"——章节能抓到，但分页被取反，只下第 1 页或把别的章节当页，**比直接失败更危险**；**F-10（MangaReader）是**"`Test()` 必然失败"——170 条里 168 条的源数据选择器在 Go 里一个都没有，启用即 0 章，属于"能编译、能过静态验证、永不出结果"。两种都不该按"选择器大体可用"来计划 P13。

---

## 8. 复现方式

| 命令 / 脚本 | 作用 |
|---|---|
| `go test ./grabber -run "Generic\|Profile\|FoolSlide\|Matrix" -v` | 19 个家族测试（18 PASS + 1 SKIP） |
| `P10_LIVE_FOOLSLIDE=1 go test ./grabber -run TestFoolSlideLiveStructure -v` | 真实结构检查（仅结构，不下载图片） |
| `g4_fs2.py` | 统计 Mihon `lib-multisrc/foolslide` 的类与消费方（1 基类 + 10 build.gradle.kts） |
| `g1_foolslide.py` | 统计 Kotatsu `/site/foolslide/` 规则（10 行）与站点关联（9 站） |
| `g3_bundlediff.py` | 校验仓库内 profile bundle 与上游 catalog 完全一致（gz sha256 `6553179f…`） |
| `h2_66.py` | 复现 P10 "66 个 FoolSlide 站点" 的算式（1717 模块 / 10 foolslide + 56 `/read/` = 66） |
| `h1_verify.py` | 逐条比对 10 个 FoolSlide Profile 的 `check_status` 与 `final_url`；统计 `@Broken` 规则文件 |

---

## 9. 外部复核补充（lead 已逐条本地验证）

本节来自对 `p12f-generic` 子代理回执的独立复核。**每条都由 lead 亲自读源码或跑脚本确认后才写入**；未确认的推断不采纳。

### 9.1 P10 "66 个 FoolSlide 站点" 的机制已完整复现（VERIFIED）

`MangaResources/scripts/analyze_adapters.py:68-75` 把 `foolslide` 的 CMS 信号定为 `[foolslide, foolslide\.php, /read/]`——**裸 `/read/` 是关键**；`:103-109` 只要命中任一正则就把该模块计为 FoolSlide。实测 `extensions-source` 的 **1717 个模块**里：

- 含 `foolslide` 的 **10 个**（foolslidecustomizable, seinagi, deathtollscans, mangatellers, lolivault, menudofansub, noranofansub, pzykosis666hfansub, juinjutsuteamreader, nifteam）
- 只含 `/read/` 的 **56 个**（与上面 0 重叠）
- 合计 **66** ← 与 P10 报告的数字精确相等

所以 P10 的 66 不是"66 个 FoolSlide 站点"，而是"10 个真 FoolSlide + 56 个链接里带 `/read/` 的无关站点"。**VERIFIED，可复现。**

### 9.2 FoolSlide 的"3 个可达"应改成"0 个仍在原域名服务 FoolSlide"（VERIFIED）

逐条查 `websites.final_url`：

| Profile | `check_status` | `final_url` |
|---|---|---|
| deathtollscans.net | captcha | `https://sektekomik.id/` |
| mangatellers.gr | error | （空） |
| ramareader.it | ok | `https://sankaku.app/` |
| read-nifteam.info | ok | `https://www.schlockmercenary.com/` |
| online/reader.seinagi.org.es | ok / error | `https://seraphmanga.com/` |
| powermanga.org | ok | `https://seraphic-deviltry.com/` |
| menudo-fansub.com | captcha | `https://myheroacademiascan.com/` |
| noranofansub.com / juinjutsureader.ovh | error / http_526 | （空）/ `https://kiwiyascans.com/` |

即所有 `ok` 的四个都跳到了**完全无关的站点**（被停放/挪用），而不是 FoolSlide 安装。唯一还有真实 FoolSlide DOM 的是 deathtollscans.net——由本轮 opt-in 实测证明（`title="Alice or Alice" chapters=37`），而它在库里是 `captcha`。**结论：`check_status=ok` 与"还是原框架"零相关；FoolSlide 的可用站点 = 1（且需绕过 captcha）。**

### 9.3 216 个 Profile 的规则文件被上游标了 `@Broken`（VERIFIED，新增）

对 682 条 `provenance.files` 逐个读盘检查 `@Broken` 注解：**216 个（31.7%）**命中 —— madara 139 / mangareader 76 / foolslide 1（powermanga）。`build_profiles.py` 完全不筛这个注解。也就是说**已发布的候选池里约三分之一是上游自己标注的损坏源**。若把 `@Broken` 视为不可用，682 的有效候选降到 **466**。

### 9.4 FoolSlide 搜索对 3/10 站点必 404（VERIFIED）

`grabber/search.go:88-92` 固定拼 `BaseURL + "/" + spec.searchPath + "/"`（默认 `search`），而 682 个 Profile 无一设置 `searchPath`；上游有三个站点改了读取路径：`MenudoFansub.kt:9` `/slide`、`NIFTeam.kt:9` `/slide`、`NoraNoFansub.kt:17` `/lector`。→ 这三站搜索必然 404。机制本身是存在的（`TestProfileAdapterFoolSlideSearchPathOverride` 单测通过），**缺的是数据**：这正是 F-09"覆盖机制从未被生产数据使用"的具体危害。

### 9.5 另外两条已确认的语义问题

- **`MaxPages` 是"含第 1 页的总页数"**：`generic.go:265` 先 `pages := []string{c.URL}`，`:269` 判 `len(pages) >= MaxPages` 才停 → `MaxPages=1` 等于关闭分页。`TestProfileAdapterPaginationCap` 用 `MaxPages=2` 断言"正好 2 页"印证了这一点。**语义上的坑，不是 bug（P3）。**
- **overlay 启用路径不校验证据真实性**：`profile/store.go:190` 只要求 `Evidence`/`VerificationEvidence` **字符串非空**；手改 `profiles.json` 填入不存在的路径 + `authorization:"documented"` + `verification:"live-verified"` + `enabled:true`，可通过 `Apply`→`ValidateBundle`→`Set.Enabled`。CLI `profiles enable` 会校验哈希，overlay 不会（本地篡改威胁模型下 **P2**）。
