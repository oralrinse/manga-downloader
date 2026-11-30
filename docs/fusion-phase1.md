# MangaResources → manga-downloader 融合调查与设计（第一阶段）

- 日期：2026-11-29
- 范围：只做调查、静态分析、非破坏性验证与方案设计；**未修改任何业务代码、数据库或上游资源**。
- 结论先行：两工程的能力层级不同。manga-downloader 是“按 URL 抓取 + 打包”的 Go 执行器；MangaResources 是“站点目录 + 规则源码 + 状态/风险数据”的研究库。可融合的是**目录数据与维护流程**，不是第三方规则本身。直接执行第三方规则（Kotlin/JS/Rust/TS/Java）既无运行时，也违反本阶段安全边界；因此融合的核心是“只读目录层 + 受控适配器注册表 + 按站点重写的 Go 适配器”。

---

## 1. manga-downloader 当前架构图

### 1.1 运行链路

```text
用户 CLI
  │  manga-downloader [flags] <系列页 URL> [章节范围]
  ▼
cmd/root.go: Run()  ─────────────────────────────────────────────┐
  │  1. grabber.NewSite(url, settings)                           │
  │       └─ Grabber.IdentifySite(): 48 个构造器依次 Test()      │
  │  2. Site.FetchTitle() / FetchChapters()                      │
  │  3. Filterables.SortByNumber()                               │
  │  4. ranges.Parse() / FilterRanges()                          │
  │  5. 章级并发信号量 ──► downloader.FetchChapter()             │
  │                          └─ 页级并发 + 重试 + http 会话      │
  │  6. packer.PackSingle() / PackBundle() ──► CBZ / raw 目录    │
  └──────────────────────────────────────────────────────────────┘
        │                    │                     │
        ▼                    ▼                     ▼
   grabber 适配器        http 包              packer 包
   (48 个, CSS/API/      (Chrome UA,         (命名/AVIF/WebP
    浏览器/专用逻辑)      cookie, proxy)       转 JPEG, 文件名模板)
                             │
                             ▼
                     browser 包 (chromedp, 共享进程,
                     headless→headed, 反爬挑战点击)
```

### 1.2 分层与证据

| 层 | 位置 | 事实 |
|---|---|---|
| 入口/编排 | `cmd/root.go:74` | `Run` 串起识别→标题→章节→范围→并发下载→打包；没有独立 service 层 |
| 站点抽象 | `grabber/site.go:67-95` | `Site` 接口 13 个方法；`Grabber` 为基类 |
| 站点注册 | `grabber/site.go:98-167` | **硬编码 48 个构造器**的切片，按顺序 `Test()`，首个 true 胜出 |
| 通用 HTML | `grabber/plainhtml.go:45-55` | `Test()` **先真实 GET 页面**再逐个试 CSS 选择器表；30+ 组选择器 |
| 浏览器站点 | `grabber/plainhtmlbrowser.go:19-33` | 基于域名精确匹配的 7 组选择器；`matchBrowserSelector` 在 `:178` |
| 专用适配器 | `grabber/*.go`（86 个文件） | API/Next.js/Astro/Madara/自定义解析，行为各写各的 |
| 下载 | `downloader/fetch.go:31` / `:97` | 章内页并发、重试、空 body 失败；不落盘，只回内存 |
| HTTP | `http/request.go:55-58` | 固定 Chrome 126 UA、Accept-Language、Referer、进程级 cookie session；非 200 即 error |
| 浏览器 | `browser/browser.go` | chromedp 驱动本机 Chrome/Chromium/Brave/Edge，共享进程 |
| 打包 | `packer/pack.go:28/36`、`packer/convert.go:39`、`packer/filename.go:31` | CBZ/raw、扩展名嗅探、转 JPEG、文件名模板 |
| 范围解析 | `ranges/` | `1-10,12,15-20` 语法 |
| 工具 | `tools/probe`、`tools/verify-cbz` | 站点调查探针与 CBZ 校验（非运行链路） |

### 1.3 已有能力 / 缺失能力 / 扩展接口

**已有能力**

- 按 URL 抓取：48 个适配器，覆盖专用 API、通用 CSS、浏览器渲染三类机制。
- 下载工程化：章/页两级并发、重试、代理、cookie 会话、CBZ/raw、图片转码、文件名模板。
- 反爬应对：浏览器渲染、可见窗口、挑战点击容器（`docker/Dockerfile.browser`）。
- 可验证性：`verify-cbz` + 单测 + `go test ./...` 全绿（cmd/downloader/grabber/packer/ranges）。
- 发布矩阵：linux/windows/darwin × 386/amd64/arm64（排除 darwin-386、windows-arm64），`-tags nodynamic`，CGO=0。

**缺失能力**

- 没有数据库/本地资源目录；站点知识只存在于 Go 源码。
- 没有 `search` 子命令，也没有站内检索接口（源码 grep `func .*Search` 为 0）。
- 没有配置文件；全部行为靠命令行 flag（`grabber.Settings` 仅内存）。
- 没有插件/动态加载/规则解释器；新增站点=改 Go 代码并重新编译。
- 没有任务持久化/断点续传/下载队列；进程退出即丢失。
- 没有缓存层（仅进程内 cookie）；没有站点健康状态/授权状态记录。
- 没有适配器清单命令（用户无法列出“支持哪些站、各自状态”）。

