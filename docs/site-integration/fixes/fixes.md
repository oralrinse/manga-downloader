# 修复记录（错误驱动）

每条修复都对应一次真实站点失败。格式：现象 → 复现 → 源码位置 → 根因 → 修复 → 验证 → 回归。

---

## FIX-01 Projectsuki 章节目录正则拒绝 `Ch.` 形式（E08）

- **站点**：`https://projectsuki.com/book/159270`（Projectsuki）
- **步骤**：chapters
- **错误码**：E08
- **实况**：`manga-downloader -o … -l en https://projectsuki.com/book/159270 51`
  退出码 1，输出 `No chapters found for the specified ranges`；但 `tools/site-probe` 在同一页面解析出 148 章。
- **实际响应**：该作品最新章节链接文本为 `Vol 2, Ch. 51 - S2 START`。
- **源码**：`grabber/projectsuki.go`（修改前 `projectsukiChapterNumRe = regexp.MustCompile("Chapter\\s+([\\d.]+)")`）。
- **根因**：适配器只接受 `Chapter 884` 形式；带卷号的条目使用 `Ch.` 缩写，正则不匹配。
  `parseChapters` 对每个不匹配的条目记录一个错误并 `return`，于是**整个章节列表变空**。
  失败形态是“静默截断 + 退出码 1”，不是崩溃，因此很容易被当成站点问题。
- **修复**：`(?i)(?:chapter|ch\.?)\s*([\d.]+)`，并加注释记录发现日期与站点。
- **测试**：`grabber/projectsuki_test.go::TestProjectsukiChapterNumRe` 新增
  `"Vol 2, Ch. 51 - S2 START"→51`、`"Ch. 7"→7`、`"CH 12.5 - Extra"→12.5`，
  负例 `"Volume 2 only"`、`"Chapter without number"`。
- **验证**：`go test ./grabber/ -run TestProjectsuki -count=1` → PASS。
- **端到端复核**：同一 URL 第 51 章 → 退出码 0，CBZ 5,074,808 B，`verify-cbz` OK，
  sha256 `0a30d66672fc11d47b558e4c8271a82923dd5aeb6c555a6577af9755abe24bce`。
- **回归**：见 `regression.md`（Projectsuki 已列入常规回归集）。

---

## FIX-02 拒绝“下载全部”提示时退出码为 0（E17）

- **站点**：任意站点（`cmd/root.go`，通用路径）
- **步骤**：确认提示
- **错误码**：E17
- **实况**：`manga-downloader -o /tmp/zm -l zh https://manhua.zaimanhua.com/details/73103`（未给章节范围）
  弹出 `Do you want to download all 3 chapters? [y/N]`，回答 no 后输出 `Canceled by user`，**退出码 0**，输出目录为空。
  非交互脚本（stdin 非 TTY）走同一分支，于是“什么都没下载”被报告成成功。
- **源码**：`cmd/root.go` 提示分支（原 `return exitOK`）。
- **根因**：P13-M1 把“成功”定义为“0 = 请求的章节全部下载成功”，但取消分支沿用了旧语义。
- **修复**：`return exitInterrupt`（130），提示语改为 `Canceled by user; nothing was downloaded`。
- **测试**：`cmd/exitcode_test.go::TestRunRootDeclinedPromptIsInterrupt`（stdin 非 TTY ⇒ 130，且不产出 CBZ）。
- **验证**：`go test ./cmd/ -run TestRunRootDeclinedPromptIsInterrupt -count=1` → PASS。
- **注意**：SIGINT 仍是 130；二者都是“用户主动中断”，与 3（部分成功）区分开。

---

## FIX-03 MangaReader 选择器与真实规则不符（D-44）

- **站点**：`https://rokaricomics.com/manga/ugly-wife/`（MangaReader 家族，Profile 自动匹配）
- **步骤**：chapters + chapter
- **错误码**：E08 / E11
- **实况**：修复前用 `.chapter-list li, .listing-chapters_wrap li` 解析该站，章节数为 **0**；
  图片选择器 `.reading-content img` 同样为空。
- **根因**：Go 里的 selector 与上游真实规则不一致。168/170 个 MangaReader 规则来自 Kotatsu
  `MangaReaderParser.kt:175 #chapterlist > ul > li`、`:303 div#readerarea img`；
  另有 KeiSource 变体 `#en-chapters > li.chapter-item`、`.container-reader-chapter > div > img`。
- **修复**：`grabber/generic.go` 的 MangaReader spec 改为两组选择器并联：
  `chapterSel: "#chapterlist > ul > li, #en-chapters > li.chapter-item"`、
  `imageSel: "div#readerarea img, .container-reader-chapter > div > img"`。
- **测试**：`grabber/generic_test.go` 重写为真实 Kotatsu/KeiSource 标记；
  `TestProfileAdapterMangaReaderKotatsuMarkup`、`TestProfileAdapterMangaReaderKeiSourceVariant`。
- **端到端**：**60 章**（与站内 `#chapterlist` 实际条目数一致），第 1 章 **8 页**，
  CBZ 31,172,792 B、8 条目、sha256 `461f44402a5e74454a7577a3c583e883667eb7100a55001cdd2e3be5b7641b9c`，
  `verify-cbz` OK。由 lead 独立重跑复现同一 sha256。

---

## FIX-04 Madara 分页语义取反（D-45）

- **站点**：Madara 家族（`https://www.mangaread.org/...`，Profile 自动匹配）
- **错误码**：E09
- **旧行为**：`pageSel: "#single-pager option[data-redirect]"` + `pageAttr: "data-redirect"`，
  把“分页下拉里的其它章节 URL”当成同一章的图片页；且永不请求 `?style=list`。
