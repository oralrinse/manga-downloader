# P12G 审计：搜索能力与下载链路

- 审计对象：工作区 `H:\PersonalComputerSoftware\Code\repository\manga-downloader`（HEAD `35fbfa8`，工作区另有 56 项 P11 未提交改动，本次审计以**工作区实际代码**为准；行号均指工作区版本）。
- 审计方式：只读代码走查 + 在 `/tmp/p12g/repo` 拷贝内新增一次性测试（`zz_p12_*_test.go`）+ `httptest` 本地服务器 + 真实 CLI 调参（**未访问任何第三方站点**）。
- 工具链：WSL `go 1.26.5`，`go vet ./...`、`go test ./...`、`go test -race ./...` 基线通过。
- 真实仓库零改动：所有实验文件只存在于 `/tmp` 拷贝；本文件是本次审计唯一新增文件。

---

## 0. 结论速览

| 问题 | 结论 | 标签 |
|---|---|---|
| P11「Provider 1 / 实现 2」 | 两个数字在各自口径下都成立，但合在一起有误导性：第 2 个实现（Keyoapp）在 CLI 里**没有任何入口**，而第 1 个实现（ProfileAdapter）一个类型覆盖 4 个家族/682 个站点。默认安装**真正可搜的站点只有 1 个**（再漫画）。 | VERIFIED |
| 是否真的多站点聚合 | 机制存在（多 provider 串行 + 错误隔离 + 去重 + 分页透传），但**出厂只有 1 个 provider**；要变成多站点必须先有「已启用且已验证」的 profile，而当前 682 个 profile 中 0 个 verified / 0 个 enabled，启用还需要真实站点授权验证。所以现状是「单站点搜索 + 一套可用的聚合框架」。 | VERIFIED |
| 最大的下载链路缺陷 | ① 图片零校验，200 的 HTML 错误页会被当作页面存进 CBZ（`downloader/fetch.go:191-208`）；② 失败不影响退出码，非 bundle 恒 `exit(0)`（`cmd/root.go:414-420`）；③ 无续传/无跳过，重跑全量重下、bundle 中断全丢（`cmd/root.go:294-403`）；④ 自定义文件名模板不含 `{{.Version}}` 且目标已存在 → **死循环**（`packer/pack.go:104-131`）。 | VERIFIED |
| P0 | **无**。未发现不可恢复的数据破坏、越权、RCE、路径穿越（`safeZipEntryName`/`resolveSafeURL`/`ValidatePublicRedirect` 均在位）。最高级别为 P1 ×4。 | VERIFIED |

---

## 1. 把「1 个 Provider / 2 个实现」钉死在代码上

### 1.1 两种口径的精确定义

P11 原文（`docs/final-acceptance.md:80`）：

> 搜索实现 / 聚合 provider | 2（再漫画 JSON + Keyoapp HTML）/ 1（仅再漫画注册）

`docs/p11-final-report.md:19`、`:56-57` 与 `docs/p11-adapter-coverage.md:13-22` 同口径，并明确写了「Keyoapp 不注册为 provider」。

| 口径 | 代码定义 | 基线值 | 证据 |
|---|---|---|---|
| **A. 聚合 provider（注册数）** | `len(grabber.NativeSearchers())` + `len(profile.Set.Enabled())`，即 `cmd/search.go:167-201` 实际构造出的 `searchProvider` 数 | **1** | `grabber/search.go:46-48` 只返回 `zaimanhuaSearcher`；`cmd/status.go:38` `searchable := len(nativeSearchers) + enabledProfiles`；`md status --json` → `"native_searchers":1,"enabled_profiles":0,"searchable_sites":1` |
| **B. `Searcher` 接口实现数** | 实现了 `Search(query string, page int) ([]SearchResult, error)`（`grabber/search.go:15-19`）的具体类型 | **2** | `(*ProfileAdapter).Search`（`grabber/search.go:67`）、`(*Keyoapp).Search`（`grabber/keyoapp.go:232`）；测试用 `[]Searcher{&ProfileAdapter{}, &Keyoapp{}}` 编译期确认恰好 2 个 |
| **C. 49 个原生适配器中「有搜索代码」的** | 在 `grabber/` 下存在 `func (...) Search(` 的原生类型 | **2 / 49**（zaimanhua、keyoapp） | `Select-String -Path grabber\*.go -Pattern 'func \([^)]*\) Search\('` 仅两条命中 |
| **D. 49 个原生适配器中「搜索可用」的** | 被 `NativeSearchers()` 注册、CLI 可达 | **1 / 49**（zaimanhua） | `grabber/search.go:46-48`；Keyoapp 的 `Search` 在 `cmd/search.go` 中无任何引用（dead code） |
| **E. 4 个通用家族是否支持搜索** | `genericSpecs` 是否有 `searchItem`/`searchLink`（`grabber/generic.go:52-92`） | **4 / 4**：madara / mangareader / mangathemesia（GET，`?s=`），foolslide（POST，`/search/`） | 见 1.2 的 URL 模板表 |
| **F. 可搜索站点数（出厂默认）** | A 口径 | **1**（再漫画） | `md status --json`；`md search 火影 --family madara` → `682 profiles exist but none is enabled` |
| **G. 理论上限** | 1 + 682（每个 profile 是一个站点，启用并验证后） | **683** | profile 库统计：total 682 / verified 0 / enabled 0 |

