# 架构（P11 后的实际结构）

更新：2026-11-29

## 1. 分层

```
cmd/                      CLI 入口（cobra）
 ├─ root.go               下载主流程：识别 → 章节 → 范围 → 并发下载 → 打包
 ├─ catalog*.go           catalog stats/show/validate/install/rollback/history
 ├─ sites.go              适配器清单（顺序即识别顺序）
 ├─ profiles.go           profile list/show/validate（含运行时覆盖）
 ├─ profiles_store.go     profile verify/enable/disable/store
 ├─ status.go             能力总览（目录/适配器/profile/搜索）
 ├─ search.go             聚合搜索（原生 provider + 已启用 profile）
 └─ output.go             终端清洗 / 输出辅助

catalog/                  只读站点目录（嵌入 + 可安装快照）
profile/                  声明式站点声明 + 运行时 store（schema/load/store）
grabber/                  站点适配器
 ├─ site.go               Site 接口 + IdentifySite（遍历 registry）
 ├─ registry.go           53 个 Adapter（49 原生 + 4 声明式家族）
 ├─ plainhtml*.go         选择器驱动的原生通用适配器
 ├─ generic.go            ProfileAdapter（Madara/MangaReader/MangaThemesia/FoolSlide）
 ├─ search.go             Searcher 接口、SearchResult、NativeSearcher
 ├─ search_native.go      内置 JSON provider（再漫画）
 ├─ keyoapp.go            P11 新增原生适配器（14 域名，单页章节 + CDN uid）
 └─ <site>.go             48 个既有原生站点实现（未改动）

http/                     HTTP 会话（UA/Cookie/Referer/代理/超时/重定向/体上限）
 ├─ dial.go               P11：DNS 固定 + 私有地址阻断（A24）
 └─ request.go            上下文感知请求（P11 增加 ctx）
downloader/               章节页并发抓取（不落盘；声明式站点逐跳重定向校验）
packer/                   CBZ/raw 打包、图片转码、文件名清洗；CBZ 临时文件 + link 原子发布（A27）
browser/                  chromedp（原生站点的 JS 门禁）
internal/integration/     本地 fixture 全链路测试
tools/                    probe / verify-cbz（调查与验收）
```

依赖方向单一：`cmd → grabber/catalog/profile → http → downloader → packer`。
`catalog` 与 `profile` 不依赖 `grabber`；`grabber` 不依赖 `cmd`。

## 2. 两条适配器路径

1. **原生适配器（49 个；48 个行为不变，P11 新增 Keyoapp）**：`registry.go` 中 `Adapter.New(g)`
   返回具体 `Site`，`IdentifySite()` 按注册顺序调用 `Test()`，首个成功者生效。
   顺序由 `registry_test.go` 冻结（`PlainHTMLBrowser` 第 1、`PlainHTML` 第 37、
   `Tcb` 第 47、`Jestful` 第 48、`Keyoapp` 第 49）。
2. **声明式家族（4 个，追加在末尾）**：`ProfileAdapter` 持有启用 profile 集合，
   只在 host 命中且站点可解析时接管；`Mode=declarative` 在 `sites`/`status`
   中单独计数。它们不会改变前 49 项的识别结果。

4 个家族是 Madara / MangaReader / MangaThemesia / FoolSlide。FoolSlide 的
页面清单来自阅读页内 `var pages = [...]` 的 JSON 数组，不执行 JS；其余三个
走 HTML 选择器。声明式路径不新增下载引擎，复用 `downloader`/`packer`。

## 3. 数据流

### 下载（不变）

```
URL → IdentifySite → FetchTitle → FetchChapters → ranges.Parse → FilterRanges
    → 每章并发 FetchChapter（页级并发 + 重试）→ packer.PackSingle/PackBundle
```

