# P10 最终报告：实际站点适配与下载能力

日期：2026-11-29
工程：`H:\PersonalComputerSoftware\Code\repository\manga-downloader`
上游：`H:\PersonalComputerSoftware\Code\MangaResources`
基线：`35fbfa897e464701dcd24f5e469f7c39e0100524`（P00–P09 已完成）

> 本报告严格区分**候选 / 静态验证 / 离线验证 / 真实站验证 / 启用 / 实际可下载**。
> “目录里有”不等于“支持”，“HTTP 200”不等于“验证通过”，“测试通过”不等于“线上可用”。

## 1. 十八项分开统计

| # | 指标 | 数值 | 口径与证据 |
| --- | --- | ---: | --- |
| 1 | 原有原生适配器 | **48** | P00 冻结顺序；`grabber/registry_test.go` |
| 2 | 新增原生适配器 | **0** | 本轮未新增 Go 站点文件 |
| 3 | 通用适配器家族 | **4** | Madara / MangaReader / MangaThemesia / FoolSlide |
| 4 | 网站目录数量 | **3,627** | `catalog stats`；65 仓 / 4,802 规则；仅目录 |
| 5 | 候选 Profile 数量 | **568** | madara 360 / mangareader 190 / mangathemesia 18 |
| 6 | 静态验证通过 | **568 / 568** | 全部通过 schema/域名/许可/枚举校验；**不等于可下载** |
| 7 | 离线完整链路通过 | **4 个家族**（4 个 fixture 站点） | `internal/integration/p10_chain_test.go`：CBZ/raw/重复/错误/30 页 |
| 8 | 真实站点验证通过 | **2 个站点** | FoolSlide 结构只读 1；再漫画完整下载 1（原有原生） |
| 9 | 实际启用数量 | **0** | 随包 0；默认 store 0；未伪造授权 |
| 10 | 新增可搜索站点 | **1 个 provider** | 再漫画（Zaimanhua）原生搜索；新增的是搜索能力，不是站点 |
| 11 | 新增实际验证可下载站点 | **0** | 再漫画为原有原生能力复验；无新增 profile 站点 |
| 12 | 中文资源统计 | 候选 **0**；目录 zh-Hans **307**、zh-Hant **6** | 中文在三家族之外；再漫画中文链路实测 1 站 |
| 13 | 失败原因 | F **200**、G **66**、B 未授权 **292**、A 重合 **10** | 见 §4；DNS 失败 119、HTTP 200 仅 258 |
| 14 | 新增测试 | **+34**（186 → 220） | 54 个测试文件；另有 `FuzzParse` |
| 15 | 缺陷发现/修复 | **新增记录 12，修复 7，保留 5** | A16–A22 修复；A23–A27 记录 |
| 16 | 三平台构建 | **3/3 成功** | Windows amd64、Linux amd64、Linux arm64 |
| 17 | 最终可执行文件 | 见 §7 | `dist/p10/` + `SHA256SUMS.txt` |
| 18 | 尚未解决 | 见 §8 | 外部授权、DNS 失效、零中文候选、DNS TOCTOU 等 |

## 2. 与 P09 宣称的差异（先纠正，再交付）

| 项目 | P09 文档宣称 | P10 实测 | 结论 |
| --- | ---: | ---: | --- |
| 测试函数 | 182 | 基线 186，P10 后 220 | P09 数字少计 4 |
| 目录仓库 | 65 | 65 | 一致 |
| 目录站点 | 3,627 | 3,627 | 一致 |
| 源规则 | 4,802 | 4,802 | 一致 |
| 候选 Profile | 568 | 568 | 一致，但全部单仓（Kotatsu） |
| 启用 Profile | 0 | 0 | 一致 |
| 中文候选 | 未说明 | **0** | 重要缺口，不能宣称支持中文候选 |
| 三平台构建 | 成功 | 3/3 重建成功 | 二进制与最终源码一致 |

## 3. 为什么此前 0 个站点能启用（P10B 结论）

不是单一原因，而是四个层次叠加：

1. **数据层**：568 条全部 `authorization_status=unknown`、
   `verification_status=unverified`、`enabled=false`；没有任何授权证据文件。
2. **状态机层**：`Profile.Validate()` 明确拒绝“未授权 + 未验证”的启用；
   `Set.Enabled()` 还要求两个状态都非默认值。这是正确的安全约束，不是 bug。
3. **工程层（已修复）**：旧 `ProfileAdapter.Test()` 要求 profile 已在启用集合中，
   而启用又要求先验证——形成死锁；且没有运行时 store，只能改嵌入包并重编译。
   P10 增加直接 profile 验证路径、`profiles verify/enable/disable/store`
   和独立 JSON store，验证不再依赖“已启用”。
