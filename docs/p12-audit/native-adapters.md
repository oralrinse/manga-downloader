# P12E 原生适配器独立审计（49 个 native adapters）

审计对象：`grabber/registry.go` 中 `Ecosystem: "native"` 的全部 49 条（`:31-177`）。4 条 `Ecosystem: "profile"`（`grabber/registry.go:178-185`）不在本报告范围。
基线：`go vet ./...` exit 0、`go test ./...` exit 0（go1.26.5 / WSL，2026-11-29）。只读审计，除本目录两份交付物外未改动任何文件。

## 0. 方法与证据边界

- 逐文件阅读 `grabber/<id>.go` 与对应 `_test.go`；共享平台 `grabber/astroisland.go`、`grabber/rsccomic.go`、`grabber/plainhtml.go`、`grabber/site.go`、`grabber/search.go`、`http/request.go`、`downloader/fetch.go`、`packer/cbz.go` 一并阅读。
- 现场存活探测：对每个站点**仅**发 1 次未认证 `HEAD/GET` 首页（curl，WSL），**未**抓取任何漫画图片/章节内容，**未**批量爬取列表页。结果见附录 A；403 只代表 CDN/Cloudflare 对 curl 拦截，不证明浏览器模式适配器失败。
- 分类口径严格按任务定义。**没有**任何测试使用真实抓取样本：仓库无 `testdata/` 目录，所有 HTML/JSON fixture 均为手写字面量（见 §4），因此 `FIXTURE_VERIFIED` 计数为 0。 [VERIFIED]

## 1. 49 个适配器总表

`search` 列：`y` = CLI 可达（仅 `NativeSearchers()` 暴露的 zaimanhua，`grabber/search.go:46-48`）；`impl` = 实现了 `Searcher` 但 CLI 不可达（keyoapp）；`n` = 无。
`test` 列：`none` / `id`（只测 `Test()`/`IsIdentified`）/ `num`（章号、slug、正则等工具函数）/ `parse`（走真实解析函数的合成输入）。

| # | adapter | mode | declared domains | search | class | test |
|---|---------|------|------------------|--------|-------|------|
| 1 | plain-html-browser | browser | 9（见 §2） | n | UNIT_TESTED | selector 单测 |
| 2 | baozimh | http | baozimh.com, twmanga.com, cn.bzmgcn.com, twbzmg.com | n | UNIT_TESTED | num |
| 3 | renrensm | http | renrensm.org, renrensm.com | n | UNIT_TESTED | num+id |
| 4 | mycomic | http | mycomic.com | n | STATIC_ONLY | none |
| 5 | zaimanhua | api | zaimanhua.com, manhua.zaimanhua.com | **y** | UNIT_TESTED | parse(search JSON) |
| 6 | weebcentral | http | weebcentral.com | n | **BLOCKED** | none |
| 7 | leercapitulo | browser | leercapitulo.co | n | STATIC_ONLY | none |
| 8 | mangak | http | mangak.io | n | UNIT_TESTED | parse |
| 9 | manganelo | http | manganelo.com, mangakakalot.com, natomanga.com, mangabats.com | n | UNIT_TESTED | parse |
| 10 | mgeko | http | mgeko.cc | n | STATIC_ONLY | none |
| 11 | mangapark | http | mangapark.page, mangapark.to | n | UNIT_TESTED | num(regex) |
| 12 | guya | http | guya.moe, guya.cubari.moe, danke.moe | n | UNIT_TESTED | num |
| 13 | atsumaru | api | atsu.moe | n | UNIT_TESTED | parse(group 选择) |
| 14 | vortexscans | http | vortexscans.org | n | UNIT_TESTED | id(+astroisland 共享) |
| 15 | bigsolo | http | bigsolo.org | n | STATIC_ONLY | none |
| 16 | drakecomic | http | drakecomic.net | n | UNIT_TESTED | id(+rsccomic 共享) |
| 17 | fmteam | http | fmteam.fr | n | UNIT_TESTED | num |
| 18 | genztoon | http | genzupdates.com | n | STATIC_ONLY | none |
| 19 | hivetoons | http | hivetoons.org | n | UNIT_TESTED | id |
| 20 | kaynscan | http | kaynscan.org | n | UNIT_TESTED | id(+rsccomic 共享) |
| 21 | hijala | api | en-hijala.com | n | STATIC_ONLY | none |
| 22 | mangaball | api | mangaball.net | n | STATIC_ONLY | none |
| 23 | mangataro | http | mangataro.org | n | STATIC_ONLY | none |
| 24 | mangitto | http | mangtto.com, mangitto.com | n | STATIC_ONLY | none |
| 25 | mangalib | api | mangalib.me | n | UNIT_TESTED | num+id |
| 26 | mangadenizi | http | mangadenizi.net | n | UNIT_TESTED | 仅 descramble |
| 27 | roliascan | http | roliascan.com | n | STATIC_ONLY | none |
| 28 | sacachispa | http | sacachispa.site | n | UNIT_TESTED | parse(RSC) |
| 29 | teamshadowi | http | team-shadowi.com | n | STATIC_ONLY | none |
| 30 | taiyo | http | taiyo.moe | n | UNIT_TESTED | parse/num |
| 31 | stonescape | http | stonescape.xyz | n | UNIT_TESTED | num+id |
| 32 | utoon | http | utoon.us | n | UNIT_TESTED | id+regex |
| 33 | comix | browser | comix.to | n | UNIT_TESTED | 分页字符串 |
| 34 | mkissa | browser | mkissa.to | n | STATIC_ONLY | none |
| 35 | witchtoons | http | witchscans.com | n | **BLOCKED** | id |
| 36 | mangahere | http | mangahere.cc | n | UNIT_TESTED | unpacker |
| 37 | plain-html | generic | （0，域名无关） | n | UNIT_TESTED | parse(合成) |
| 38 | inmanga | api | inmanga.com | n | STATIC_ONLY | none |
| 39 | mangadex | api | mangadex.org | n | **LIVE_STRUCTURE_VERIFIED** | none |
| 40 | mangafire | browser | mangafire.to | n | UNIT_TESTED | parse(合成 JSON) |
| 41 | fanfox | http | fanfox.net, mangafox.me | n | UNIT_TESTED | unpacker |
| 42 | flamecomics | http | flamecomics.xyz | n | STATIC_ONLY | none |
| 43 | qimanga | http | qimanga.com, qimanhwa.com, aurorascans.com | n | STATIC_ONLY | none |
| 44 | bluesolo | api | bluesolo.org | n | STATIC_ONLY | none |
| 45 | luascans | http | luacomic.org | n | UNIT_TESTED | parse(分页 walk) |
| 46 | projectsuki | http | projectsuki.com | n | UNIT_TESTED | num(regex) |
| 47 | tcb | http | （0，域名无关 Madara） | n | UNIT_TESTED | parse(手写 Madara 片段) |
| 48 | jestful | http | jestful.net | n | STATIC_ONLY | none |
| 49 | keyoapp | http | **14 个**（`keyoappDomains`） | **impl** | UNIT_TESTED | parse(合成全流程) |

