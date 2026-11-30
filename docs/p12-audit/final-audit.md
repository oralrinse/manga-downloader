# P12J · 独立审计最终报告

审计日期：2026-11-29
审计对象：`H:\PersonalComputerSoftware\Code\repository\manga-downloader`（HEAD `35fbfa8`，分支 `ai/rework`）+ 上游 `H:\PersonalComputerSoftware\Code\MangaResources`
审计方式：只读。未修改业务代码 / 数据库 / Profile / 规则 / 配置；未 git 提交；未对未授权站点批量访问或下载正文。
本报告只登记问题，不含修复。

标签：**VERIFIED** 有实测证据 · **PARTIAL** 部分证据 · **BLOCKED** 外部条件不可验证 · **UNVERIFIED** 无可靠证据 · **FAILED** 实测失败

---

## 0. 一句话结论

**P11 的工程是真实存在的、可复现的、三平台可构建的；它的数据管线是准确的（682 个 Profile 可逐字节复现）；但它的"能力叙事"系统性高估了实际可用性**——49 个原生适配器里只有 1 个有真实站点证据，682 个 Profile 里 0 个有选择器、465 个域名已迁走、42.8% 的站点当前不可达、216 个（31.7%）的规则文件被上游标了 `@Broken`，而搜索能力是"2 个实现 / 1 个可达 / 1 个站点"。
**没有 P0。** 有 **11 个 P1**：其中 3 个（图片零校验、退出码恒 0、无断点续传）是**下载器核心语义缺陷**，任何一个都会让用户拿到"看起来成功、实际损坏"的产物；另有 3 个（D-44/D-45/D-46）是**通用家族的选择器语义与上游实现不符**，一旦批量启用 Profile 就会表现为"识别成功、解析错误"的隐蔽故障。

---

## 1. 基线事实（P12A 摘要，详见 `baseline.md`）

| 项 | 实测值 | 标签 |
|---|---|---|
| HEAD / 分支 | `35fbfa897e464701dcd24f5e469f7c39e0100524` / `ai/rework` | VERIFIED |
| 与 upstream/master | 领先 4 个提交，落后 0 | VERIFIED |
| tracked 修改 | **16 个文件**，+521 / −116，**0 删除** | VERIFIED |
| 未跟踪 | 40 条（含整个 `docs/`、`profile/`、`catalog/`、`tools/p11/`、`dist/`） | VERIFIED |
| 9 个用户文件 | **7 个字节完全一致**；README.md / SUPPORTED_SITES.md 为**纯追加**（P00 备份的行 0 丢失） | VERIFIED |
| `go vet ./...` | exit 0 | VERIFIED |
| `go test ./...` | exit 0，10 个包全 ok | VERIFIED |
| `go test ./... -race` | exit 0 | VERIFIED |
| 三平台产物 | `dist/p11/` 3 个二进制，sha256 与 `SHA256SUMS.txt` 一致，含 `Keyoapp` / `profile-foolslide` 符号 | VERIFIED |
| 测试函数 | **240 个 `func Test` + 1 个 `FuzzParse`**（P11 报告写 239，任务书写 242，两者都不准） | VERIFIED |
| 覆盖率 | **38.0%**（2505/6584）；"38.2%" 在仓库中不存在 | VERIFIED |
| 原生适配器 | **49 个 `Ecosystem:"native"`**，其中 3 个非站点适配器（`plain-html`、`plain-html-browser`、`tcb`） | VERIFIED |
| 原生域名 | **83 个**（53 个条目带域名） | VERIFIED |
| Profile | **682**，4 家族，**0 启用**，**0 中文** | VERIFIED |
| 规则 | `source_rules` **4802 行**，`website_sources` **29985 行**，4757 行文件在盘 | VERIFIED |

---

## 2. 缺陷登记表

### 2.1 总表

