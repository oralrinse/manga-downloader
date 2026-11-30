# 测试与验证记录

更新：2026-11-29（P10 最终）

## 1. 一键命令

```bash
# 全量
go vet ./...
go test ./...
go test -race ./...
go test ./... -coverprofile=dist/coverage.out && go tool cover -func=dist/coverage.out | tail -1

# 新代码重点
go test ./catalog/ ./profile/ ./grabber/ ./http/ ./cmd/ ./internal/integration/

# fuzz（有界）
go test ./profile/ -run '^$' -fuzz FuzzParse -fuzztime 10s

# 可选：FoolSlide 只读结构 live 检查（不下载图片）
P10_LIVE_FOOLSLIDE=1 go test ./grabber -run TestFoolSlideLiveStructure -v
```

```powershell
# Windows 二进制冒烟
.\dist\p10\manga-downloader-windows-amd64.exe status
.\dist\p10\manga-downloader-windows-amd64.exe search 火影 --site zaimanhua --limit 3 --json
```

## 2. 当前结果（P11，2026-11-29 12:30 UTC+8）

| 项 | P10 | P11 |
| --- | --- | --- |
| `go vet ./...` | 通过 | 通过（无输出） |
| `go test ./...` | 全部 ok | 全部 ok（13 包） |
| `go test -race ./...` | 通过 | 通过（0 FAIL） |
| 测试函数总数 | 220 | **241** |
| 总覆盖率 | 35.4% | **38.0%** |
| catalog | 71.8% | 71.8% |
| cmd | 16.8% | 16.6% |
| downloader | 38.9% | **83.3%** |
| grabber | 31.4% | 34.4% |
| http | 44.2% | **45.1%** |
| packer | 83.6% | 82.4% |
| packer/imgfmt | 100% | 100% |
| profile | 75.2% | 74.8% |
| ranges | 86.4% | 86.4% |
| fuzz `FuzzParse` | 691,021 / 10 s | **357,405 / 15 s**，无 panic |

`cmd` 覆盖率低的原因是 cobra 命令层多为参数解析与输出，逻辑集中在
`catalog`/`profile`/`grabber`；`grabber` 的 31.4% 主要是 48 个原生适配器
依赖真实站点，无法离线覆盖。P10 新增的 profile store、搜索聚合、证据校验
都有独立单元测试。

## 3. 新增/扩展测试清单（P10）

| 文件 | 覆盖点 |
| --- | --- |
| `profile/store_test.go` | 覆盖层启用、未知 ID、未授权拒绝、域名冲突、选择器/limits 覆盖、基础包更新后决策保留、原子保存/`.bak` 回滚、损坏 store、锁与陈旧接管、`Active` 环境变量、证据解析、`max_images` 边界 |
| `grabber/generic_test.go` | FoolSlide JSON 页清单、去重、缺/坏清单、`MaxImages`、POST 搜索、括号在字符串内、图片重定向策略（私网拒绝/公网放行）、空章节列表报错、超时/体上限 |
| `grabber/search_native_test.go` | 再漫画 JSON 解析、中文 URL 编码、空结果、errno/HTTP/JSON 错误、分页参数 |
| `grabber/foolslide_live_test.go` | 可选只读 live 结构检查（标题/章节数/首章 URL），默认 skip |
| `cmd/search_test.go` | provider 错误隔离、URL 去重、limit 提前停止、单 provider 超时、过滤器（site/family/language） |
| `cmd/output_dir_test.go` | 输出目录不存在时创建、空目录 no-op、路径是文件时报错 |
| `internal/integration/p10_chain_test.go` | 4 家族离线全链路；30 页并发；缺图错误不产出压缩包；重复运行版本号递增 |
| `internal/integration/fusion_test.go` | 原有 Madara fixture 全链路（保留） |

既有回归：`catalog/*`、`profile/load_test.go`、`profile/fuzz_test.go`、
`grabber/registry_test.go`（52 项顺序/类型/Mode 冻结）、`grabber/page_test`、
`http/bytes_test.go`、`cmd/output_test.go`、`packer/*`。

## 4. 离线全链路（fixture，明确非真实站）

`internal/integration/p10_chain_test.go` 对 4 个家族各起一个 `httptest` 站点：

- 作品页 → `Test()` 识别 → `FetchTitle` → `FetchChapters` → `SortByNumber`；
- 章节页 → 分页 → 图片 URL 顺序/去重/占位符跳过；
- `downloader.FetchChapter` 并发下载合法 1×1 PNG；
- `packer.PackSingle` 生成 CBZ，重新打开 zip 逐条比对字节与顺序；
- `SaveRaw` 生成 raw 目录并逐条比对；
- 重复运行不覆盖旧文件，版本号递增；
- 缺图 + 0 重试时返回错误且输出目录为空；
- MangaThemesia 30 页 / Pages 并发 8 的稳定性。

这些证据标记为**离线验证通过**，不代表任何真实站点可用。