4. **外部层**：大量候选域名 DNS 失败/403/付费/登录/MangaDex bot 门禁。
   这些不能靠代码修复，只能记录 BLOCKED。

因此“0 启用”在 P10 后仍是 **0**，但原因从“无法验证”变为“没有授权证据”。
这是有意为之：不伪造验证、不虚构授权、不删除检查。

## 4. 568 个候选的静态分类

| 类别 | 数量 | 含义 |
| --- | ---: | --- |
| A 已由原生适配器支持 | **10** | 域名与 48 原生重合，不应重复启用 |
| B 通用适配器可声明支持 | **292** | 可达且家族匹配；仍需授权/验证 |
| C 需少量声明式调整 | **0** | 无静态证据要求改选择器 |
| D 需扩展通用适配器 | **0** | 三家族现有 spec 已覆盖结构 |
| E 需独立 Go 适配器 | **0** | 568 条均属三家族 |
| F 站点失效/信息不足 | **200** | DNS 119、404/410 3、5xx 14、其余不可达 |
| G 授权/访问限制 | **66** | 401/402/403/407/451 |
| H 安全风险 | **0** | 未发现需单独拉黑的候选 |

补充事实：

- 568 个唯一域名，无重复域名/规则文件；
- 550 个有 catalog+DB 记录，**18 个无目录记录**（数据陈旧/孤儿，保持候选）；
- 全部 `license=GPL-3.0`、仓库均为 `KotatsuApp/kotatsu-parsers`；
- 全部 `nsfw=false`（数据集层面），不表示站点内容 SFW；
- 逐站表见 `docs/p10-site-validation.md`（568 行，含 HTTP/DNS/类别/原因/所需工作）。

可访问性探测（每域一次只读 GET，7 s 超时，32 并发，不登录、不绕过）：

| 指标 | 数量 |
| --- | ---: |
| DNS 成功 | 449 |
| 任意可达 | 385 |
| HTTP 200 | 258 |
| 401/402/403/407/451 | 66 |
| 404/410 | 3 |
| 5xx | 14 |
| DNS 失败 | 119 |

## 5. 本轮实际新增的能力

### 5.1 第四个通用家族：FoolSlide

- 归档依据：KeiSource `lib-multisrc/foolslide/.../FoolSlide.kt`（Apache-2.0），
  66 个站点；
- 结构：`div.group div.element, div.list div.element` 章节、
  `a[title]` 链接、POST `/search/`、阅读页 `var pages = [...]` JSON；
- 实现：受约束 HTML 解析 + 平衡括号 JSON 数组提取（不执行 JS），
  相对 URL 解析、`MaxImages` 上限、逐跳重定向/私网校验；
- 验证：4 个本地 fixture 全链路 + 1 个真实站只读结构验证
  （`reader.deathtollscans.net/series/alice_or_alice/`，37 章，
  标题 `Alice or Alice`，**未下载正文图片**）；
- 随包 profile：**0**。66 站仍需逐站授权后手工建 profile。

### 5.2 再漫画（Zaimanhua）搜索与完整链路

- 新增原生 `NativeSearcher`：`v4api.zaimanhua.com/api/v1/comic2/search`，
  中文关键词、URL 编码、分页、去重、上限、错误隔离；
- `search 火影 --json` 返回 3 条真实结果；
- 搜索→下载：`details/73103` 第 1 话 CBZ 541,829 B，4 个 JPEG
  （160556/191686/179972/74957 B），zip `testzip() None`；
- 这是**原有原生适配器**的搜索/下载复验，不是新增站点支持。

### 5.3 其他

- `MaxImages` 与 `MaxPages` 语义拆分（A17）；
- 缺失输出目录自动创建（A16）；
- profile 独立 store + 证据链 + `.bak` 回滚（A19/A21）；
- 验证/启用死锁解除（A18）；
- 通用适配器图片重定向 SSRF 校验（A20）；
- `status` 搜索能力真实计数（A22）；
- 中文候选为 0 的事实写进文档，而不是用目录 307 条充数。

## 6. 测试、覆盖率与模糊测试

| 项目 | 结果 |
| --- | --- |
| `go vet ./...` | 通过 |
| `go test ./...` | 全绿 |
| `go test -race ./...` | 全绿 |
| 测试函数 | 220（基线 186，+34） |
| 总覆盖率 | 35.4% |
| profile | 75.2% |
| packer / imgfmt | 83.6% / 100% |
| ranges | 86.4% |
| catalog | 71.8% |
| downloader | 38.9% |
| grabber | 31.4% |
| http | 44.2% |
| cmd | 16.8% |
| `FuzzParse` 10 s | 691,021 次执行，27 个新 interesting，无 panic |