### 1.2 4 个家族搜索 URL 模板

`grabber/search.go:58-63`（GET 家族）与 `grabber/generic.go:52-92`（foolslide）：

| 家族 | 方式 | 搜索 URL/路径 | 选择器（item / link） |
|---|---|---|---|
| madara | GET | `/?s=%s&post_type=wp-manga` | `.c-tabs-item__content` / `h3 a, a[href]` |
| mangareader | GET | `/?s=%s` | `.manga-item, .listupd .bs` / `.listupd .bs` |
| mangathemesia | GET | `/?s=%s` | `.listupd .bs .bsx` / `.listupd .bs` |
| foolslide | **POST** | `search/`，表单字段 `search` | `div.list div.group, div.group` / `.title a, a[title]` |

再漫画（native）：`https://v4api.zaimanhua.com/api/v1/comic2/search?keyword=<q>&page=N&size=20`（`grabber/search_native.go:18-21,57`）。

### 1.3 判定

- 「实现数量 2」：**成立但不完整**。它数的是「写了一个 `Search` 方法」的类型，而不是「用户能用的 provider」。Keyoapp 的 `Search` 从 CLI 完全不可达（`cmd/search.go:167-201` 只消费 `NativeSearchers()` 与 `set.Enabled()`），只有 fixture 测试在调用它。换句话说，这 2 个实现里 **50% 是死代码**。
- 「Provider 1」：**成立**，且这是用户实际得到的数字：`md search` 只会打再漫画一个站点。
- 真正的口径应是三个数：**接口实现 2 个 / CLI 可达 provider 1 个 / 出厂可搜站点 1 个（潜在 683）**。P11 的写法会让读者把「2」误读成「2 个站点可搜」。

---

## 2. 聚合搜索逐项评估

### 2.1 调用模型：串行 + 强制间隔

`cmd/search.go:133-163`：

```go
for i, p := range providers {
    if i > 0 && delay > 0 { time.Sleep(delay) }   // :137-139
    ...
    results, err := searchProviderWithTimeout(p, query, page, timeout) // :141
```

- 串行、无并发；`--delay` 默认 1s、上限 30s，作用于 **provider 之间**（不是 per-host、也不是 per-request）。
- 实测：`TestP12AggregateOrderDedupeKeyAndDelay` 证明 provider 按切片顺序 `a,b` 调用，delay=250ms 时两次调用间隔 ≥240ms。
- **标签：VERIFIED**。

### 2.2 错误隔离

- 单 provider 失败只记录到 `out.Errors` 并 `continue`（`cmd/search.go:142-149`），不会中止整体。
- 全部失败且零结果时返回 `all %d providers failed`（`:114-116`）；部分失败但 ≥1 结果时退出码 0、warning 走 stderr（`:110-112`）。
- 实测：`TestExecuteSearchIsolatesProviderErrors` + 新增 `TestP12AggregateOrderDedupeKeyAndDelay`（第二个 provider 报错，第一个结果仍在）。**VERIFIED**。
- 注意：一条 `ErrSearchNoPagination` 被计入 `Errors` 又在 `:114` 被减掉，因此「分页不支持」不会被误判为「全部失败」。**VERIFIED**。

### 2.3 去重：只按「完全相同的 URL 字符串」

`cmd/search.go:151-160`：

```go
if seen[r.URL] { continue }
seen[r.URL] = true
```

- 不做规范化（scheme/host 大小写、尾斜杠、`www.`、query 顺序），不做 title 去重。
- 实测：`https://a.example/1` 与 `https://a.example/1/` 同时保留（3 条结果），完全相同的 URL 被丢弃。
- 跨站点基本不会碰撞（域名不同），所以聚合结果本质是**并集**，没有「同一系列多站点合并」。
- **标签：VERIFIED（缺陷 P3，见 D-16）**。

### 2.4 分页：page N 透传给每个 provider，不是全局偏移

