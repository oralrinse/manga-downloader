# 站点授权与启用操作手册

本手册只解决一件事：把 682 个候选 profile 中的**某一个**，从
`unknown / unverified / disabled` 变成有明确授权依据、经过验证、可以启用的状态。

它不授权任何网站，也不替你判断合法性。授权依据必须由你（运营者）确认并留证。

---

## 0. 先分清三个层次

| 层次 | 数量 | 含义 |
|---|---|---|
| 目录站点 | 3,627 | MangaResources 的公开索引，只代表“存在这个站” |
| 候选 profile | 682 | 结构上像 Madara / MangaReader / MangaThemesia，**默认全部禁用** |
| 已验证适配器 | 53 | 49 个原生 Go 适配器 + 4 个通用家族适配器 |

启用一个 profile ≠ 项目支持该站。`status` 里“53 adapters / 682 profiles / 0 enabled”
就是当前真实口径，不要对外宣传成 682 个支持站点。

> P10 起推荐使用 Go 二进制内置的运行时 store：
> `profiles verify → profiles enable → profiles disable / profiles store --restore-backup`。
> 它写入独立的 `profiles.json`（可用 `MANGA_DOWNLOADER_PROFILE_STORE` 指定），
> 不需要重新编译。下面第 4 节的 Python 流程仍然有效，适合需要把决策固化进
> 上游 `profiles-v1.json` 并重新生成快照的场景；两者不要同时改同一条 profile。


---

## 1. 什么算“授权”

`authorization_status` 只有四个合法值：

- `documented`：站点公开条款、版权声明或书面许可明确允许此类个人使用/自动化访问，且你有存档证据。
- `not-required`：内容本身是公有领域、CC 授权，或站点是你自己的。
- `test-fixture`：只对本地 fixture 使用，不允许指向真实公网站点。
- `unknown`：默认值，**永远不能启用**。

`verification_status` 三个值：

- `unverified`：没有验证。
- `fixture-verified`：用本地 HTML fixture 或只读页面结构验证过解析。
- `live-verified`：你亲自对真实站点执行过一次受控请求并确认解析结果正确。

“能打开网页”“robots.txt 没禁止”“别人也在抓”都不等于授权。阅读权也不自动等于
自动化抓取权；条款含糊时按 `unknown` 处理，保持禁用。

---

## 2. 操作前检查清单

对目标站点逐项确认，全部为“是”才继续：

- [ ] 公开可访问，不需要登录、付费、邀请码。
- [ ] 没有验证码 / Cloudflare 挑战 / JS 反爬门禁。
- [ ] 服务条款或版权页没有禁止自动化访问、批量下载、再分发。
- [ ] 内容为 SFW（`metadata.nsfw=false` 已由导出保证）。
- [ ] 你愿意为该站的行为负责，并保留证据文件。

任何一项为“否”，到此为止：只保留目录元数据。

---

## 3. 证据文件

在 `H:\PersonalComputerSoftware\Code\MangaResources\authorization\` 下为每个站点建一个
Markdown 文件，例如 `example.com.md`：

```markdown
# example.com

- 检查时间：2026-11-29
- 检查人：<你>
- 条款/版权页：https://example.com/terms
- 结论：documented / not-required
- 允许范围：个人阅读、单章下载；禁止再分发
- 关键原文摘录：
  > "…"
- 访问方式：公开页面，无登录
- 备注：搜索页为 /?s=，章节页结构为 Madara 默认
```

这份文件会被计算 SHA256 并写入决策记录；内容为空会被工具拒绝。

---

## 4. 五步操作

以下命令均在 `H:\PersonalComputerSoftware\Code\MangaResources` 下执行，
并先设置 `$env:PYTHONIOENCODING='utf-8'`。

### 第 1 步：选一个候选

```powershell
$env:PYTHONIOENCODING='utf-8'
Import-Csv catalog\profiles-candidates.csv |
  Where-Object { $_.nsfw -eq 'False' -and $_.language -eq 'zh-Hans' } |
  Select-Object -First 20 profile_id,domain,name,family,license,authorization