| 编号 | 等级 | 一句话 | 位置 | P11 是否遗漏 | 影响融合目标 |
|---|---|---|---|---|---|
| D-01 | **P1** | 图片首跳 URL 未校验，恶意页面可让下载器打到 `127.0.0.1` | `http/dial.go:34-39` · `downloader/fetch.go:70-96` | **遗漏**（P11 全文无 `127.0.0.1`） | 否（安全） |
| D-02 | **P1** | 图片字节零校验：200 的 HTML/验证码页被当作页面写进 CBZ | `downloader/fetch.go:191-208` | 遗漏 | **是**（产物不可用） |
| D-03 | **P1** | 章节下载失败不改变退出码，非 bundle 恒 `exit 0` | `cmd/root.go:360-367,414-421` | 遗漏 | **是** |
| D-04 | **P1** | 无断点续传；bundle 中断全丢；失败章节静默丢章仍返回 0 | `cmd/root.go:294-403` | 遗漏 | **是** |
| D-05 | **P1** | 文件名模板不含 `{{.Version}}` 且目标已存在 → 无限循环重写整包 | `packer/pack.go:104-131` | 遗漏 | 是 |
| D-06 | **P1** | Keyoapp 的 `Search` 是死代码，CLI 永远调不到 | `grabber/keyoapp.go:232` · `cmd/search.go:169` | **遗漏**（P11 宣称 Keyoapp 有搜索） | **是** |
| D-07 | **P1** | witchtoons 注册域名已死，`Test()` 匹配的是另一个域名（被别的站吸收） | `grabber/registry.go:135-137` · `grabber/witchtoons.go:22-25` | 遗漏 | 否 |
| D-08 | **P1** | 通用家族无章节列表翻页/AJAX 能力，Madara 类站点会被静默截断章节目录 | `grabber/generic.go:48-92` | 遗漏 | **是** |
| D-09 | P2 | 465/682 个 Profile 的域名已跨可注册域名迁走（占有响应的 486 个的 95.7%），选择器必然失配；真正"可达且未迁移"的只有 15 个 | `profile/data/profiles-v1.json.gz` | 遗漏 | **是** |
| D-10 | P2 | Cookie 的 `Domain` 属性从不校验是否为请求主机的后缀 | `http/request.go:159-165` · `http/session.go:37-45,58-75` | 遗漏 | 否 |
| D-11 | P2 | `plain-html` 位于注册表第 36 位且无条件 GET，后续 12 个适配器各多一次整页抓取 | `grabber/plainhtml.go:45-55` · `grabber/registry.go` | 遗漏 | 否 |
| D-12 | P2 | MangaThemesia 家族 spec 只读 `#readerarea img`，不认 `ts_reader.run()` JSON；而 `plainhtml.go:531` 已有该正则 | `grabber/generic.go:69-78` | 遗漏 | **是** |
| D-13 | P2 | 292/682（42.8%）Profile 站点当前不可达 | `websites.check_status` | 部分披露 | **是** |
| D-14 | P2 | `profiles enable` 只校验证据的**形状**，一份手写伪造 JSON 即可翻为 enabled | `profile/store.go:334` · `cmd/profiles.go` | 遗漏 | **是** |
| D-15 | P2 | Profile 的 `license` 是**规则仓库**的许可证，被当成站点内容许可证 | `profile.go` / `build_profiles.py` | 遗漏 | 是（合规） |
| D-16 | P2 | `profiles-meta.json` 的 `excluded_duplicate_domain` 结构上恒为 0；`sites_seen` 记的是域名数 | `build_profiles.py:242,204` | 遗漏 | 否 |
| D-17 | P2 | `verify-cbz` 不校验 CRC，翻转字节仍报 OK | `tools/verify-cbz/main.go:69-98` | 遗漏 | 是（验收工具不可信） |
| D-18 | P2 | 页面 GET 无单请求超时（transport 无 `ResponseHeaderTimeout`） | `downloader/fetch.go:70-74` · `http/` | 遗漏 | 是 |
| D-19 | P2 | 图片 `io.ReadAll` 无大小上限 | `downloader/fetch.go:198` | 遗漏 | 否 |
| D-20 | P2 | bundle 模式常驻约 1GB 内存，且每章 `FetchChapter` 被调用两次 | `cmd/root.go:248-259,302,398` | 遗漏 | 是 |
| D-21 | P2 | 404 也重试 3 次（`retryDelay` 递增），约 1.5 s 无效等待 | `downloader/fetch.go:160-188` | 遗漏 | 否 |
| D-22 | P2 | 3 个适配器用 0 基 `Page.Number`，与 packer 的 `%03d` 命名冲突 | `leercapitulo.go:160` · `mgeko.go:177` · `mangahere.go:167` | 遗漏 | 是（页序） |
| D-23 | P2 | 7+ 适配器无章节号去重 | 多处 | 遗漏 | 是 |
| D-24 | P2 | manganelo 注册域名两个都已死，且 `Test()` 正则与注册表不一致 | `registry.go:57-58` · `manganelo.go:51` | 遗漏 | 是 |
| D-25 | P2 | genztoon 的 `Test()` 精确主机已被 `genztoons.org` 取代 | `genztoon.go:43` | 遗漏 | 是 |
| D-26 | P2 | mangalib 硬编码 CDN 主机 | `mangalib.go:27` | 遗漏 | 是 |
| D-27 | P2 | 46 个站点适配器中 37 个的 `FetchChapters`/`FetchChapter` 覆盖率双 0% | 测试 | 遗漏 | **是**（质量盲区） |
| D-28 | P2 | 整个 `docs/`、`profile/`、`catalog/`、`tools/p11/` 未纳入版本控制 | `.gitignore` / 未跟踪 | 遗漏 | 是（不可复现） |
| D-29 | P2 | Keyoapp 硬编码 14 域名、无运行时发现、实测 0/14 可用 | `grabber/keyoapp.go:19-34` | 部分（P11 说"全死"） | 是 |
| D-30 | P2 | P11 宣称 4 个 `FIXTURE_VERIFIED` 原生适配器，仓库内**无任何 `testdata/`**，实为内联字符串 | `grabber/*_test.go` | **遗漏/表述失实** | 是 |
| D-31 | P2 | P10 称 FoolSlide 覆盖 66 站；实测 Mihon `lib-multisrc/foolslide` 仅 **10** 个扩展消费 | `docs/p10-final-report.md:103` | **遗漏** | 是 |
| D-32 | P2 | P11 的 313 中文分类是 5 个**重叠**谓词，相加 411–416 > 313 | `docs/p11-chinese-resource-analysis.md` | **遗漏** | 是 |
| D-33 | P2 | 677/4802 = 14.1% 是把"4 家族胜出文件数"除以"全部规则行数" | `docs/p11-source-utilization.md:101` | **遗漏** | 是 |
| D-34 | P3 | "239 个测试函数 / 38.2% 覆盖率"是误读；真实 241 / 38.0%，实测 240 | 任务书与 P11 文档 | — | 否 |
| D-35 | P3 | 文件名未处理 Windows 保留名 / 零宽字符 / RTL 覆写 / 长度上限 | `packer/filename.go:74-95` | 遗漏 | 否 |
| D-36 | P3 | 公共后缀表不完整：`Validate("co.uk")` 通过 | `profile/profile.go:51,271` | 部分（P11 声称已修） | 否 |
| D-37 | P3 | `ArchiveCBZ` 接受 NUL 与盘符（CLI 不可达） | `packer/cbz.go:111-125` | 遗漏 | 否 |
| D-38 | P3 | CBZ 以 `Chmod(0666)` 写盘，绕过 umask | `packer/cbz.go:78` | 遗漏 | 否 |
| D-39 | P3 | bundle 阶段的 SIGINT 被吞：退出码 0 且照常产出完整包 | `cmd/root.go:409-412,439` | 部分（P11 只测了下载阶段） | 否 |
| D-40 | P3 | 仓库根目录存放 4.6GB CBZ 产物与 3 个调试日志、一个旧 exe | 仓库根 | 遗漏 | 否 |
| D-41 | P3 | `native_domains()` 正则看不到 `keyoappDomains`（当前 0 影响） | `build_profiles.py` | 遗漏 | 否 |
| D-42 | P3 | 全仓库只有 1 个 fuzz target，且只 fuzz 配置文件解析，不 fuzz 任何 HTML/JSON 解析器 | `profile/fuzz_test.go:11` | 遗漏 | 是 |
| D-43 | P3 | 测试中有 3 处 `time.Sleep`，最长 1500 ms | `grabber/generic_test.go:230` | 遗漏 | 否 |
| D-44 | **P1** | **MangaReader 家族 spec 与它自己的 170 条数据不匹配**：168 条源自 Kotatsu `MangaReaderParser.kt`（`#chapterlist > ul > li` / `div#readerarea img` / `ts_reader`），2 条源自 KeiSource `MangaReader.kt`（`#en-chapters > li.chapter-item` / `.container-reader-chapter > div > img`），Go 用的是 `.chapter-list li` + `.reading-content img` | `grabber/generic.go:59-67` | 遗漏 | **是** |
| D-45 | **P1** | **Madara 分页语义错误**：标准 Madara 是"有 `#single-pager` → 用 `?style=list` 重取整章"，Go 把 `#single-pager option[data-redirect]` 当多页列表；`data-redirect` 在 upstream 只出现在 kotatsu `Manhastro.kt:60` 的**章节下拉框**里 | `grabber/generic.go:54-55`（对照 `MadaraBase.kt:379-381`） | 遗漏 | **是** |
| D-46 | **P1** | **`plain-html` 抢占家族站点**：注册表第 36 位、`Test()` 无条件 GET、硬编码表里已有 Madara/MangaThemesia/FoolSlide 行，且无 `?style=list` 与 `/ajax/chapters/` → 多页 Madara 站被它认领后只下第 1 页 | `grabber/plainhtml.go:45-55,162-169,184-191,223-230`；`grabber/registry.go:141` | 遗漏 | **是** |
| D-47 | P2 | MangaThemesia 章节目录上游四路选择器只实现一路；搜索选择器也少两路 | `generic.go:71,76` vs `MangaThemesia.kt:343,145` | 遗漏 | 是 |
| D-48 | P2 | `imageAttr` 缺 `data-lzl-src`/`data-manga-src`，`src` 先于 `srcset`，srcset 只取首个候选 | `generic.go:523,529-545` vs `MadaraBase.kt:471-489` | 遗漏 | 是 |
| D-49 | P2 | Madara 章内 `#chapter-protector-data`（AES-CBC/MD5）无实现 → 该类站点 `no page images found` | `MadaraBase.kt:427`；Go 无对应 | 遗漏 | 否 |
| D-50 | P2 | FoolSlide 搜索对 3/10 站点必 404：上游 `urlModifier` 为 `/slide`（menudo、nifteam）、`/lector`（noranofansub），Go 固定 `/search/` | `grabber/search.go:88-92` | 遗漏 | 是 |
| D-51 | P2 | **216/682（31.7%）个 Profile 的规则文件带上游 `@Broken` 注解**，生成器不筛（madara 139 / mangareader 76 / foolslide 1）；剔除后有效候选 466 | `build_profiles.py`；`profile/data/profiles-v1.json.gz` | 遗漏 | **是** |
| D-52 | P2 | 非 CLI 的 overlay 启用路径不校验证据哈希：`store.go:190` 只查字符串非空 → 手改 JSON 即可启用 | `profile/store.go:190`；`profile/profile.go:197,339-348` | 遗漏 | 否 |
| D-53 | P3 | `MaxPages` 语义是"含第 1 页的总页数"，`MaxPages=1` 等于关闭分页（易误用） | `grabber/generic.go:265-269` | 遗漏 | 否 |
| D-54 | P3 | `--authorization test-fixture` 可让 NSFW profile 通过启用门槛，但 `Test()` 永远拒绝 NSFW → "已启用但永不生效"的僵尸 profile | `cmd/profiles_store.go:251-253` vs `grabber/generic.go:170` | 遗漏 | 否 |

