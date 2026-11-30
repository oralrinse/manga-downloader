# P12I — 测试质量审计（只读、独立复核）

- 审计对象：`H:\PersonalComputerSoftware\Code\repository\manga-downloader`，工作区 HEAD `35fbfa8`（2026-09-09），含未提交改动；下文所有 `文件:行` 均指**当前工作区**（审计在 `/tmp/p12i-repo` 的 `cp -a` 副本上执行，真实仓库零写入，除本文件）。
- 审计范围：测试质量（不是测试数量）。覆盖率复算、测试分类、假阳性风险、fixture 漂移、未覆盖错误分支、顺序依赖、抖动、fuzz。
- 判定标签：**VERIFIED**（我亲自复现/测量）、**PARTIAL**（部分复现或有口径限制）、**BLOCKED**（环境或权限受限）、**UNVERIFIED**（仅推断）、**FAILED**（尝试并证伪）。
- 未改动：业务代码、现有测试、配置、git 状态；未执行任何 `git reset/checkout/restore/clean`。

---

## 0. 结论摘要（TL;DR）

| # | 结论 | 标签 |
|---|---|---|
| 1 | 覆盖率复算 **38.0%**（`go tool cover -func` 口径），与 P11 文档自称的 38.0% 完全一致；**仓库里不存在 38.2% 这个数字**（`grep -rn "38\.2" docs/ *.md` 零命中） | VERIFIED |
| 2 | "239/242 个测试函数"两边都不对：实际 **240 个 `func Test` + 1 个 `func Fuzz`**。P11 写的 **241**（=240+1）是对的；242 是把两个 `fakeSite.Test()` 方法误计；239 是 `docs/p10-site-validation.md:317` 的站点表行号 | VERIFIED |
| 3 | 49 个原生 adapter 中，**只有 1 个（keyoapp）的 `FetchChapter`（章节→图片页解析）被任何测试执行过**；37/46 个 adapter 文件的 `FetchChapters` 与 `FetchChapter` **双双 0.0%** | VERIFIED |
| 4 | 全仓内联 HTML fixture 共 93 处、**合计 17,874 字节**、最大 2,643 字节、中位 **98 字节**、**≥4 KB 的 0 个**，且全仓**没有 `testdata/` 目录**——没有任何一份真实站点整页快照 | VERIFIED |
| 5 | Fuzz 只有 1 个目标且 **只 fuzz `profile.Parse`（gzip/JSON 配置包），HTML/JSON 章节解析器完全没有 fuzz**；20s 运行 PASS 但执行数在第 3 秒后归零（worker 停摆） | VERIFIED / PARTIAL |
| 6 | 顺序依赖与抖动：`-count=2 -shuffle=on` 全绿、grabber 连跑 9 轮全绿；但有 3 处 `time.Sleep`（最长 1.5s）在负载高的机器上是潜在抖动点 | VERIFIED / PARTIAL |
| 7 | 覆盖率没有被子"琐碎 getter"灌水（getter 大多 0%），真正撑起 38% 的是**registry/URL 匹配 + profile/catalog schema 校验 + 4 个家族的解析器**；风险在于最大的那块（37 个 adapter 的解析）根本没被测过 | VERIFIED |

一句话：**38.0% 是真的，但它测的是"配置与 4 个家族"，不是"49 个站点"。测试数量不是问题，测试的纵深是问题。**

---

## 1. 覆盖率独立复算

### 1.1 复算结果

在 `/tmp/p12i-repo`（副本）执行，profile 写到 `/tmp/p12i/cover.out`，未污染仓库：

```
go test ./... -count=1 -coverprofile=/tmp/p12i/cover.out      # 全绿
go tool cover -func=/tmp/p12i/cover.out | tail -1
total:  (statements)  38.0%
```

| 口径 | 结果 | 说明 |
|---|---|---|
| `go tool cover -func` 总计 | **38.0%** | 官方口径，**与 P11 一致** |
| 仅函数体内语句（我写的 AST 复现器） | 2505/6584 = **38.0468%** | `go tool cover -func` 的实现方式 |
| profile 原始全量 | 2560/7075 = **36.18%** | 差额 338 条语句在函数体外（包级 `var` 字面量，如 `grabber/registry.go:128-185` 的 adapter 表） |
| `-coverpkg=./...`（跨包合并） | **39.2%** | 默认 profile 只记"本包测试覆盖本包"，跨包调用被丢弃 |

**结论：38.2% 不成立，38.0% 成立。**（VERIFIED）
差异来源已定位：`docs/p11-final-report.md:22`、`:65`、`docs/testing.md:38`、`docs/fusion-progress.md:185` 全部写 38.0%；`239` 只出现在站点表行号；`38.2` 全仓无命中。

### 1.2 每包覆盖率（`go test ./... -cover`，本包测本包）

| 包 | 覆盖率 | 覆盖/语句 | 未覆盖语句占比 |
|---|---|---|---|
| `ranges` | 86.4% | 19/22 | — |
| `packer` | 83.6% | 133/159 | 1.7% |
| `downloader` | 83.3% | 65/78 | 0.9% |
| `packer/imgfmt` | 100% | 11/11 | — |
| `profile` | 74.8% | 247/330 | 5.5% |
| `catalog` | 71.8% | 338/471 | 8.8% |
| `http` | 45.1% | 92/204 | 7.4% |
| **`grabber`** | **34.4%** | **1494/4349** | **63.2%** |
| **`cmd`** | **16.6%** | **172/1039** | **19.2%** |
| `browser` | 0% | 0/292 | 6.5% |
| `tools/probe` | 0% | 0/84 | 1.9% |
| `tools/verify-cbz` | 0% | 0/46 | 1.0% |
| `main` | 0% | 0/1 | — |