- `--page`（1-100，默认 1）被原样传给每个 provider（`:141`）。因此「聚合第 N 页」= 每个 provider 各自第 N 页的并集，不是全局 offset。
- 对 GET 家族，`grabber/search.go:113-120` 在模板 URL 后追加 `?paged=N` / `&paged=N`。
- 对 native 再漫画，`grabber/search_native.go:57` 拼 `&page=N&size=20`。
- 实测：`TestP12ProfileSearchGETEncodingAndPaging` 捕获到 page 2 请求带 `paged=2`；`grabber/search_native_test.go` 断言 `page=1&size=20`。
- **隐藏风险（PARTIAL/UNVERIFIED）**：`paged=` 是 WordPress 主查询变量，但真实站点是否接受（而不是 301 到 `/page/2/?s=`）无法在本地证明；mangareader 家族不一定是 WordPress，若站点忽略 `paged`，返回的仍是第 1 页内容——`executeSearch` 会因 URL 完全相同而全部丢弃，表现为「第 2 页为空」而不是报错。按任务约束未爬第三方站点，故标 UNVERIFIED。

### 2.5 POST 搜索的分页：显式报错，不静默重复第 1 页

- `grabber/search.go:85-87`：POST 家族（仅 foolslide）`page > 1` 时直接返回 `ErrSearchNoPagination`（`grabber/search.go:56`），**不发第二次请求**。
- `cmd/search.go:143-146` 把它转成 `"%s: %s (page %d unavailable, only page 1 exists)"` 警告并继续，`NoPagination` 计数进 JSON。
- 实测：`TestP12ProfileSearchPOSTNoPagination`——POST 路径 `/search/`、body 精确为 `search=%E7%81%AB%E5%BD%B1+%E5%BF%8D%E8%80%85`；page 2 返回 `ErrSearchNoPagination` 且服务端只收到 1 次请求。**VERIFIED（无静默重复）**。
- 代价：混合 provider 聚合时，第 2 页起对 POST 站点就是**覆盖缺口**（不是重复数据）。属于设计取舍，但 CLI 帮助/文档没有讲清「第 2 页起只有部分站点参与」。

### 2.6 中文关键词编码

- GET 家族：`fmt.Sprintf(tmpl, url.QueryEscape(query))`（`grabber/search.go:113`）。
- POST 家族：`url.Values{field: {query}}` 经 `fetchDocBytes` 编码（`grabber/search.go:100`）。
- native：`url.QueryEscape(query)`（`grabber/search_native.go:57`）。
- 实测（本地假服务器记录**原始 query bytes**）：`s=%E7%81%AB%E5%BD%B1+%E5%BF%8D%E8%80%85`、`keyword=%E7%81%AB%E5%BD%B1+%E5%BF%8D%E8%80%85`、POST body `search=%E7%81%AB%E5%BD%B1+%E5%BF%8D%E8%80%85`——标准 UTF-8 百分号编码，空格为 `+`，正确。**VERIFIED**。
- GBK：49 个原生适配器里没有任何搜索实现会发 GBK；4 个家族按 UTF-8 发送。若未来接入 GBK 站点（如部分老站）会乱码，当前不构成缺陷。**VERIFIED（当前无 GBK 搜索路径）**。

### 2.7 超时与取消

- 每 provider 一个 goroutine + `time.After(timeout)`（`cmd/search.go:221-240`），默认 25s，范围 1s–5m。
- **没有 context 取消**：超时后 goroutine 继续跑（`:234-238` 注释自认「provider 自己的 HTTP 超时更短，会自己结束」）。profile 抓取实际是 15s 超时 × 2 次尝试 + 250ms（`grabber/profile.go:256-263`、`grabber/generic.go:554-560`），所以最坏可到 ~30s，**会超过 25s 的聚合超时**。
- 没有整体 deadline：N 个 provider 最坏 N×(25s+delay)。默认 1 个 provider 无所谓；一旦用户启用几十个 profile，搜索会变成分钟级。
- 实测：`TestP12ProviderTimeoutDoesNotCancelWork`——`searchProviderWithTimeout` 在 <100ms 返回 timeout，而 provider goroutine 在 120ms 后才结束（证明没有取消）。**VERIFIED（缺陷 P2/P3：D-12、D-14）**。

### 2.8 限速

- 搜索路径**没有 per-host limiter**：全仓 `rate.?limit|limiter|x/time/rate|Ticker` 只在 `grabber/mangadex.go:35,41,167`（mangadex `/at-home` 的 39 次/分 ticker）命中，与搜索无关。
- 唯一的节流是 provider 之间的固定 `--delay`（`cmd/search.go:137-139`，默认 1s）。同一 host 有多个 profile 时，1s 间隔对站点也算克制；但 `--delay 0` 时无任何保护。
- **标签：VERIFIED（无 per-host limiter，属 P3）**。

### 2.9 结果交接给下载引擎

- 结果里的 `URL` 是系列页 URL；`md download <url>` 会重新走 `IdentifySite`（`grabber/site.go:99-118`，注册表顺序匹配，第一个 `Test()` 为真者胜），**不信任 provider 的 `Site` 字段**（该字段只用于展示）。
- 再漫画端到端实测：`searchZaimanhua` 返回 `https://manhua.zaimanhua.com/details/73103` → `NewZaimanhua(g).Test()==true` → `IdentifySite()` 返回 `*Zaimanhua`。**VERIFIED**。
- profile 结果：URL 是站点真实域名，交接依赖「该 profile 已启用 + `Test()` 能抓取并识别章节列表」。当前 0 个 enabled，无法端到端验证；`--allow-private-hosts` 的 profile 在本地 fixture 下可识别，但真实站点未测。**PARTIAL/UNVERIFIED**。
- Keyoapp 结果：CLI 根本产不出（见 2.1 的 provider 构建），所以「Keyoapp 搜索 → 下载」链路在 CLI 上不存在。**VERIFIED（不可达）**。