**P0 数量：0。** 理由：ZIP 路径穿越已被 `safeZipEntryName` 拦截（`../`、绝对路径、反斜杠实测拒绝）；重定向链已整体走 `ValidatePublicRedirect`；私网拨号已拦截主机名形式；无 RCE、无数据库写入、无删除用户文件的代码路径。

---

### 2.2 P1 详解

#### D-01 图片首跳 URL 未校验 → 可打 `127.0.0.1`

- **位置**：`http/dial.go:34-39`
  ```go
  if blockedIP(ip) && !ip.IsLoopback() {
      return nil, fmt.Errorf(...)
  }
  ```
  `downloader/fetch.go:70-96` 只把 `ValidateRedirect` 装到**重定向**上，首跳 `params.URL = page.URL` 不经过任何校验；else 分支用 `origin := page.URL` 自证清白。
- **触发条件**：适配器/Profile 从第三方页面取到一个绝对指向 `http://127.0.0.1:PORT/...` 的图片 URL（`grabber/plainhtml.go:498-509`、`grabber/mangak.go:115-121` 都把页面提供的 img URL 直接塞进 `Page.URL`）。
- **实际证据（动态）**：本地起一个"公网页面 + 环回靶机"，命令输出 `PUBLIC ORIGIN -> LOOPBACK IMAGE FETCHED: 1 file(s), body="LOCALHOST-ADMIN-PANEL host=127.0.0.1:38301"`，产物 CBZ 里包含本地 HTTP 服务的响应体。
- **影响**：恶意站点可让用户的下载器读取本机服务（路由器管理页、本地 API），并把响应体写进 CBZ 回传给用户——典型 SSRF。P11 声称修了 A24，但 P11 全文没有出现过 `127.0.0.1`，说明只修了"域名解析后再校验"，漏了"字面环回 IP 直接放行"。
- **融合目标影响**：随着 Profile / Legado 规则大量引入不受信任的第三方模板，攻击面会随适配器数量线性增长。
- **建议**：`blockedIP` 判定不应为环回开例外；首跳也应走 `ValidateURL`，把 `origin` 改成"用户输入的站点 URL"而不是 `page.URL`。

