# 独立审计（P08 + P10 复审）

更新：2026-11-29
范围：`catalog/`、`profile/`、`grabber/{generic,registry,search,search_native}.go`、
`cmd/`、`http/`、`downloader/`、`internal/integration`，以及上游
`MangaResources/scripts` 与导出物。

## 0. 结论

P08：P0 0 项；P1 1 项（A01 已修复）；P2 5 项（A02/A03/A14 修复，A04 BLOCKED，
A15 过程已恢复）；P3 9 项（A05/A06/A11/A12 修复，A07–A10/A13 文档化）。

P10 复审新增：**P2 4 项、P3 8 项，共 12 项，其中 7 项已修复**：

- 已修复：A16（缺输出目录）、A17（`MaxPages` 复用）、A18（验证/启用死锁）、
  A19（无 profile store）、A20（验证图片重定向）、A21（无证据启用）、
  A22（`status` 搜索陈述过期）。
- P11 已修复：A24（DNS TOCTOU + 原生图片重定向）、A26（POST 搜索无分页）、
  A27（SIGINT 取消留下半成品），以及 zip 路径注入与文件名清洗。
- 保留/记录：A23（数据集重叠与孤儿）、A25（搜索部分失败 exit 0，设计选择）。

未发现：panic、死锁、数据竞争（`-race` 全绿）、路径穿越、zip 路径注入、
命令注入、凭据读取、第三方代码执行。输入型网络风险（重定向 SSRF）现已在
直连 dial、声明式路径与原生图片路径三层覆盖。


## 1. 缺陷明细

### A01（P1，已修复）`manifest.json` 不是提交点

- 位置：`catalog/store.go:62`（`Current`）、`:150-153`（`Install` 写 current 后再写 manifest）。
- 条件：`Install` 在写完 `current.json.gz`、尚未写 manifest 时崩溃。
- 预期：旧目录继续生效，历史与 previous 一致。
- 实际（修复前）：`Current()` 只读 `current.json.gz`，会加载未提交的新快照；
  manifest 仍指向旧快照，`rollback` 语义错乱。
- 修复：`Current()` 以 manifest 的 `current` 为唯一真相，`current.json.gz` 降级为缓存；
  manifest 仍最后写。回归：`TestStoreCurrentPrefersManifest`、
  `TestStoreCurrentMissingSnapshot`。
- 状态：已修复并测试。

### A02（P2，已修复）重定向可绕过私网限制（SSRF）

- 位置：`grabber/generic.go:369`（`resolveSafeURL` 只校验首跳）、
  `http/request.go`（旧 `CheckRedirect` 只计数）。
- 条件：profile 站点返回 `302 → http://127.0.0.1/...` 或云元数据地址。
- 预期：每一跳都复检 scheme/host/凭据。
- 实际（修复前）：首跳校验通过后，Go 的 client 会跟随任意重定向。
- 修复：`RequestParams.ValidateRedirect` 在 `CheckRedirect` 中对每一跳调用；
  `generic.go:359` 传入 `checkAllowedURL`（`:399`），与首跳共用同一策略。
  回归：`TestGetBytesRedirectValidation`。
- 状态：已修复并测试。

### A03（P2，已修复）摘要语义混用（压缩字节 vs 解压载荷）

- 位置：`catalog/store.go:269`（`VerifyFile`）、`MangaResources` 导出元数据。
- 条件：拿 gzip 文件的 SHA-256 去比对 `Set.Digest`（载荷摘要）。
- 实际（修复前）：`VerifyFile` 对压缩字节求 sha，与 `Install`/`validate` 不一致；
  文档一度把 `profiles-meta.json` 的摘要说成 gzip 摘要。
- 修复：`VerifyFile` 统一返回解压后 `Set.Digest`；`docs/profile-schema.md`
  明确“摘要针对解压 JSON”，gzip 摘要单列。
- 状态：已修复并文档化。

### A04（P2，路径已补齐，外部授权仍 BLOCKED）没有可用的“授权 + 验证 + 启用”路径

- 位置：`profile/profile.go`（启用前提）、`cmd/profiles_store.go`（P10 新增）。
- 条件：想启用任一候选站点。
- 预期：有记录授权依据、验证证据并启用的受控流程。
- P08 实际：568 条 profile 全部 `authorization=unknown`、`verification=unverified`，
  没有 CLI 可以设置这些字段；`search` 永远返回“无可用站点”。
- P10 修复：新增运行时 store 与 `profiles verify/enable/disable/store`；
  验证不再要求先启用（A18），启用必须有授权证据 + 验证证据 + SHA-256（A21）。