- **真实规则**（`MadaraBase.kt:379-381`）：章节页若存在 `#single-pager`，说明是分页阅读模式，
  应改请求 `?style=list` 拿到整章一页；`data-redirect` 只出现在 `Manhastro.kt:60` 的章节下拉里，
  不是图片页。
- **修复**：spec 去掉 `pageSel`/`pageAttr`，改为 `styleList: true`；`FetchChapter` 检测到
  `#single-pager` 时调用 `styleListURL(c.URL)`（只改 `style=list`，保留其它查询参数，例如签名 token），
  重新抓取后以该 URL 为基准解析图片。原来的 `pages[1:]` 顺序翻页逻辑删除。
- **测试**：`TestProfileAdapterMadara`（list 模式 2 页）、`TestProfileAdapterMadaraStyleList`
  （分页 URL 只有 1 张图 + `#single-pager`；`?style=list` 返回 3 张；断言恰好 1 次分页请求 + 1 次 list 请求、
  `token` 参数保留、`MaxImages` 生效、相对路径按 list URL 解析）、`TestProfileAdapterMadaraListModeNoRefetch`。
- **端到端**：**30 章**，第 1 章 **33 页**，CBZ 19,232,957 B、33 条目、
  sha256 `24343f730877aa2c6d90ab4e93ae3e80eaf3ee5272f4bf24bc3969557c57a0d3`，`verify-cbz` OK（lead 独立复现）。
- **覆盖缺口（必须诚实记录）**：本轮可达的 Madara 站点中没有找到同时暴露 `#single-pager` 的，所以
  `?style=list` 分支只有 fixture 证据，没有真实站点证据。旧行为会把章节下拉误当图片页，
  这一点在 fixture 中已能复现；真实站点证据待后续站点补齐。

---

## FIX-05 Profile 无法启用（authorization/verify 死锁）

- **问题**：682 个 Profile 全部 `Enabled=false`；`profile.Enabled()` 要求 `Enabled && auth != unknown && verify != unverified`，
  而 `Validate` 又拒绝在授权/验证前启用。于是 4 个家族适配器在真实站点上永远无法参与匹配（只能靠 PlainHTML 兜底）。
- **修复**：新增 `cmd/profiles_activate.go`（`manga-downloader profiles activate <id>`）：
  一次运行内完成 verify → 写证据 → 启用单个 Profile，且走 `Overlay.Set/Apply/Save` 的正式存储路径。
  守卫：
  - `--authorization documented` 必须提供人工撰写的 `--evidence` 文档，否则**在发请求之前**就拒绝；
  - `test-fixture` 只允许 loopback/私网 URL，公开站点用 `test-fixture` 直接拒绝；
  - 公开站点被记录为 `live-verified`，loopback 永远记为 fixture，不冒充 live；
  - NSFW Profile 拒绝 live 启用；
  - 验证失败 → `verification failed, profile left disabled`，**不写任何状态**；
  - `--dry-run` 只打印将要写入的 decision。
- **附带修复**：`cmd/profiles_store.go` 的 `profiles verify` 图片请求缺少 `AllowPrivateHosts`，
  导致 fixture 证据永远验证失败（`blocked address 127.0.0.1`）。改为按 `p.Limits.AllowPrivateHosts`
  （仅 fixture 授权会置位），未放宽全局 SSRF 策略。
- **测试**：`cmd/profiles_activate_test.go` 6 个（fixture 启用成功、loopback 拒绝 live 授权、
  验证失败保持 disabled、dry-run 不落盘、公开站点拒绝 fixture、documented 必须带证据）。
- **结果**：`mangaread.org`（madara）与 `rokaricomics.com`（mangareader）两个 Profile 以
  `documented + live-verified` 启用，内嵌 682 Profile 数据未改动。

---

## FIX-06 InManga：错误吞没 + 过宽识别 + 旧 CDN 依赖（S-INMANGA，E08/E04）

- **站点**：`https://inmanga.com/ver/manga/Solo-nosotras-dos/d50934d1-0b30-4499-99f4-d0be440244e9`（原生 `Inmanga`）
- **步骤**：chapters / chapter / identification
- **错误码**：E08（章节列表）、E04（适配器误识别）
- **实况**：DB 显示 `check_status=captcha/403`，CLI 报 `No chapters found for the specified ranges`（退出码 1），
  真实原因是 `/chapter/getall` 对坏 UUID 返回 **HTTP 200 + `result:[]`**，适配器把空结果当成“0 章”。
  同时 `Test()` 只做 `inmanga\.com` 子串匹配，`https://inmanga.com/` 与阅读页 URL 都被当作作品页接受。
- **源码**：`grabber/inmanga.go`（修改前 159 行；`Test()` `:32-35`，feed 解析 `:73-91`，图片 URL `:129`）
- **根因**：① 端点用 200 表示业务失败，代码只认退出码不认 `success`；② 识别只匹配域名不匹配路径形态；
  ③ 图片 URL 仍走 `pack-yak.intomanga.com` 旧主机（**该主机 301→cdn1，实际能下载，属可省略的两次重定向，不是坏链**）。
- **修复**：`grabber/inmanga.go` 重写为 377 行——`Test()` 解析 URL 并要求 `http(s)://(www.)inmanga.com/ver/manga/<slug>/<uuid>`；
  新增 `decodeInmangaChapterFeed`（校验外层 `data`、内层 `success`、空 `result`，返回带端点与 HTTP 状态的 `inmangaError`）；
  `chapters.SortByNumber()`；新增 `baseURL`/`cdnBase`（默认 `https://inmanga.com`、`https://cdn1.intomanga.com`）；
  页面 URL 统一 `cdnBase + /i/m/<mid>/c/<cid>/o/<page>.jpg`，三段 UUID 一律小写；`parseInmangaPageList` 去重并校验 UUID。