### 2.10 CLI 行为观察（实测）

| 命令 | 结果 | 标签 |
|---|---|---|
| `md search 火影 --site nosuchsite` | exit 1，`no searchable site matches --site "nosuchsite"`，**打印两次**（cobra + 自打印） | VERIFIED |
| 同上 `--json` | `{"error":...,"errors":[...],"providers":[],"query":"火影","results":[],"sites":0}`，**缺 `page`/`no_pagination` 键**（schema 与成功路径不一致） | VERIFIED |
| `md search 火影 --timeout 100ms` | `Error: timeout must be between 1s and 5m`，exit 1（先校验后建 provider） | VERIFIED |
| `md search --help` | family 帮助只列 `(native, madara, mangareader, mangathemesia)`，**漏 foolslide**（`cmd/search.go:252`） | VERIFIED |
| `md search 火影 --family foolslide` / `--family madara` | exit 1：`682 profiles exist but none is enabled and no native provider was selected`——family 过滤本身工作，但没有可用 profile | VERIFIED |
| `md status --json` | `native_searchers:1, enabled_profiles:0, searchable_sites:1`，`profiles total 682 / verified 0 / enabled 0` | VERIFIED |

补充：`--site` 的帮助写的是 "provider id/name or profile host"，但 `searchFilterMatch` 只比较 `ID`/`Name`（`cmd/search.go:206-208`），**按域名过滤不生效**（P3，D-17）。

---

## 3. 下载链路逐项评估

### 3.1 重试策略

- `-r/--retry` 默认 1，硬上限 3（`cmd/root.go:495`）；总尝试次数 = 1 + retries。
- 退避：线性 `retryDelay * (attempt+1)` = 1s、2s、3s，`retryDelay` 是可被测试覆盖的包变量（`downloader/fetch.go:21,183`）。
- **所有错误一律重试**：没有按状态码/错误类型分类。`http/request.go:167-168` 把任何非 200 都变成同一句 `received %d response code`。
- 实测（`TestP12RetryCountsAndClassification`，Retry=2）：`/ok` 1 次；`/notfound`(404) **3 次**；`/boom`(500) 3 次；`/empty`(200,0 字节) 3 次。
  - → **404/403 被无谓重试（浪费）**；500 重试是对的；空 body 重试是对的。
- 429 没有 `Retry-After` 处理，退避固定线性。
- 重试对 `transform`（图转 JPEG）失败同样生效——会重新下载整页。
- **标签：VERIFIED**。

### 3.2 并发限制

- 章节级：`g := make(chan struct{}, s.GetMaxConcurrency().Chapters)`（`cmd/root.go:223`），launch 时 `select { case g <- struct{}{}: case <-ctx.Done(): }`（`:285-290`），每条退出路径都 `<-g`（`:298,306,313,365,373,402`），`wg.Wait()` 后 `close(g)`（`:406-407`）。
- 页面级：`guard := make(chan struct{}, site.GetMaxConcurrency().Pages)`（`downloader/fetch.go:43`），launch 前 `select guard <- / ctx.Done`（`:55-60`），每页成功/失败路径都释放（`:96-100` 等）。
- 实测（`TestP12PageConcurrencyCap`）：12 页、Pages=3、handler 睡 25ms → 峰值在飞 2–3，最终 12 个文件。**页面级 VERIFIED（运行时）**。
- 章节级没有运行时注入点（`cmd` 包依赖真实 Site），只能代码走查：信号量 + 每条路径释放，未见泄漏/死锁；`-C 0` 时是无缓冲 channel，效果为串行而不是死锁。**VERIFIED（代码）/ PARTIAL（未运行时验证）**。
- 真实并发上限是 Chapters×Pages（默认 5×10=50 个页面请求在飞），这是有意的，但帮助文本没有点明乘数关系。
- 旗标硬上限在 `-c 5 / -C 10 / -r 3`（`cmd/root.go:486-487,495` + `grabber/site.go:201-208`），帮助文本已写明 "hard-limited"，故不算静默缺陷。

### 3.3 图片响应校验：**几乎没有**

`downloader/fetch.go:191-208` 只做两件事：非 200 报错、`len(data)==0` 报错（`:205-206`）。**不检查**：

