# Agent 工作记录 / Agent worklog

本轮由 Lead 统一集成，生产文件严格执行"同一时刻一个写入者"。Agent 一律不得 commit / push。

## 编队与文件所有权

| 角色 | 归属 | 可写文件 | 交付物 |
|---|---|---|---|
| Lead | 集成、共享文件 | `grabber/registry.go`、`cmd/**`、`grabber/site.go`、`tools/mvp/**`、`docs/mvp/**`、git | 全部交付物的最终版本 |
| squad-madara-images | 修 Tcb 阅读器 | 先 `grabber/generic.go`，重定范围后 **`grabber/tcb.go`** | `docs/mvp/squads/madara-images/{report.md,fixtures/,evidence/}` |
| squad-plainhtml | PlainHTML 选择器 | **`grabber/plainhtml.go`** | `docs/mvp/squads/plainhtml/` |
| squad-zh-native | 中文原生适配器复验 | **无生产代码**（只读 + 自己的目录） | `docs/mvp/squads/zh-native/` |
| verify-l8-c0 | 独立下载验证 | 只写 `docs/mvp/squads/l8-c0/` | `evidence.json`、`comparison.json`、`report.md` |
| auditor | 独立审计 | 只写 `docs/mvp/audit/` | `final-audit.md` |

Lead 独占的共享文件在本轮**只改了一处**：`downloader/fetch.go` 的图片请求头（见下），没有新增注册项，没有改下载引擎的其它逻辑。

## Lead 自己动共享文件的那一次（有记录）

`squad-madara-images` 把 mangarama 的适配器修好后卡在最后一步：正文图片的 CDN 对非浏览器请求一律 403，除非带上浏览器加载 `<img>` 时必发的三个 Fetch Metadata 头
（`Sec-Fetch-Dest: image`、`Sec-Fetch-Mode: no-cors`、`Sec-Fetch-Site: same-site`）。它用二分法证明过：三个头齐了 200 `image/webp`，少任何一个（或不带）都 403，Referer/UA/Accept 都不起作用。

`downloader/` 是 Lead 独占文件，squad 不许动，于是由 Lead 亲自改：

- `downloader/fetch.go`：在已有的图片 `Accept` 旁边加上这三个头，并写明这是"浏览器加载图片时的请求元数据"，不涉及 cookie、token、JS 或挑战求解。
- `downloader/fetch_accept_test.go`：新增 `TestFetchChapterSendsFetchMetadataHeaders`，断言图片请求三个头齐全；原有的 `TestPageRequestsKeepHTMLAccept` 继续保证 HTML/JSON 路径不带这些头。

这不是把 WAF 当靶子打：三个头描述的是"这个请求是干什么的"，浏览器对每张图都发；我们的客户端此前只是漏发了。改完仍然要过全站回归（见 `implementation-report.md` 的 A/B 结果）。

## 各组的实际工作

### squad-madara-images（已完成）

只改 `grabber/tcb.go`（+167 行）：读 `window.MANHVA_READER_CONFIG` → 调 manhva-reader REST → 拿 87 个签名 URL；任何异常都回落到原来的 Madara DOM 路径。
测试 `grabber/tcb_manhva_test.go`（3 个新测试 + 8 个既有 Tcb/ResolveTcb 子测试全过），fixture 在 `docs/mvp/squads/madara-images/fixtures/`。

mangarama.com.ua 最终结果：**87 页，26,359,986 B，`sha256 ac3dbe7a…2552ec`，`verify-cbz` OK**。
站点自身的限制如实记录：`-C 10` 时媒体 CDN 返回 429（第 54/59 页），`-C 1` 又会在 45 秒超时；`-c 2 -C 2 -r 3 --timeout 90s` 稳定通过。

### squad-plainhtml（已完成）

改 `grabber/plainhtml.go`：选择器表从 `Test()` 里提到包级 `var siteSelectors`（顺序不变），加 `(*PlainHTML).matchSite`；
新增 `madaraHolderAwaitingChapters()`，让 `Test()` 接受"列表容器还在转圈"的 Madara 页面，从而由 `FetchChapters` 去 `POST /ajax/chapters`；
为 mangadrama.com 新增选择器条目，并实现它的加密阅读器（PBKDF2-HMAC-SHA512 → AES-CBC → PKCS#7），只在页面给出 `InitMangaEncryptedChapter` + `decryption_key` 时才走。
测试 `grabber/plainhtml_squad_fixtures_test.go`（6 个）。