- **测试**：`grabber/inmanga_test.go` 12 个单测；QA 另加 `grabber/inmanga_qa_test.go`（httptest，无实网）覆盖 site root / reader URL /
  `evil-inmanga.com` / 4 段路径 / 非 UUID / `success:false` / `result:[]` / 0 page options / 去重 / 小写 CDN URL。
- **验证（QA 独立）**：ch1 退出码 0，分母 64（=32×2），32 张 JPEG，CBZ 16,629,493 B，
  sha256 `a3cba8f6d770def060a2685f5ac63a71af144475537b10321d30bc8e5b171e89`，`verify-cbz` OK；
  第二次下载 sha256 **完全相同**。ch3：17 页，sha256 `e18d6a16408a034077704edbdfc09c4288a80c5621f74f15f90b0c148d872538`。
  `-b 1-2`：58 张（32+26），29,056,850 B，sha256 `e45b57ac7bed49f2fd9bb6961b3894ff24ce150bb4d7ddda120dc0752a49feb4`，`verify-cbz` OK。
- **诚实记录**：spec §3 的 D1（“死 CDN 导致下载失败”）**被 QA 证伪**——旧代码在基线也能下到 32 张真实 JPEG，
  因此该项降级为“去除死依赖 + 减少 2 次重定向”的加固；D3（未排序）在 3 章样例上被 `cmd` 的范围选择掩盖。
  真正被修复的可见缺陷是 D2（200 空结果吞没）与 D4（识别过宽）。
- **回归**：`go vet ./...`、`go test ./...`、`CGO_ENABLED=1 go test -race ./...` 全绿；53 项 registry 黄金顺序未变；
  见 `regression/regression.md`（已加入回归集，20/20）。

---

## FIX-07 Jestful：标题选择器过期 + 空 feed 静默通过 + 阅读页选择器不匹配（S-JESTFUL，E07/E08/E11）

- **站点**：`https://jestful.net/hwms-ao-ashi-raw.html`（原生 `Jestful`）
- **步骤**：title / chapters / chapter / identification
- **错误码**：E07（标题）、E08（章节列表）、E11（图片）、E04（列表页误识别）
- **实况**：`FetchTitle` 只用 `ol.breadcrumb`（真实页面已是 `h1.manga-detail-title`），CBZ 文件名标题为空
  （实测文件名 ` 410 - Chapter 410.cbz`）；`.lst` feed 返回 `[]` 时被当成“0 章”静默接受；阅读页真实标记是
  `img.reader-img`，适配器只认 `img.chapter-img`；`Test()` 对 `manga-list.html` 也返回 true（子串匹配），
  随后在 `slug()` 处报 `could not find manga slug`，把“列表页”误报成“解析失败”。
- **源码**：`grabber/jestful.go`（修改前 353 行；`Test()` `:88-96`，`FetchTitle` `:100-120`，
  `FetchChapters` `:183-190`，`FetchChapter` `:232-300`）
- **根因**：① 站点改版后选择器未跟进；② HTTP 200 + 空数组被当作有效数据；③ 阅读页 DOM 类名变化；
  ④ 识别用子串匹配而不锚定作品/阅读页 URL 形态。
- **修复**：`grabber/jestful.go` 现 464 行——`Test()` 仅认 `hwms-<slug>.html` / `bsaq-<slug>-chapter-<n>.html`
  （列表页 `(false,nil)`）；`FetchTitle` 依次 `h1.manga-detail-title` → 旧 `ol.breadcrumb` → 类型化错误；
  `FetchChapters` 以 `.lst` JSON（带 `Referer`）为主，空/失败/畸形时回退 SSR `a.chapter-card-item`，并按数字排序，
  两者都空则报错；`FetchChapter` 依次 `img.reader-img` → `img.chapter-img` → `.iog?cid=`（仅当 feed 带 `id`），
  0 页返回带阅读页 URL 的类型化错误。
- **测试**：`grabber/jestful_test.go` 719 行；fixtures `grabber/testdata/jestful/` 10 个 + `MANIFEST.md`
  （真实 series/`.lst`/reader 410，另含空 feed、旧标记、空阅读页、iog、列表页、旧标题、无标题）。
- **验证（QA 独立）**：261 章；ch410 28 页，18,227,964 B，sha256
  `fc28e13545942eb463c358c7b488e321333cad7321ed75e32db3278f0b1a3797`；ch150 18 页，
  sha256 `2a6e259c5afb84096a9200e6601efaf97dea6b6c5c401e7307d64ce85a9dad30`；重跑 sha256 相同；
  `-b 150-151` 两个文件夹 36 张（18+18），sha256 `e5937b01…`；`verify-cbz` 全部 OK；列表页退出码 1 且不产出 CBZ。
- **评审（jestful-review）**：**APPROVE_WITH_MINORS**，独立复现全部 sha256；变异测试 8 组（识别锚定、标题选择器、
  `.lst` 主路径、SSR 回退、`reader-img`、`.iog` 条件、0 页错误）均有测试转红。发现 3 个真实小缺陷，Lead 本轮已修：
  - **F1**（已修）`Test()` 曾接受 `www.jestful.net`，但该主机现指向无关站点（CineHub），会拿本适配器的路径去抓外站；
    现仅接受 apex `jestful.net`，测试中 3 个 `www` 用例改为 false。
  - **F2**（已修）0 页错误文案曾称 “.iog fallback are empty”，但无 `id` 时 `.iog` 根本没请求；现分开措辞。
  - **F3**（已修）feed 的章节号直接拼进 URL 路径；现在拼接前用 `^\d+(?:\.\d+)?$` 校验，
    并对 `../evil`、`410?x=1`、`410#frag`、`410/1` 增加“先校验、零请求”的单测。