（各包数字来自独立 `-cover` 运行，与合并 profile 的总量有 ±1% 的口径差。`internal/integration` 只有测试代码，无被测语句，不参与统计。）

**谁主导了未覆盖行**：`grabber` 2855 条（63.2%）+ `cmd` 867 条（19.2%）= **82.4%**。剩下 `browser` 292、`catalog` 133、`http` 112、`profile` 83、`tools` 130。

### 1.3 逐文件：0% 与 3–5% 的"僵尸覆盖"

0% 的文件只有 7 个：`browser/browser.go`(292)、`tools/probe/main.go`(84)、`tools/verify-cbz/main.go`(46)、`http/redirect.go`(23)、`http/get.go`(9)、`http/post.go`(9)、`main.go`(1)。

**但更危险的是 3–5% 的 21 个 adapter 文件**——它们只覆盖了 `Test()`（URL 识别，3 条语句），解析侧一条没跑：

`grabber/mangataro.go` 3/98 · `mkissa.go` 2/64 · `hijala.go` 3/82 · `mangaball.go` 3/79 · `utoon.go` 3/77 · `roliascan.go` 3/76 · `mangadex.go` 3/74 · `flamecomics.go` 3/68 · `mycomic.go` 5/112 · `jestful.go` 3/67 · `mangapark.go` 3/63 · `qimanga.go` 3/63 · `bigsolo.go` 3/62 · `mangitto.go` 3/61 · `bluesolo.go` 3/59 · `mangadenizi.go` 3/51 · `inmanga.go` 3/48 · `zaimanhua.go` 5/78 · `weebcentral.go` 4/59 · `genztoon.go` 4/58 · `leercapitulo.go` 4/52。

这 21 个文件合计 **1451 条语句、仅约 63 条被覆盖**，独占 grabber 未覆盖量的 **48.6%**。（VERIFIED）

`cmd` 侧的单文件黑洞：`cmd/profiles_store.go` **18/372 = 4.8%**（全仓最大单文件），`cmd/root.go` 61/268 = 22.8%，`cmd/catalog.go` 11/115、`cmd/profiles.go` 8/78、`cmd/status.go` 2/28、`cmd/sites.go` 2/20、`cmd/version.go` 1/13。

### 1.4 口径陷阱：跨包覆盖被默认 profile 吃掉

`http/redirect.go` 在自己的包口径下是 **0/23 = 0.0%**，但它并不是死代码：`downloader/fetch.go:90` 调用 `http.ValidatePublicRedirect(origin, target)`，`downloader/fetch_context_test.go:141 TestFetchChapterRejectsPrivateRedirect` 确实执行了它。实测：

```
go test ./downloader -coverpkg=./http -coverprofile=/tmp/p12i/dl_http.out
  http/redirect.go:24  ValidatePublicRedirect  61.1%
  http/redirect.go:55  originIsLoopback        80.0%
```

即：**"0% 覆盖"里至少有一部分是记账口径造成的假象**（跨包补齐 +1.2pp，38.0%→39.2%）。审计时若只看本包 profile，会把"别的包测过的代码"误判为死代码。（VERIFIED）

---

## 2. 全部测试函数的分类（240 Test + 1 Fuzz）

### 2.1 计数（推翻 239 / 242）

| 计数方式 | 结果 |
|---|---|
| `grep -rn "^func Test"` | 240 |
| AST 顶层 `FuncDecl`，名字 `Test*` 且签名 `func(*testing.T)` | **240** |
| AST 顶层 `FuncDecl`，名字 `Fuzz*` 且签名 `func(*testing.F)` | **1**（`profile/fuzz_test.go:11 FuzzParse`） |
| Benchmark / Example | 0 / 0 |
| 名字像测试但不是测试的方法 | 2：`downloader/fetch_context_test.go:24 func (f *fakeSite) Test() (bool, error)`、`packer/cbz_test.go:108 func (f *fakeSite) Test() (bool, error)` |

→ 241 = 240 + 1 是正确总数；242 多算了那两个 `fakeSite.Test` 方法；239 是站点表行号。（VERIFIED）

### 2.2 分类统计（AST 脚本遍历 240 个测试的函数体）

| 指标 | 计数 |
|---|---|
| **0 断言**的测试 | **0** |
| 1 个断言 | 53 |
| 2 个断言 | 77 |
| 3 个断言 | 39 |
| 4 个断言 | 27 |
| **≥5 个断言（实质性）** | **44**（5:18, 6:10, 7:5, 8:5, 10:3, 11:1, 12:1, 20:1） |
| 断言数 p25 / 中位 / p90 / max | 2 / 2 / 6 / 20 |
| 函数体语句数 min / p25 / 中位 / p90 / max | 2 / 6 / 9 / 20 / 62 |
| 函数体行数 min / 中位 / max | 5 / 22 / 121 |
| 使用 `httptest.NewServer` | **29**（12.1%） |
| 带内联 HTML fixture（>200B 字面量） | 9 |
| 使用 `time.Sleep` | 3 |
| 写文件 | 7 |
| 网络访问（真实域名） | 1（被 `P10_LIVE_FOOLSLIDE` 门控跳过） |
| `t.Run` 子测试总数 | 16 |
| **只检查 `err == nil` 的测试** | **0** |

目录分布：grabber 131、packer 24、profile 22、catalog 21、cmd 19、downloader 13、http 8、internal/integration 4、ranges 1。