#### D-02 图片零校验

- **位置**：`downloader/fetch.go:191-208`（`fetchFileOnce`）：只要 `http.Get` 返回非空 body 就算成功，**不检查 Content-Type、不检查魔数、不检查尺寸**。
- **证据（动态）**：让图床返回 `200 + text/html` 的验证码页，产物写进 CBZ，文件名 `001.jpg`，`verify-cbz` 也报 OK（因为它只读 12 字节，见 D-17）。
- **影响**：Cloudflare/captcha 站点的产物是"图片数正确、内容全是 HTML"的坏包；用户只有在阅读器打开时才发现全部损坏。这是**损坏静默化**，比报错更糟。
- **建议**：`fetchFileOnce` 增加 `http.DetectContentType` 白名单（jpeg/png/gif/webp/avif）+ 最小字节数 + 可选 `image.DecodeConfig` 校验；失败走重试。

#### D-03 失败不改退出码

- **位置**：`cmd/root.go:360-367`（章节失败仅 `color.Red` + `return`）、`:414-421`（非 bundle 无条件 `exit(0)`）。
- **证据（代码复核 + 动态）**：非 bundle 模式下即使所有章节都失败，进程仍 `exit 0`；bundle 模式下失败章节不进入 `downloaded`，最终包"成功"产出且 `exit 0`（`tools/verify-cbz/main.go:15-16` 的注释自证）。
- **影响**：任何脚本化/定时下载都会把"全站解析失败"当成功。对"批量扩充站点"的目标而言，这是**验收口径被污染**的根源：没有可信的失败信号。
- **建议**：累计 `chapterErr`/`pageErr`，非零则 `exit 1`（或 `--strict` 时 `exit 2`）；bundle 缺章应显式列出。