- `Content-Type`（`http/request.go` 只读状态码，不读头）；
- magic bytes（`imgfmt.Sniff` 只在打包命名时用于选扩展名，`packer/imgfmt/imgfmt.go:25`，且 `extFromContent` 对未知内容回退 `"jpg"`，`packer/raw.go:48-53`）；
- 响应体大小上限（`io.ReadAll` 无界，`:198`）；
- 解压/解码是否成功（不 decode 图片）。

实测（`TestP12HTML200StoredAsPage`）：服务器返回 `200 Content-Type: text/html`、body `<html><body>captcha / error page</body></html>` → `FetchChapterContext` **无错误**，`File.Data` 就是这段 HTML，`imgfmt.Sniff(data)==""`。随后打包会把它命名成 `000.jpg` 塞进 CBZ。

补充实验：把同样 3 条 HTML 写成 `html.cbz`，`go run ./tools/verify-cbz` 报 `FAIL ... entry "000.jpg" is not a recognised image`——**只有手动跑 verify-cbz 才能发现**，下载器自己从不校验。

**标签：VERIFIED（缺陷 D-01，P1）**。

### 3.4 临时文件

- CBZ：`os.CreateTemp(dir, "."+base+".part-*")`，与目标**同目录**（`packer/cbz.go:40`），失败时 defer 删除（`:99-102`），实测 `TestP12ArchiveCBZCleansTempOnFailure` 失败后目录为空。**VERIFIED**。
- raw 格式：没有临时目录，直接 `os.Mkdir(dirname)` 后逐页 `os.WriteFile`（`packer/raw.go:24,35`）；中断会留下半个目录且无清理/无标记。**VERIFIED（P3，D-23）**。

### 3.5 CBZ 原子发布

`packer/cbz.go:34-104` 顺序：同目录 temp → `zip.NewWriter` 写完全部 entry → `w.Close()` → `tmp.Sync()` → `tmp.Chmod(0666)` → `tmp.Close()` → `os.Link(tmp, filename)`。

- 同目录 + 硬链接 = 原子且**不覆盖**；`EEXIST` 变成 `os.ErrExist`，驱动 `pack()` 的版本号 +1 重试。实测 `TestP12ExistingCBZNotOverwritten`：第二次 `ArchiveCBZ` 返回 `os.ErrExist`，原文件内容完好。**VERIFIED**。
- 正常路径下最终文件不会「半可见」：链接发生在完整写入 + fsync 之后。
- 缺陷：
  - 若 `os.Link` 因文件系统不支持而失败，回退是 `Lstat` 检查 + `os.Rename`（`:92-97`）——TOCTOU，rename 会**覆盖**在窗口内出现的同名文件，与「不覆盖」承诺矛盾（P3，D-25）。
  - `tmp.Chmod(0666)` 忽略 umask → 产物 `-rw-rw-rw-`（实测），多用户机器上世界可写（P3，D-24）。
  - 链接后没有对父目录 fsync，掉电窗口内可能丢目录项（P3，未实测）。

### 3.6 中断 / 续传 / 跳过已存在

- 中断：`ctx` 一路传到页面 GET（`downloader/fetch.go:70-74`），Ctrl+C → `Interrupted: no incomplete archive was kept`，exit 130（`cmd/root.go:409-412`）。已发布的单章 CBZ 保留，bundle 因为「最后一次性打包」**什么都不留**。
- **无续传**：全仓没有断点/进度文件；没有 `os.Stat` 目标文件做跳过（`grep resume|skip|os.Stat` 只命中打包版本号与测试）。
- **`--bundle` 不跳过已存在**：重跑同一区间会在 `pack()` 里因 `EEXIST` 把 `Version` +1，生成 `... v2.cbz` 的完整副本，而不是复用/跳过（`packer/pack.go:122-125` + 默认模板 `packer/filename.go:28`）。
- 非 bundle 重跑：每个章节重新下载全部页面，已存在的单章 CBZ 变成 `v2`。
- 实测支撑：`TestP12DefaultTemplateBumpsVersion`（第二次得到 `v2`）、`TestP12ExistingCBZNotOverwritten`。
- **标签：VERIFIED（缺陷 D-03，P1）**。

### 3.7 文件完整性

- zip writer 正常 `Close()`（写 central directory），temp 有 `Sync()`；CRC 由 `zip.Writer` 在写入时计算并写入。
- **但代码从不校验产物**：没有回读、没有 CRC 比对、没有调用 `tools/verify-cbz`。
- `tools/verify-cbz` 本身有盲区：它只读每条 entry 的**前 12 字节**做 `imgfmt.Sniff`，然后检查扩展名与 `UncompressedSize64 != 0`、`images >= 3`（`tools/verify-cbz/main.go:69-98`）。Go 的 zip reader 只有在**读完一条 entry 到 EOF** 时才校验 CRC，所以它**从不验 CRC**。
- 实验证明：
  - `good.cbz` → `OK`，exit 0。
  - `html.cbz` → `FAIL ... not a recognised image`。
  - 用 Python `zipfile` 定位 entry `000.jpg` 的 `header_offset` 与 `compress_size`（319），在 `data_start + 90%` 处翻转一个字节（0xa8→0x57）得到 `good-corrupt2.cbz`：`verify-cbz` 打印 **`OK`，exit 0**；而 Python `z.read("000.jpg")` 报 `Error -3 while decompressing data: invalid distance too far back`（其余 entry 正常）。
  - 另一次在 data_start 直接翻转的尝试被 `flate: corrupt input before offset 3` 抓到（因为破坏了 deflate 流开头），说明能否抓到纯属运气。