**关于"纯构造/字段校验"**：没有一个测试"只 new 一个结构体然后比字段"到毫无意义的程度——53 个单断言测试绝大多数是**负向用例**（"非法输入必须被拒"），例如 `catalog/catalog_test.go:89/97/105/113/121` 的 5 个 schema 拒绝用例、`profile/load_test.go:61/68`。它们廉价但有效。真正"装饰性"的是另一类：**只验证 adapter 能否识别 URL**（见 §3）。

### 2.3 最实质的 12 个测试（质量标杆）

| 测试 | 断言 | 语句 |
|---|---|---|
| `internal/integration/p10_chain_test.go:231 TestProfileFullChainAllFamilies` | 20 | 62 |
| `grabber/astroisland_test.go:11 TestUnwrapDevalue` | 12 | 41 |
| `internal/integration/fusion_test.go:35 TestFixtureFullChain` | 11 | 50（httptest） |
| `cmd/root_test.go:97 TestRequestsBelowListedFloor` | 10 | 20 |
| `profile/bundle_invariants_test.go:15 TestEmbeddedBundleInvariants` | 10 | 34 |
| `profile/store_test.go:141 TestSaveLoadRoundTripAndBackup` | 10 | 26 |
| `grabber/generic_test.go:83 TestProfileAdapterMadara` | 8 | 23 |
| `grabber/generic_test.go:359 TestProfileAdapterFoolSlidePagesJSON` | 8 | 24 |
| `grabber/keyoapp_test.go:59 TestKeyoappFetchTitleAndChapters` | 8 | 22 |
| `grabber/sacachispa_test.go:7 TestSacachispaSeriesData` | 8 | 20 |
| `profile/store_test.go:222 TestActiveUsesStoreOverride` | 8 | 20 |
| `catalog/store_test.go:99 TestStoreRollback` | 7 | 22 |

`internal/integration`（4 个测试）是**唯一**把"fixture 站 → FetchChapters → downloader → packer → zip 校验"整条链跑通的测试，这 4 个测试的价值高于其余 200+ 个。（VERIFIED）

### 2.4 最弱的 14 个（1 断言、≤4 语句）

`cmd/output_dir_test.go:22 TestEnsureOutputDirEmptyIsNoop`(2) · `grabber/mangahere_test.go:37 TestUnpackMangahereImageURLError`(2) · `cmd/root_test.go:14 TestTruncateStringCountsRunesNotBytes`(3) · `grabber/astroisland_test.go:105 TestExtractAstroIslandPropsMissingMarker`(3) · `grabber/convert_test.go:59 TestConvertFormatsHasIsNilSafe`(3) · `grabber/mangadenizi_scramble_test.go:146 TestDescrambleMangadeniziImage_UnsupportedMethod`(3) · `packer/cbz_test.go:34 TestArchiveCBZNoFiles`(3) · `packer/convert_test.go:132 TestFlattenAlphaPreservesOpaqueImage`(3) · `packer/raw_test.go:81 TestSaveRawNoFiles`(3) · `profile/load_test.go:61 TestParseRejectsUnknownField`(3) · `profile/load_test.go:68 TestParseRejectsTrailingData`(3) · `catalog/catalog_test.go:89/97/105/113/121`(4 each) · `grabber/registry_test.go:116 TestAdaptersReturnsCopy`(1)。

单独看这些不算错（负向用例本就短），问题在于**它们是某些模块仅有的测试**（如 `packer/cbz.go` 的错误路径只有 `TestArchiveCBZNoFiles` 一条）。

---

## 3. Mock 过度使用与假阳性风险

### 3.1 没有"只断言 HTTP 200"或"只断言 err == nil"的测试

分类器扫描结果：`only_err_nil = 0`，断言 200 的测试 0 个（`w.WriteHeader(http.StatusOK)` 只出现在 fixture 的 handler 里，不在断言里）。**这类最粗暴的假阳性在本仓库不存在。**（VERIFIED）

### 3.2 真正的假阳性来源：只测 URL 识别的 16 个测试

`Test()` 方法只做域名正则匹配（3 条语句）。16 个测试（≤2 断言、无 httptest、只调 `.Test()`）以此为准一 criterion，其中 14 个名字直接叫 `TestXxxTest`：

`grabber/hivetoons_test.go:7 TestHivetoonsTest` · `grabber/guya_test.go:33 TestGuyaTest` · `grabber/comix_test.go:58 TestComixTest` · `grabber/mangahere_test.go:43 TestMangahereTest` · `grabber/vortexscans_test.go:7 TestVortexscansTest` · `grabber/witchtoons_test.go` · `grabber/taiyo_test.go` · `grabber/utoon_test.go` …

这些测试名会让读者以为"这个站点被覆盖了"，实际只证明了"URL 能落到这个 adapter"。**一个站点最可能出的 bug（选择器失效、分页错、图片 URL 拼错）它一个都抓不到。**

### 3.3 量化：49 个原生 adapter，解析侧几乎裸奔

| 指标 | 数值 |
|---|---|
| registry 中 adapter 总数 / native | 53 / **49**（`plain-html`、`tcb` 是仅有的 2 个无 domains 的 domain-agnostic adapter） |
| 声明域名去重数 | 83 |
| 定义了 `FetchChapters` 的 adapter 文件 | 46 |
| **`FetchChapters` 与 `FetchChapter` 双双 0.0% 的** | **37 / 46 = 80%** |
| 章节解析有任何覆盖的 | 9：`astroisland`(FC 90%)、`atsumaru`(86%)、`generic`(78/84%)、`keyoapp`(81/81%)、`mangak`(82%)、`manganelo`(86%)、`plainhtml`(96%)、`rsccomic`(42%)、`tcb`(85%) |
| **`FetchChapter`（章节页→图片）被任何测试执行过的原生 adapter** | **1 个：`keyoapp`（81.1%）** |

