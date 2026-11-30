# 最终验收（P00–P10）

更新：2026-11-29
判定规则：只有“有证据”的项才 PASS；依赖外部授权/真实站点的项标 PARTIAL 或 BLOCKED。
候选、静态验证、离线验证、真实站验证、启用、实际可下载**分开计数**，不互相替代。

| # | 验收项 | 结论 | 证据 |
| --- | --- | --- | --- |
| 1 | P00–P09 回归 | PASS | `go vet`/`go test`/`-race` 全绿；48 原生适配器顺序冻结；9 个用户文件基线内容保留 |
| 2 | P10A 基线复核 | PASS | HEAD、9 文件 SHA-256、P00 adapter-order、二进制与源码一致（`docs/fusion-progress.md` §2） |
| 3 | 架构文档 | PASS | `docs/architecture.md`：52 适配器、4 家族、store、搜索、信任边界 |
| 4 | 原生适配器数量 | PASS（48，未新增） | `grabber/registry.go` + `registry_test.go`；`status` 48 native |
| 5 | 通用家族数量 | PASS（4） | Madara / MangaReader / MangaThemesia / FoolSlide；FoolSlide 0 随包 profile |
| 6 | 注册表总数 | PASS（52） | 48 native + 4 declarative；识别顺序未变 |
| 7 | 目录数量 | PASS | 3,627 站 / 4,802 规则 / 65 仓；DB `integrity_check=ok`；catalog 摘要 `8f7344ca…` |
| 8 | 候选 Profile | PASS（568） | 360/190/18；568 唯一域；全部 GPL-3.0、单仓、unknown/unverified/disabled |
| 9 | 静态筛选 | PASS（568/568 有类别） | A10/B292/C0/D0/E0/F200/G66/H0；`docs/p10-site-validation.md` |
| 10 | 离线全链路 | PASS（4 家族） | `internal/integration/p10_chain_test.go`：4 家族 CBZ/raw/重复/错误/30 页并发 |
| 11 | 真实站结构验证 | PARTIAL（1 站） | FoolSlide `Alice or Alice` 37 章，只读；不下载正文 |
| 12 | 真实站完整下载 | PARTIAL（1 站，原有原生） | 再漫画 `details/73103` 第 1 话 CBZ 4 JPEG；非新增 profile |
| 13 | 中文资源 | PASS（如实记录） | 候选 0 个 zh；catalog 有 307 zh-Hans/6 zh-Hant 但不在三家族 |
| 14 | 搜索 | PASS（1 原生 provider） | 再漫画中文关键词；错误隔离/超时/去重/JSON 测试；搜索→下载衔接实测 |
| 15 | 启用数量 | PASS（0） | 随包与默认 store 均 0；无授权证据不启用 |
| 16 | 持久化 | PASS | store 启用/禁用/`.bak` 恢复；上游 `authorize_profile.py --dry-run`；`build_profiles.py --decisions` |
| 17 | 安全审计 | PASS | 0 P0/P1；P10 修复 A16–A22；A23–A27 记录；无 P0 回归 |
| 18 | 测试 | PASS | 220 个测试函数（+34）；总覆盖率 35.4%；`FuzzParse` 691,021 次无 panic |
| 19 | 三平台构建 | PASS | Win/amd64、Linux/amd64、Linux/arm64；`dist/p10/` + SHA256SUMS |
| 20 | CRLF/Git 保护 | PASS | 13 tracked 修改；无批量格式化；未提交/推送/清理；8 个用户文件逐字节一致，README 仅追加（原文重建一致） |
| 21 | 不夸大站点数 | PASS | `status` 区分 catalog 3,627 / 候选 568 / 启用 0 / 原生 48 / 家族 4 |

## 1. 证据命令

```bash
go vet ./... && go test ./... && go test -race ./...
go test ./... -coverprofile=/tmp/coverage.out && go tool cover -func=/tmp/coverage.out | tail -1
go test ./profile/ -run '^$' -fuzz FuzzParse -fuzztime 10s
go run . status
go run . profiles validate --sha256 993334a78de88ee620939e0e5643d65293f48bc7f87e2c81b368ebcb32a08a63
go run . catalog validate --sha256 8f7344ca0cf6d918845efa3e07e5a9f016ddf8dca501579191327321e891a6ac
```

```powershell
.\dist\p10\manga-downloader-windows-amd64.exe status
.\dist\p10\manga-downloader-windows-amd64.exe search 火影 --site zaimanhua --limit 3 --json
```

## 2. 交付物

| 路径 | 内容 |
| --- | --- |
| `dist/p10/manga-downloader-windows-amd64.exe` | Windows x86_64，19,721,216 B |
| `dist/p10/manga-downloader-linux-amd64` | Linux x86_64，19,034,274 B |
| `dist/p10/manga-downloader-linux-arm64` | Linux ARM64，18,022,562 B |
| `dist/p10/SHA256SUMS.txt` | 三个二进制摘要 |
| `catalog/data/catalog-v1.json.gz` | 目录快照（3,627/4,802/65） |
| `profile/data/profiles-v1.json.gz` | 568 条候选 profile |
| `docs/p10-site-validation.md` | 568 行逐站分类/可访问性/失败原因 |
| `docs/p10-final-report.md` | P10 最终报告（18 项分开统计） |
| `docs/` | architecture / profile-schema / testing / final-audit / rollback / fusion-progress 等 |
| `MangaResources/scripts/p10_probe.py` 等 | 可访问性探测、筛选、站点验证文档生成 |

## 3. 明确未做/未声称

- 未启用任何随包 profile（0 个授权）；
- 未声称 FoolSlide 的 66 站可下载（只做结构验证，0 profile）；
- 未把 3,627 目录条目当作支持数量；
- 未绕过登录、付费、验证码、MangaDex bot 门禁；
- 未抓取未授权正文；FoolSlide 未下载任何图片；
- 未触碰 ARM64 平板，未提交/推送 Git，未删除 P00 备份。

## 4. P11 增量验收（2026-11-29）

| 项 | 结果 |
| --- | --- |
| P10 → P11 对比表 | `docs/p11-final-report.md` 第 1 节（含实测增量） |
| 新增文档 | `p11-chinese-resource-analysis` / `p11-source-utilization` / `p11-adapter-coverage` / `p11-regression-matrix` / `p11-final-report` |
| 原生适配器 | 49（新增 Keyoapp，14 域名） |
| 通用家族 | 4（Madara / MangaReader / MangaThemesia / FoolSlide） |
| 候选 Profile | 682（+114）；启用 0、verified 0、中文 0 |
| 搜索实现 / 聚合 provider | 2（再漫画 JSON + Keyoapp HTML）/ 1（仅再漫画注册） |
| 测试 | 241 函数 / 38.0%；`-race` 通过；fuzz 357,405 execs |
| 构建 | `dist/p11/` 三平台 + `SHA256SUMS.txt`；未覆盖 `dist/p10/` |
| CLI 全链路 | 本地 fixture 搜索→下载→CBZ→解包通过 |
| 修复 | A24 / A26 / A27 / zip 路径穿越 / 生成器 glob / 公共后缀域名 |

仍未声称（与 P10 相同边界）：

- 682 条候选不是 682 个可用站点；未授权即不启用；
- Keyoapp 真实站点 0/14、FoolSlide 真实站点 0/10；
- ARM64 仅交叉编译，未在平板/真机运行；
- 未提交、未推送、未覆盖 `dist/p10/`、未动用户原有 13 个 tracked 修改。
