# Catalog schema v1

`catalog-v1.json` 是 MangaResources 与 manga-downloader 之间的**只读元数据契约**。
它不包含规则源码、不包含可执行片段，也不包含任何抓取凭据。

- 生产者：`MangaResources/scripts/export_catalog.py`，产物在 `MangaResources/catalog/`
- 消费者：`catalog` 包（`catalog.Parse` / `catalog.LoadFile`），编译期嵌入 `catalog/data/catalog-v1.json.gz`
- 版本：`schema_version = 1`，与 SQLite `PRAGMA user_version` 一致
- 生成时间：2026-11-29；当前快照 3,627 站 / 4,802 规则 / 65 仓库
- 当前摘要：以 `MangaResources/catalog/catalog-v1.sha256` 为准（每次导出会因 `generated_at` 变化）
- 大小：JSON 3,583,093 B；gzip 442,008 B
- 可复现：`generated_at` 取数据库 mtime（UTC），同一 DB 重复导出字节一致，摘要不变

## 1. 文件与摘要

| 文件 | 说明 |
| --- | --- |
| `catalog-v1.json` | 完整快照，UTF-8，紧凑 JSON（无缩进） |
| `catalog-v1.json.gz` | 同一字节流的 gzip，供 Go 二进制嵌入 |
| `catalog-v1.sha256` | `sha256  catalog-v1.json`，用于分发校验 |
| `catalog-meta.json` | 计数、摘要、字节数、数据库摘要（工具消费） |

Go 侧 `catalog.Parse` 对**解压后的 JSON 字节**计算 SHA-256，因此 `catalog-v1.sha256` 与 CLI 打印的 `digest` 可直接对比。

## 2. 顶层结构

```json
{
  "schema_version": 1,
  "generated_at": "2026-11-29T...+00:00",
  "generator": "MangaResources/scripts/export_catalog.py",
  "source": {
    "db_sha256": "<64 hex>",
    "sites": 3627,
    "rules": 4802,
    "repos": 65
  },
  "sites": [ ... ],
  "rules": [ ... ],
  "repos": [ ... ]
}
```

`schema_version` 不匹配时加载失败；`source.*` 计数与实际数组长度不一致时也失败（防止截断/拼接的快照被静默接受）。

## 3. Site

| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| `id` | string | ≤16，唯一，`wNNNNN` | 站点主键，来自 `websites.website_id` |
| `name` | string | 1–256 | 站点显示名，加载时清洗控制字符 |
| `url` | string | http/https，≤512，无 userinfo | 公开主页；**加载方不得自动请求** |
| `domain` | string | 小写，≤255，无路径/端口 | 主机名 |
| `base_domain` | string | 小写，≤255 | 注册域（去 www 后） |
| `language` | string | ≤32，缺省 `unknown` | 主语言 |
| `languages` | string[] | ≤8 | 源声明的全部语言 |
| `region` | string | ≤32，缺省 `unknown` | 地区 |
| `category` | string | ≤64，缺省 `unknown` | 站点分类 |
| `ecosystems` | string[] | ≤16 | 覆盖该站的规则生态 |
| `primary_ecosystem` | string | ≤32，缺省 `unknown` | 主生态 |
| `repos` | string[] | ≤16，`owner/name` | 来源仓库 |
| `files` | string[] | ≤24 | 来源文件相对路径（溯源） |
| `nsfw` | bool | — | 研究目录的 NSFW 标记；CLI 默认排除 |
| `status` | string | 见下 | 最近一次公开主页检查结果 |
| `http_status` | int? | 100–599 | 最近一次 HTTP 状态 |
| `checked_at` | string | ≤40 | ISO 时间 |

`status` 允许固定集合：`ok`、`error`、`captcha`、`login`、`parked`、`unknown`、`http_400`、`http_401`、`http_402`、`http_403`、`http_404`、`http_410`、`http_412`、`http_429`、`http_456`、`http_500`、`http_502`、`http_503`、`http_520`、`http_521`、`http_522`、`http_523`、`http_525`、`http_526`、`http_530`。其他值在导出时归一为 `unknown`。