#### D-04 无断点续传 + bundle 中断全丢

- **位置**：`cmd/root.go:294-403`；`packer/pack.go:122-125`。
- **证据（动态）**：bundle 模式跑到一半 Ctrl+C，输出目录为空（对比 `:410` 的 `"Interrupted: no incomplete archive was kept"` 是设计意图）；重跑时**不会跳过任何已下载章节**，全量重下。
- **影响**：`--range 1-9999` 这种真实用法下，任何一次网络抖动都会让几小时的下载归零。P11 把"中断不留半成品"当作安全修复（A27），但没意识到它把"可恢复"也一起砍掉了。
- **建议**：章节级 `part` 目录 + 清单文件，重启时按清单跳过；bundle 用临时文件 + `rename` 原子发布。

#### D-05 pack 无限循环

- **位置**：`packer/pack.go:104-131`：`for { ... if os.IsExist(err) { parts.Version++; continue } }`，无尝试上限。
- **触发条件**：用户自定义 `-t` 模板不含 `{{.Version}}`，且目标文件已存在。
- **证据（动态）**：400 ms 内未返回，CPU 占比持续上升；每次循环都重新整包写临时文件。
- **影响**：用户给自己造了一个死循环（磁盘/CPU 打满）。属可用性缺陷，但触发条件完全在正常使用范围内。
- **建议**：`parts.Version` 上限（如 999）后返回明确错误；或先检测模板是否含 `{{.Version}}`。

#### D-06 Keyoapp 搜索是死代码