## 2. 通用回退适配器：**不是**站点适配器

- **`plain-html`**（`grabber/registry.go:141-142`, Mode `generic`, 无域名）：`grabber/plainhtml.go` 的启发式匹配器。`Test()` 不校验 host，依次尝试约 20 组站点选择器（TCB/Madara/themesia/FoOlSlide 等，`grabber/plainhtml.go:58-317`），任一 `Rows` 选择器命中才返回 true，否则 false（`:319-330`）；识别链中仅受 registry 顺序保护（排在精确适配器之后，`grabber/registry.go:8-13` 注释）。它属于“第 5 类之外的兜底层”，**不应**按站点计入覆盖率。 [VERIFIED]
- **`plain-html-browser`**（`grabber/registry.go:32-35`, Mode `browser`）：同一 generic 思想的浏览器渲染版（`grabber/plainhtmlbrowser.go`），排在识别链**第一位**是因为它能过 JS 挑战页。它声明的 9 个域名只是展示元数据：实测 5 个对 curl 返回 403（toongod.org、dragontea.ink、manhuaus.com、toonily.com、sushiscan.net）、2 个 DNS 死（setuscans.com、mangahub.com）、1 个已停放（manhuatop.com → surveymrs.com）、仅 kappabeast.com 200。域名表陈旧，但因域名无关，不影响功能。 [PARTIAL → P3-3]

## 3. 类别统计（合计 49）

| class | 数量 | 说明 |
|---|---|---|
| STATIC_ONLY | 17 | 无测试文件，仅有代码 |
| UNIT_TESTED | 29 | 合成输入单测；其中 9 个仅测 `Test()`/`IsIdentified`，5 个只测章号/slug/正则 |
| FIXTURE_VERIFIED | **0** | 仓库无真实抓取 fixture（§4） |
| LIVE_STRUCTURE_VERIFIED | **1** | mangadex（API 元数据结构现场验证，未下载图片） |
| LIVE_CONTENT_VERIFIED | **0** | 无授权数据，按任务预期为 0 |
| BLOCKED | 2 | weebcentral（Cloudflare 403）、witchtoons（站点已并入 drakecomic.net） |
| FAILED | **0** | 未发现“代码导致不可用”的适配器；不可用均来自站点侧 |