- 仍 BLOCKED 的部分：没有逐站授权文件，随包 568 条仍全部 unknown/unverified/disabled。
  这不是代码缺陷；按用户约束不得伪造授权或删除检查。
- 结论：**机制已可用并实测（临时 store 启用/禁用/备份恢复）**；真实启用数仍为 0。


### A05（P3，已修复）错误输出到 stdout，污染 `--json`

- 位置：`cmd/root.go:422`（原 `fmt.Println(err)`）。
- 条件：任意命令失败且使用 `--json`。
- 实际：JSON 之后多一行纯文本，stdout 不再是合法 JSON 文档。
- 修复：改为 `fmt.Fprintln(os.Stderr, err)`；实测 `search --json` 的 stdout
  只有一行 JSON，exit 1。
- 状态：已修复。

### A06（P3，已修复）`search --json` 无站点时 exit 0

- 位置：`cmd/search.go:66-68`。
- 实际（修复前）：JSON 分支 `return nil`，脚本无法区分“空结果”和“不可用”。
- 修复：JSON 分支也返回 error，exit 1；并给命令加 `SilenceUsage`，避免
  运行时错误打印整页用法。
- 状态：已修复并实测。

### A07（P3，接受）锁的陈旧判定只有 2 分钟

- 位置：`catalog/store.go:236`（`time.Since(info.ModTime()) < 2*time.Minute`）。
- 条件：一次 install 超过 2 分钟（16 MiB 上限下几乎不可能），或进程被暂停。
- 影响：第二个进程可能删除仍有效的锁并并发写。
- 处理：接受。原子 rename + manifest 提交点已把损坏面降到最低；后续可改为
  锁文件内 PID + 进程存活检测。

### A08（P3，P10 已修复）`MaxPages` 同时限制分页数与图片数

- 位置：`grabber/generic.go`（旧分页循环/图片截断）。
- 影响：无法分别为“最多翻几页”和“每章最多几张图”设限；对超长章节会少图。
- 修复：新增 `Limits.MaxImages`（默认 300，0–2000），图片收集用
  `MaxImages`，`MaxPages` 只限制 HTML 分页；schema/CLI/测试同步。
- 状态：已修复并测试（`TestProfileAdapterFoolSlideMaxImages`、profile store 测试）。

### A09（P3，P10 已修复）profile 只有嵌入副本，没有安装/覆盖机制

- 位置：`profile/load.go`（旧 `Embedded`）、`cmd/search.go`。
- 影响：更新 profile 必须重新编译二进制；与 catalog 的 `Store` 不对称。
- 修复：新增 `profile/store.go` 运行时覆盖层 + `profile.Active()`；
  未知 ID fail closed，启用必须有证据，原子保存/`.bak`/陈旧锁接管。
- 状态：已修复；CLI 启用/禁用/备份恢复实测通过。


### A10（P3，接受）目录计数可能滞后于数据库

- 位置：`catalog` 嵌入快照与 `MangaResources/database/manga.db` 各自版本。
- 影响：上游重建后未重新导出，`catalog stats` 仍是旧数字；`validate` 只比对
  摘要，不比对数据库。
- 处理：`update.ps1 -Step db,export` 为唯一入口；文档写明“以嵌入摘要为准”。

### A11（P3，已修复）分页图片相对 URL 使用了错误的 base

- 位置：`grabber/generic.go:210-223`（`appendImages`）。
- 条件：第 2 页的图片是 `2.png` 这类相对路径。
- 实际（修复前）：用系列页（`.../1/`）解析，得到 `.../1/2.png` 而非
  `.../1/2/2.png` 之类的真实地址。
- 修复：改为用当前页 URL 作 base；回归 `grabber/generic_page_test.go`。

### A12（P3，已修复）重复安装同一快照会堆积历史

- 位置：`catalog/store.go:113-121`。
- 实际（修复前）：同摘要重复 install 会新增历史条目并可能淘汰旧快照。
- 修复：同摘要幂等 no-op；回归 `TestStoreReinstallIsIdempotent`。

### A13（P3，接受）`sites --json` 返回对象而非数组

- 位置：`cmd/sites.go`。
- 影响：与 `catalog search --json` 的数组风格不一致，脚本需按 `adapters` 取。
- 处理：保留（对象带 `count`/`adapters`，信息更全）；在 README 写明。

### A14（P2，已修复）测试假阳性：httptest 的路由忽略 query