```

先小范围试 1 个，不要批量。

### 第 2 步：写证据文件

按第 3 节创建 `authorization\<domain>.md`。

### 第 3 步：预演（不写任何文件）

```powershell
python scripts\authorize_profile.py `
  --id auto-madara-example.com `
  --authorization documented `
  --verification fixture-verified `
  --evidence authorization\example.com.md `
  --note "terms checked; personal use only" `
  --enable `
  --dry-run
```

`--dry-run` 只打印将要写入的决策。确认无误后去掉它。

### 第 4 步：记录决策并重建

```powershell
python scripts\authorize_profile.py `
  --id auto-madara-example.com `
  --authorization documented `
  --verification fixture-verified `
  --evidence authorization\example.com.md `
  --note "terms checked; personal use only" `
  --enable `
  --app-data ..\repository\manga-downloader\profile\data
```

这条命令会：

1. 写入/更新 `catalog\profile-decisions.json`（**这是唯一的授权真相**）；
2. 追加审计日志 `catalog\authorization-log.jsonl`；
3. 调用 `build_profiles.py` 重建 `profiles-v1.json` / `.gz` / `.sha256` / `profiles-meta.json`；
4. 把新的 gz 复制到 Go 工程的 `profile\data\`。

`profile-decisions.json` 与生成物分离，所以以后重跑 `build_profiles.py` 或
`update.ps1 -Step ...` 不会丢掉已授权记录。

### 第 5 步：验证

```powershell
cd ..\repository\manga-downloader
go run . profiles validate --file profile\data\profiles-v1.json.gz
go run . status
```

期望看到 `1 enabled, 1 verified`，且 `auth documented=1`。

再对真实站点做一次受控请求：

```powershell
go run . search "keyword" --site auto-madara-example.com --limit 3 --delay 2s
```

搜索模板对部分 Madara 主题不生效；若搜索失败但站点可用，直接测试系列 URL：

```powershell
go run . -o .\tmp-download "https://example.com/manga/some-series" 1
```

只下 1 章，确认文件名、页数、CBZ 可打开，然后删掉 `tmp-download`。
这一步成功后，把 `--verification` 改为 `live-verified` 再记录一次：

```powershell
python scripts\authorize_profile.py --id auto-madara-example.com `
  --authorization documented --verification live-verified `
  --evidence authorization\example.com.md --enable `
  --app-data ..\repository\manga-downloader\profile\data
```

---

## 5. 回滚

立即停用：

```powershell
python scripts\authorize_profile.py --id auto-madara-example.com --disable `
  --app-data ..\repository\manga-downloader\profile\data
```

这会保留决策与证据，只把 `enabled` 置为 false；重建后该站不再参与识别和搜索。

彻底撤销授权记录：

```powershell
python scripts\authorize_profile.py --id auto-madara-example.com --disable --authorization unknown `
  --app-data ..\repository\manga-downloader\profile\data
```

然后删除对应证据文件与日志行（日志是审计记录，建议保留而不是删）。

---

## 6. 常见错误

| 现象 | 原因 |
|---|---|
| `--enable requires --verification fixture-verified|live-verified` | 还没验证就启用 |
| `documented authorization ... requires --evidence FILE` | 缺证据文件，或文件为空 |
| `decision enables unknown profile` | profile_id 拼错，或该站已从候选消失 |
| `profiles validate` 报 `enabled profile must be authorized and verified` | 手改了生成物而没走决策文件 |
| 启用后 `search` 无结果 | 该站搜索路径不是 `/?s=`，或页面结构被主题改过；改用系列 URL 测试 |
| 重建后 enabled 变 0 | 没有走 `authorize_profile.py`，而是直接改了 `profiles-v1.json`（重建会覆盖） |

---

## 7. 边界

- 不绕过登录、付费、验证码、Cloudflare 挑战。
- 不把 `test-fixture` 用于公网站点。
- 不批量启用；一次一个站，留证据，能回滚。
- 不因为“目录里有 3,627 个站”就宣称支持 3,627 个站。
- 授权依据不足的站，永远停留在目录层。