- **诚实记录**：`-b 149-150` 只有 1 个文件夹不是缺陷——该作品从 150 开始，149 不存在
  （`/bsaq-ao-ashi-raw-chapter-149.html` 302 → `/404.html`，`.lst` 261 条无 149）。按 rackus 先例作 spec rev 2 勘误，
  验收改用 `150-151` 证明打包器本身能产两个文件夹。
- **回归**：`go vet ./...`、`go test ./...`、`CGO_ENABLED=1 go test -race ./...` 全绿；registry 53 未变；
  madara/rokaricomics 参照站 sha256 不变；见 `regression/regression.md`。

---

## FIX-08 mangathemesia 家族：阅读页无图时不会读 `ts_reader`（S-VIOLET，E11）

- **站点**：`https://violetmanga.com/comics/serena/`（Mihon `VioletScans.kt:7` `: MangaThemesia`）
- **步骤**：chapter（图片解析）
- **错误码**：E11
- **实况**：该站 169 章，`div#readerarea` 为空，图片只存在于单个 `ts_reader.run({...})` 里；
  家族 `ProfileAdapter.FetchChapter` 只读 `#readerarea img`，启用已有 profile
  `auto-mangathemesia-violetmanga.com` 会得到 169 章 × 0 页。当时站点仅靠兜底的 `plain-html`
  MangaThemesia 表项可用（`grabber/plainhtml.go:184-191`，`ts_reader` 分支 `:513-540`）。
- **源码**：`grabber/generic.go`（`genericSpec`、`FetchChapter` 的 `:299-302`）
- **修复**：新增 `grabber/generic_tsreader.go`（204 行）——`tsReaderBalanced` 字符串/转义感知的花括号扫描，
  `encoding/json` 解码（自动还原 `\/`），取第一个非空 `sources[].images`（兼容 `imageUrls`/根数组），
  去重、`MaxImages` 截断、`resolveSafeURL` 解析相对地址；`genericSpec` 增加 `tsReader bool`，
  **仅**在 mangathemesia 字面量置 true；钩子在 DOM 图片为空时触发，`?style=list` 重取时读 `listBody`；
  错误文案区分 "DOM: 0 images; ts_reader: …"。
- **测试**：`grabber/generic_tsreader_test.go` 483 行 + `grabber/testdata/mangathemesia/` 7 个夹具 + MANIFEST
  （含真实 Serena 第 1 章 payload，4,950 B）；`TestTSReaderFlagFamilyIsolation` 断言 madara/mangareader/foolslide 均为 false。
- **验证（QA 独立）**：169 章；payload 预言 ch1=60、ch151=9、ch152=6；ch152 6 页 12,797,620 B，
  sha256 `f69f3e46a0af6221b861cb7f4c9cee280c951c531f0a312cd731133c3928489d`；bundle 151-152 15 张；
  关闭 profile 时同章节经 `plain-html` 得到相同 sha256。评审 **APPROVE**，变异测试（madara 置 true 2 处红、
  移除钩子 10 处红）通过。

## S-RACKUS 零代码激活（无代码改动）

`rackusreads.com` 的 profile 已在上游数据里（`auto-mangathemesia-rackusreads.com`，mangathemesia 家族，348 章）。
squad 结论是**不写代码**：用 `profiles activate --id … --url https://rackusreads.com/manga/ahiru-no-sora/ --authorization not-required`
走真实验证（章节 348、页 72、图片 2）后启用，ch100 20 页 14,289,451 B，sha256 `651a5bfc08a3…`；
在隔离 `XDG_CONFIG_HOME` 下做 A/B，证明启用后确实走家族路径且 CBZ 字节一致。评审 APPROVE_WITH_MINORS。
唯一代码级新发现是章节号 float64 撞车（见下节），属已知未修。

---

## Review reconciliation — S-INMANGA (2026-11-29)

inmanga-review returned **CHANGES_REQUIRED** with one blocker: site-spec.md §4.1 required
https:// only while the frozen code accepts http(s) and both test suites assert it.

**Resolution: spec rev 3, code unchanged.** The site 301s plain-http to https, the SSRF policy in
http/policy.go is scheme-independent, and rejecting http would break deliberate test coverage
for no security gain. Same pass: spec §6.7 now names the real golden-order test
(TestAdapterRegistryGoldenOrder), the two untested defensive branches in grabber/inmanga.go
(:139-141 empty title fallback, :226-229 wrong-type guard) are recorded as accepted risks in
spec §5, and dapter-design.md's "images completely broken" line is corrected to the measured
truth (pack-yak 301s to cdn1; the old adapter already produced 32 real JPEGs, sha 3cba8f6…).

No production code changed for the review; the reviewer's blocker was a contract mismatch, not a defect.

---
## Newly found, not yet fixed — chapter-number collision (2026-11-29)

Found by 
ackus-qa and reproduced by 
ackus-review on rackusreads.com: chapter numbers are
loat64, so 250.10 == 250.1. The site has three such groups (248/249/250) where a x.10
chapter and a x.1 chapter collide. Running -b 250.1 downloads **both** chapters (23 + 21
entries, two CBZs, 5,414,360 B + 5,584,427 B), because range matching compares numbers, not
chapter identity.

- Code locations: chapter number parse grabber/generic.go (parseChapters, number fallback
  i+1), range filter grabber/site.go (Filterables), CLI range parser 