Lead 用 `tools/mvp/sel_compare.py` 对比了 HEAD 与集成后的选择器表：**29 条既有条目逐字段完全一致，只新增 1 条（mangadrama）**，另有 1 条独立的 `madaraAjaxSelector`；重构没有偷改任何既有选择器。

sleepytranslations.com 的结论是**应当放弃**：它的章节页是 `chapter-type-text` 的纯文字，正文里没有任何 `<img>`，只有主题装饰箭头；再叠加站点 429/JS 挑战，写选择器也只能拿 0 页。已记入 `selection-report.md`。

### squad-zh-native（已完成）

## 范围重定（一次，有记录）

`squad-madara-images` 开工后先用临时测试确认真实路由，发现我给的假设是错的：

- `sleepytranslations.com/series/...` → `*grabber.PlainHTML`（Tcb 不匹配 `/series/`；它的 auto-madara profile 在本地 store 里是 disabled），
  所以它的"主题装饰图当正文"问题在 `plainhtml.go`，不在 `generic.go`。
- `mangarama.com.ua/manga/...` → `*grabber.Tcb`（Tcb 的 `POST /ajax/chapters` 返回 60 个 `li.wp-manga-chapter`），
  它的零页问题在 `tcb.go`（正文页没有 `<img>`，真实图片来自 manhva-reader REST + `window.MANHVA_READER_CONFIG` 里的 token）。

处理：把 `grabber/tcb.go` 划给该 squad，把 `sleepytranslations.com` 移交 `squad-plainhtml`（它本来就独占 `plainhtml.go`），
`grabber/generic.go` 保持不动。这样每个文件仍然只有一个写入者，也避免了为了一个站点改四个家族共用的解析器。

## 各组的实际工作

### squad-zh-native（已完成）

复验四个中文原生适配器，**没有改任何生产代码**——结论是代码没坏，坏的是外部。

| 站点 | 结果 | 证据 |
|---|---|---|
| zaimanhua | LIVE，21 页 jpg，6,961,725 B，`verify-cbz` OK | `sha256 0f6df736…ffa0eff`；`search "王者"` 也通（8 条命中） |
| baozimh（twbzmg.com 镜像） | LIVE，36 页 webp，3,203,428 B，`verify-cbz` OK | `sha256 898d4920…15fc57`；`大奉打更人` 在 CDN 节点 `s1-mha1-nlams.bzcdn.net` TLS 断开，非我方问题 |
| renrensm | LIVE，40 页 webp，5,162,247 B，`verify-cbz` OK | `sha256 b7362e4a…80e8f7b`（squad 的 `/tmp/sq3` 树；该站每次抓取的字节数都不同，见下）；适配器解析 42 页，共享广告条过滤掉 2 页 |
| mycomic | BLOCKED | Cloudflare 403（`Attention Required!` + `cf-ray`），裸客户端、完整浏览器头、直连/代理都 403；未尝试绕过 |

残留问题（如实记录，不修）：`baozimhChapterNumber` 处理不了 `[第二季] 第170話` 这类季标签，编号退化为位置序（已证明：请求第 170 章拿到 `[第二季] 第78話`）。强行解析会与重复的 `第1話` 撞号，所以保持现状。

### verify-l8-c0（已完成）

独立第二遍下载，独立目录、同一枚哈希固定二进制的第二进程，逐页 sha256 + 整包 sha256 比对：
**12 个站点 397 页，0 处逐页不一致，12 个整包 sha256 全部与第一遍相同**，24 次 `verify-cbz` 都 exit 0（证书见 `verify-l8-final.md`）。
它先在 C0 的 8 个站点上跑通了同一套方法（236 页），再对最终 12 源重跑第二遍。
它同时明确拒绝把 `toonhunter.com`（2 页，`verify-cbz` exit 1）算进结果。

### squad-madara-images / squad-plainhtml

见各自的 `report.md`；Lead 的集成与回归结论写在 `implementation-report.md`。

## Agent 纪律执行情况

- 没有 Agent 执行过 `git commit` / `push` / `reset --hard` / `clean`。
- 每个 Agent 的最终消息都带了"命令报错回顾"（自行复查非零退出与根因），Lead 复核后计入 `final-report.md`。
- 三个 squad 都被要求"两次相同外部失败即停止投入"：`mycomic` 的 Cloudflare、`baozimh` 的 CDN 节点、`sleepytranslations` 的 403 限流都按此处理。