即：**49 个站点里，48 个的"从章节页抠图片 URL"这条最关键、最容易随站点改版失效的代码路径，一次都没被执行过。**（VERIFIED，`go tool cover -func` 逐函数统计）

### 3.4 fixture 规模：全部是玩具片段，没有一份真实整页

| 指标 | 数值 |
|---|---|
| 内联 HTML 字面量（≥20B，含标签） | **93 处** |
| 总字节数 | **17,874 B（≈17 KB）** |
| 最大单份 | **2,643 B**（`grabber/manganelo_test.go:26`） |
| 中位数 | **98 B** |
| ≥4 KB 的 | **0** |
| `testdata/` 目录 | **不存在**（`find . -type d -name testdata` 为空） |

对比：一个真实的 Madara 主题连载页通常 200–600 KB、含上百个 DOM 节点、内联 state、懒加载占位符、脚本噪声。仓库里最大的一份 fixture 只有 2.6 KB。

**所以"grabber 测试解析真实整页 fixture"的数量是 0，玩具片段是 9 个测试 / 93 处（其余是更小的零散片段）。**（VERIFIED）

唯一的补偿是 `internal/integration` 的 4 个家族（madara / mangareader / mangathemesia / foolslide）+ `grabber/generic_test.go` 的 `fixtureServer`——它们结构上是"忠实的小页"（含重复章节去重、分页、`data-src` 懒加载），这是本仓库最好的那部分测试。但仍是小页，且只覆盖 4 个家族。

---

## 4. Fixture–逻辑漂移（4 个实例 + 1 个系统性判断）

判定方法：把每个测试 HTML fixture 里的 `class`/`id` token 抽出来，逐个对照**全仓非测试 `.go` 文件**。93 处 fixture 共 81 个 token，**19 个在生产代码里从未出现**——即"fixture 里有、代码永远不读"的标记。

| # | 位置 | 证据 | 性质 |
|---|---|---|---|
| 1 | `grabber/tcb_test.go:15 volumeGroupedChaptersHTML` | fixture 1025 B / 15 个 class-id token，其中 **9 个生产代码从不读取**：`page-content-listing`、`listing-chapters_wrap`、`cols-1`、`show-more`、`main`、`version-chap`、`volumns`、`has-child`、`sub-chap`、`sub-chap-list`。而 `grabber/tcb.go:60` 只有一行 `t.chaps = body.Find("li.wp-manga-chapter")` | **漂移**：注释宣称"mimics…groups chapters under Volume N wrappers"，但代码/断言完全不读 volume 结构。把 fixture 换成一串扁平的 `<li class="wp-manga-chapter">`，测试照样通过。 |
| 2 | `grabber/keyoapp_test.go:12 keyoappSeriesHTML` | fixture 里的 `<span class="text-xs">2024-03-01</span>`（日期）与 `<img alt="Coin">` 从未被读；`grabber/keyoapp.go:134` 只取 `.text-sm`，`:141` 只取 `a[href]` | **漂移（轻度）**：装饰性标记，制造"日期解析也被测了"的错觉。 |
| 3 | `grabber/utoon_test.go:32` | fixture 含 `id="mangaverse-load-more-js-extra"`，该 id 在全仓非测试代码中 **0 次出现** | **漂移**：fixture 里的脚本容器是死标记，说明测试是照抄页面片段而非照抄解析器需求。 |
| 4 | `grabber/astroisland_test.go:117` | fixture 含 `id="trending"`，生产代码从不查询 | 同上 |

**系统性判断**：这些漂移的共同根因不是"改代码忘改测试"，而是**从来没有采集过真实页面**——fixture 是手写想象出来的"看起来像"的 HTML（VERIFIED：无 `testdata/`、无 `*.html`/`*.json` 存档、最大 2.6 KB）。手写 fixture 会**同时多写（代码不读的标记）和少写（真实页面的嵌套/噪声/边界）**，前者制造虚假的"真实感"，后者让测试在真实页面上失效。

另一个"伪漂移"值得记录：`http/redirect.go` 在本包 profile 里 0%，但被 `downloader` 测试实际执行到 61.1%（§1.4）。**不做跨包复算就会把"有测试"误判成"无测试"**。

---

## 5. 6 个最复杂函数的未覆盖错误分支

以下每条的"未覆盖"均取自 `/tmp/p12i/cover.out`（本包口径），行号为工作区当前行号，条件文字为原文引用。

### 5.1 `grabber/plainhtml.go:464 FetchChapter` — **0.0%**（连带 `:482 chapterFromDoc` 0.0%、`:493-501` 循环 0.0%）

这是全仓"最被信任的解析器"（`plainhtml.go` 整文件 82.5%），但它的章节装配部分一条没跑：

- `grabber/plainhtml.go:469 if err != nil { return nil, err }` —— 抓取失败无测试
- `grabber/plainhtml.go:474 if err != nil { return nil, err }` —— goquery 解析失败无测试
- `grabber/plainhtml.go:494 if img == "" {` —— 空图片 URL 的跳过逻辑（`color.Yellow("page %d of %s has no URL to fetch from 😕 (will be ignored)")`）无测试，**如果哪天这行改成报错，测试不会红**
- `grabber/plainhtml.go:499 if !strings.HasPrefix(img, "http") { img = m.BaseUrl() + img }` —— **相对图片 URL 补全无测试**。这是最经典的站点改版 bug（图片变成 `//cdn/...` 或 `/img/1.jpg`），测试完全抓不到；而且这里用的是 `m.BaseUrl()` 裸拼，和 `resolveURL`（`:448`）的语义不同，属于**已被怀疑但未验证的一致性风险**。