**诚实结论**：[PARTIAL]
- 有**直接现场证据**可用的只有 **1 个**（mangadex，且仅元数据/章节清单与 at-home 服务器字段结构，`at-home` 返回 baseUrl/hash/pages=17 已核对，但未下载任何图片字节）。
- 有单位测试 + 首页存活（HEAD 200/403 但域名未易主）的“**可能可用**”约 **14 个**：fanfox、mangahere、baozimh、renrensm、mangak、mgeko、manganelo（经 natomanga/mangabats）、drakecomic、fmteam、taiyo、stonescape、luascans、comix、mangafire。
- 其余 34 个：仅有代码或仅有 `Test()` 级测试，**live 行为 UNVERIFIED**；其中 17 个连单测都没有。
- 因此“49 个适配器”这一数字**不能**理解为 49 个可用站点；任何“P11 已覆盖 49 站点、可日常使用”的表述都高于证据。 [VERIFIED]

## 4. 测试深度与 P11 fixture 声明核查

- 38 个 `grabber/*_test.go`；**19 个** native 适配器完全没有测试文件（mycomic, weebcentral, leercapitulo, mgeko, bigsolo, genztoon, hijala, mangaball, mangataro, mangitto, roliascan, teamshadowi, mkissa, inmanga, mangadex, flamecomics, qimanga, bluesolo, jestful）。其中 weebcentral 因站点 403 归 BLOCKED、mangadex 因现场 API 验证归 LIVE_STRUCTURE_VERIFIED，其余 **17 个**计 STATIC_ONLY。 [VERIFIED]
- 无 `grabber/testdata/`；`httptest` 只出现在 `generic_page_test.go`、`generic_test.go`、`keyoapp_test.go`、`mangak_test.go`、`manganelo_test.go`、`search_native_test.go`，喂给它们的 body 全是测试内手写字符串。 [VERIFIED]
- 手写 fixture 的证据：
  - `grabber/keyoapp_test.go:12-39`：8 行手写 series/chapter/search HTML + `:41-57` 的 `httptest` mux；它确实串起 FetchTitle→FetchChapters→FetchChapter(CDN)→Search 全流程，但**不是**真实站点抓取样本。 [VERIFIED]
  - `grabber/tcb_test.go:15-49`：手写 Madara volume-wrapper 片段，结构真实但非抓取。 [VERIFIED]
  - `grabber/manganelo_test.go:190+`：编造的章节 JSON 分页响应。 [VERIFIED]
  - `grabber/comix_test.go`：只有 `TestComixParsePaging`/`TestComixWithPage`/`TestComixTest`，没有页面抓取。 [VERIFIED]
  - `grabber/witchtoons_test.go`、`hivetoons_test.go`、`vortexscans_test.go`、`drakecomic_test.go`、`kaynscan_test.go` 只断言 `Test()` 或 `IsIdentified`，27-51 行。 [VERIFIED]
- 因此 **P11 的 4 个 native `FIXTURE_VERIFIED`（zaimanhua/mangak/manganelo/keyoapp，“httptest 全链路”）全部名不副实**：链路是合成的，只覆盖“代码路径通”，不覆盖“真实结构与选择器仍有效”。 [FAILED（对 P11 声明）]

## 5. 逐适配器裁决

### 5.1 LIVE_STRUCTURE_VERIFIED（1）

- **mangadex**（api）：自定义 UA 降低 bot 挑战（`grabber/mangadex.go:22-26`），限速 39 req/min（`:41`），feed 分页 limit 500、order volume/chapter asc，跳过 `Pages==0` 与 `ExternalUrl!=""`（`:140`），at-home 取 pages（`:170-199`），标题优先 `Settings.Language` 的 alt title（`:81-98`）。现场验证：`/manga?limit=1`、`/manga/{id}/feed?limit=2`（total=167，chapter="1"/"2"，translatedLanguage en/fr，pages 17/114）、`/at-home/server/{id}`（baseUrl、hash、data 17、dataSaver 17）字段结构与代码一致。**无测试文件**是最大短板。 [LIVE_STRUCTURE_VERIFIED；内容下载 UNVERIFIED]

### 5.2 BLOCKED（2）

- **weebcentral**（http）：HTMX 片段式章节列表（`grabber/weebcentral.go:90`），标题合成 `"Chapter N"`（`:105-127`），reader 长条图（`:136-166`），**零页时静默返回空 Chapter**（`:157-166`）。weebcentral.com 对 curl 恒 403（CF）。无测试。 [BLOCKED]
- **witchtoons**（http，rscComic 包装）：`Test()` 匹配 `witchtoons.net`（`grabber/witchtoons.go:22-25`），但 registry 声明 `witchscans.com`（`grabber/registry.go:135-137`，已死 000）；实测 witchtoons.net 301 → `drakecomic.net/?from=witchtoons`，站点已并入 drakecomic，路径丢失 ⇒ 该适配器对其声明生态已失效。 [BLOCKED + P1-2]

### 5.3 UNIT_TESTED（29）

**有真实解析路径单测的（9）**