**扩展接口**

- 新增站点：实现 `Site` 并加入 `IdentifySite()` 切片；或往 `plainhtml.go` / `plainhtmlbrowser.go` 加选择器。
- 站点自有 flag：`Site.InitFlags(cmd)`。
- 传输/打包/范围：`http.RequestParams`、`packer` 模板、`ranges` 语法。
- 现成调查工具：`tools/probe`。

### 1.4 工程基线（本次实测）

- 模块 `github.com/elboletaire/manga-downloader`，`go.mod` = `go 1.26`；`LICENSE` = **AGPL-3.0**（README 第 417 行起同样声明）。
- Git：221 commits；HEAD `35fbfa897e464701dcd24f5e469f7c39e0100524`（2026-09-09）；最新 tag `v1.9.0`。
- 工作区是脏的：9 个已修改文件（`grabber/baozimh.go` +101/−35、`grabber/mangadex.go` +15/−2、`packer/pack.go` +6/−1 等），3 个未跟踪目录/文件（`.codex/`、`.dsh/`、`.mcp.json`）。**P00 必须先隔离这些改动**，否则后续 diff 无法归因。
- 测试：WSL `go1.26.5 linux/amd64` 下 `go test ./...` 全绿；Windows 无 Go。
- 版本横幅 `cmd/version.go` 打印 “All Rights Reserved © 2023-2026”，与 AGPL-3.0 声明冲突——属于文档/版权声明不一致，建议后续单独修正。

---

## 2. MangaResources 当前资源结构

### 2.1 数据规模（以 `database/manga.db` 为准）

| 表/产物 | 数量 | 说明 |
|---|---:|---|
| repositories | 65 | downloader 10 / index 5 / reader 12 / source 36 / server 2 |
| websites | 3,627 | 去重后的站点 URL |
| domains | 3,365 | base_domain 聚合 |
| source_rules | 4,802 | 规则文件（含索引/清单） |
| website_sources | 29,985 | 站点↔规则/来源关系；仅 9,099 行带 rule_id |
| check_results | 3,627 | 最新状态；2,682 行有 HTTP 状态码 |
| 导出 | `websites.json` 3.7MB、`websites.csv` 1.7MB、`repositories.json`、`source_inventory.json` 2.9MB | 均带 `generated_at` |

数据库 `PRAGMA integrity_check` = ok。检查状态：ok 2,110 / error 945 / captcha 327 / http_403 96 / http_404 38 / login 18 / parked 18 / 其余 4xx-5xx 75。

**质量警告（直接决定可导入范围）**

- `websites.license_status` **3,627/3,627 全是 unknown**；`category` 3,380 unknown、`region` 3,082 unknown。授权状态不能作为启用依据。
- 检查只打首页：例如 `w00023`（MH360，`100fanwo.com`）最终跳到 `s1.shinigami.mx`，title=Shinigami。域名/品牌漂移普遍，`final_url` 不能当作站点身份。
- 现有适配器支持的站点也有目录缺口：`renrensm.org`、`utoon.us`、`mangapark.page`、`guya.moe`、`kaynscan.org`、`aurorascans.com`、`twbzmg.com`、`utoon` 等不在库内；而库内 `zaimanhua.com` 的名字是 “HAOMAN8”、`mycomic.com` 状态是 403、`baozimh.com` 是 error——目录状态与真实可用性不一致。
- 维护脚本无 `schema_version` / `PRAGMA user_version`；`build_database.py` 每次 DROP 重建，只保留 `check_results`。这对下游“增量导入”是硬缺陷。

### 2.2 资源分层（必须区分）

```text
① 站点目录（可导入的数据）
   3,627 站点：名称、URL、域名、语言、地区、状态、生态标签、来源引用
② 规则源码（只能参考，不能在 Go 中执行）
   4,802 文件：Mihon Kotlin / Kotatsu Kotlin / Aidoku Rust /
   Venera JS / Paperback TS / Legado JSON / Cimoc Java/JS
③ 规则清单/索引（只是列表，不是适配器）
   mihon-index-json、index-json、kotatsu-json、mangayomi-index-json、crawl-report
④ 研究结论（可读，不可自动执行）
   reports/*.md、security_findings.json、reader_compat.json
```

**关键统计：** 有代码型规则关联的站点 2,816 个；只有列表型关联的 628 个；完全没有 rule_id 的 183 个。中文且可访问（ok）的站点 213 个，其中有代码型规则 138 个、仅列表 75 个。

“code 型”指 `gradle-kts`、`kotatsu-kt`、`aidoku-rust`、`venera-js`、`paperback-ts`、`cimoc-js`、`cimoc-java`、`legado-json`、`legado-txt`。它们面向 Kotlin/JS/Rust/TS/Java 运行时，**Go 端一个都不能直接跑**。

### 2.3 规则许可（source_rules）

| 生态 | 文件数 | 许可分布 |
|---|---:|---|
| Mihon | 1,998 | Apache-2.0 1,989；unknown 9 |
| Kotatsu | 1,267 | GPL-3.0 1,261；unknown 6 |
| Aidoku | 598 | Apache-2.0 532；unknown 66 |
| Paperback | 394 | MIT 394 |
| Venera | 275 | unknown 171；MIT 104 |
| Legado | 161 | unknown 161 |
| Others | 56 | MIT 43；unknown 11；Apache-2.0 2 |
| Cimoc | 53 | unknown 51；GPL-3.0 2 |