### 5.2 `grabber/generic.go:249 ProfileAdapter.FetchChapter` — 84.3%

- `grabber/generic.go:251 if !ok { return nil, fmt.Errorf("profile %s: unexpected chapter type %T", a.prof.ID, f) }` —— 类型不匹配无测试
- `grabber/generic.go:273 if raw == "" { raw = strings.TrimSpace(s.Text()) }` —— 分页链接用文本而非属性的 fallback 无测试
- `grabber/generic.go:277 if err != nil || seen[u] { return true }` —— 分页 URL 去重/非法 URL 跳过（`return true` 继续）无测试
- `grabber/generic.go:290 if len(urls) >= a.prof.Limits.MaxImages { return false }` —— **`MaxImages` 上限无测试**（limit 是安全/DoS 边界）
- `grabber/generic.go:311 if len(urls) == 0 { return nil, fmt.Errorf("profile %s: no page images found", a.prof.ID) }` —— 空图片集无测试

### 5.3 `packer/cbz.go:34 ArchiveCBZ` — 73.2%

该函数有 9 个错误返回，**8 个未覆盖**：

- `packer/cbz.go:41 if err != nil { return err }`（`os.CreateTemp` 失败）
- `packer/cbz.go:62 if err != nil { return err }`（`zip.Writer.Create` 失败）
- `packer/cbz.go:65 if _, err = f.Write(file.Data); err != nil { return err }`（磁盘满）
- `packer/cbz.go:70 if err = w.Close(); err != nil`、`:75 tmp.Sync()`、`:78 tmp.Chmod(0666)`、`:81 tmp.Close()` —— 落盘四个步骤全无测试
- `packer/cbz.go:92 if _, statErr := os.Lstat(filename); statErr == nil { return &os.PathError{Op:"open", Path:filename, Err:fs.ErrExist} }` —— **"不覆盖已有文件"的硬链接 fallback 分支无测试**（这条正是 A 系列里最容易被误改的语义）
- `packer/cbz.go:95 if renameErr := os.Rename(tmpName, filename); renameErr != nil` —— 无测试

现有测试只有 `packer/cbz_test.go:34 TestArchiveCBZNoFiles`（空输入立即返回）+ 正向打包断言。**"atomic publish" 这套逻辑（temp→sync→chmod→link→rename）在测试里只走了成功路径。**

### 5.4 `http/dial.go:27 safeDialContext` — 62.5%

DNS-rebinding 防线（A24）的核心循环完全未覆盖：

- `http/dial.go:42 if err != nil { return nil, err }`（`LookupIPAddr` 失败）
- `http/dial.go:50 conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(candidate.IP.String(), port))` / `:51 if err == nil { return conn, nil }` —— **逐个候选 IP 拨号的成功路径无测试**
- `http/dial.go:54 lastErr = err` / `:55 if ctx.Err() != nil { break }` / `:59 if lastErr != nil { return nil, lastErr }` —— "第一个 A 记录超时、第二个可用"的重试无测试

原因很清楚：三个测试分别用**字面量私有 IP**（`:54`）、**localhost**（`:64`，全被 `blockedIP` 跳过，落到 `:62` "no public address"）、**字面量 loopback**（`:76`，`:34` 直接返回）。**没有任何测试让一个非字面量主机名解析出多个公网 IP 并完成拨号**。一个把"跳过被拒 IP 后继续尝试"改成"遇到第一个被拒就整体失败"的回归，现有测试全绿。

### 5.5 `downloader/fetch.go:41 FetchChapterContext` — 81.1%（跨包 84.9%）

- `downloader/fetch.go:58 case <-ctx.Done(): break launch` —— **启动阶段就被取消无测试**（现有取消测试是在下载中途取消）
- `downloader/fetch.go:120 if ctxErr := ctx.Err(); ctxErr != nil { return nil, ctxErr }` / `:131` —— 收尾阶段判定取消无测试
- `downloader/fetch.go:137 if res[i] == nil { return false }` / `:140 if res[j] == nil { return true }` —— 结果排序里的 nil 防护无测试
- `downloader/fetch.go:147 if f == nil { return nil, errors.New("chapter download is incomplete") }` —— **"章节下载不完整"这条完整性错误无测试**，而它正是防止产出缺页 CBZ 的最后一道闸
- `downloader/fetch.go:179 if ctxErr := params.GetContext().Err(); ctxErr != nil` / `:184 case <-params.GetContext().Done()` —— `FetchFile` 的取消路径无测试

### 5.6 `catalog/schema.go:198 validate` — 78.8%（99 语句，全仓第二大函数）

21 条语句未覆盖，且**全是安全/完整性边界**：

