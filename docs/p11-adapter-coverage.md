# P11 适配器覆盖与验证等级

## 1. 数量（实测，`go run . status` / `sites --json`）

| 项 | P10 | P11 |
|---|---:|---:|
| 注册表条目 | 52 | 53 |
| 原生适配器 | 48 | **49** |
| 声明式家族 | 4 | 4 |
| 候选 Profile | 568 | **682** |
| 已验证 Profile | 0 | 0 |
| 已启用 Profile | 0 | 0 |
| 搜索实现（代码 + 测试） | 1 | **2** |
| 聚合搜索 Provider（实际注册） | 1 | **1** |

新增的原生适配器只有 1 个：`keyoapp`（Keyoapp 主题）。没有为了数量新增
"只有域名、没有解析逻辑"的适配器。

搜索口径必须分开：`keyoapp` 实现了 `grabber.Searcher` 并有 fixture 测试，
但聚合搜索只注册 `grabber.NativeSearchers()`（JSON API）与已启用 Profile，
所以**实际可用的 provider 仍是 1**（再漫画）。Keyoapp 站点不可达，把它注册成
provider 只会让失败数变多，不会让搜索变好。

## 2. 验证等级定义与实际分布

| 等级 | 含义 | P11 实际数量 |
|---|---|---:|
| METADATA_ONLY | 只有域名/语言元数据 | 0（候选至少通过 schema） |
| CONFIG_VALIDATED | 通过 `profile.Validate()`，可被加载 | **682** |
| FIXTURE_VERIFIED | 用本地 fixture 跑通标题/章节/图片/搜索 | 4 个家族 + Keyoapp |
| LIVE_STRUCTURE_VERIFIED | 真实公开页面结构可解析 | **0 新增**（P10 的 1 条已失效） |
| LIVE_CONTENT_VERIFIED | 真实授权内容完整下载 | 0 |
| ENABLED | 允许下载 | 0 |
| BLOCKED | 有证据但外部条件不可用 | FoolSlide 10、Keyoapp 14 域名 |

"682 条 CONFIG_VALIDATED"不等于"682 个可用站点"。它们全部 `enabled=false`、
`authorization=unknown`、`verification=unverified`，`download` 命令不会使用。

## 3. 新增：Keyoapp 原生适配器

来源证据：Kotatsu `site/keyoapp/` 16 个规则文件 + Mihon `lib-multisrc/keyoapp`
12 个模块。实现为纯 Go（`grabber/keyoapp.go`），不执行第三方代码。

- 域名（14，`genzupdates.com`、`luacomic.org` 已由 genztoon/luascans 原生覆盖，故排除）：
  `4uscans.com`、`agrcomics.com`、`anteikuscan.fr`、`arvencomics.com`、`astrames.fr`、
  `edscanlation.fr`、`ezmanga.org`、`kenscans.com`、`kewnscans.org`、`laidbackscans.org`、
  `necroscans.com`、`reaper-scans.fr`、`rezoscans.com`、`starboundscans.com`。
- 解析：列表 `#searched_series_page button` / `div.grid > div.group`；详情标题
  `div.grid > h1`；章节 `#chapters` 子节点（跳过 Upcoming）；图片 `#pages > img[uid]`
  拼 `https://<cdn>/uploads/<uid>`，CDN host 从内联脚本 `realUrl = ...` 提取。
- 搜索：`GET /series?q=`，单页；page>1 返回 `ErrSearchNoPagination`。
- 测试：`grabber/keyoapp_test.go` 4 个 fixture 测试（标题/章节排序/图片 URL/搜索/域名匹配）。

**真实结构验证结果：0/14。** 2026-11-29 实测：

| 域名 | 实测 | 结论 |
|---|---|---|
| kenscans.com | 302 → `kencomics.com/series/`，返回 `/_vcomics/` SPA，无 Keyoapp 标记 | 已改版，非 Keyoapp |
| 4uscans.com | 200，但跳转到无关站点 | 域名已易主 |
| agrcomics.com | 403 captcha，跳转 `ailurascans.com` | 不可用 |
| reaper-scans.fr | 404 | 停站 |
| rezoscans.com / necroscans.com | TLS 握手失败 | 不可用 |
| 其余（DB `final_url`） | 跳转到 `lezhinde.com`、`sukunaindoslot.com` 等无关站点 | 已易主 |