仓库许可（65 个）：NULL 24、MIT 15、Apache-2.0 13、GPL-3.0 8、MPL-2.0 2、Unlicense 1、NOASSERTION 1、AGPL-3.0 1（本项目）。

---

## 3. 两个工程的接口及功能对照

| 维度 | manga-downloader | MangaResources | 融合判断 |
|---|---|---|---|
| 形态 | Go CLI，单二进制 | Python 维护脚本 + SQLite + Markdown | 不合并运行时；以导出文件为契约 |
| 站点知识 | 编译进 Go 代码 | 数据库 + 规则源码 | 目录数据可导入；规则不可执行 |
| 站点识别 | `Test()` 逐个探测（含网络 GET） | 域名/URL 匹配 + 状态检查 | 目录可用于“提示/纠错”，不能替代 `Test()` |
| 搜索 | 无 | 无（只有目录检索的原料） | 需在 app 侧新增；目录搜索先做 |
| 下载 | 成熟（并发/重试/打包/代理） | 不做正文 | 完全复用，不重建 |
| 本地内容管理 | 输出 CBZ/raw；无库 | 无 | 不在本阶段范围 |
| 持久化 | 无 | SQLite 6 表 | app 侧不引入 DB；用 JSON 快照 |
| 更新 | GitHub tag 检查 | `update.ps1` 全量重建 | 上游继续跑；app 只读同步 |
| 扩展机制 | 改代码 + 重编译 | 抓取更多仓库 | 目录扩展自动化；适配器仍需人工 |
| 授权信息 | 无 | 有字段但全 unknown | 不能作为自动启用门槛 |
| 安全数据 | 无 | 107 条人工复核发现 | 作为“禁用清单/警示”，不自动加载 |

**十问逐条回答**

1. **现有适配机制？** Go 接口 `Site` + 48 个构造器硬编码顺序；通用 HTML 用 CSS 选择器表；浏览器站点用域名表；其余专用解析。
2. **统一搜索/下载接口？** 下载有统一接口（`Site` + `downloader`）；搜索没有。
3. **动态注册适配器？** 没有。注册=改 `IdentifySite()` 并重编译。
4. **外部 JSON/JS 配置？** 没有。唯一外部输入是 URL、flag、浏览器 localStorage（个别站）。
5. **已有资源数据库？** 没有；MangaResources 有，但属于另一个进程/机器。
6. **哪些结构化数据可直接导入？** 站点目录（名称/URL/域名/语言/状态/生态/来源）、仓库元数据、规则清单的溯源字段。不能导入规则文本作为可执行配置。
7. **哪些规则需重新实现合法接口？** 全部代码型规则。优先为“用户指定 + 人工合法性确认 + 站点公开可访问”的少数站点写原生 Go 适配器。
8. **哪些只能作源码参考？** GPL/unknown 许可的 Kotatsu/Legado/Venera/Cimoc 规则，以及所有混淆/打包文件；只读其请求路径与字段语义，不复用代码。
9. **许可证冲突/安全风险？** 见第 9 节。重点：24 个仓库无许可、475 条规则许可 unknown、Kotatsu GPL-3.0、Cimoc 仓库泄漏签名密钥、hakuneko 入库私钥与混淆连接器、work_crawler 的 eval 链。
10. **哪些不应重复开发？** 下载引擎、并发/重试、CBZ/raw、图片转码、文件名模板、代理、浏览器渲染、`verify-cbz`、范围解析；以及 MangaResources 的抓取/去重/检查/审计流水线。

---

## 4. 现有站点与新资源的重合统计

### 4.1 口径

- “现有站点”取 `SUPPORTED_SITES.md` 与 `grabber/` 源码中的域名（canonical，去掉 `www.`、CDN/API 子域）。
- “目录命中”指该域名或 base_domain 出现在 `websites` 表。
- 源码域名字面量去重后 122 个；文档中可解析域名 111 个。两个口径都统计，避免单一来源偏差。

### 4.2 结果

| 口径 | 总数 | 目录命中 | 未命中 |
|---|---:|---:|---:|
| `grabber/` 源码域名字面量 | 122 | 91 | 31 |
| `SUPPORTED_SITES.md` 文档域名 | 111 | 90 | 21 |

未命中的文档域名中，**真实站点品牌 13 个**：`renrensm.org`、`utoon.us`、`mangapark.page`/`mangapark.to`、`guya.moe`、`kaynscan.org`、`aurorascans.com`、`cn.bzmgcn.com`、`twbzmg.com`、`mangitto.com`、`tcbscans.com`、`asuratoon.com`、`mangabat.com`。其余是 CDN/API/示例/已评估不支持（`18senlin.xyz`、`images.zaimanhua.com`、`api2.mangalib.me`、`imgchest.com`、`obfuscator.io`、`www.copy3000.com`、`www.vomicmh.com`）。

**结论：** 目录对现有适配器的覆盖率约 **75%（91/122）**；它不能替代 `SUPPORTED_SITES.md`，但能补上“语言/状态/来源”三个维度。反过来，现有适配器也补上了目录缺失的 13 个品牌。