anges/parser.go.
- Severity: **data selection**, not corruption — every downloaded page is real and verified, but the
  user can silently get one extra chapter. No wrong bytes, no missing pages.
- Not fixed this round: the correct fix is chapter identity (URL/UUID) rather than float equality,
  which touches the Chapter.Number contract used by every adapter — an M2-scale decision.
- Recording: rrors/site-errors.csv (rackus row, E18) and this section. Do not paper over it by
  rounding differently.

---
## 已确认但**未修复**的问题（保留证据，分类定级）

这些问题都已复现，但本轮不盲改；原因写在“为何暂不修”一栏，避免为凑数量做出破坏性改动。

| 站点 | 码 | 现象 | 根因判断 | 为何暂不修 |
|---|---|---|---|---|
| ezmanga.org | E08/E10 | 适配器找 `#chapters`，页面是 Angular（`#tab-chapters`、`ng-state`），章节来自 `https://vapi.ezmanga.org/api/v2/series/<slug>/chapters` | 站点换代：Keyoapp 静态 HTML → Angular + JSON API | 需要新增 API 路径；且抽样显示 `requiresPurchase: true`、`price: 100` 付费章节占多数，免费章节少。先修会引入付费/登录边界，需单独决策 |
| kenscans.com | E08/E10 | 同上，主题为 “vcomics” React，无 `#chapters` | 与 ezmanga 同类，但 API 未知 | 未找到公开 JSON 端点；记录证据（`raw/kenscans-series-page.sample.html`） |
| en-hijala.com | E04 | `could not find series id in https://en-hijala.com/series/the-greatest-magician` | 适配器按数字 id 解析，站点已改 slug | 属站点级小修，交给 native-sites worker 处理，避免与本人并行改同一文件 |
| sacachispa.site | E07 | `no __next_f payload found` | Next.js payload 形态变化 | 需要先抓一份真实 payload 再定解析位置 |
| luacomic.org | E11/E12 | `no pages found for chapter … (it may be a premium/paywalled chapter)` | 疑似付费墙 | 付费墙不得绕过；标记 BLOCKED 候选 |
| mangataro.org | E16 | 第 290 章 CBZ 只有 1 张图，`verify-cbz` 要求 ≥3 | **不是缺陷**：该章在源站确实只有 1 页 | 改用多页章节复测 → 第 76 章 24 页通过；`verify-cbz` 的 ≥3 阈值作为默认严格度保留 |

---

## 与 P13-M1 的关系

本轮所有站点级验证都建立在 M1 的真值基线上：

- 图片必须通过 `downloader/validate.go` 的魔数 + 解码校验（`ImageValidationError`），
  所以“HTTP 200 的 HTML/验证码页”不会进入 CBZ。
- 失败必须反映为退出码：0 全成、3 部分、1 失败、130 中断（`cmd/root.go`）。
- CBZ 发布前自校验，`tools/verify-cbz` 独立重算 CRC 并真正解码每张图。
- 请求经过 `http/policy.go` 的首跳与每跳 SSRF 校验，测试不得触达 loopback/私网。

因此下表中 `LIVE_DOWNLOAD_VERIFIED` 的含义是：**该站点的图片确实被下载、被解码校验、被打包、被独立验证**，
而不是“解析出了一章”。

---
## S-ECLIPSE：Tcb 已可下载，但暴露两个家族级问题（2026-11-29，**未修复**，登记为 Lead backlog）

站点 `mangaeclipse.com`（Madara，Mihon `MangaEclipse.kt` 7 行空壳继承 `Madara()`，`ContentWarning.SAFE`）本轮**没有改代码、没有启用 profile**：

- 直连（本机出口）被 Cloudflare 403；经 `-x http://127.0.0.1:10808` 代理后，现有原生 **`Tcb`** 适配器（`grabber/tcb.go:41` 用 `POST <series>/ajax/chapters/`）直接拿下：
  14 章、第 14 章 30 页、CBZ 11,247,125 B、sha256 `7a83bb5f5ce3dd6dc4ca57b8f7f3da5fafb2963e55da496b54961fb123589f53`、`verify-cbz OK`。
  该证据已写入 `raw/downloads.jsonl` / `raw/regression.jsonl`，`priority.csv` 的 `S-ECLIPSE` 置为 `DONE_LIVE`。
- 为什么**不**启用 `auto-madara-mangaeclipse.com`：`Tcb` 在注册表 `grabber/registry.go:170-171`，`profile-madara` 在 `:178-179`，
  两个 pass 都在同一轮里按顺序匹配，`/manga/<slug>/` 这种路径会先被 `Tcb` 认领；启用 profile 对规范 URL 是 **no-op**。

### 发现 1：章节号兜底取“最后一个数字”，标题里的编号会撞号

`grabber/generic.go:487-503`：先尝试 `chapter N`，失败后取**最后一个数字**。本站真实标题：

| 标题 | 期望 | 当前得到 |
|---|---|---|
| `9 - Turntables 3` | 9 | **3** |
| `8 - Turntables 2` | 8 | **2** |
| `7 - Turntables 1` | 7 | **1** |
| `6 - Deadlock Part 4` | 6 | **4** |

后果：与真实第 1–4 章**重号**；`packer/pack.go:67-75` 会把重号章放进 `Chapter 0001 (2)`，页面不丢但章节归属错误；`cmd/root.go` 的范围选择也会选中错误的章。
**为何不本轮修**：正解需要“优先用列表顺序/URL 段/站点声明的 chapter number”，属于跨 431 个 Madara profile 的家族改动，必须单独设计 + 全量回归（且与 `S-RACKUS` 记录的 float64 同号问题同源）。已在 `## Newly found, not yet fixed — chapter-number collision` 记录同类问题。

