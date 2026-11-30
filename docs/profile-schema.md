# Profile schema v1（受限声明式站点适配）

更新：2026-11-29

Profile 是**候选适配器声明**，不是可执行插件。它只能描述某一类站点共有的
HTML/JSON 结构，由内置 Go 家族适配器解释执行；不存在脚本字段、通用表达式、
动态加载或任意网络目标。

## 1. 数据来源

| 项目 | 路径 |
| --- | --- |
| 上游导出文件 | `MangaResources/catalog/profiles-v1.json` / `.json.gz` |
| 导出脚本 | `MangaResources/scripts/build_profiles.py` |
| 候选清单 | `MangaResources/catalog/profiles-candidates.csv` |
| 元数据 | `MangaResources/catalog/profiles-meta.json` |
| Go 嵌入副本 | `manga-downloader/profile/data/profiles-v1.json.gz` |
| 运行时覆盖 | `profile.StorePath()`（默认 `%APPDATA%\manga-downloader\profiles.json`） |
| 清单摘要 | `MangaResources/catalog/profiles-v1.sha256`（解压后 JSON） |

清单摘要：`993334a78de88ee620939e0e5643d65293f48bc7f87e2c81b368ebcb32a08a63`
（682 条；未压缩 JSON 395,722 B，gzip 21,596 B）。`profiles validate --sha256`
比对的是**解压后 JSON** 的 SHA-256（`profile.Parse` 存入 `Set.Digest`）；
gzip 文件本身没有单独的摘要，`profiles-meta.json` 记录的是同一个 JSON 摘要。

## 2. 顶层结构

```json
{
  "schema_version": 1,
  "generated_at": "2026-11-29T02:00:00Z",
  "generator": "mangaresources/build_profiles.py",
  "profiles": [ ... ]
}
```

加载规则：gzip 魔数校验、解压上限 32 MiB、`DisallowUnknownFields`、拒绝
JSON 之后的尾随字节、`schema_version` 必须为 1。加载后 `ValidateBundle`
再做全库唯一性、域名冲突与归一化。

## 3. Profile 字段

| 字段 | 类型 | 约束 |
| --- | --- | --- |
| `schema_version` | int | 必须为 1 |
| `profile_id` | string | `^[a-z0-9][a-z0-9._-]{2,63}$`，全库唯一 |
| `family` | enum | `madara` / `mangareader` / `mangathemesia` / `foolslide` |
| `domains` | []string | 1–16 个，小写、无 scheme/端口/路径、全库唯一 |
| `base_url` | string | `http(s)://`，禁止 userinfo |
| `metadata.name` | string | ≤120 字符 |
| `metadata.language` | string | BCP-47 风格前缀（`zh-Hans`、`en`、`multi`、`unknown`） |
| `metadata.region` | string | ISO 风格或 `unknown` |
| `metadata.nsfw` | bool | true 的 profile 永远不参与识别与搜索 |
| `provenance.repos` | []string | 至少 1 个 `owner/name` |
| `provenance.files` | []string | 相对仓库路径，≤32 条 |
| `license` | string | 必填；无 SPDX 时写 `unknown` |
| `authorization_status` | enum | `unknown` / `documented` / `not-required` / `test-fixture` |
| `verification_status` | enum | `unverified` / `fixture-verified` / `live-verified` |
| `enabled` | bool | 默认 false；启用前提见 §4 |
| `selectors` | object | 可选覆盖，缺省用家族内置选择器 |
| `limits` | object | 可选，缺省见 §5 |

### 家族

| 家族 | 结构 | 当前随包候选 |
| --- | --- | ---: |
| `madara` | WordPress/wp-manga：`div.reading-content`、可选 `#single-pager` | 360 |
| `mangareader` | 目录页 + `.reading-content` + `.pagination` | 190 |
| `mangathemesia` | `#chapterlist` + `#readerarea` | 18 |
| `foolslide` | `div.element` 章节 + 阅读页 `var pages = [{url}]` JSON | 0 |

`foolslide` 不执行 JS：只截取 `var pages =` 后第一个平衡方括号数组并
`json.Unmarshal`；搜索是受限 POST `/search/`（字段 `search`），没有结果分页。

### selectors

| 键 | 用途 |
| --- | --- |
| `title` | 系列标题（缺省回退 `og:title`） |
| `chapter_list` | 章节条目容器选择器 |
| `chapter_link` | 章节链接（缺省取条目内第一个 `a[href]`） |
| `page_image` | 阅读页图片（尝试 `data-src`/`data-lazy-src`/`data-original`/`data-cfsrc`/`data-url`/`src`） |
| `search_item` | 搜索结果条目 |
| `search_title` | 搜索结果标题 |

选择器为纯 CSS，最长 200 字符，禁止控制字符；实现只调用 goquery
`Find`，不支持脚本求值。`foolslide` 的 `page_image` 为空，走 JSON 路径。

### limits