### 4.3 新资源候选（中文、ok、有代码型规则、排除已支持）

共 **130 个**，其中 SFW 105、NSFW 25。注意 `primary_ecosystem` 被索引类规则污染（index 77、mihon 48、aidoku 5），应按规则格式判断：`gradle-kts` 103、`legado-json` 11、`venera-js` 9、`aidoku-rust` 5、`kotatsu-kt` 1、`legado-txt` 1。

代表性候选（仅示例，未做合法性/可用性确认）：

`8comic.com`、`dm5.com`、`dmzj.com`、`kuaikanmanhua.com`、`komiic.com`（已知登录墙）、`m.g-mh.org`（已知客户端解码墙）、`copy20.com`、`copymanga.com`、`2cycomic.com`、`gufengmh.com`、`90mh.org`、`kukanmanhua.com`、`manga.bilibili.com`。

其中 `komiic`、`m.g-mh`、`copy3000` 已被本工程评估为不可纯 HTTP 抓取；目录把它们标为 ok 只说明首页可达，不代表可下载。**这是“不能把网站记录当作可下载资源”的最直接反例。**

---

## 5. 各生态规则兼容性分析

| 生态 | 规则形态 | 目标运行时 | Go 可否直接执行 | 迁移成本 | 许可 | 建议 |
|---|---|---|---|---|---|---|
| Mihon | Kotlin `build.gradle.kts` + 扩展源码 | Android/JVM | 否 | 中（HTTP+HTML/JSON 解析，需逐站读源码） | Apache-2.0（少量 unknown） | 作为“站点协议参考”；重写 Go 适配器 |
| Venera | 单文件 JS，`extends ComicSource` | JS 引擎（QuickJS 类） | 否 | 低-中（逻辑通常最短） | MIT/unknown 混合 | 参考价值最高；unknown 部分只读语义 |
| Aidoku | Rust `src/lib.rs` + `source.json` | Rust/WASM | 否 | 中 | Apache-2.0 为主 | 参考 API/字段；可作第二优先 |
| Kotatsu | Kotlin `MangaParser` 子类 | Android/JVM | 否 | 中-高（站点多、逻辑厚） | GPL-3.0 | 仅参考；避免代码复制 |
| Legado | JSON 书源（XPath/正则/JS） | Android 阅读器 | 否（需规则引擎） | 高（语义复杂、JS 片段） | unknown 为主 | 不实现通用引擎；按站重写 |
| Cimoc | Java parser / JS 规则 | Android/JVM | 否 | 中-高 | unknown + GPL-3.0 | 仅参考；仓库有密钥泄漏，避免取码 |
| Paperback | TypeScript `main.ts` | TS 运行时 | 否 | 中 | MIT | 参考请求/解析；许可最友好 |
| Others | index/list JSON、巡检报告 | 无 | 否 | — | 混合 | 只作目录数据 |

**通用结论**

- 没有任何生态提供“Go 可直接消费的声明式规则”。所谓“导入适配器”在本工程里只能等于“导入站点元数据 + 人工重写 Go 代码”。
- 不建议引入 QuickJS/goja 执行 Venera/Legado 规则：会引入执行第三方代码、网络与文件写入面，违反当前安全边界，且规则质量/许可不可控。
- 可安全扩展的是**声明式 HTML 选择器**（现有 `SiteSelector` 已是这种形态），但 MangaResources 没有抽取选择器，无法自动生成。

---

## 6. 第三方项目代码复用价值分析

### 6.1 复用分级

| 级别 | 内容 | 例子 | 处理 |
|---|---|---|---|
| A. 可直接作为数据导入 | 站点名/URL/域名/语言/状态/来源/许可 | `websites.json`、`repositories.json` | 生成只读 catalog，保留出处与生成时间 |
| B. 可参考设计、需重写 | 请求路径、字段名、分页/签名方式 | Mihon/Venera/Aidoku 规则 | 读源码写 Go；不复制代码 |
| C. 只能作行为证据 | 混淆连接器、打包产物、APK/JAR | hakuneko 混淆 mjs、`.apk` | 不反编译、不加载、不执行 |
| D. 禁止复用 | 泄漏密钥、eval 链、未知许可代码 | Cimoc `hellovr10.jks`、work_crawler `eval` | 列入禁用清单 |

### 6.2 许可矩阵（与本项目 AGPL-3.0 的关系）

| 上游许可 | 仓库数（65） | 与本项目兼容性 | 义务 |
|---|---:|---|---|
| Apache-2.0 | 13 | 兼容 | 保留 NOTICE/版权；修改文件标注 |
| MIT | 15 | 兼容 | 保留版权与许可文本 |
| GPL-3.0 | 8 | 兼容（AGPL 更强） | 衍生部分按 GPL/AGPL 提供源码；建议 clean-room |
| MPL-2.0 | 2 | 兼容（文件级） | 被修改的 MPL 文件继续 MPL |
| Unlicense | 1 | 兼容 | 无 |
| AGPL-3.0 | 1（本项目） | — | 分发/网络服务需提供源码 |
| NULL / NOASSERTION | 25 | **不兼容默认复用** | 只可使用事实性元数据；代码不复制 |