### 发现 2：`Tcb` 与 `profile-madara` 的注册表顺序决定谁真正服务站点

`Tcb` 的 `Test()` 只按 URL 形状 `manga/(.*)/$` + AJAX 探测，因此对任何 Madara 站点都可能先于 profile 家族命中；本轮还观察到 `mangaread.org`（已启用 Madara profile）同样先落到 `Tcb`，只是因为它的 `/ajax/chapters/` 不可用才回落到家族。
**为何不本轮修**：调整顺序会一次性改变 431 个 Madara profile 与 4 个已启用 profile 的分流（含 `mangaread.org`、`rokaricomics.com`），必须与 golden-order 测试、`tools/p11/native_adapters.json`、`docs/p11-regression-matrix.md` 同步改，并用全量站点回归证明无退化。登记为 Lead backlog，优先于“继续加站点”。
---
## FIX-09 Leercapitulo：整站选择器过期，浏览器路径是死重（S-LEERCAPITULO，E08/E07/E11）

**现象**：`manga-downloader -o out https://www.leercapitulo.co/manga/6ielisg7jn/0-zero/` → `No chapters found`，exit 1。

**根因**（三处独立证据，source/web/arch 三份分析一致）：
- 章节行旧选择器 `.chapter-list li.row` + `a.xanh`（改前 `grabber/leercapitulo.go:87-88`），现站为 `div#chapterList a.lc-chapter-row`（`span.n` = "Capitulo N"、`span.d` = 日期）。
- 标题 `h1.title-manga` 已不存在，现为 `article.lc-panel h1`（class `h3 mb-1`）。
- 阅读页 `.comic_wraCon img` 不存在，现为 `main#lcPages img[data-src]`；全站 SSR，`display_mode` 键根本不存在 → chromedp/localStorage 分支是死代码。

**修改**：`grabber/leercapitulo.go` 重写为 471+ 行（host+path `Test()`、reader URL 归一化、标题两级回退、章节列表 `span.n` 数字解析含小数 + `span.d` 日期 + href 去重 + 无上限 + 与 "N disponibles" 对照的截断保护、阅读页 `data-src`→`data-original`→`src`、占位图跳过、1-based 页码、两类可区分错误 `errLeercapituloMarkupChanged` / `errLeercapituloChapterUnavailable`）。移除该适配器的浏览器调用。新增 `grabber/leercapitulo_test.go`（22 个用例）+ `grabber/testdata/leercapitulo/`（12 个真实 fixture + MANIFEST）。

**验证**：0-zero ch1 11 页 3,352,916 B sha `50490d8d83aec3b5489a720907090737dffd143d7a0f3e3dbf49166f02835203`；100 ch1 34 页 18,157,022 B sha `d3c710392932e6f412bd107e13ca56adb279c7cb0cd83795a9156b66f35403f1`；Kingdom 895 21 页 13,201,090 B sha `8f5791cb11d9d6ef6209f3c6a91ba3d58f1d55e9ade3f36265340a2535d191f0`；章节数 4 / 1 / 884 / **1276（One Piece，无 1000 上限）**；reader URL 与 series URL 下载同一 sha；重跑 sha 相同；全程无 Chrome 进程。独立 reviewer 复现全部 sha，mutation 三项（行选择器 / 属性链 / 截断保护）各自变红后恢复。

**Review 后处理**：F1（不可解析的图片 URL 被静默跳过 → 章节可能变短）已在 Lead 集成时修复：现在返回 `errLeercapituloMarkupChanged`，并新增 `TestLeercapituloFetchChapterRejectsUnparsableImageURL`；F3（未被引用的 137 KB fixture）已删除。D1（不存在的章节号在 `cmd/root.go:259-266` 就被范围过滤，提示 `No chapters found for the specified ranges`）判为可接受的 CLI 文案差异——退出码 1、无 CBZ、无 `.part-*` 均正确。

---
## FIX-10 PlainHTML：页图收集把导航横幅当页面（S-RIZZ，E11）

**现象**：`rizzfables.com` 第 1 章 exit 1，报 `error downloading page 29: received 526`（旧代码收集 30 张，第 30 张是 Discord 横幅）。

**根因**：阅读页 `div#readerarea` 内 29 张正文图 + 1 张 `<a href="https://discord.gg/...">` 包住的横幅；`plainhtml.go` 的 MangaThemesia 行 `Image: "#readerarea img"` 把横幅也算作页面。更糟的是该横幅 CDN 现在返回 **HTTP 526**，所以整章下载失败（不只是多一页）。

**修改**：`grabber/plainhtml.go` 新增 `getPlainHTMLImageURLFromPage`（保留 DOM 顺序与原选择器语义）、`chapterPageURL`、`isNavigationBannerImage`：向上找最近的 `a[href]`，按章节 URL 解析，**仅当 scheme 为 http(s)、去掉 `www.` 后 host 不同、且路径没有图片扩展名时跳过**。新增 `grabber/plainhtml_banner_test.go` 两条测试（30→29 / 17→16，以及"锚点本身是图片 URL / 同 host / 无锚点 / `data:`"必须保留）；fixture 为真实抓取（96,291 B / 91,661 B）。

**验证**：ch1 exit 0、**29** 页 9,429,257 B sha `a145dafdd3bf0d61707985cc53af4db948060616aa36db93dc120dab8dcc3c48`；ch163 exit 0、**16** 页 27,936,230 B sha `e5b111fd0876ed85dba4841f2843221353149c284dc7f4151fd4f551dabce1ee`；重跑字节一致；横幅 URL 已不在条目里、日志中 0 次 526；章节数 165。回归（全部 exit 0 + verify OK）：mangapill 92+37、mangaread 9、rokaricomics 24、violetmanga 29、demonicscans 9、thunderscan 9；`utoon` 走两参 helper，行为严格不变。独立 reviewer 用基线二进制复现了"旧代码 exit 1 / 新代码 exit 0"，mutation 两条测试各自变红后恢复。