## 5. 真实站点证据（有边界）

| 站点 | 能力 | 证据 | 结论 |
| --- | --- | --- | --- |
| 再漫画 `manhua.zaimanhua.com` | 原生适配器：搜索 → 作品 → 章节 → 图片 → CBZ | `search 火影 --json` 返回 3 条；取 `details/73103` 下载第 1 话，CBZ 541,829 B，4 个 JPEG，`zipfile.testzip()` 为 None | **真实站下载链路通过**（原有原生能力，不是新启用 profile） |
| FoolSlide `reader.deathtollscans.net` | 新家族结构解析 | `P10_LIVE_FOOLSLIDE=1`：标题 `Alice or Alice`，37 章，首章 `Chapter 36: Yamiry's secret plot!?` | **只读结构验证通过**；未下载正文图片（内容授权未知） |
| MangaDex API | 搜索/元数据 | 从本机返回浏览器验证挑战页（HTTP 200 text/html） | **BLOCKED（外部 bot 门禁）**，未绕过 |

## 6. 未覆盖与已知缺口

| 缺口 | 原因 | 影响 |
| --- | --- | --- |
| 568 个候选的 live 启用 | 无逐站授权证据 | 全部 `unverified`，启用数 0 |
| 真实站图片下载（FoolSlide） | 归档扫描组内容授权未知 | 只做结构验证，不冒充可下载 |
| 原生 48 站逐站线上回归 | 需要真实网络与各站授权 | 只冻结顺序/类型与既有 fixture |
| Windows/ARM64 端到端 | 无 ARM64 设备；Windows 仅 CLI 冒烟 | 交叉编译通过，未做下载实测 |
| Ctrl+C 中途取消 | 下载器没有 context，SIGINT 直接杀进程 | 可能在 CBZ/raw 写入中留下半成品（A27） |
| 上游 Python 单测 | 研究库无 pytest 框架 | 用 `py_compile` + dry-run/decisions 幂等验证 |

## 7. P11 新增测试与验收

| 文件 | 覆盖点 |
| --- | --- |
| `http/dial_test.go` | `IsBlockedIP` 表（含 100.64/10 边界、nil）；私有字面量拒绝；主机名 localhost 拒绝；回环 fixture 放行（A24） |
| `packer/cbz_atomic_test.go` | 临时文件 + link 原子发布；已存在文件不覆盖；恶意条目名（`../`、绝对路径、`a//b`）拒绝（A27） |
| `downloader/fetch_context_test.go` | 正常并发下载；150 ms 截止中途取消（返回 context 错误、不产出文件、3 s 内结束）；单页失败返回错误（A27）；原生图片重定向到私网被拒（`blocked`）、回环 fixture 跳转放行（A24 原生重定向） |
| `grabber/keyoapp_test.go` | 标题/章节（Upcoming 跳过、编号排序）；`#pages > img[uid]` + CDN host；单页搜索；域名匹配（含 genzupdates 排除、后缀伪造拒绝） |
| `grabber/generic_test.go`（追加） | FoolSlide `search_path="slide/search/"` + 中文查询 `火影` + POST 表单 + page 2 `ErrSearchNoPagination`（A26） |
| `grabber/regression_matrix_test.go` | 49 原生适配器域名矩阵（形状/重复声明/域无关白名单/总数下限）、构造器完整性、排列顺序 |
| `profile/bundle_invariants_test.go` | 682 条、0 启用、家族分布、域名唯一、授权/验证/许可证字段齐全 |

补充命令与结果：

- `go test ./profile -run '^$' -fuzz FuzzParse -fuzztime 15s`：357,405 execs，PASS。
- `MangaResources/scripts` 与 `tools/p11` 的 `compileall`：通过。
- SQLite `pragma integrity_check`：ok（3,627 sites / 4,802 rules）。
- catalog：`validate` OK；注入 1 站的增量安装 → 3,628；`rollback` 恢复摘要与 3,627。
- profile store：disable 写入 + `.bak`；无授权 `enable` 被拒绝（exit 1）；备份恢复成功。
- CLI 全链路：本地 fixture（2 页 1×1 PNG）→ CBZ 376 B → 解包 2 张 PNG 校验通过，
  目录无 `.part` 残留。

## 8. P11 仍未覆盖

| 缺口 | 原因 |
| --- | --- |
| 682 条候选的 live 内容验证 | 无逐站授权证据（外部 BLOCKED） |
| Keyoapp 真实站点 | 14 域名全部停站/易主/改版（2026-11-29 探测） |
| FoolSlide 真实站点 | 10 域名全部不可达或被 captcha 拦截 |
| 49 个原生站逐站线上回归 | 站点可访问性与授权限制；19 个仅有静态注册 |
| Windows 下载中断实测 | 仅有单元级取消测试；Windows 控制台 Ctrl+C 未做进程级验证 |
| ARM64 端到端 | 仅交叉编译，无设备 |