- **zaimanhua**（api）：`Test()` 用 `HasSuffix("zaimanhua.com")`（`grabber/zaimanhua.go:74`）——`.notzaimanhua.com` 也会命中（P3 lookalike）；按分组取最大组、忽略 `is_fee`（`:164-176`）；搜索是唯一 CLI 可达搜索（`grabber/search_native.go:30-98`，`grabber/search.go:46-48`），`search_native_test.go` 用 httptest 覆盖结果解析/空/错误。 [PARTIAL]
- **mangak**（http）：`__NEXT_DATA__` 取 series（`grabber/mangak.go:128-163`）+ `/titles/{id}/chapters?cv=` 全量（`:178-209`），能识别“被截断”并报错（`:146-153`）；`Test()` 是 `mangak\.io` 子串匹配（`:42-44`，lookalike 洞，P3）。`mangak_test.go` 7 个函数覆盖列表解析、API 失败、截断分支 —— 合成 JSON。 [PARTIAL]
- **manganelo**（http）：章节 API 分页 9999/页、最多 100 页（`grabber/manganelo.go:144-187`），reader 只取 `cdns[0]`（`:207-231`，空图无 guard）；`manganelo_test.go` 8 个函数含中途失败/上限/JS 切片解析。**Registry 域名与实际匹配不符**（见 P2-1）。 [PARTIAL]
- **atsumaru**（api）：group 选择（`--scanlator`/`all`/最多章节，`grabber/atsumaru.go:157-193`）、重号加 `[group]`（`:84-110`）、scanlator 名从 `window.mangaPage` 抓取且失败不致命（`:197-235`）。10 个单测全在 group 逻辑，无页面 fixture。 [PARTIAL]
- **guya**（http）：JSON `/api/series/{slug}/`（`grabber/guya.go:129-150`）；章节从 map 迭代（顺序随机，`:70-96`），`preferredGroup` 未命中时取任意 key（`:167-177`，P3）。 [PARTIAL]
- **sacachispa**（http）：单 RSC payload 解析 title+chapters+pages（`grabber/sacachispa.go:166-191`），空页显式报错（`:108-115`）；`sacachispa_test.go` 用合成 RSC 覆盖 parse/seriesURL/Test。 [PARTIAL]
- **taiyo**（http）：tRPC `chapters.getByMediaId` 分页（`grabber/taiyo.go:71-118`），reader 用 RSC 转义正则取 pages（`:213-239`），零页报错（`:141-143`），CDN 模板（`:213` 附近）。单测只测 mediaID/分页正则。 [PARTIAL]
- **luascans**（http）：`walkLuascansChapters` 按 slug 去重、无新行/`last_page` 停止（`grabber/luascans.go:85-131`），零页显式报错（`:205-207`）；`luascans_test.go` 用 fake fetcher 测分页 walk —— 29 个 UNIT 里分页逻辑覆盖最好的一档。 [PARTIAL]
- **keyoapp**（http）：见 §6；`keyoapp_test.go:12-57` 合成全流程。 [PARTIAL]

**只测 `Test()`/`IsIdentified` 的包装层（9）**