---
## FIX-11 Mangaball：站点从 Laravel 迁到 Next.js + 换域名，CSRF 已消失（S-MANGABALL，E02/E07）

**现象**：`manga-downloader -o out https://mangaball.net/title-detail/<id>-<slug>` → `could not find csrf token on the series page`，exit 1。

**根因**（source/web/arch 三份独立分析一致）：
- 域名迁移：`mangaball.net` **301 → `mangaball.com`**（API 也一起迁；`.net` + 尾斜杠的 POST 被重放成 GET → 405）。
- 后端从 Laravel 换成 Next.js App Router + 公开 JSON API；旧代码的 `<meta name="csrf-token">` + `X-CSRF-TOKEN` 表单 POST（`grabber/mangaball.go:76-85`）在今日站点**逐字节失去对象**：页面里 `csrf` 出现 0 次，无 `Set-Cookie`，伪造 token 也被忽略；Mihon `MangaBall.kt:230`、Aidoku `lib.rs:99-104` 都只发 JSON。
- 章节接口：`POST https://mangaball.com/api/v1/chapter/chapter-listing-by-title-id`，body `{"title_id":"<24-hex>","user_id":"demo_user"}`，`Content-Type: application/json`；旧表单 → `400 Missing title_id`。
- 响应从 `ALL_CHAPTERS`/`translations` 变成扁平 `data[]`（同一作品多语言多行；一个标题可有 2,337 行 / 1,148 英文行 / 365 个不同英文号），必须按数字 `number` 去重。
- 阅读页图片不再内联，改为 `GET /api/v1/chapter-detail?chapter_id=<id>` → `data.chapter.pages`；旧 `chapterImages` 正则永不再命中。

**修改**：`grabber/mangaball.go` 重写 315 行（无 token、JSON POST、语言过滤、`map[float64]bool` 去重 + 升序、`data.chapter.pages` 顺序解析 + 相对路径解析 + 仅去连续重复、零页/业务失败均报错）；`grabber/mangaball_test.go` 627 行 9 个测试；`grabber/testdata/mangaball/` 4 个真实 fixture + MANIFEST；`grabber/registry.go:96-98` 域名加 `mangaball.com`；`makefile:134` smoke URL 改到 `.com`。

**验证**：Baki Gaiden（`6a5ffe5d…`）6 原始行中 3 行英文且 `number` 全为 1 → **1 章**，ch1 **34 页** 9,156,988 B sha `9447bb2522bdb1459a03e9cdbdaa25f070a0838d722977adc9b7f79021c70b7d`，`verify-cbz OK`，重跑字节一致；`.net` URL 同一 sha（301 平权）；Tears（`685155e6…`）1,148 行 / 366 英文 / **140** 个英文去重号，CLI 报 140；God of Blackfield（`6851548e…`）2,337 行 / 1,148 英文 / **365** 号，用作去重 fixture；akemi（`6b0a92f8…`）**0 章** → exit 1、无 CBZ、报 `mangaball api returned no chapters`。Referer A/B：有/无都 200 且同 sha（`curl` 才会被 Cloudflare 挡）。回归 mangaread/rokaricomics/violetmanga sha 与基线逐字节一致。

**Spec 勘误**：spec §4 初稿把 Baki 的 6 行当 6 章、把 1148→365 记在 Tears 名下；已按 QA 实测改成 Baki 1 章 / Tears 140 / God of Blackfield 365，并写入 spec 的 Errata 段。适配器无需为此改动。

---
## FIX-12 Fanfox：直连落停放页 + 空结果静默 + 域名正则未锚定（S-FANFOX，E08/E02）

**现象**：直连 `https://fanfox.net/manga/one_piece/` → `empty chapter list`；同一构建加代理 → 466 章、真实页图。`m.fanfox.net/manga/<slug>/` 被同一个正则命中却是另一种无 `#chapterlist` 的移动页（第二次静默零）。

**根因**：
- 网络层：直连出口被 `302 → http://parking.fanfox.net/`，落地 1,606 B 宣传页（HTTP 200、`<title>MangaFox</title>`、0 个 `#chapterlist`）——**不是选择器坏**；代理下同一代码 466 章（`#list-1` 1 章 + `#list-2` 465 章）。
- `FetchChapters` 空列表返回 `nil, nil`、`FetchTitle` 空标题返回 `"", nil`，于是停放页/年龄门/移动页/版权下架全部塌缩成 `No chapters found`。
- 域名正则 `fanfox\.net` 未锚定：命中 `m.fanfox.net`，又不匹配同内容的 `mangafox.me`。
- 年龄门是**按作品生效**（`world_s_end_harem` 无 `isAdult` 时 0 章、有时 1 章）——cookie 不能删。

**修改**（Lead 直接改，改动小于一个 squad）：`grabber/fanfox.go` 正则锚定 `^https?://(?:www\.)?(?:fanfox\.net|mangafox\.me)(?:$|[/?#])`；`Test()` 对两个域名都写 `isAdult`；新增 `fanfoxUnusablePageError(kind, uri)`，标题为空/章节为空时返回明确错误（点名 parked/geo-blocked/age-gated/removed）；新增 `grabber/fanfox_page_test.go`（12 条 host 锚定、真实 Tomie 目录解析 32+ 章、停放页两类错误）与 `grabber/testdata/fanfox/{series.html,parked.html,MANIFEST.md}`（真实抓取，sha 记录在 MANIFEST）。