- **标签：VERIFIED（缺陷 D-07，P2）**。

### 3.8 页面顺序与重复页

- 顺序：`sort.SliceStable(res, func(i,j) { return res[i].Page < res[j].Page })`（`downloader/fetch.go:136`），并发完成顺序不影响最终顺序；打包再按索引 `%03d` 顺序命名（`packer/pack.go:78-102`）。**VERIFIED（代码）**。
- 重复页：**没有按 URL 去重**。`TestP12DuplicatePageURLDownloadedTwice`：同一 URL 写两次 → 2 个文件、服务端 2 次命中。若站点章节页重复列同一张图，CBZ 里就有两份（P3，D-28）。
- 同名 entry：命名是按序 `000.jpg` 递增，不会重名；bundle 内 `Chapter 0001/000.jpg`，重复章节号用 ` (2)` 后缀区分（`packer/pack.go:45-52`）。

### 3.9 退出码与静默丢失（bundle 特有）

- 非 bundle 路径：章节错误只 `color.Red` 打印并 `return`（`cmd/root.go:360-367`），最后 `p.Wait(); exit(0)`（`:414-420`）——**即使所有章节都失败也返回 0**。
- bundle 路径：失败章节被 `continue` 掉，`PackBundle` 用剩余章节打包；只有「打包本身出错」才 `exit(1)`（`:453-456`）。所以「缺了 3 章的 bundle」退出码 0，用户不看进度条不会知道。
- 这一点被 `tools/verify-cbz/main.go:15-16` 的注释直接承认：*"The downloader exits 0 even when individual chapters or pages fail, so smoke tests must inspect the produced archives"*——即 P11 已经知道，并用外部工具兜底，但没有修 CLI 退出码。
- **标签：VERIFIED（缺陷 D-02，P1）**。

### 3.10 bundle 的内存与重复抓取

- `--bundle`：所有章节的所有页面 `Data` 在 `downloaded` 里驻留到打包结束（`cmd/root.go:398`）。真实样本 221 章 / 9565 页 / 915MB → 峰值约 1GB 内存（外加 zip 压缩缓冲）。
- 预扫描：为了算进度条总页数，先**串行**对每章调一次 `s.FetchChapter(chap)`（`cmd/root.go:248-259`），下载阶段在 `:302` 再调一次——每章的章节页 HTML 被请求 **2 次**。预扫描的错误被静默忽略（`:256-258`），且用的是无 ctx 的 `FetchChapter`（`:255`），预扫描期间 Ctrl+C 只能等当前章结束。
- **标签：VERIFIED（代码）/ PARTIAL（未跑真实大系列到 OOM）**。

---

## 4. 缺陷清单（P0–P3）

> 「P11 漏报」：是 = P11 文档未提及；部分 = 提及了但影响被低估/用外部工具兜底；否 = P11 已声称修复且本次复核通过。