- **位置**：`grabber/keyoapp.go:232` 实现了 `Search`；但 `cmd/search.go:169` 只遍历 `grabber.NativeSearchers()`，而 `grabber/search.go:46-48` 只返回再漫画一个。全仓库无任何 `Searcher` 接口断言把 Keyoapp 纳入。
- **证据（静态 + 子审计实测）**：`grep` 全仓库 `Keyoapp` 无 `Searcher` 断言；CLI `search` 的 provider 列表只有 1 项。
- **影响**：P11 报告"搜索 Provider 报告数量 1、实现数量 2"在技术上成立（两个 `Search` 方法存在），但**用户可达的搜索 provider 只有 1 个**，Keyoapp 那个永不可达。这直接支撑 P13 的一个结论：**搜索能力不能在报告里按"实现方法数"计量**。

#### D-07 witchtoons 域名分叉

- **位置**：`grabber/registry.go:135-137` 声明 `witchscans.com`（DNS 无记录）；`grabber/witchtoons.go:22-25` 的 `Test()` 却匹配 `witchtoons.net`，该域 301 到 `drakecomic.net/?from=witchtoons` 并丢失路径。
- **影响**：这个适配器既不会被 `witchscans.com` 命中（注册表域名死），命中 `witchtoons.net` 时又会拿到 drakecomic 的首页去解析。**代码能编译、测试能过，但业务上是死的。**

#### D-08 通用家族无法翻章节列表（静默截断）

- **位置**：`grabber/generic.go:48-92` 的 `genericSpec` 结构体只有 `pageSel/pageAttr`（图片分页），**没有章节列表翻页字段**；`parseChapters` 只解析单页 DOM。
- **影响**：Madara / MangaReader 大量站点在 HTML 里只输出最近 10–20 章，完整目录要走 `admin-ajax.php?action=manga_get_chapters`（Madara）或 `/ajax/chapters`（MangaReader）POST。通用适配器拿到的是**截断的章节表**，而且不报错。
- **严重性判断**：对一个"下载整部作品"的工具，静默丢章比解析失败更危险——用户会得到一个看似完整的包。
- **证据**：结构体无该字段（静态 VERIFIED）；具体站点是否走 AJAX 未逐站验证（BLOCKED，需授权访问）。
- **建议**：给 spec 增加 `chaptersAJAX` 模板（含 POST 参数与 `action` 名），或至少检测"章节数 == 页面显示的 latest 数"时告警。

#### D-44 MangaReader 家族 spec 与它自己的 170 条数据不匹配

- **位置**：`grabber/generic.go:59-67`：
  ```go
  chapterSel: ".chapter-list li, .listing-chapters_wrap li",
  imageSel:   ".reading-content img",
  ```
- **数据来源实测**：682 个 Profile 里 170 个是 MangaReader，其中 **168 个的 provenance 是 `KotatsuApp/kotatsu-parsers`**、2 个是 `keiyoushi/extensions-source`。
  - Kotatsu `MangaReaderParser.kt:175` `selectChapter = "#chapterlist > ul > li"`；`:303` `selectPage = "div#readerarea img"`；`:305/:329` 还从 `script:containsData(ts_reader)` 里解 pages。
  - KeiSource `lib-multisrc/mangareader/.../MangaReader.kt:205` `chapterIdSelect = "en-chapters"`；`:214` `#en-chapters > li.chapter-item`；`:230` `.container-reader-chapter > div > img`；`:228` 走 `/ajax/image/list/$id?mode=vertical`。
- **证据**：`listing-chapters_wrap` 在 `lib-multisrc` 全库 **0 命中**；`chapter-list` 只出现在无关的 `yiimanga` 主题；`reading-content` 只出现在 5 个其他主题里。也就是说 Go 的三个选择器**不对应任何一个 MangaReader 上游实现**。
- **影响**：启用后 `Test()` 会在"抓页面后 0 章"这一步失败（fail-closed，不会误下载），但也不会有任何一个 MangaReader Profile 能用。**这类"能编译、能过静态验证、永不出结果"的配置比直接崩溃更难发现。**
- **建议**：改用 `#chapterlist > ul > li` + `div#readerarea img`，把 KeiSource 变体（`#en-chapters > li.chapter-item`）作为 profile `selectors` 覆盖；两条线的 pages 来源（`ts_reader` 与 `/ajax/image/list/`）分别补。

#### D-45 Madara 分页语义取反（会静默只下第 1 页）