规则级：475 条 unknown 许可（Legado 161、Venera 171、Cimoc 51、Aidoku 66、Mihon 9、Kotatsu 6、Others 11）→ 一律按“仅参考、不复制”处理。

**复用价值排序：** 数据（高）> 设计/协议（中高）> 代码（几乎为零，语言与运行时都不同）> 二进制（零，禁止）。

### 6.3 安全审查结论（来自 `reports/security_audit.md`）

- 65 仓、25,754 个文本文件/180MB/4,744,385 行；自动命中 15,914，人工复核 107 条（high 12 / medium 16 / low 42 / info 37）。
- 高危集中在：`work_crawler` 的 `eval(eval(Buffer.from(...)))`、`hakuneko` 的加密 RSA 私钥 `key.pem` 与 8 个混淆连接器（运行时持有站点 cookie）、`Cimoc` 的 `storePassword '123456'` + 入库 `.jks`。
- 未发现后门/隐蔽外发，但“不可审计的打包文件 + 入库密钥”足以将这些仓库定为**只读参考**。
- 本次融合**不引入任何第三方二进制、不执行规则、不复制混淆代码**；catalog 只保留文本元数据。

---

## 7. 最小侵入式融合架构

### 7.1 设计原则

1. **不碰下载主链路**：`cmd/root.go` 的抓取/打包逻辑保持原样；目录只在“识别失败/用户主动查询”时提供信息。
2. **数据与代码分离**：MangaResources 继续产数据；app 只读快照，带 schema 版本与摘要。
3. **适配器仍是 Go 代码**：注册表化只做“可枚举、可禁用、可测试”，不做动态加载。
4. **零新依赖**：catalog 用 `encoding/json` + `go:embed` + `crypto/sha256`；不引入 SQLite/CGO。
5. **默认关闭新行为**：所有新命令都是附加的；下载路径在无 catalog 时行为与现在完全一致。

### 7.2 目标架构

```text
MangaResources/                         manga-downloader/
  database/manga.db                       cmd/
  scripts/export_catalog.py  ──导出──►      catalog.go   (catalog stats/search/show/sync)
  catalog-v1.json + .sha256               sites.go     (适配器清单)
        │                                 search.go    (P04，可选)
        │ 只读快照                        │
        ▼                                 ▼
  manga-downloader 内置/旁置 catalog ──► catalog 包（加载/校验/查询/转义）
                                          │
                                          ├─► grabber/registry.go（AdapterInfo + 顺序表）
                                          │      └─ IdentifySite() 行为不变
                                          ├─► cmd/root.go（仅“未识别站点”提示）
                                          └─► grabber/search.go（可选接口，P04）
```

### 7.3 新增/修改文件清单（设计，不是本次实施）

**上游（MangaResources，后续阶段）**

| 文件 | 动作 | 作用 |
|---|---|---|
| `scripts/export_catalog.py` | 新增 | 从 SQLite 生成精简 `catalog-v1.json`、`catalog-v1.sha256`、`catalog_meta` |
| `scripts/build_database.py` | 修改 | 写入 `schema_version`（`PRAGMA user_version=1`）与 `catalog_generated_at` |
| `update.ps1` | 修改 | 新增 `export` 步骤（在 `db` 之后） |
| `reports/summary.md` | 修改 | 增加 catalog 版本/摘要 |

**客户端（manga-downloader）**

| 文件 | 动作 | 作用 |
|---|---|---|
| `catalog/schema.go` | 新增 | v1 结构体、字段校验、URL/语言/状态枚举 |
| `catalog/load.go` | 新增 | 读内置/外部 JSON，校验 `schema_version`、sha256、计数上限 |
| `catalog/query.go` | 新增 | 按域名/名称/语言/状态/生态查询；离线 |
| `catalog/catalog_test.go` | 新增 | 正常/损坏/超限/控制字符 fixture |
| `catalog/testdata/*.json` | 新增 | 最小样本（3 站点/2 规则/1 仓库） |
| `catalog/catalog-v1.json` | 新增（生成物） | 内置快照 |
| `cmd/catalog.go` | 新增 | `catalog stats/search/show/sync/rollback` |
| `cmd/sites.go` | 新增 | 列出 48 个适配器 + 目录状态 |
| `grabber/registry.go` | 新增 | `AdapterInfo{ID,Name,Domains,Ecosystem,Status,Capabilities}` + 顺序表 |
| `grabber/site.go` | 修改 | `IdentifySite()` 改为遍历 registry；顺序与原切片逐项一致 |
| `grabber/registry_test.go` | 新增 | golden 顺序/ID 列表，防回归 |
| `grabber/search.go` | 新增（P04） | `Searcher` 可选接口、结果结构 |
| `http/limiter.go` | 新增（P04） | 按 host 的令牌桶（搜索/批量时使用） |
| `cmd/search.go` | 新增（P04） | 站内搜索聚合 |
| `docs/catalog.md` | 新增 | 数据契约、更新/回滚、许可与安全边界 |
| `THIRD_PARTY_NOTICES.md` | 新增 | 目录数据来源与许可归属 |

### 7.4 数据契约（catalog v1）