- **vortexscans**、**hivetoons**（astroPlatform 包装，`grabber/vortexscans.go:23-26`、`grabber/hivetoons.go:23-26`）：真实解析在 `grabber/astroisland.go`（devalue 解包、astro-island 全量章节、零页报错 `:149-152`），`astroisland_test.go` 6 个函数覆盖共享层，但**没有**任何一个测试从 wrapper 走完站点结构。 [PARTIAL]
- **drakecomic**、**kaynscan**（rscComic 包装）：drakecomic 的 `Test()` 会把 `drakecomic.org`→`.net`、`/manga/`→`/series/comic/`（`grabber/drakecomic.go:38-59`，靠改写 URL）；kaynscan 把 `kaynscan.org`→`kaynscans.com`（`grabber/kaynscan.go:32-53`）；共享层 `rsccomic_test.go` 4 个函数（100 章分页、incomplete count guard）。registry 的 kaynscan.org 实测 200 且 301 到 kaynscans.com，别名可用（P3 元数据陈旧）。 [PARTIAL]
- **hivetoons** 同上；**utoon**（mangaverse 主题）：章节服务端渲染 + admin-ajax 分页带 nonce（`grabber/utoon.go:61-141`），按 URL 显式去重，单测只有 `Test()` 与 `ajaxConfigRe`。 [PARTIAL]
- **mangalib**（api）：`api2.mangalib.me`，章号从字符串解析 float，语言 ru（`grabber/mangalib.go:114-129`），**CDN 硬编码 `https://img2.imglib.info`**（`:27`，P2-5），刻意不带 Origin（`:147-185`）。 [PARTIAL]
- **stonescape**（http）：JSON by-slug + chapters + pages，Page.Number 来自 API，相对图片 URL 用 BaseUrl 拼（`grabber/stonescape.go:67-170`）。 [PARTIAL]
- **comix**（browser）：`?page=N` footer 解析（`grabber/comix.go:67/:245`），按章号去重保留首个（`:132/:160`），reader 必须 `GetHTMLWithScroll` 35×600ms 等 IntersectionObserver 挂载（`:77-78`），零页静默返回（`:226-228`）。单测只测分页字符串/`Test()`。 [PARTIAL]
- **fmteam**（http）：`/api/comics/{slug}`，章号=chapter+subchapter（`grabber/fmteam.go:163-175`），`Test()` 要求路径含 `/comics/`（`:37-40`）。 [PARTIAL]
- **mangadenizi**（http）：JSON API + 每页 `Transform` 解扰（`grabber/mangadenizi.go:107-116`，`mangadenizi_scramble.go`），单测只测解扰往返（`mangadenizi_scramble_test.go`），**没有**测整体解析。 [PARTIAL]
- **mangahere**（http）：`chapterfun.ashx` 每页 + Dean Edwards unpacker（`grabber/mangahere.go:151-263`），Page.Number = page-1（0 基，`:167`），章节列表单页无去重（`:78-97`）。单测只测 unpacker。 [PARTIAL]
- **fanfox**（http）：`chapterfun.ashx` + packer 解包含 pix/pvalue 特例（`grabber/fanfox.go:195-279`），`Test()` 会写 `isAdult=1` cookie（`:40-52`）；章节单页无去重。 [PARTIAL]
- **mangafire**（browser）：签名 vrf API 通过浏览器响应拦截（`grabber/mangafire.go:94-101/:160-167`），pager 最多 400 页（`:21`），按章号去重并优先 official（`:245-276`），零页显式报“premium/locked”（`:121-123`）；`parseMangafireChapters` 用合成 JSON 单测。 [PARTIAL]
- **projectsuki**（http）：靠 `/999999` 重定向探测页数再合成 `00{i}`（`grabber/projectsuki.go:160-202`，脆弱但显式），单测只有 bookID/正则。 [PARTIAL]
- **tcb**（http，0 域名）：`Test()` 自己 POST `ajax/chapters`（`grabber/tcb.go:34-62`），`FetchChapters` 依赖 `Test` 缓存的 `t.chaps`（`:89-115`，P3），每页失败只黄字警告继续（`:156-165`）。`tcb_test.go` 手写 volume 片段。 [PARTIAL]
- **plain-html**（generic）：`Test()` 不校验 host，依次试约 20 组选择器（`grabber/plainhtml.go:58-317`，命中 `Rows` 才 true `:319-330`），`FetchChapters` 有 URL 回退、跳过 locked 行、标题清洗（`plainhtml_test.go` 7 个函数）。它是兜底不是站点。 [PARTIAL]
- **plain-html-browser**（browser，generic）：选择器表完整性 + `MatchBrowserSelector` 单测（`plainhtmlbrowser_test.go`）。 [PARTIAL]
- **baozimh**（http）：精确 host switch 接受 4 个声明域 + 2 个未声明 host（`cnbzmg.com`、`bzmgcn.com`，`grabber/baozimh.go:115-125`）；章节 `#chapter-items`/`#chapters_other_list` + URL 去重 + SortOrder（`:168-276`），`l-box` 回退有重号 guard；reader 最多 20 段“下一頁”（`:285-368`），`amp-img[id^=chapter-img-]`，零页显式报错（`:350-354`）。单测只有章号/下一段。 [PARTIAL]
- **renrensm**（http）：精确 renrensm.org/.com（`grabber/renrensm.go:81-91`），章节按 URL 去重、跳无编号（`:155-205`），reader `img.lazyload[data-original]`（`:211-254`），无 referer 需求。同站还有 mycomic 复用其 `renrensmChapterNumber`。 [PARTIAL]
- **mangapark**（http）：`get-chapter-list?slug` JSON（`grabber/mangapark.go:84-126`），reader `img.image-thumb[data-number]` 用 data-src、零页报错（`:160-174`）；浏览器预热兜底（`:186-208`）。单测只有一个正则常量。 [PARTIAL]

### 5.4 STATIC_ONLY（17）