- **位置**：`grabber/generic.go:54-55` `pageSel: "#single-pager option[data-redirect]"`、`pageAttr: "data-redirect"`。
- **上游真实语义**：`MadaraBase.kt:379-381`
  ```kotlin
  val document = if (first.selectFirst("#single-pager") != null) {
      client.get(chapterUrl.toHttpUrl().newBuilder().addQueryParameter("style", "list").build(), ...)
  } else { first }
  ```
  即"有 `#single-pager` 就整章用 `?style=list` 重取"，Kotatsu `MadaraParser.kt:619` 全程带 `?style=list`。
- **证据**：`data-redirect` 在整个 upstream 只出现在 `kotatsu .../madara/pt/Manhastro.kt:60`，而且那里是**章节下拉框**（`select.single-chapter-select option`，option 的 label 是章节名）。
- **两种失败模式**：(a) 真实 `#single-pager` 里没有 `data-redirect` → `pages` 只剩 `[chapterURL]`（`generic.go:265`），静默只下第 1 页；(b) 若某站的 select 恰好在 `#single-pager` 内，则把**其它章节的 URL 当成本章页面**去抓 → 产物内容错乱。
- **建议**：删掉 `data-redirect` 逻辑，改为"检测 `#single-pager` → 追加 `?style=list` 重取"。

#### D-46 `plain-html` 会在家族适配器之前抢走站点

- **位置**：`grabber/registry.go:141`（`plain-html`，注册表第 36 位）vs 末尾的 4 个 `Ecosystem:"profile"` 条目。
- **机制**：`grabber/plainhtml.go:45-55` 的 `Test()` 对**任意主机无条件 `http.Get`**，然后按硬编码选择器表逐条尝试；表里已有：
  - `:162-169` Madara 行（`li.wp-manga-chapter` + `div.reading-content img`）
  - `:184-191` MangaThemesia 行（`#chapterlist li:has(.chapternum)` + `#readerarea img`）
  - `:223-230` FoolSlide deathtoll 行（`.list .element` + `.title a` + `img.open`）
- **后果**：一旦 Profile 被启用，家族站点可能先被 `plain-html` 认领。而 plain-html 全文件**没有 `?style=list`、没有 `/ajax/chapters/`**（`:17` 的注释自述 "no ajax pagination whatsoever"）→ 多页 Madara 站只下第 1 页，且没有任何错误。
- **建议**：家族特征命中时让位（在 `Test()` 里先检测家族标记），或把 `plain-html` 移到注册表末尾。

---

## 3. P11 报告与实测的差异汇总（"原有报告是否遗漏"）

| P11 表述 | 实测 | 判定 |
|---|---|---|
| 49 个原生适配器 | 49 个 `Ecosystem:"native"`，其中 3 个非站点 | 数字对，口径需说明 |
| 三平台构建通过 | `dist/p11` 3 个二进制 sha256 全对 | **VERIFIED** |
| 682 个 Profile 静态验证通过 | 682 个 schema 合法 + 来源可追溯；**解析 0 验证** | **PARTIAL（表述误导）** |
| 677 个不同规则文件 | 677 = 1134 家族规则里胜出者 | 数字对，14.1% 口径错 |
| 真实站点结构验证 +0 | 与我一致（Profile 侧）；原生侧我找到 1 个（mangadex） | 大体一致 |
| 新增授权内容下载验证 0 | 与实测一致 | **VERIFIED** |
| 搜索 Provider 1 / 实现 2 | 实现 2、CLI 可达 1、可搜站点 1 | **VERIFIED**（需按"可搜站点"表述） |
| 239 个测试函数 | 241（P11 自己写的）/ 240（实测 `func Test`） | **FAILED（文档）** |
| 覆盖率 38.2% | 38.0% | **FAILED（文档）** |
| 4 个原生适配器 FIXTURE_VERIFIED | 仓库无 `testdata/`，全部内联字符串 → 0 个 | **FAILED** |
| A24 已修 | 重定向链已修；**首跳环回未修** | **PARTIAL** |
| A26 已修 | POST 分页正确返回显式错误 | **VERIFIED** |
| A27 已修 | 下载阶段 SIGINT → 130；**bundle 阶段吞信号** | **PARTIAL** |
| FoolSlide 映射已修 | 修复有效，但 P10 的 66 站是错的（真实 10 个 Mihon 扩展） | 修复 VERIFIED，历史数字 FAILED |
| Mihon 递归扫描已修 | 有效（312 个 Mihon 家族文件可复现） | **VERIFIED** |
| 公共后缀处理已修 | 方向正确，但 PSL 表不完整（`co.uk` 通过校验） | **PARTIAL** |
| 313 中文 = 118 索引 + 150 Kotlin + 89 脚本 + 13 原生 + 46 污染 | 5 个**重叠**谓词；去重后 115/107/39/52 | **FAILED（方法论）** |