```json
{
  "schema_version": 1,
  "generated_at": "2026-11-29T00:00:00Z",
  "source": {"db_sha256": "…", "websites": 3627, "rules": 4802, "repos": 65},
  "sites": [{
    "id": "w00024", "name": "zh.kks101", "url": "https://101kks.com",
    "domain": "101kks.com", "base_domain": "101kks.com",
    "languages": ["zh"], "region": "unknown", "nsfw": false,
    "status": "ok", "checked_at": "2026-11-28T…",
    "ecosystems": ["aidoku"], "repos": ["Aidoku-Community/sources"],
    "files": ["sources/zh.kks101/src/lib.rs"]
  }],
  "rules": [{
    "id": "r02274", "ecosystem": "Aidoku", "format": "aidoku-manifest",
    "repo": "0BlueYan0/aidoku-new-zh-sources", "path": "sources/zh.18mh/res/source.json",
    "sha256": "…", "license": "Apache-2.0", "applies_to": "Aidoku", "count": 1
  }],
  "repos": [{"full_name": "…", "license": "Apache-2.0", "category": "source", "head_sha": "…"}]
}
```

校验规则：`schema_version==1`；数组长度与 `source` 计数一致；URL 仅 `http/https`；字符串长度上限；剔除控制字符；失败则拒绝加载（不降级到“猜”）。

### 7.5 适配器注册表

```go
type AdapterInfo struct {
    ID         string   // "mangadex"
    Name       string   // "MangaDex"
    Domains    []string // 仅用于展示/提示，不参与 Test
    Ecosystem  string   // "native" | "mihon" | ...
    Status     string   // "stable" | "experimental" | "blocked"
    Capabilities []string // "download", "search"(P04)
}

type adapterEntry struct {
    Info  AdapterInfo
    New   func(*Grabber) Site
}
```

约束：`registry` 顺序必须与当前 `IdentifySite()` 的 48 项**逐项一致**；`Test()` 语义不变；`sites` 命令只读；禁用实验适配器只影响 `sites/search` 展示，不影响既有 URL 识别，直到 P03 明确开关。

### 7.6 目录如何进入用户流程（不破坏现有行为）

- `manga-downloader download <URL>`：行为不变。仅在 `IdentifySite()` 返回空且本地有 catalog 时，打印“目录中有 N 个相近站点/该域名有 Mihon 规则（仅参考）”，不自动下载。
- `manga-downloader catalog search <kw>`：离线查目录（名称/域名/语言）。
- `manga-downloader sites`：列出适配器；按域名关联 catalog 显示 `ok/captcha/error` 与语言。
- `manga-downloader search <kw>`（P04）：仅查询显式实现 `Searcher` 且 `Status=stable` 的适配器；默认并发 2、按 host 限速、总超时。

### 7.7 更新与回滚

```text
MangaResources update.ps1 (discover→…→db→export)
        │ 产出 catalog-v1.json + sha256 + meta
        ▼
manga-downloader catalog sync --from <path> [--dry-run]
        │ 校验 schema/摘要/计数 → 备份旧文件（保留 3 份）→ 原子替换
        ▼
~/.config/manga-downloader/catalog/catalog-v1.json
        │ 加载失败自动回退到内置快照（只读，不联网）
        ▼
catalog rollback [--to <backup>]
```

不启动常驻服务；不自动联网；不执行任何规则代码。

---

## 8. 分阶段开发计划

> 工期是单人估算，按“先数据、后代码、最后适配器”排序；每阶段独立可回滚。  
> 所有阶段的前置条件都包含：**P00 已把当前脏工作区提交/暂存并打基线**。

### P00 基线与护栏（0.5–1 天）

- **涉及文件**：无业务代码；`docs/fusion-phase1.md`（本文件）、`docs/baseline.md`（新增，记录 48 项顺序/测试/构建命令）。
- **技术方案**：提交或 stash 现有 9 个修改文件；记录 `go test ./...`、`go vet ./...`、构建矩阵基线；抓取 48 个适配器顺序快照。
- **前置条件**：用户确认如何处理未提交改动（建议单独 commit）。
- **改动范围**：0 行业务代码。
- **兼容性风险**：低；若把用户 WIP 误提交会污染历史。
- **验收标准**：`git status` 干净（除 `.codex/.dsh/.mcp.json` 的忽略策略明确）；测试全绿；基线文档含 commit SHA。
- **回滚**：删除基线 commit 或 `git reset` 到记录 SHA。

### P01 目录数据管线 + 离线 catalog（2–3 天）

- **涉及文件**：上游 `scripts/export_catalog.py`、`build_database.py`、`update.ps1`；客户端 `catalog/*`、`cmd/catalog.go`、`catalog/testdata/*`、`docs/catalog.md`、`THIRD_PARTY_NOTICES.md`。
- **技术方案**：上游导出精简 JSON（去重字段、只保留可公开事实）；客户端 `go:embed` 快照 + `--catalog` 覆盖；严格 schema 校验；所有输出做终端控制字符转义。
- **前置条件**：P00 完成；确认可接受的二进制体积增量（预估 +0.6–1.2MB gzip）。
- **改动范围**：新增约 700–900 行（含测试）；`cmd/root.go` 只加子命令注册，不改 `Run`。
- **兼容性风险**：低；命令是附加的。数据风险：目录过期/名称乱码。
- **验收标准**：`catalog stats` 输出与 DB 的 3,627/4,802/65 一致；损坏 JSON/错误 schema 被拒绝；无网络请求（测试中用 `httptest` 断言 0 调用）；`go test ./...` 全绿。
- **回滚**：删除 `catalog` 包与 `cmd/catalog.go`；内置文件无副作用。