- 位置：`grabber/generic_test.go` 初版。
- 条件：`HandleFunc("/manga/one/1/?page=2")` 永远不匹配（ServeMux 只看 path）。
- 影响：分页测试实际上从未请求第 2 页，属于假阳性。
- 修复：单 handler 内按 `r.URL.Query().Get("page")` 分支，并断言 page3 请求数为 0。

### A15（P2，过程，已恢复）`gofmt -w` 批量改写 tracked 文件换行

- 位置：工作区，非代码。
- 条件：对 `cmd catalog grabber http profile internal` 整目录执行 `gofmt -w`。
- 实际：约 140 个 tracked 文件 CRLF→LF，产生 10,198/10,088 行噪声 diff，
  掩盖了真实改动。
- 恢复：`git checkout -- .` + 从 `MangaResources/backups/manga-downloader-p00/files/`
  逐字节恢复 9 个用户文件；`git status` 回到 9 个 M + 未跟踪目录；随后只对
  新文件执行 gofmt。
- 规则：见 `docs/rollback.md` §5。

## 2. P08 补充测试

| 测试 | 目的 |
| --- | --- |
| `TestStoreCurrentPrefersManifest` | 崩溃窗口内旧快照仍生效 |
| `TestStoreCurrentMissingSnapshot` | 快照丢失时报错而非静默降级 |
| `TestGetBytesRedirectValidation` | 重定向目标复检 |
| `TestProfileAdapterRelativePageImages` | 分页相对 URL |
| `TestProfileParseRejectsScript` | 未知字段/脚本注入 |
| `TestProfileAdapterSearch*` | 搜索路径与去重 |
| `FuzzParse`（8 s） | 任意 profile 输入不 panic |

## 3. P10 复审新增缺陷

### A16（P2，已修复）输出目录不存在导致所有保存失败

- 位置：`cmd/root.go`（未创建 `-o` 目录）、`packer/pack.go:104`（只创建章节目录）。
- 复现：`manga-downloader <url> 3-3 -f raw -o /tmp/p10/missing` →
  `mkdir ...: no such file or directory`；CBZ 路径同样失败。
- 修复：`ensureOutputDir` 在下载前 `MkdirAll`，失败即退出并打印
  `cannot create output directory`。
- 证据：`cmd/output_dir_test.go` 3 个测试；真实再漫画第 3 话 raw 4 张 JPEG，
  CBZ 4 条目且 `testzip() == None`。

### A17（P3，已修复）`MaxPages` 语义复用（见 A08）

### A18（P2，已修复）验证/启用死锁

- 位置：`grabber/generic.go` `Test()` 旧逻辑要求 `set.Match`（只含已启用）。
- 复现：未启用 profile 调 `profiles verify` → `no enabled profile matches` 或
  `no profile set loaded`；启用又要求先验证。
- 修复：绑定集合时仍只匹配启用集合；直接验证时按 `a.prof.ID` 校验
  family + host，允许未启用 profile 做只读验证。启用仍受 A04 硬条件约束。
- 证据：`TestFoolSlideLiveStructure`、`profiles verify` 路径、generic 测试。

### A19（P2，已修复）没有 profile store（见 A09）

### A20（P2，已修复）`profiles verify` 的图片重定向可离开公网

- 位置：`cmd/profiles_store.go` `verifyProfile` 图片下载。
- 条件：合法图片 URL 返回 `302 → http://127.0.0.1/...`。
- 修复：新增 `grabber.ValidateURL`、`ProfileAdapter.ValidateRedirect/
  MaxRedirects`；verify 与声明式下载器都逐跳复检；私网需 fixture 放行。
- 证据：`TestProfileAdapterImageRedirectPolicy`。

### A21（P3，已修复）覆盖层可启用“有状态、无证据”的 profile

- 位置：`profile/store.go` `Apply`。
- 修复：启用决策缺少 `evidence` 或 `verification_evidence` 时整体失败
  （`has no evidence trail`）；顺序稳定，先报缺失证据再报未知 ID。
- 证据：`profile/store_test.go`。

### A22（P3，已修复）`status` 在原生搜索实现后仍称“搜索不可用”

- 位置：`cmd/status.go` 旧文案与 `profile.Embedded()`。
- 修复：改用 `profile.Active()`，JSON/文本报告 native searchers、enabled
  profiles、searchable sites、overlay 路径/摘要。
- 证据：最终 `status` 输出 `search 1 site(s): 1 native searcher(s), 0 enabled profile(s)`。

### A23（P3，数据集，记录）候选与原生重叠、18 个孤儿

- 10 个候选域名已在原生适配器域列表中（A 类）；18 个候选没有 catalog/DB 记录。
- 两者是上游导出/去重缺陷，不是解析器缺陷；分类为 A/孤儿，永不自动启用。
- 位置：`MangaResources/reports/p10/p10-candidates.json`、`docs/p10-site-validation.md`。