---

## 4. 三个统计口径错误的共同根因

P11 的三个数字问题（313 分类相加 > 313、677/4802 误作利用率、239/38.2% 误读）有同一个模式：

> **把"在某个中间集合上统计到的条数"直接当作"在最终目标集合上的比例"，且没有验证分子分母是否同一量纲。**

- 313：五个分类是**谓词**（overlapping predicates），不是 partition。
- 677：分子是"4 家族胜出文件"，分母是"全部生态全部格式的规则行"。
- 239/38.2%：`239` 来自 `docs/p10-site-validation.md:317` 的**表格行号**，38.2% 无来源。

**建议（P13 落地项）**：所有面向用户的统计数字必须由一段可执行的核对脚本产出，脚本同时打印"分子定义、分母定义、恒等式校验"。本轮的 `rule-utilization.md` §3 的两条恒等式（`1124 = 330+12+0+682+100`、`1134 = 677+326+12+99+20`）就是这个做法的样板。

---

## 5. 对"资源融合目标"的总体判断

目标：*把 GitHub 上收集的漫画资源融合进本项目，尽可能扩展实际支持的网站/搜索/下载能力。*

| 维度 | P10/P11 声称 | 实测（本轮） | 判定 |
|---|---|---|---|
| 实际可下载的站点 | 49 原生 + 682 候选 | **1 个有真实证据**（mangadex，且未下载图片） | **PARTIAL** |
| 实际可搜索的站点 | 2 个实现 | 1 个（再漫画） | **VERIFIED（1）** |
| 中文站点支持 | 0 个 Profile | 0 个 Profile；原生覆盖 3 个站点/13 个镜像域名 | 一致 |
| 规则接通率 | 677/4802 = 14.1% | 4 家族 677/1134 = 59.7%；全库 677/4802 无意义 | **FAILED（口径）** |
| 未被利用的最大池 | 未提及 | **Legado 196 站 / 161 文件**（中文最大池）+ **C 级共享主题 369 文件** | **遗漏** |
| 四家族"已实现" | 4/4 | 语法与识别链完整，但 **MangaReader spec 对 168 条源数据零命中、Madara 分页语义取反、plain-html 会抢占** | **PARTIAL** |
| 候选池数据质量 | "682 条全部有来源" | 465 个域名已迁走、**216 个（31.7%）规则文件被上游标 `@Broken`** | **遗漏** |

**结论**：已建成的是一条**正确但窄**的管线（4 个声明式家族 + 1 个数据驱动的 Profile 体系），以及 49 个"多数无法验证可用性"的原生适配器。**距离"大规模漫画源支持"的真实差距不在适配器数量，而在三件事**：
1. 没有一条能覆盖中文生态的规则解释器（Legado）；
2. 没有声明式主题的横向扩展机制（C 级 369 个文件只差 spec）；
3. 下载链路的核心语义（失败可见、断点续传、内容校验）不可靠，导致任何规模化尝试都无法被可信地验收。

---

## 6. 交付物与证据索引

| 文件 | 内容 |
|---|---|
| `baseline.md` | P12A 工程基线与 Git 变更审计 |
| `chinese-resources.md` + `.csv` | P12B 313 条中文资源逐条分类 |
| `rule-utilization.md` + `.csv` | P12C 4802 条规则逐条分级 + 两条恒等式 |
| `profile-quality.md` + `.csv` | P12D 682 个 Profile 质量分级 |
| `native-adapters.md` + `.csv` | P12E 49 个原生适配器验收矩阵 |
| `generic-adapters.md` | P12F 4 个通用家族 + FoolSlide 专项 |
| `search-download.md` | P12G 搜索与下载链路 |
| `security-review.md` | P12H A24/A26/A27 及扩展安全复核 |
| `test-quality.md` | P12I 测试质量与覆盖率重算 |
| `p13-roadmap.md` | P12K P13 技术路线 |
| `SHA256SUMS.txt` | 全部审计文件摘要 |

问题只登记，未修改任何业务代码。