### P02 适配器注册表 + `sites` 清单（1–2 天）

- **涉及文件**：`grabber/registry.go`、`grabber/site.go`、`grabber/registry_test.go`、`cmd/sites.go`。
- **技术方案**：把 48 项构造器移入有序 registry；`IdentifySite()` 遍历同一顺序；`AdapterInfo` 只加元数据，不改 `Site` 接口；golden 测试锁定顺序。
- **前置条件**：P00 的 48 项快照。
- **改动范围**：约 200–300 行（其中 `site.go` 净变化小）。
- **兼容性风险**：**顺序即行为**——任何重排都可能让 `PlainHTML` 抢走专用站。必须逐项 diff。
- **验收标准**：golden 顺序完全一致；`sites` 输出 48 项；对 2 个真实站点下载 1 章结果与基线一致（CBZ 条目数/文件名）；`go test ./...` 全绿。
- **回滚**：恢复 `IdentifySite()` 原字面量切片，删除 registry。

### P03 合法适配器试点（2–3 个站，每站 1–3 天）

- **涉及文件**：`grabber/<site>.go`、`grabber/<site>_test.go`、`grabber/testdata/<site>/*.html`、registry 条目、`docs/sites/<site>.md`。
- **技术方案**：从目录选 2–3 个“公开可访问 + 无登录/验证码 + 许可/ToS 可接受”的站点，按公开页面/JSON 写原生 Go 适配器；不复制第三方代码；单测用离线 fixture；实验标记 `Status=experimental`。
- **前置条件**：用户选定站点并确认合法性依据；站点现状复核（DNS/HTTPS/robots/ToS）。
- **改动范围**：每站 200–500 行 + 测试。
- **兼容性风险**：新 `Test()` 若过宽会截胡现有站；必须用域名/路径精确匹配，且在 registry 中排在 `PlainHTML` 之前、专用站之后。
- **验收标准**：能取标题/章节列表；下载 3 章；`verify-cbz` 通过；无登录/验证码绕过；单测离线；`go test ./...` 全绿。
- **回滚**：从 registry 移除该条目（功能即刻消失），或 `Status=disabled`。

### P04 检索接口与 `search`（2–3 天，可选）

- **涉及文件**：`grabber/search.go`、`cmd/search.go`、`http/limiter.go`、2–3 个适配器的 `Search` 实现、测试。
- **技术方案**：新增可选 `Searcher` 接口（不改 `Site`）；只对声明支持的适配器聚合；结果统一为 `{site,title,url,language,latest}`；并发 2、按 host 限速、总超时 20s。
- **前置条件**：P02 完成；至少 2 个站点有公开搜索入口。
- **改动范围**：约 400 行 + 每站 50–150 行。
- **兼容性风险**：搜索请求量增加，可能触发站点限流；默认关闭/显式子命令。
- **验收标准**：`search` 对 2 站返回结果；`httptest` 验证限速与超时；无结果时不报错；不访问未启用站点。
- **回滚**：删除 `cmd/search.go` 并移除接口实现；不影响下载。

### P05 CLI 体验与文档整合（1 天）

- **涉及文件**：`cmd/root.go`（仅提示文案）、`README.md`、`SUPPORTED_SITES.md`、`docs/catalog.md`。
- **技术方案**：未识别 URL 时给目录提示；`sites` 支持 `--json`；文档写清“目录≠授权/≠可用”。
- **前置条件**：P01/P02。
- **改动范围**：约 100–200 行文案/输出。
- **兼容性风险**：低；不要改退出码与既有输出格式（脚本可能依赖）。
- **验收标准**：`--json` 可解析；原命令输出逐字节对比无变化（除新增提示）。
- **回滚**：还原文案。

### P06 增量更新与回滚（1–2 天）

- **涉及文件**：`cmd/catalog.go`（sync/rollback）、`catalog/load.go`、上游 `update.ps1`/`export_catalog.py`。
- **技术方案**：`catalog sync` 校验 schema/sha/计数 → 备份 3 份 → 原子替换；`--dry-run`；加载失败回退内置；不做后台更新。
- **前置条件**：P01 的导出格式稳定；确定用户目录（`os.UserConfigDir`）。
- **改动范围**：约 250 行 + 测试。
- **兼容性风险**：写用户目录需权限；Windows 路径/编码。
- **验收标准**：重复 sync 幂等；篡改文件被拒；rollback 恢复上一版；单测覆盖。
- **回滚**：删除用户目录 catalog 即回内置。

### P07 回归与交付（2 天）

- **涉及文件**：`.github/workflows/*`（仅测试矩阵，可选）、`README.md`、`THIRD_PARTY_NOTICES.md`、版本号。
- **技术方案**：`go vet`、`go test -race ./...`、linux/windows/darwin amd64/arm64 交叉构建；CBZ 回归；文档/许可清单。
- **前置条件**：P01–P06 合入。
- **改动范围**：构建/文档为主。
- **兼容性风险**：低；注意 `-tags nodynamic` 与 AVIF 解码。
- **验收标准**：矩阵构建成功；全测试绿；2 个真实站端到端通过；`verify-cbz` 通过。
- **回滚**：按阶段 revert；catalog 可整体移除。