因此 Keyoapp 适配器计入"框架能力 + fixture 验证"，**不计入真实站点覆盖**。
保留它的理由是：域名一旦恢复或出现新 Keyoapp 站点，识别与解析逻辑可直接复用；
且它证明了该家族可以用约 290 行 Go 覆盖，而不是必须跑脚本。

## 4. FoolSlide：66 → 10，且当前全部 BLOCKED

P10 文档里的"66 个 FoolSlide 站点"来自 `analyze_adapters.py` 的
`CMS_SIGNALS["foolslide"] = [r"foolslide", r"foolslide\.php", r"/read/"]`，
其中 `/read/` 会把任何漫画阅读页算进来。严格检查 `extends FoolSlide` 后，
KeiSource 生态里真正的 FoolSlide 站点是 **9 个 Kotatsu `FoolSlideParser` 子类**：

| 候选域名 | 语言 | 备注 |
|---|---|---|
| reader.deathtollscans.net | en | P10 曾读到 37 章；2026-11-29 返回 403 captcha |
| reader.mangatellers.gr | en | 无分页 |
| reader.seinagi.org.es | en | 无分页；目录 `base_domain` 被误写为 `org.es`（已由生成器修正） |
| www.menudo-fansub.com | es | 搜索/列表前缀 `slide/` |
| lector.pzykosis666hfansub.com | es | nsfw |
| adulto.seinagi.org.es | es | nsfw |
| reader.powermanga.org | it | 标 `@Broken`；现跳转无关站点 |
| www.ramareader.it | it | 前缀 `read/`；现跳转无关站点 |
| read-nifteam.info | it | 前缀 `slide/`；现跳转无关站点 |

加上 Mihon 侧的 `juinjutsureader.ovh`、`noranofansub.com`、`online.seinagi.org.es`，
生成器最终产出 10 条 FoolSlide 候选（全部 disabled/unverified）。
**没有因为"它用 FoolSlide"就宣称支持某个站点**：候选不等于启用，启用需要
授权 + 真实验证，两者都不具备。

## 5. 四个声明式家族的覆盖结构

| 家族 | 列表 | 章节 | 图片 | 搜索 | 分页 |
|---|---|---|---|---|---|
| madara | `h1` + WP 结构 | `li.wp-manga-chapter` | `div.reading-content img` | `/?s=&post_type=wp-manga` | `paged=N` |
| mangareader | `h1` | `.chapter-list li` | `.reading-content img` | `/?s=` | `.pagination a[href]` |
| mangathemesia | `h1.entry-title` | `#chapterlist li` | `#readerarea img` | `/?s=` | 单页 |
| foolslide | `h1.title` | `div.list div.element` | `var pages =` JSON | POST `search=` | 单页（page>1 明确报错） |

FoolSlide 新增 `selectors.search_path`（相对路径，校验拒绝绝对路径/`..`/`:`），
用于 `slide/search/`、`read/search/` 这类前缀不同的站点。

## 6. 安全边界现状

- 统一网络层（`http/dial.go`）：直连时先解析、再对解析出的 IP 字面量建连，
  私有/回环/链路本地/CGNAT 地址在 dial 阶段拒绝，DNS rebinding 的 TOCTOU 窗口关闭。
- 声明式家族下载：`ValidateRedirect` + `MaxRedirects` 对每一跳校验。
- **原生适配器仍未统一跳转校验**（P10 遗留项）：它们在 `Test()` 中做域名匹配，
  但图片 URL 的重定向不经过 `ValidateRedirect`。本轮只修了统一 dial 层，
  没有逐个改 49 个适配器（会改变既有合法行为且无法用 fixture 全覆盖），
  该问题在 `docs/p11-final-report.md` 中列为"未完全修复"。