**验证**：`go vet ./grabber/` 0、`go test ./grabber -run Fanfox` ok、全量 `go test ./...` 0；代理下 `mangafox.me` 别名与 `fanfox.net` 下载同一 CBZ（54 页 12,895,266 B sha `c976d77f64dd004d9a75f1a44ebe1fa114f73bcfe731340aa204fe74a761ecd3`），`verify-cbz OK`；停放页现在得到错误而不是"0 章"。

---

## FIX-13 Vortexscans：Astro→TanStack 迁移，章节/标题改走 JSON API（S-VORTEX，E04/E10）

**现象**：`vortexscans.org/series/<slug>` → exit 1，`Error fetching title: astro-island: could not find the astro-island tag holding totalChapterCount`。直连另报 403 WAF。

**根因**（source/web/arch 三份独立一致）：
- 站点已从 Astro 迁到 **TanStack Start**：页面里 `<astro-island` 计数 0，但 `totalChapterCount` 字符串仍残留在内联流式脚本里，`grabber/astroisland.go:240-242` 找到 marker 却找不到开标签 → 报错；
- 数据改由同源 JSON API 提供：`GET /api/post?postSlug=`（`postTitle`/`post.id`/`firstChapter`/`lastChapter`/`totalChapterCount`）、`GET /api/chapters?postId=`、`GET /api/chapter?chapterId=`（图片带 `order`）；
- 阅读页仍 SSR（`img[data-reader-page-image]` 131 处），继承的 `astroPlatform.FetchChapter` 继续可用；
- 直连 403 与 UA 无关，纯出口 IP（代理即 200），属环境限制，不绕过。

**修改**：只改 `grabber/vortexscans.go`（255 行）——`FetchTitle` 走 `/api/post`，`FetchChapters` 走 `/api/chapters`（`number`/`title`/`id`/`slug`，空 title → `Chapter <n>`，升序，锁章保留），`FetchChapter` 保留 `astroPlatform` 解析并加 0 页守卫（锁章 200+空图集必须报错）；新增导出 `VortexChapter` 桥接。测试：`grabber/vortexscans_test.go`（7 个）+ `grabber/vortexscans_query_test.go`（钉住 `postId`/`postSlug` 查询值，reviewer F2）+ QA 的 `grabber/vortexscans_qa_test.go`（8 个）。

**验证**：未锁章 1 exit 0、**30** 页 9,026,262 B sha `548073fe599513ebb3838180639d97f7c227eb739dbe753526c4660b4d6581ae`，`verify-cbz OK`，两次下载字节一致；ch2 30 页 7,849,283 B sha `87ff23f9…`；锁章 6 exit 1、无 CBZ、错误点名 locked；直连 403 错误含完整 URL（不再是 astro-island 文本）。章节数以 `/api/chapters` 为真：实测 5 条 `{1,2,3,4,6}`（chapter-5 上游 404），`totalChapterCount=5`、`lastChapter.number=6`。reviewer **APPROVE_WITH_MINORS**（F1 冗余守卫、F2 已用新测试关闭、F3 前缀断言；均不阻塞）。

---

## FIX-14 Roliascan：`N/A` 章标题污染文件名 + 分页无界（S-ROLIASCAN，E08/E11）

**现象**：`roliascan.com` 第 10 章下载成功但文件名为 `… 10 - N_A.cbz`；且服务端若持续返回 `has_more=true` 且忽略 offset，客户端会无限分页（QA fixture 曾 120s 挂死整包测试）。

**根因**：
- `grabber/roliascan.go` 旧逻辑只把**空串**回退成 `Chapter <n>`；站点对大批导入章节直接返回字面 `N/A`（One Piece 前 500 行中 219 行，43.8%），`/` 被文件名清洗成 `_` → `N_A`；
- 章号 `ParseFloat` 失败时静默 `continue`，会"成功但少章"；
- 无同章号去重（多组重复上传）；
- 空图集不报错 → 0 页成功；
- Novel（`chapter_type=text`）错误报得太晚；
- 分页只信任 `has_more`，无 offset 前进/同页回放/上限保护。

**修改**：`grabber/roliascan.go` —— 占位符集合 `{"", "N/A", "-", "—", "–"}`（去空白、大小写不敏感）→ `Chapter <n>`，真实标题 → `Chapter <n>: <title>`；`RoliascanChapterNumberError` 带 chapter id/value；按 number 去重保留第一条；`RoliascanNoImagesError` 带 id+URL；Novel 在列表期与下载期都报错；分页新增同页回放检测、0 行语义（`has_more=false` 正常结束 / `has_more=true` 报错）、到达声明 total 即停止、`maxRoliascanPages=200` 硬上限。测试：`grabber/roliascan_test.go`（10 个）+ `grabber/roliascan_pagination_test.go`（3 个：空页却 has_more、total 收敛、200 页上限，关闭 reviewer F1）+ 修好的终端空页用例（关闭 F2）+ QA 的 7 个。

**验证**：第 10 章 exit 0、文件名 `… 10 - Chapter 10.cbz`（无 `N_A`）、11 entries、20,603,763 B sha `2bfabee97f35264cc249c1b3b62237161ae41090afc90b1ff90d6098cb6b2465`（与修复前内容逐字节相同，只改命名）、`verify-cbz OK`；One Piece 前 500 行 → 498 章、0 解析错、0 `N/A` 残留；分页 0 行/回放/total/上限四条路径均有单测。reviewer **APPROVE_WITH_MINORS**（F1/F2 已用新增测试关闭，F3 服务端谎报 total 的残余风险记录在案）。