**建议顺序**：P00 → P01 → P02 →（P03 与 P04 可并行，取决于用户选站）→ P05 → P06 → P07。

---

## 9. 许可证及安全风险清单

### 9.1 许可证

| 风险 | 证据 | 影响 | 处置 |
|---|---|---|---|
| 本项目 AGPL-3.0，但 `version` 横幅写 “All Rights Reserved” | `cmd/version.go`；README:417 | 声明冲突，可能误导再分发者 | 单独修正文案（非本阶段） |
| 24 个归档仓库无许可/NULL | `repositories.license` | 代码不可复用，只能使用事实数据 | 列入“仅元数据”白名单 |
| 475 条规则许可 unknown | `source_rules.license` | 规则文本可能受版权保护 | 不复制、不翻译、不打包 |
| Kotatsu GPL-3.0（1,261 文件） | `source_rules` | 复制即衍生，需 GPL 义务 | 只读参考，clean-room |
| Mihon/Aidoku Apache-2.0 | 同上 | 兼容，但需 NOTICE/归属 | 若移植逻辑，保留声明 |
| MPL-2.0（2 仓） | `repositories` | 文件级 copyleft | 修改的 MPL 文件继续 MPL |
| 目录数据本身 | 站点名/URL 属事实 | 一般不受版权保护；数据库可能有汇编权 | 保留 `generated_at`/来源；不整库再分发 |
| 上游站点 ToS/robots | 全部 3,627 站 | 抓取/下载可能违反站点条款 | **逐站人工确认**，目录不提供授权结论 |

### 9.2 安全

| 风险 | 证据 | 处置 |
|---|---|---|
| 动态执行第三方代码 | `work_crawler/archive/733mh.js:134` 双层 eval；`10Comic` 多处 eval | 绝不引入/执行；不建通用 JS 引擎 |
| 入库私钥 | `hakuneko/key.pem` 加密 RSA 私钥 | 不复制该仓任何文件；仅登记哈希 |
| 签名密钥泄漏 | `Cimoc/app/build.gradle:46` `storePassword '123456'` + `hellovr10.jks` | 不构建/不签名；避免取码 |
| 混淆连接器 | hakuneko 8 个 100KB–1.36MB 混淆文件 | 不可审计；只作行为线索，不执行 |
| 不可信目录字符串 | 站点名可能含控制字符/ANSI | 输出前转义；限制长度；JSON 严格解析 |
| 目录 URL 注入 | 非 http(s)/file/javascript scheme | 加载时白名单校验 |
| 供应链 | 新增依赖 | 零新依赖；只用 stdlib |
| 自动更新执行 | 未来 sync | 只同步数据；校验摘要；不执行、不自动联网 |
| 反向代理/SSRF | CLI 本地工具，风险低 | 仍拒绝私网/环回目标用于“站点探测”类命令 |

---

## 10. 需要用户决定的关键技术问题

1. **试点站点选哪 2–3 个？**  
   建议从 130 个中文候选中选“公开可访问、无登录/验证码、SFW”的站点，并覆盖不同生态以便评估：例如 `90mh.org`（Legado JSON）、`gufengmh.com`（Kotatsu Kotlin）、`2cycomic.com`（Venera JS）。但**必须先确认你对这些站点的抓取/下载有合法依据**；目录无法提供授权结论。也可由你直接指定。
2. **NSFW 是否纳入？** 建议默认排除（25/130 候选为 NSFW）。
3. **目录分发方式？** 建议“内置快照 + 外部 `--catalog` 覆盖 + 手动 sync”，不自动联网更新；二进制约 +0.6–1.2MB。
4. **检索范围？** 建议 P01 先做离线目录检索；P04 的站内实时搜索作为可选阶段，仅对明确支持的适配器开放。
5. **是否允许修改 MangaResources 上游？** 建议允许：新增 `schema_version`、`export_catalog.py`、`update.ps1` 的 `export` 步骤；不改其研究边界。
6. **当前 9 个未提交文件如何处理？** 建议先单独 commit（或 stash）并记录 SHA，再开始 P01；否则基线不可复现。
7. **合法性审查由谁签字？** 建议每个试点站点一份 `docs/sites/<site>.md`，记录 ToS/robots/公开性证据与日期；没有签字不合并。
8. **是否规划 GUI/Web UI？** 本阶段不建议；若未来要做，catalog 层可复用，但需要先定服务端架构。

---

## 附：本次调查的可复现证据

```powershell
# 工程基线
git rev-list --count HEAD                # 221
git log -1 --format='%H %cI %s'
go test ./...                            # WSL, 全绿

# 目录统计
sqlite3 database/manga.db "select count(*) from websites;"        # 3627
sqlite3 database/manga.db "select count(*) from source_rules;"    # 4802
sqlite3 database/manga.db "select count(*) from repositories;"    # 65

# 重合（源码域名字面量 vs websites.domain/base_domain）
# 122 个域名 → 91 命中；文档 111 → 90 命中
```

**本次未做**：未修改业务代码/数据库；未安装任何软件；未执行第三方脚本；未访问受限内容；未提交/暂存现有改动。