- **mycomic**（http）：Alpine `chapters:` JSON 括号扫描（`grabber/mycomic.go:161-263`），reader 403 才重试 6 次、`SkipDefaultAccept`、`img[x-ref^=page-]` data-src||src（`:278-328`），零页报错。无测试。 [UNVERIFIED]
- **leercapitulo**（browser）：`localStorage display_mode=1` 渲染（`grabber/leercapitulo.go:127-164`），Page.Number 从 0 起（0 基，P2-7），零页无 guard，`Test()` 精确 host（`:39-44`）。无测试。 [UNVERIFIED]
- **mgeko**（http，0 基页码 + 无条件拼 `/all-chapters/`）：`grabber/mgeko.go:107`、`:177`；`Test()` 是 `mgeko\.(cc|com)` 子串（`:38-41`）。无测试。 [UNVERIFIED + P3-4]
- **bigsolo**（http）：series JSON `#series-data-placeholder`（`grabber/bigsolo.go:154`），章节 map 迭代顺序随机（`:62-85`），reader 走 imgchest `data-page` JSON 并按 Position 排序（`:117-119`），语言 fr（`:125`）。无测试。 [UNVERIFIED]
- **genztoon**（http）：精确 host `genzupdates.com`（`grabber/genztoon.go:43`，实测该 host 405 → genztoons.org，P2-3），reader 从 `img.myImage[uid]` 拼 `cdn.meowing.org/uploads/{uid}`（`:146-171`），零页显式报 locked（`:174-176`）。无测试。 [UNVERIFIED]
- **hijala**（api）：postId 从 RSC payload 正则（`grabber/hijala.go:47`），skip/total 分页（`:116-162`，空页即停），reader 图片去重 + 按 `page-NNNN` 排序（`:188-215`），零页无 guard。无测试。 [UNVERIFIED]
- **mangaball**（api）：meta CSRF + PHPSESSID POST `/api/v1/chapter/chapter-listing-by-title-id/`（`grabber/mangaball.go:76-96`），语言过滤默认 en，图片来自 `const chapterImages` JSON.parse（`:206-220`），无去重。无测试（反爬 token 逻辑零覆盖）。 [UNVERIFIED]
- **mangataro**（http）：自造 token `md5(unix+"mng_ch_"+UTChour)[:16]`（`grabber/mangataro.go:240-248`），chapters limit 500 order ASC 分页（`:73-133`），reader 拒绝非图片 URL（`:139-182`）。无测试。 [UNVERIFIED]
- **mangitto**（http）：API `/api/manga/{slug}/chapters?page`（`grabber/mangitto.go:81-113`），标题永远 `"Chapter N"`，**语言硬编码 "tr"**（`:104`，P3），reader `img[data-page-number]`（`:145-155`）。无测试。 [UNVERIFIED]
- **roliascan**（http）：token 同 mangataro（`grabber/roliascan.go:201-210`），chapters limit 500 order DESC（`:76-127`），reader `/auth/chapter-content`（`:133-169`）。无测试。 [UNVERIFIED]
- **teamshadowi**（http）：RSC `self.__next_f.push` 流正则（`grabber/teamshadowi.go:142-167`），章节/图片在 `publicData` 内嵌（`:171-188`），`FetchChapter` 无零页 guard（`:100-109`）。无测试。 [UNVERIFIED]
- **mkissa**（browser）：Apollo persisted query **硬编码 hash**（`grabber/mkissa.go:79`，注释承认会轮换 `:74-78`），reader 用浏览器 tab/pagination 选择器 + 按 `/{mangaId}/{num}/` 过滤（`:194-215`）。registry 的 mkissa.to 实测 DNS 死，mkissa.com 200（代码只匹配路径 `/manga/{id}`，故新域名仍可识别，P2-4）。无测试。 [UNVERIFIED]
- **inmanga**（api）：`chapter/getall?mangaIdentification=` 双重编码 JSON（`grabber/inmanga.go:66-84`），reader `PageListClass` option 值=页 id、文本=页号，按 id 去重（`:119-131`），标题 `"Capítulo %04d"`（`:143`），语言 es。无测试。 [UNVERIFIED]
- **flamecomics**（http）：`__NEXT_DATA__` series/reader，图片 map 按数值排序、CDN URL 合成 `cdn.flamecomics.xyz/...?{releaseDate}`（`grabber/flamecomics.go:121-149`），零页无 guard、无去重。无测试。 [UNVERIFIED]
- **qimanga**（http）：`api.qimanga.com/api/v1/series/{slug}/chapters?page=`（`grabber/qimanga.go:76-113`），reader **只读 `img.r-page-img` 的 src**、无 data-src 回退（`:145-154`），无去重/零页 guard。无测试。 [UNVERIFIED]
- **bluesolo**（api）：`/api/comics/{slug}` 全量章节、跳过 licensed、语言过滤、subchapter 章号（`grabber/bluesolo.go:69-83`），reader pages 数组（`:104-133`）。无测试。 [UNVERIFIED]
- **jestful**（http）：要求 Referer、随机 20 字符路径段 + `.lst?manga=`/`.iog?cid=`（`grabber/jestful.go:91-151`），否则 403；`img.chapter-img`（`:165-174`）。无测试（反爬签名零覆盖，最脆弱）。 [UNVERIFIED]

## 6. Keyoapp 深挖（P11 新增）