| ID | 级别 | 位置 | 触发 | 证据 | 影响 | P11 漏报 |
|---|---|---|---|---|---|---|
| D-01 | **P1** | `downloader/fetch.go:191-208`；`http/request.go:167-168` | 站点对图片 URL 返回 200 的 HTML/验证码/错误页 | `TestP12HTML200StoredAsPage`：无错误、Data 即 HTML、Sniff 为空；`html.cbz` 仅被 verify-cbz 发现 | CBZ 里混入 HTML 当 `.jpg`，下载器自认成功 | 是 |
| D-02 | **P1** | `cmd/root.go:360-367,414-420,453-456` | 任一章/页失败 | 代码路径；`tools/verify-cbz/main.go:15-16` 自证 | 自动化无法用退出码判断成败；bundle 可静默缺章 | 部分（已知，未修） |
| D-03 | **P1** | `cmd/root.go:294-403`；`packer/pack.go:122-125` | 中断后重跑 / 重复下载同一区间 | 无 `os.Stat`/断点代码；`TestP12DefaultTemplateBumpsVersion` 生成 v2 | 全量重下；bundle 中断零产物；带宽与时间成倍浪费 | 是 |
| D-04 | **P1** | `packer/pack.go:104-131` + `packer/filename.go:28` | `-t` 模板不含 `{{.Version}}` 且目标文件已存在 | `TestP12PackLoopsForeverWhenTargetExists`：400ms 未返回，只能删目录打断 | **死循环**（反复写整包临时文件），CPU/IO 打满，只能 Ctrl+C | 是 |
| D-07 | P2 | `tools/verify-cbz/main.go:69-98` | 归档内容位翻转（非 deflate 头部） | `good-corrupt2.cbz`：verify-cbz `OK`，Python 解压报 `invalid distance too far back` | 完整性工具给出假阴性；下载器自身从不校验 | 是 |
| D-08 | P2 | `downloader/fetch.go:70-74`；`http/proxy.go:39-70` | 站点接受连接后不返回响应 | 页面请求 `Timeout` 为零、transport 无 `ResponseHeaderTimeout`/读超时 | 单页可永久挂起，只能 Ctrl+C | 是 |
| D-09 | P2 | `downloader/fetch.go:198` | 图片响应体超大/无限流 | `io.ReadAll` 无 `LimitReader`（`http/bytes.go` 的有界版本未被使用） | 单页可耗尽内存；与 bundle 全量驻留叠加 | 是 |
| D-10 | P2 | `downloader/fetch.go:96-115` | 一页失败、其余页仍在飞 | `TestP12FailureReturnsBeforeSlowPagesFinish`：1.145ms 返回，慢页 400ms 后仍在跑 | 章节错误快速返回，后台继续下载但结果丢弃，浪费带宽 | 是 |
| D-11 | P2 | `downloader/fetch.go:160-188` | 404/403 | 404 请求 3 次（Retry=2） | 无谓重试；固定线性退避，无 429/`Retry-After` | 是 |
| D-12 | P2 | `cmd/search.go:133-163,221-240` | 启用大量 profile 或站点慢 | 无全局 deadline；每 provider 25s 串行 | 搜索总时长 N×25s，可能数十分钟 | 是 |
| D-13 | P2 | `cmd/search.go:167-201`；`grabber/keyoapp.go:232` | 用户期望「2 个实现」可用 | Keyoapp `Search` 在 `cmd/` 无引用 | 文档口径误导；第二条搜索链路实际不存在 | 部分（P11 写「不注册」但计入实现数） |
| D-05 | P2 | `cmd/root.go:398` | `--bundle` 大系列 | 221 章/9565 页/915MB 样本 → 约 1GB 常驻 | OOM/swap；无法流式打包 | 是 |
| D-06 | P2 | `cmd/root.go:248-259` + `:302` | `--bundle` | 每章 `FetchChapter` 调 2 次；预扫描串行 | 章节页请求翻倍，慢站点上预扫描本身耗时翻倍 | 是 |
| D-14 | P3 | `cmd/search.go:221-240` | provider 超时 | 超时后 goroutine 继续（实测 120ms 后才结束） | goroutine 泄漏（进程将退出，影响有限） | 是 |
| D-15 | P3 | `cmd/search.go:157-159` | 结果数达到 `--limit` | 提前 `return`，后续 provider 不再调用、其错误不收集 | 覆盖偏向靠前的 provider；`--json` 的 `errors` 不完整 | 是 |
| D-16 | P3 | `cmd/search.go:151-160` | 同站 URL 尾斜杠/规范化差异 | `https://a.example/1` 与 `/1/` 同时保留 | 聚合结果重复条目 | 是 |
| D-17 | P3 | `cmd/search.go:203-219,251` | `--site <域名>` | 只比较 ID/Name，不比较 host | 帮助文本承诺的按域名过滤不生效 | 是 |
| D-18 | P3 | `cmd/search.go:252` | `--family foolslide` | help 未列 foolslide，但实际可用 | 用户不知道 foolslide 支持搜索 | 是 |
| D-19 | P3 | `cmd/search.go:80-86` | 无可用 provider + `--json` | JSON 缺 `page`/`no_pagination` 键 | 消费方 schema 不一致 | 是 |
| D-20 | P3 | `cmd/search.go:137-139,257` | 多 profile 同 host / `--delay 0` | 无 per-host limiter（全仓仅 mangadex 有 ticker） | 对站点可能过快 | 是 |
| D-21 | P3 | `grabber/search.go:113-120` | 非 WordPress 家族的 GET 分页 | 只追加 `paged=`，无 `/page/N/` 回退 | 站点忽略该参数时第 2 页为空（非报错） | 是（UNVERIFIED 实数） |
| D-22 | P3 | `grabber/search.go:85-87` | page ≥ 2 且含 POST 家族 | 显式 `ErrSearchNoPagination` | 第 2 页起站点覆盖不完整，文档未说明 | 是 |
| D-23 | P3 | `packer/raw.go:19-41` | `-f raw` 中断 | 直接 Mkdir+逐页写，无 temp/清理 | 半成品目录残留；重跑生成 `v2` 目录 | 是 |
| D-24 | P3 | `packer/cbz.go:78` | 任何 CBZ | `tmp.Chmod(0666)` 绕过 umask | 产物世界可写 | 是 |
| D-25 | P3 | `packer/cbz.go:92-97` | 文件系统不支持硬链接 | `Lstat` + `Rename` 回退 | TOCTOU：窗口内可覆盖同名文件 | 是 |
| D-26 | P3 | `packer/cbz.go:68`；`packer/raw.go:38` | `progress == nil`（库/测试调用） | 实测 SIGSEGV panic | 库 API 不健壮；生产调用均传函数 | 是 |
| D-27 | P3 | `tools/verify-cbz/main.go:35,97-98` | 1–2 页的短章 | `MinPages=3`，少于 3 张即 FAIL | 合法短章被误判失败 | 是 |
| D-28 | P3 | `downloader/fetch.go:41-153` | 章节内重复图片 URL | 实测 2 次下载、2 个文件 | 归档体积膨胀；无法去重 | 是 |
| D-29 | P3 | `cmd/root.go:255-258` | `--bundle` + 预扫描 | 用无 ctx 的 `FetchChapter` 且忽略错误 | 预扫描不可中断；错误被吞（下载阶段会再报一次） | 是 |