- `catalog/schema.go:202 if len(c.Sites) > maxSites`、`:205 maxRules`、`:208 maxRepos` —— **三个数量上限一条没测**（DoS 边界）
- `catalog/schema.go:214 if c.Source.Rules != 0 && c.Source.Rules != len(c.Rules)`、`:217 Repos` —— **声明数与实际数不一致的探测无测试**（这是"目录被截断"的关键检测）
- `catalog/schema.go:220 if c.Source.DBSHA256 != "" && !isHexSHA256(...)` —— 摘要格式校验无测试
- `catalog/schema.go:281 if s.HTTPStatus != nil && (*s.HTTPStatus < 100 || *s.HTTPStatus > maxHTTPCode)` —— 非法 HTTP 码无测试
- `catalog/schema.go:303 if _, dup := ruleIDs[r.ID]; dup` —— **重复 rule id 无测试**
- `catalog/schema.go:310 if r.Count < 0` —— 负计数无测试
- `catalog/schema.go:158 if strings.ContainsAny(d, "/:@ \t") || strings.HasPrefix(d, ".")` / `:161 if strings.ToLower(d) != d` —— 非法/大写域名无测试
- `catalog/schema.go:132 if raw == "" { return "", fmt.Errorf("empty url") }`、`:135 len(raw) > maxURLLen`、`:139 url.Parse`、`:145 u.Host == ""` —— `validateURL` 的 4 个错误分支全未覆盖

同类问题（第 7 个高复杂度函数，顺带记录）：`profile/profile.go:152 Validate` **69.2%**，未覆盖包括 `:200 if p.Limits.AllowPrivateHosts && (p.AuthorizationStatus != AuthTestFixture || ...)`（**"允许私有主机"的安全约束**）、`:212 search_path must be a relative path`（**路径穿越防护**）、`:222/:225/:234/:237` 的 limits 上下界、`:162 need 1-16 domains`、`:171 duplicate domain`、`:184 license is required`。

**结论（VERIFIED）**：这些不是"边角料"，而是**安全边界（私有地址、上限、重复 ID、路径穿越）和完整性错误（缺页、不完整章节、不覆盖已有文件）**。它们恰好是"测试覆盖率数字涨不上去、但一旦出事最贵"的那部分。

---

## 6. 测试污染与顺序依赖

| 检查 | 结果 | 标签 |
|---|---|---|
| `go test ./... -count=2 -shuffle=on` | **exit 0**，10 个包全 ok，无 FAIL/panic（日志 `/tmp/p12i/shuffle.log`） | VERIFIED |
| shuffle 是否真的生效 | 生效：`go test ./grabber -shuffle=on -v` 打印 `-test.shuffle 1795937275851920873`；`./...` 那次未记录 seed（未加 `-v`） | PARTIAL |
| 包级可变状态 | 没有任何测试调用 `http.SetUserAgent/SetCookie`、`http.SetProxy`、`browser.SetVisible/SetSettle`（grep 零命中）——这几个全局 setter 也因此 0% 覆盖 | VERIFIED |
| `os.Setenv` / `t.Setenv` | 仅 1 处：`profile/store_test.go:231 t.Setenv("MANGA_DOWNLOADER_PROFILE_STORE", path)`，由 `t.Setenv` 自动还原，安全 | VERIFIED |
| 硬编码绝对路径 | `profile/store_test.go:47/69/79/89` 用 `"/tmp/store.json"`，但 `Overlay.Apply(base, path)`（`profile/store.go:140`）只把 path 存进 `out.OverlayPath`，**不写盘**——不构成污染，只是可读性问题 | VERIFIED |
| 固定临时路径写入 | 7 个测试写文件，全部用 `t.TempDir()`（`tmpdir` 标记） | VERIFIED |
| 环境门控的测试 | 1 个：`grabber/foolslide_live_test.go:22 t.Skip("set P10_LIVE_FOOLSLIDE=1 to run the live structure-only check")`；默认跳过，`TestAdapterConstructors` 会调用所有 adapter 的 `Test()`，但只要求"不 panic"，网络失败被容忍 | VERIFIED |

**顺序依赖结论**：没有发现真实的顺序依赖或状态泄漏。（VERIFIED）

---

## 7. 抖动（flake）

| 实验 | 结果 |
|---|---|
| grabber 包 `-count=3` × 3 轮（共 9 次迭代） | 全部 ok，耗时 8.740s / 9.266s / 7.874s，无 FAIL（日志 `/tmp/p12i/flake.log`） |
| 全仓 `-count=2 -shuffle=on` | 全绿 |
| `time.Sleep` 使用点 | 3 处：`cmd/search_test.go:73`（200ms）、`http/bytes_test.go:35`（300ms）、**`grabber/generic_test.go:230`（1500ms）** |

风险点：`grabber/generic_test.go:230` 是超时类测试（fixture 故意 hang 1.5s），断言依赖"客户端超时先于服务端响应"。在 CI 负载高、GC 停顿长时有 flake 可能；200/300ms 的两处同理但窗口更宽。**本次未复现任何抖动**（PARTIAL：9 轮样本不足以证明稳定，但足以排除高频 flake）。

---

## 8. Fuzz 覆盖

**唯一 fuzz 目标**：`profile/fuzz_test.go:11 FuzzParse`。

- **fuzz 的对象**：`profile.Parse(data []byte)` —— profile bundle 的 gzip/JSON 解析与校验（`profile/load.go:53`）。
- **种子语料**：4 个显式 seed（合法 bundle、`{}`、`"not gzip"`、`{"schema_version":1}`），无 `testdata/fuzz` 目录、无持久化语料文件——**fuzz 发现的崩溃不会留下回归用例**。
- **不变量**：解析成功时断言 `set != nil`；对每个 profile 断言"enabled 必须已授权/已验证"（`f.Fatalf("enabled without authorization: %s", p.ID)`）。
- **运行结果**：`go test ./profile -run=NONE -fuzz=FuzzParse -fuzztime=20s` →

  ```
  fuzz: elapsed: 0s, gathering baseline coverage: 231/231 completed, now fuzzing with 8 workers
  fuzz: elapsed: 3s, execs: 148140 (49378/sec), new interesting: 2 (total: 233)
  fuzz: elapsed: 6s / 9s / ... / 21s, execs: 148140 (0/sec)
  PASS   ok  github.com/elboletaire/manga-downloader/profile  21.096s
  ```

  **PASS，无 crash**；但**第 3 秒后执行数不再增长**（0/sec 持续 18s）——8 个 worker 卡住，实际有效 fuzz 时间约 3 秒。这是 fuzz 基础设施的观察项，不是失败。（VERIFIED / PARTIAL）