- **14 个域名**（`grabber/keyoapp.go:19-34`）：4uscans.com、agrcomics.com、anteikuscan.fr、arvencomics.com、astrames.fr、edscanlation.fr、ezmanga.org、kenscans.com、kewnscans.org、laidbackscans.org、necroscans.com、reaper-scans.fr、rezoscans.com、starboundscans.com。刻意排除 genzupdates.com 与 luacomic.org 以免抢占 native 适配器（`:15-18`）。 [VERIFIED]
- **它是框架/主题适配器，不是单站**：代码显式命名为 Keyoapp CMS 主题（`grabber/keyoapp.go` 文件头/注释），页面契约是 `#chapters` 子节点、`#pages > img[uid]`、inline script 的 `realUrl` 正则（`:39`, `:188-222`）。若站点换主题，14 个站点会一起失效；若新增 Keyoapp 站，必须改 Go 代码加域名。**它是实质上的“第 5 个 family”，但一个封闭 family**（没有 profile 那样的运行时域名发现/声明能力）。 [VERIFIED]
- 能力细节：`Test()` 精确/后缀 host 匹配（`:63-75`）；章节 newest-first 后反转，无编号项按最旧回填编号，“Upcoming” 跳过（`:118-167`）；零页显式报错（`:220-221`）；**Search 单页上限 50，page>1 返回 `ErrSearchNoPagination`**（`:232-284`）。 [VERIFIED]
- 现场（14 域名各 1 次 HEAD，附录 A）：6 个 DNS/TLS 死（4uscans、edscanlation、laidbackscans、necroscans、rezoscans、starboundscans）、1 个停放（agrcomics → survey-twist.com）、1 个迁移（kenscans → kencomics.com 521）、5 个活着但拦截（anteikuscan 429、astrames 429、arvencomics 429、ezmanga 403、kewnscans 405）、reaper-scans.fr 200 但只有 4 字节 JS 壳、无 keyoapp 标记。**0/14 可用，无法做 live 结构验证**。 [BLOCKED]
- 对 P11 声明“14 域名全死/停放/重设计”的核查：**方向正确、措辞不准**——并非全死，5 个仍在服务只是拒绝未认证客户端；结论（0 个可用）不变。 [PARTIAL]
- **关键缺陷：Search 实现了但 CLI 不可达**（P1-1）。`cmd/search.go:169` 只遍历 `grabber.NativeSearchers()`，而该函数只返回 zaimanhua（`grabber/search.go:46-48`）；没有任何代码对 adapter 做 `Searcher` 类型断言。即 `search` 命令永远查不到 keyoapp，P11 交付的“keyoapp search”在用户侧是死代码。 [VERIFIED]

## 7. 缺陷清单

定义：P0 = 数据损坏/安全漏洞/崩溃；P1 = 对外宣称的核心能力实际不可用，或静默产出错误结果；P2 = 健壮性/准确性下降、元数据错误、需要人工介入；P3 = 文档/提示/外观。

| ID | 级别 | 位置 | 触发 | 证据 | 影响 | P11 是否漏掉 |
|----|------|------|------|------|------|--------------|
| P1-1 | P1 | `grabber/keyoapp.go:232` vs `grabber/search.go:46-48`、`cmd/search.go:169` | 运行 `search` | `NativeSearchers()` 只含 zaimanhua；全仓无 `Searcher` 断言 | keyoapp 搜索能力对用户完全不可达，宣称的搜索未交付 | **漏掉**（P11 文档称已实现搜索） |
| P1-2 | P1 | `grabber/registry.go:135-137`、`grabber/witchtoons.go:22-25` | 用 witchtoons 下载 | witchscans.com 000；witchtoons.net 301 → drakecomic.net/?from=witchtoons | 该适配器对其声明生态已失效，且 registry 域名是死的 | 未提（P11 只统计了数量） |
| P2-1 | P2 | `grabber/registry.go:57-58` vs `grabber/manganelo.go:51` | 展示 `sites`/粘贴 manganelo.com、mangakakalot.com 链接 | 两域实测 000；代码正则只匹配 mangakakalot.gg/natomanga/mangabats | 元数据错误 + 用户旧链接识别失败（活跃站反而没列） | 漏掉 |
| P2-2 | P2 | `grabber/genztoon.go:43`、`grabber/registry.go:84-86` | 用新域名 genztoons.org | genzupdates.com 405 且 301→genztoons.org；`Test()` 精确 host | 新域名 URL 识别失败；旧链接可能仍靠重定向 | 漏掉 |
| P2-3 | P2 | `grabber/mangalib.go:27` | CDN 轮换 | 硬编码 `img2.imglib.info`，不带 Origin | CDN 换域名即全站图片 404 | 漏掉 |
| P2-4 | P2 | `grabber/registry.go:132-134` | — | mkissa.to 实测 DNS 死，mkissa.com 200 | `sites` 元数据指向死域名（代码按路径识别故功能仍在） | 漏掉 |
| P2-5 | P2 | 多处：`grabber/weebcentral.go:105-127`、`grabber/leercapitulo.go:87-108`、`grabber/mangahere.go:78-97`、`grabber/flamecomics.go:58-90`、`grabber/qimanga.go:76-113`、`grabber/bluesolo.go:69-83`、`grabber/inmanga.go:119-131` | 站点存在多 scanlator/多语言同名章 | 这些适配器无按章号去重（对比 baozimh `:168-276`、comix `:132/:160`、luascans `:85-131` 有去重） | 重复章节导致重复下载/覆盖，章节名冲突 | 漏掉 |
| P2-6 | P2 | `grabber/leercapitulo.go:160`、`grabber/mgeko.go:177`、`grabber/mangahere.go:167` | 下载任意章 | `Page.Number` 从 0 开始，其余适配器从 1 开始 | CBZ 内页码编排不统一（首张图为 0 号） | 漏掉 |
| P3-1 | P3 | `grabber/mgeko.go:107` | 用户给的是 `.../all-chapters/` URL | 无条件 `+= "/all-chapters/"` | 路径重复，请求 404 | 漏掉 |
| P3-2 | P3 | `grabber/tcb.go:89-115` | 不先调 `Test()` 直接 `FetchChapters()` | 依赖 `Test` 期间缓存的 `t.chaps` | 库调用者拿到空列表/错误；CLI 流程恰好安全 | 漏掉 |
| P3-3 | P3 | `cmd/root.go:169-173` | 适配器返回空章节 | 提示“language filter matched nothing” | 误导用户（真实原因可能是站点结构变化/被墙） | 漏掉 |
| P3-4 | P3 | `grabber/zaimanhua.go:74`、`grabber/mangak.go:42-44` | `notzaimanhua.com`/`xmangak.io` | `HasSuffix`/子串匹配 | 误识别，后续请求打到错误域名 | 漏掉 |
| P3-5 | P3 | `grabber/registry.go:32-35` | — | 9 域中 5×403、2×DNS 死、1 停放 | `plain-html-browser` 域名表陈旧（因 generic 但仍是误导元数据） | 漏掉 |
| P3-6 | P3 | `docs/p11-regression-matrix.md` | 阅读 P11 报告 | 4 个 native `FIXTURE_VERIFIED` 均为手写合成数据；文档称 native 图片重定向未验证，但 `downloader/fetch.go:81-93` 已为 native 默认套用 `http.ValidatePublicRedirect` | 覆盖率报告高估证据等级、低估已完成的安全修复 | **文档本身即缺陷** |