### A24（P3，P11 已修）DNS-rebinding TOCTOU 与原生重定向

- **修复**：新增 `http/dial.go`。直连模式下 `safeDialContext` 先解析一次，
  对每个 IP 做 `IsBlockedIP` 校验，然后直接向**已校验 IP 字面量**建连，消除了
  “检查后再次解析”的窗口。探针/测试允许 `127.0.0.1`、`::1` 字面量回环，
  其他私有地址一律拒绝（`errBlockedAddress`）。
- HTTP(S) 代理模式仍由代理解析目标（代理是信任边界）；SOCKS5 保持远程 DNS，
  代码注释已说明。
- **修复（原生重定向）**：`downloader.FetchChapterContext` 对未实现 `ValidateRedirect`
  的适配器统一注入 `http.ValidatePublicRedirect`：拒绝非 http(s)、带凭据、
  localhost/`*.local`、以及字面私有地址；回环字面量仅当请求源本身是回环时放行
  （本地 fixture），公网页面无法把下载引到 `127.0.0.1`。合法 CDN 跨域跳转不受影响。
- 证据：`http/dial_test.go`、`downloader/fetch_context_test.go` 的
  `TestFetchChapterRejectsPrivateRedirect` / `TestFetchChapterAllowsLoopbackRedirect`；
  声明式路径仍保留自己的 host 白名单 `ValidateRedirect`。

### A25（P3，残余，设计选择）搜索部分失败仍 exit 0

- 设计选择：单 provider 失败不使聚合失败（错误隔离）；只有全部失败/无匹配
  exit 1。脚本若要求“零错误”需自行检查 JSON `errors` 数组。

### A26（P3，P11 已修）POST 搜索无结果分页

- **修复**：`grabber/search.go` 新增 `ErrSearchNoPagination`；POST 分支在
  `page > 1` 时明确返回该错误，不再重复请求第一页。`cmd/search.go` 将其计入
  `no_pagination`（JSON 字段同名），既不算失败也不虚构分页。
- 同时用 `selectors.search_path` 支持 `slide/search/`、`read/search/` 等前缀，
  并对该字段做 schema 校验（拒绝绝对路径、`..`、反斜杠、`:`、`//`）。
- 证据：`grabber/generic_test.go` 的 `TestProfileAdapterFoolSlideSearchPathOverride`
  （中文查询 `火影`、POST 表单、page 2 返回 `ErrSearchNoPagination`）。

### A27（P3，P11 已修）SIGINT 中途取消可能留下半成品

- **修复（打包）**：`packer/cbz.go` 改为原子发布——同目录临时文件
  `.<name>.part-*`，写完 `Sync` 后通过 `os.Link`（`EEXIST` 即失败）发布，
  仅在 link 不可用时回退到受检 `os.Rename`；失败/中断路径由 `defer` 删除临时文件。
  zip 条目名经 `safeZipEntryName` 规范化，拒绝绝对路径、`..`、空段。
- **修复（取消）**：`downloader.FetchChapterContext` + `cmd/root.go` 的
  `signal.NotifyContext(os.Interrupt, syscall.SIGTERM)`；取消后不再启动新章节、
  不再打包，退出码 130，并打印 `Interrupted: no incomplete archive was kept`。
- 证据：`packer/cbz_atomic_test.go`（原子发布、不覆盖、恶意条目名）、
  `downloader/fetch_context_test.go`（完成/中途取消/页失败）、
  `go test -race ./...` 全部通过。

## 4. 未解决 / 需人工（P11 更新）

1. **A04 授权缺失**：682 个候选全部未授权，真实启用数为 0（外部 BLOCKED）。
2. **A07**：锁 2 分钟陈旧判定，无 PID 存活检查（P3）。
3. **A10**：目录计数可能滞后于数据库（P3，`catalog validate` 只比摘要）。
4. **A13**：`sites --json` 返回对象而非数组（P3，已文档）。
5. **A23**：候选与原生重叠、孤儿候选仍存在（数据集缺陷，P3）。
6. **A25**：搜索部分失败仍 exit 0（设计选择，P3）。
7. 真实站点 live 下载只验证了再漫画（原生）；Keyoapp 0/14、FoolSlide 0/10
   当前不可达；原生 49 站中 19 个仅静态注册。
8. 上游语言字段污染（46 条记录主语言为 ab/af/de 等）未修，需改
   `MangaResources/scripts/deduplicate.py` 的合并策略并全量重跑。