**HTML/JSON 章节解析器有没有被 fuzz？——没有。**（明确回答）
`grabber` 包 0 个 fuzz 目标：`getPlainHTMLImageURL`（`grabber/plainhtml.go:513`，87 条语句的正则+DOM 混合解析）、`unpackDeanEdwards`/`unpackMangahereImageURL`（`grabber/mangahere.go:229/189`，执行站点 JS 的解析器）、`extractPageManifest`（`grabber/generic.go:368`）、`unwrapDevalue`（`grabber/astroisland.go:264`）、`descrambleMangadeniziImage`（`grabber/mangadenizi_scramble.go:50`）全部**只靠表驱动单测**（输入是手写的 3–12 个样本），没有任何 fuzz。**风险最高的代码（解析不受信任的 HTML/JS）恰恰是唯一没有 fuzz 的那块**，而唯一有 fuzz 的 `profile.Parse` 处理的是本地配置文件。

---

## 9. 覆盖率是否被"无意义代码"撑起？

对照 `grabber` 解析函数 vs `profile` 校验函数的覆盖结构：

| 类别 | 覆盖情况 | 判断 |
|---|---|---|
| 平凡 getter/setter | `grabber/site.go` 的 `GetFormat/GetRetries/GetConvertImages/SetMaxConcurrency` 等 **0.0%**；`http/session.go:29 SetUserAgent`、`:37 SetCookie`、`http/proxy.go:20 SetProxy` 0.0% | **没有灌水**——getter 基本没测 |
| registry / URL 匹配 | `grabber/registry.go` 60/60 = **100%**；50 个 `Test()` 里 32 个 100% | 覆盖率高但价值低（3 语句/个），合计仅约 100 条语句 |
| profile 校验 | `profile` 74.8%（247/330）：`Validate` 69.2%、`validate` 69.2%、`ValidateBundle` 89.5%、`Normalized` 100% | **覆盖的主体是结构体字段校验/枚举合法性**，不是解析 |
| catalog 校验 | `catalog` 71.8%：`schema.go` 128/178 = 71.9%（`validate` 78.8%）、`query.go` 65/94 | 同上 |
| 真正的解析逻辑 | `grabber` 34.4%：`getPlainHTMLImageURL` 100%、`parseChapterNumber` 88.9%、`unpackFanfoxImages` 85.7%、`mangahere` 解包 84.2%；但 `FetchChapter` 全军覆没 | **只有"纯函数式小解析器"被测，"取回+装配"的链路没测** |
| 整块业务 | `cmd` 16.6%、`browser` 0%、`cmd/profiles_store.go` 4.8% | 完全未测 |

**结论（VERIFIED）**：38.0% 不是被 getter 或空壳撑起来的（getter 大多 0%），而是由 **① registry/URL 匹配（高但廉价）② profile/catalog 的 schema 校验（真代码，但只覆盖合法/非法枚举）③ 少数几个家族的纯函数解析器** 三块构成。**数字本身诚实，但它掩盖了"49 个站点里 48 个的解析链路从未被执行"这个事实**——因为 `grabber` 的分母里，adapter 的 `FetchChapter` 占了大头却全是 0。

对比一句话：`profile` 用 74.8% 覆盖证明了"配置校验很扎实"；`grabber` 的 34.4% 里，真正在测"网页→章节→图片"的只有 `keyoapp` 一个站点。

---

## 10. 排名：看起来在测、实际抓不到它声称要抓的 bug

按"严重性 × 发生概率"排序：