未发现 P0；未发现 FAILED 级（代码导致不可用）适配器。 [VERIFIED]
关于重定向：P11 声称的“native 图片重定向未经校验”**已不成立**——`downloader/fetch.go:78-93` 对不实现 `ValidateRedirect` 的适配器统一套 `http.ValidatePublicRedirect`（`http/request.go:54-94` 的默认策略），只有 generic profile 用更严的私有 host 策略（`grabber/generic.go:198`、`:587`）。 [VERIFIED]

## 8. 附录 A：现场探测（每站 1 次未认证 HEAD/GET 首页，2026-11-29）

| 域 | 结果 |
|---|---|
| baozimh.com | 403（CF） |
| renrensm.org | 200 |
| mycomic.com | 403（CF） |
| zaimanhua.com | 200 |
| weebcentral.com | 403（CF） |
| leercapitulo.co | 200（首测 000 为瞬时 DNS 失败） |
| mangak.io | 200 |
| natomanga.com / mangabats.com | 200 / 200（manganelo 实际可匹配域） |
| manganelo.com / mangakakalot.com | 000 / 000（死） |
| mgeko.cc | 200 |
| mangapark.page | 403 → mangapark1.com |
| guya.moe | 200 → guya.cubari.moe |
| vortexscans.org | 200 |
| bigsolo.org | 403（CF） |
| fmteam.fr | 200 |
| genzupdates.com | 405 → genztoons.org |
| hivetoons.org | 200 |
| kaynscan.org / kaynscans.com | 200 → kaynscans.com / 200 |
| en-hijala.com | 200 |
| mangaball.net | 200 → mangaball.com |
| mangataro.org | 200 |
| mangtto.com | 403（CF） |
| mangalib.me | 200 |
| mangadenizi.net | 200 |
| roliascan.com | 200 |
| sacachispa.site | 200 |
| team-shadowi.com | 403（CF） |
| taiyo.moe | 200 |
| stonescape.xyz | 200 |
| utoon.us | 200 → www.utoon.us/en/ |
| comix.to | 403（CF） |
| mkissa.to / mkissa.com | 000 / 200 |
| witchscans.com / witchtoons.net | 000 / 200 → drakecomic.net/?from=witchtoons |
| mangahere.cc | 200 → http://www.mangahere.cc/ |
| inmanga.com | 200 |
| mangadex.org | 405（活，拒 HEAD） |
| mangafire.to | 403（CF） |
| fanfox.net | 200 |
| flamecomics.xyz | 200 |
| qimanga.com | 200 |
| bluesolo.org | 200 |
| luacomic.org | 200 |
| projectsuki.com | 403（CF） |
| jestful.net | 200 |
| genztoons.org | 405（活） |
| keyoapp 14 域 | 见 §6 |

403 仅说明 curl 被边缘拦截，不构成浏览器模式适配器失败证据。 [PARTIAL]