| 键 | 默认 | 上限 |
| --- | --- | --- |
| `max_chapters` | 1000 | 2000 |
| `max_pages` | 300 | 500（只限制 HTML 分页页数） |
| `max_images` | 300 | 2000（只限制单章图片数） |
| `max_body_bytes` | 8 MiB | 16 MiB |
| `timeout_seconds` | 15 | 60 |
| `max_redirects` | 3 | 5 |
| `allow_private_hosts` | false | 仅 `test-fixture` + 已验证可为 true |

## 4. 启用规则（强制）

`enabled=true` 必须同时满足：

1. `verification_status` 为 `fixture-verified` 或 `live-verified`；
2. `authorization_status` 不为 `unknown`；
3. profile 通过全部结构校验；
4. 运行时 store 中的启用决策带有 `evidence` 与 `verification_evidence`
   两个文件路径及 SHA-256（`Apply` 检查，缺一即失败）。

违规的 profile 会使加载整体失败（fail closed），而不是悄悄跳过。
`allow_private_hosts=true` 还要求 `authorization_status=test-fixture` 且已验证，
否则报 `allow_private_hosts is restricted to verified test fixtures`。

**当前 682 条随包 profile 全部为 `unknown` + `unverified` + `enabled=false`。**
FoolSlide 家族有 0 条随包 profile。因此随包状态启用数仍为 0；
`search` 的原生 provider 不依赖 profile。

## 5. 运行时行为

- `Test()`：若绑定的是启用集合，按 host 精确匹配；若直接验证单个 profile，
  校验家族与 host。随后真实 GET 并解析出至少一个章节；无章节返回错误；
  NSFW 直接拒绝。验证不再要求 profile 先启用。
- `FetchTitle` / `FetchChapters`：按家族选择器提取；章节按 URL 去重，编号
  解析失败时用序号兜底。
- `FetchChapter`：先取首章页，再按分页选择器逐页抓取（最多 `max_pages`）；
  图片数量上限 `max_images`；重复图片去重；相对 URL 用**当前页 URL** 解析。
- 所有请求经 `http.GetBytes`/`PostBytes`，受 `max_body_bytes`、
  `timeout_seconds`、`max_redirects` 约束；非 http/https、含 userinfo、
  localhost/私有地址（除非显式放行 fixture）一律拒绝；图片/分页每跳
  重定向复检。
- 元数据请求有 2 次有界重试、250ms 退避；4xx/超时/私网/体超限不重试。
- 单 profile 解析/请求失败只影响该站；`search` 将错误汇总为 warning。

## 6. 运行时 store 与证据

`profile/store.go` 的 JSON 覆盖层只允许修改已有 profile，未知 ID 直接失败：

```json
{
  "schema_version": 1,
  "updated_at": "2026-11-29T00:00:00Z",
  "profiles": {
    "auto-madara-example.com": {
      "authorization_status": "documented",
      "verification_status": "live-verified",
      "enabled": true,
      "evidence": ".../authorization/example.com.md",
      "evidence_sha256": "...",
      "verification_evidence": ".../evidence/auto-madara-example.com.json",
      "verification_sha256": "...",
      "note": "reviewed by operator"
    }
  }
}
```

- 覆盖层与嵌入包合并后重新跑 `ValidateBundle`；任一非法决策使整体失败。
- 保存顺序：临时文件 → fsync → 备份旧文件为 `.bak` → rename；O_EXCL 锁，
  2 分钟陈旧接管。
- `profiles store --restore-backup` 从 `.bak` 恢复并先做完整校验。
- `profiles verify` 生成证据 JSON（`result=pass`、页数、图片数、图片摘要、
  时间）；`profiles enable` 不接受手写摘要，实际读取文件计算 SHA-256；
  `live` 证据还要求 URL host 属于该 profile。

## 7. 新增/更新 profile 的流程

```powershell
# 1) 上游重新聚类并导出（不自动启用）
cd H:\PersonalComputerSoftware\Code\MangaResources
python scripts\build_profiles.py

# 2) 校验导出（可选：带 decisions，但默认 0 启用）
python scripts\authorize_profile.py --id <id> --authorization documented `
  --verification live-verified --evidence authorization\<domain>.md --enable

# 3) 复制到 Go 嵌入目录（仅当需要更新随包候选）
Copy-Item catalog\profiles-v1.json.gz ..\repository\manga-downloader\profile\data\ -Force
```

推荐路径是**运行时 store**，不需要重编译：

```powershell
cd H:\PersonalComputerSoftware\Code\repository\manga-downloader
.\manga-downloader.exe profiles verify --id <id> --url <series-url> --evidence .\evidence.json
.\manga-downloader.exe profiles enable --id <id> --authorization documented `
  --verification live-verified --evidence .\authorization.md `
  --verification-evidence .\evidence.json
.\manga-downloader.exe profiles list --enabled
.\manga-downloader.exe profiles disable --id <id>
.\manga-downloader.exe profiles store --restore-backup
```

启用某站必须**人工**确认授权依据并保留证据；不存在自动启用命令，
也不提供绕过登录/付费/验证码的路径。