`downloader` 只返回内存页数据；落盘、转码、命名全部在 `packer`。新增的
`ProfileAdapter` 复用同一接口，因此错误处理、代理、Cookie、重试、并发上限、
CBZ 校验对两条路径基本一致。声明式站点通过可选接口向下载器提供
`ValidateRedirect`/`MaxRedirects`，图片重定向逐跳复检；原生适配器未实现该
接口时由下载器注入默认策略 `http.ValidatePublicRedirect`（拒绝非 http(s)、
带凭据、localhost/*.local、字面私有地址；回环仅在源本身是回环时放行），
合法 CDN 跨域跳转不受影响（P11，见 final-audit A24）。

### 目录（P01）

```
MangaResources/database/manga.db
  → export_catalog.py → catalog-v1.json(.gz) + sha256
  → //go:embed → catalog.Embedded()
  → （可选）catalog install --file → Store 快照 → Current()
  → catalog search/stats/show/validate
```

`Store` 的提交点是 `manifest.json`：`current.json.gz` 只是缓存，崩溃不会暴露
半安装快照；保留 3 份历史，`rollback` 切换 `previous`。

### Profile（P03B + P10H）

```
MangaResources/catalog/profiles-v1.json
  → build_profiles.py（规则聚类 + 去重 + 排除原生/NSFW）
  → profile/data/profiles-v1.json.gz → profile.Embedded()
  → （可选）+ profile.StorePath() 运行时覆盖 → profile.Active()
  → ProfileAdapter（仅启用的 profile 参与识别/搜索）
```

运行时覆盖层与嵌入包合并后重新校验；启用决策必须带授权证据与验证证据。
`profiles verify/enable/disable` 不重编译，更新嵌入包不会丢用户决策。
568 条随包候选全部未授权、未验证、未启用；启用是人工审阅行为。

### 搜索（P10F）

```
query → buildSearchProviders()
      ├─ grabber.NativeSearchers()（再漫画 JSON API）
      └─ profile.Active().Enabled()（声明式 profile）
      → 每 provider 独立超时 + 错误隔离
      → URL 去重 → JSON/文本
      → 用户拿结果 URL 交给原有下载命令
```

单个 provider 失败不会中止聚合；只有“没有 provider 匹配”或“全部 provider
失败”才返回非零。搜索不保证结果可下载，最终仍由 `IdentifySite` 决定。

## 4. 信任边界

| 输入 | 处理 |
| --- | --- |
| catalog 快照 | 仅 JSON 字段；加载即校验；不执行、不联网 |
| profile 文件 | 固定 schema；拒绝未知字段；选择器只做 CSS 查询 |
| profile store | 仅覆盖已有 ID；拒绝未知字段；启用必须有证据；原子写 + `.bak` |
| 站点 HTML | 只读解析；不执行脚本；不跟随页面内 JS 跳转 |
| 页面内 JSON | 只截取平衡数组并 `json.Unmarshal`，只读 `url` 字段 |
| 图片/页面 | 仅 http(s)；拒绝 userinfo、字面私有地址 + DNS 解析私有地址；体上限 |
| 用户输入 | URL 校验、query 长度限制、终端输出清洗（`cleanText`） |

不存在：第三方 JS/Kotlin/Rust/WASM 运行时、动态库加载、Shell 调用、任意文件写、
凭据读取。归档仓库只作为数据来源，未被编译或执行。

## 5. 与上游研究库的边界

- `MangaResources` 负责采集、去重、检查、导出；`manga-downloader` 只读其导出物。
- 两个 `update.ps1` 步骤可串联：`-Step db,export` 重建并导出，再复制嵌入副本。
- 目录数量（3,627 站）不是支持数量；`status` 明确区分
  native / declarative / catalog entries / enabled profiles。
- 授权决策有两条路径：Go 运行时 store（推荐，免重编译）与上游
  `authorize_profile.py` + `--decisions` 重建嵌入包（可选，需重新编译）。

## 6. P11 变更（2026-11-29）

- **网络边界**：直连模式所有请求经 `http/dial.go` 的 `safeDialContext`，解析一次后
  对已校验 IP 字面量建连，堵住 A24 的 TOCTOU；HTTP(S) 代理由代理解析（代理是
  信任边界），SOCKS5 保持远程 DNS。`grabber` 的 `privateIP` 委托 `http.IsBlockedIP`，
  两处判定不再漂移。图片重定向新增 `http/redirect.go`：原生适配器未提供
  `ValidateRedirect` 时注入 `ValidatePublicRedirect` 默认 hop 策略（本地 fixture
  回环跳转仍放行）。
- **打包**：`packer.ArchiveCBZ` 写同目录临时文件，`Sync` 后 `os.Link` 发布
  （`EEXIST` 直接失败，不覆盖），link 不可用时回退受检 `Rename`；zip 条目名过滤
  绝对路径与 `..`。
- **取消**：`cmd/root.go` 以 `signal.NotifyContext` 贯穿 `downloader.FetchChapterContext`；
  取消后不启动新章节、不打包，退出码 130。
- **适配器**：新增 `keyoapp`（原生，第 49 位，14 域名，`#pages > img[uid]` +
  `realUrl` CDN host）。声明式 FoolSlide 增加 `selectors.search_path`，
  支持非默认搜索前缀（`slide/search/`、`read/search/`）。
- **搜索**：`grabber.ErrSearchNoPagination` 显式表达"该 provider 只有第一页"；
  `cmd/search.go` 计入 `no_pagination`，不伪造分页。
- **Profile 包**：682 条（+114），其中 189 条来自修复后的 Mihon 模块扫描；
  `profile/bundle_invariants_test.go` 冻结条数与家族分布，防止静默截断。