| 排名 | 测试 | 它声称覆盖的 | 实际抓不到的 bug |
|---|---|---|---|
| 1 | `grabber/hivetoons_test.go:7 TestHivetoonsTest`（同类 14 个 `TestXxxTest`，如 `guya_test.go:33`、`comix_test.go:58`、`mangahere_test.go:43`） | "Hivetoons adapter 有测试" | 该站点选择器失效、分页错、图片 URL 拼错——一个都抓不到，只证明了域名正则 |
| 2 | `grabber/plainhtml_test.go` 全套（`TestGetPlainHTMLImageURL` 100%） | "最通用的 HTML adapter 解析已测" | `grabber/plainhtml.go:464 FetchChapter` / `:482 chapterFromDoc` **0%**：相对图片 URL 补全（`:499`）、空 URL 跳过（`:494`）任何回归都静默通过 |
| 3 | `packer/cbz_test.go:34 TestArchiveCBZNoFiles` + 正向用例 | "CBZ 打包已测" | `packer/cbz.go:34 ArchiveCBZ` 的 8 个错误返回全未覆盖：磁盘满、sync 失败、**不覆盖已有文件的 `os.Link`→`Lstat`→`Rename` fallback（`:85-97`）** |
| 4 | `http/dial_test.go:64 TestSafeDialContextRejectsLocalhostName` | "DNS-rebinding 防线（A24）已测" | `http/dial.go:46-61` 的多候选 IP 拨号循环从未执行；"第一个 IP 挂、第二个可用"的场景无测试；任何 goto-first 的回归都过 |
| 5 | `grabber/tcb_test.go`（`volumeGroupedChaptersHTML`） | "Madara volume 分组解析已测" | 代码只读 `li.wp-manga-chapter`（`grabber/tcb.go:60`），fixture 里 9 个 volume 结构 class 从不被读；volume 语义的任何变化都无感 |
| 6 | `catalog/catalog_test.go:89-121` 5 个 schema 拒绝用例 | "catalog schema 校验已测" | `catalog/schema.go:198 validate` 的数量上限（`:202/:205/:208`）、`source.rules` 计数不一致（`:214`）、重复 rule id（`:303`）、负计数（`:310`）全未测 |
| 7 | `profile/load_test.go:61/68` | "profile 解析会拒绝坏输入" | 只覆盖 2 个拒绝分支；`profile/profile.go:200 allow_private_hosts` 的安全约束、`:212 search_path` 路径穿越防护未覆盖 |
| 8 | `cmd/*` 的 19 个测试（`cmd` 16.6%） | "CLI 有测试" | `cmd/profiles_store.go`（372 语句，**4.8%**）= 信任库/profile 库的安装、备份、恢复、证据哈希、`verifyProfile` 全未测；`cmd/root.go:89 Run`（170 语句）**0%** |
| 9 | `grabber/registry_test.go:116 TestAdaptersReturnsCopy` | "registry 返回副本" | 唯一断言是 `len(Adapters()) != len(wantAdapterOrder)` 之类；不验证副本隔离性 |
| 10 | `browser` 包（0% / 292 语句） | 无 | 5 个依赖浏览器的 adapter（mkissa、mangafire、comix、leercapitulo、plainhtmlbrowser）的取页逻辑全部未执行；`browser/browser.go` 甚至没有编译期构建标签区分，只是没测 |
| 11 | `downloader/fetch_test.go` 系列（83.3%） | "下载完整性已测" | `downloader/fetch.go:147 errors.New("chapter download is incomplete")` 未覆盖；启动前取消（`:58`）、收尾取消（`:120/:131`）未覆盖 |
| 12 | `internal/integration`（质量最高） | "全链路已测" | 只覆盖 4 个 family 且 fixture 是小页；49 个原生站点无一进入该链路 |

---

## 11. 复现命令（全部在副本中执行，未污染仓库）

```bash
# 0. 副本
cp -a /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader /tmp/p12i-repo

# 1. 覆盖率（本包口径）
cd /tmp/p12i-repo && PATH=$PATH:/home/larva/.local/go/bin \
  go test ./... -count=1 -coverprofile=/tmp/p12i/cover.out
PATH=$PATH:/home/larva/.local/go/bin go tool cover -func=/tmp/p12i/cover.out | tail -1   # 38.0%
go test ./... -cover                                                                       # 每包

# 1b. 跨包口径
go test ./... -count=1 -coverpkg=./... -coverprofile=/tmp/p12i/cover_all.out             # 39.2%

# 2/3. 分类与逐函数
#   /tmp/p12i/classify  (AST 分类器，输出 tests.json)
#   /tmp/p12i/bigfunc   (按函数聚合 coverprofile)
#   /tmp/p12i/uncovered.py /tmp/p12i/cover.out grabber/plainhtml.go

# 6. 顺序
go test ./... -count=2 -shuffle=on

# 7. 抖动
for i in 1 2 3; do go test ./grabber -count=3; done

# 8. fuzz
go test ./profile -run=NONE -fuzz=FuzzParse -fuzztime=20s
```

辅助脚本（内容速览，便于复查）：`/tmp/p12i/classify/main.go`（AST 分类器：断言数/语句数/httptest/写文件/sleep/tmpdir/子测试）、`/tmp/p12i/covcheck/main.go`（复现 `-func` 只算函数内语句的口径）、`/tmp/p12i/perfile.py`（逐文件聚合）、`/tmp/p12i/dedup.py`（跨包 profile 去重取 max）、`/tmp/p12i/uncovered.py`（打印某文件的未覆盖块及源码片段）、`/tmp/p12i/fixtures.py`（fixture class/id 与生产代码比对）。

---

## 12. 判定标签汇总

| 结论 | 标签 |
|---|---|
| 覆盖率 38.0%，与 P11 一致；38.2% 不存在 | VERIFIED |
| 240 Test + 1 Fuzz（241），242/239 均误 | VERIFIED |
| 每包覆盖率与逐文件 3–5% adapter 分布 | VERIFIED |
| 默认 profile 漏记跨包覆盖（38.0→39.2） | VERIFIED |
| 分类统计（断言分布、httptest 29、fixture 93/17.8KB、0 个 err-only） | VERIFIED |
| 37/46 adapter 章节函数 0%；仅 keyoapp 的 FetchChapter 被执行 | VERIFIED |
| 4 个 fixture 漂移实例（tcb/keyoapp/utoon/astroisland） | VERIFIED |
| 6 个复杂函数的未覆盖错误分支逐条引用 | VERIFIED |
| 无顺序依赖、无状态泄漏、无固定临时路径写入 | VERIFIED |
| 9 轮 grabber 无抖动；3 处 sleep 为潜在风险 | VERIFIED / PARTIAL（样本有限） |
| Fuzz 仅覆盖 profile.Parse，HTML 解析 0 fuzz | VERIFIED |
| 20s fuzz PASS 但第 3 秒后 worker 停摆 | PARTIAL（现象确证，成因未查明） |
| 覆盖率未被 getter 灌水，主体是校验+registry+少数解析器 | VERIFIED |
| `browser` 包为何 0%（无测试 vs 构建标签排除） | VERIFIED：无构建标签，单纯没有测试 |
| 真实站点上这些测试是否有效 | UNVERIFIED（无网络探测，超出本审计范围） |