P0：**无**。理由：没有路径能在不报错的情况下覆盖已有好文件（`os.Link` no-clobber 生效；回退路径需竞态）、没有路径穿越（`packer/cbz.go:111` `safeZipEntryName`、`grabber/generic.go:632` `resolveSafeURL`、`http/redirect.go:24` `ValidatePublicRedirect`）、URL 由适配器解析且下载层有私网拨号拦截（`http/dial.go:27-50`）。

---

## 5. 结论标签汇总

- **VERIFIED**：第 1 章全部计数；2.1–2.10 的全部运行时结论；3.1、3.2（页面级）、3.3、3.4、3.5（正常路径）、3.6、3.7（verify-cbz 盲区）、3.8、3.9、3.10（代码）。
- **PARTIAL**：章节级并发的运行时验证（无 CLI 注入点，仅代码走查）；profile 搜索结果的下载交接（无 enabled profile 可端到端跑）；bundle 内存峰值（按样本推算，未跑到 OOM）；`verify-cbz` 对短章的误报（代码推断 + 阈值，未造 2 页样本实测）。
- **UNVERIFIED**：GET 家族 `paged=` 在真实 WordPress/非 WP 站点上的分页语义（任务约束禁止爬第三方站点）；`os.Link` 回退路径在 exFAT/SMB 上的实际行为；掉电窗口内目录项丢失。
- **BLOCKED**：无（没有因权限/环境完全做不了的检查；profile 端到端属于缺前置条件，归 UNVERIFIED）。
- **FAILED**：无（所有本地实验均得到预期可解释的结果）。

---

## 6. 证据与复现

一次性测试（只在 `/tmp/p12g/repo`，**未提交**）：

| 文件 | 覆盖 |
|---|---|
| `grabber/zz_p12_search_test.go` | Searcher 清单（2 实现/1 注册/3 GET 家族/1 POST 家族）、GET 原始 query 字节与 `paged=2`、POST body 与 `ErrSearchNoPagination`、再漫画结果 → `IdentifySite` 交接 |
| `cmd/zz_p12_search_test.go` | 串行顺序与 delay、精确 URL 去重、per-provider 超时不取消、`--limit` 提前截断 |
| `downloader/zz_p12_download_test.go` | 404/500/空 body 各 3 次请求、HTML 200 被存为页面、页面并发峰值、重复 URL 双下载、失败快速返回 |
| `packer/zz_p12_pack_test.go` | 无 Version 模板死循环、默认模板 v2、失败清理 temp、已存在 CBZ 不覆盖、产物写入 |

命令（WSL，拷贝内）：

```bash
cd /tmp/p12g/repo
/home/larva/.local/go/bin/go test ./cmd -run P12 -v
/home/larva/.local/go/bin/go test ./grabber ./downloader ./packer -run P12 -v
/home/larva/.local/go/bin/go run ./tools/verify-cbz /tmp/p12g-artifacts/*.cbz
/tmp/p12g/md search 火影 --family madara
/tmp/p12g/md status --json
```

产物：`/tmp/p12g-artifacts/{good,html,good-corrupt2}.cbz`（good=3 张 JPEG 魔数；html=3 条 HTML；good-corrupt2=CRC 损坏但 verify-cbz 通过）。

环境限制说明：

- 真实仓库工作区在审计前即存在 56 项未提交改动（P11 修复），本审计以工作区代码为准；审计期间未修改任何业务文件、未触碰 git 状态，`docs/p12-audit/search-download.md` 为唯一新增。
- 未访问第三方站点；所有搜索/下载行为测试均对 `httptest` 本地服务器。
- 审计过程中的命令报错：一次 `wsl -e bash -lc "... \$PATH ..."` 因 PowerShell 变量展开报 `export: /tmp/p12g/repo not a valid identifier`，改为整段单引号后修复；`git` 的 LF→CRLF warning 属仓库既有配置，未处理。