离线全链路覆盖 4 个家族，每族验证：标题→章节→排序→分页/JSON 页→
图片下载→CBZ→zip 条目逐字节→raw→重复运行版本号→错误不产半包→
30 页并发顺序。真实站验证与离线验证在 `docs/testing.md` 分表列出。

## 7. 三平台构建

构建参数：`CGO_ENABLED=0 -tags nodynamic -trimpath -ldflags "-s -w"`；
输出到新目录 `dist/p10/`，**未覆盖** 原有 `dist/` 发布文件。

| 平台 | 文件 | 大小 | SHA-256 |
| --- | --- | ---: | --- |
| Windows amd64 | `dist/p10/manga-downloader-windows-amd64.exe` | 19,721,216 B | `a9faa64cacd7c7d17842ac900450367aaef55c340574cf98a4838b34750815ea` |
| Linux amd64 | `dist/p10/manga-downloader-linux-amd64` | 19,034,274 B | `817db817008987f82b439eee6249b71aca9f9100ee8af5d02d2255789971f0b2` |
| Linux arm64 | `dist/p10/manga-downloader-linux-arm64` | 18,022,562 B | `19af6d24eff141017bd1796236f90c7fc666ff642b7f7ea4818ad8046f424071` |

`dist/p10/SHA256SUMS.txt` 只含以上三行。Windows 二进制冒烟：
`status` 显示 3,627 站 / 48 原生 / 4 家族 / 568 候选 / 0 启用 /
1 搜索 provider；`profiles validate` 通过；`search 火影` 可用；
下载 CBZ 可解开。`--version` 的 `Version develop` 源自构建时未注入版本，
不影响功能。

## 8. 尚未解决 / BLOCKED

1. **授权证据缺失（BLOCKED，外部）**：568 条全部 unknown；没有站点所有者
   的书面授权。按规则不得启用、不得批量真实下载。
2. **119 个候选 DNS 失败、66 个 401/403/付费墙**：站点侧问题，代码不可修。
3. **中文候选为 0**：中文资源在 Aidoku/Legado/Venera 等生态，不在三家族；
   本轮未新增中文家族（FoolSlide 是英文扫描组为主）。目录 307 条中文
   不能当作支持。
4. **FoolSlide 66 站未建 profile/未启用**：只有 1 站结构只读验证；
   正文授权不明。
5. **MangaDex 真实 API 验证 BLOCKED**：从本机返回浏览器验证挑战页，
   不是代码错误。
6. **A24 DNS-rebinding TOCTOU**：`resolvesToPrivate` 与真正 dial 之间仍有
   时间窗；通用适配器逐跳校验，原生适配器图片重定向未纳入统一策略。
7. **A25 部分搜索失败仍 exit 0**：错误隔离的有意设计；全部 provider 失败
   或无匹配才 exit 1。
8. **A26 FoolSlide POST 搜索无分页**：站点无结果分页参数，page>1 重复第 1 页。
9. **A27 Ctrl+C 可能留下部分 CBZ**：SIGINT 未走清理路径；不影响成功下载。
10. **10 个候选与原生域重合、18 个候选无目录记录**：上游数据缺陷，
    已在筛选中标注，不自动启用。
11. **旧目录问题 A07/A10/A13**：见 `docs/final-audit.md`；不阻塞 P10 验收。

## 9. 最终判定

- **P10A（基线核实）**：通过；9 个用户文件在 P10 开始时逐字节一致，
  最终 8 个仍一致，README 为满足“更新 README”只追加 P10 小节
  （删除该小节后与 P00 备份逐字节相同，原文未改）。
- **P10B（无法启用原因）**：通过；定位 4 层原因，修复工程死锁与
  store 缺失，未伪造授权。
- **P10C（候选筛选）**：通过；568 条逐条分类，中文为 0 的结论明确。
- **P10D（家族深化）**：通过；4 家族离线全链路，FoolSlide 新增。
- **P10E（业务链路）**：通过；离线 4 家族 + 真实站 1 完整下载 + 1 结构。
- **P10F（搜索）**：通过；1 个原生 provider，中文关键词/去重/超时/
  错误隔离/JSON/搜索→下载均有测试或实测。
- **P10G（其他生态）**：部分通过；FoolSlide 已实现，Genkan 因缺源码
  不实现，其他生态只做分析、不引入运行时。
- **P10H（持久化）**：通过；store/证据链/回滚/上游 decisions 均验证。
- **P10I（审查）**：通过；新增记录 12 项，修复 7（A16–A22），保留 5（A23–A27），0 P0/P1。
- **P10J（验收）**：通过；220 测试、race、覆盖率、fuzz、DB/catalog 校验、
  三平台构建、真实链路均完成。

**P10 的实际增量是：1 个通用家族、1 个原生搜索 provider、1 套可回滚的
profile store、7 个缺陷修复、34 个测试；不是 568 个“已支持站点”。**