同一域名可以有多条 Site（不同生态/入口），加载器**不**强制域名唯一；查询时 `ByDomain` 返回全部。

## 4. Rule

| 字段 | 类型 | 约束 |
| --- | --- | --- |
| `id` | string | ≤32，唯一 |
| `ecosystem` | string | `Mihon`/`Kotatsu`/`Aidoku`/`Venera`/`Legado`/`Cimoc`/`Paperback`/`Others` |
| `repo` | string | ≤160，`owner/name` |
| `path` | string | ≤512，仓库内相对路径 |
| `format` | string | ≤64，如 `gradle-kts`、`aidoku-rust` |
| `name` | string | ≤256 |
| `language` | string | ≤32，缺省 `unknown` |
| `version` | string | ≤64；无自声明版本时为 `commit:<sha7>` |
| `sha256` | string | 空或 64 hex |
| `license` | string | ≤64，缺省 `unknown` |
| `applies_to` | string | ≤128，目标软件 |
| `count` | int | ≥0；单文件内的源数量 |

Rule 只描述“哪份文件、属于哪个运行时、许可证是什么”。**Go 侧从不读取 `path` 指向的文件**，也不执行其中的代码。

## 5. Repo

`full_name`（≤160，唯一）、`license`、`category`、`stars`、`archived`、`is_fork`、`head_sha`（空或 40 hex）、`pushed_at`。

## 6. 校验规则（加载时强制执行）

1. `schema_version == 1`；`source.sites/rules/repos` 若为非 0，必须等于数组长度。
2. 数量上限：20,000 站 / 20,000 规则 / 2,000 仓库；解压后 ≤64 MiB（gzip 炸弹防护）。
3. URL 仅允许 `http`/`https`，必须有 host，禁止 userinfo（`user:pass@`）。
4. 域名必须小写、非空、不含 `/ : @ 空白`；缺失时由 URL 主机推导。
5. ID 唯一；重复直接失败，不静默合并。
6. 所有字符串经 `Sanitize`：丢弃控制字符与 ANSI 序列，保留可打印 Unicode，按字段上限截断。
7. `status` 归一；`http_status` 范围校验；`sha256` 十六进制校验。
8. JSON 必须是单个对象，尾部多余数据视为损坏。

失败一律返回错误，不做“尽力加载”。

## 7. 生成与更新

```powershell
# 1) 研究库重建（会保留 check_results），并写入 PRAGMA user_version=1
python scripts\build_database.py

# 2) 导出快照，并复制 gzip 到 Go 客户端嵌入目录
python scripts\export_catalog.py --app-data ..\repository\manga-downloader\catalog\data
```

`update.ps1` 已加入 `export` 步骤：

```powershell
.\update.ps1 -Step db,export
```

重新编译 Go 二进制后，新快照即生效（`go:embed` 在编译期读取文件）。

## 8. 安全模型

- **不可信输入**：所有字段来自第三方仓库/站点，按不可信数据处理；CLI 输出前再次 `Sanitize`。
- **无网络副作用**：加载、查询、展示均不发起请求。
- **无代码执行**：Rule 的 `path` 只是字符串；不存在按路径加载/求值的分支。
- **无 HTML 渲染**：CLI 纯文本输出；不解析站点 HTML。
- **资源上限**：数组长度、单字段长度、解压大小均有硬上限，避免恶意快照耗尽内存。
- **摘要校验**：`catalog validate --sha256 <hex>` 可拒绝被替换的快照。

## 9. 已知限制

- `license_status` 在研究中全部为 `unknown`，目录不能作为再分发授权依据；规则文件许可证另见 `source_rules.license`。
- 列表型规则（`index-json`、`mihon-index-json` 等）只是站点清单，不是可执行适配器；schema 不区分“可执行/仅列表”，由 `format` 表达。
- 目录中的 `status` 只反映一次公开主页探测，不代表站点内容可下载或仍可用。
- 域名可能重复，调用方需按 `id` 去重，而不是按域名。
