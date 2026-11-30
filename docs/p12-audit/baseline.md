# P12A · 工程基线与变更审计

审计日期：2026-11-29（Asia/Shanghai）
审计者：P12 独立审计者（未参与 P00–P11 开发）
方法：只读检查 Git 元数据、工作区文件、P00 备份与构建产物；未执行任何 reset/checkout/clean/restore，未提交、未推送、未修改任何业务文件。

标签含义：**VERIFIED** 有实测证据 · **PARTIAL** 仅部分证据 · **BLOCKED** 外部条件不可验证 · **UNVERIFIED** 无可靠证据 · **FAILED** 实测失败

---

## 1. 仓库身份与 HEAD

| 项 | 值 | 标签 |
|---|---|---|
| 工作目录 | `H:\PersonalComputerSoftware\Code\repository\manga-downloader` | VERIFIED |
| HEAD | `35fbfa897e464701dcd24f5e469f7c39e0100524` | VERIFIED |
| 分支 | `ai/rework` | VERIFIED |
| HEAD 提交 | `35fbfa8 merge: absorb upstream master (24 commits)` | VERIFIED |
| 上一提交 | `29630e0 wip: Chinese-sites support (zaimanhua, mycomic, proxy) checkpoint` | VERIFIED |
| 最新 tag | `v1.9.0`（仓库 tag 序列 v1.6.1 → v1.9.0） | VERIFIED |
| 与 `upstream/master` 关系 | 领先 4 个提交，落后 0 个提交 | VERIFIED |
| remote `origin` | `https://github.com/oralrinse/manga-downloader.git` | VERIFIED |
| remote `upstream` | `https://github.com/elboletaire/manga-downloader.git` | VERIFIED |
| 暂存区 | 空（`git diff --cached` 无输出） | VERIFIED |
| stash | 空 | VERIFIED |
| tracked 文件总数 | 144 | VERIFIED |

结论：仓库不是"干净基线 + 未提交增量"之外的任何异常状态。**没有已删除的 tracked 文件**（`git status` 中无 `D` 条目）——**VERIFIED**。

---

## 2. 完整 git status（16 个 tracked 修改）

`git diff --stat`：**16 files changed, 521 insertions(+), 116 deletions(-)**。

| 文件 | +/− | 归属 | 说明 |
|---|---|---|---|
| `.gitignore` | +4 | 用户（P00 前） | 逐字节与 P00 备份一致 |
| `AGENTS.md` | +1/−1 | 用户（P00 前） | 逐字节一致 |
| `README.md` | +50（净增 48 行） | 用户原文 + P11 追加 | P00 备份 → 现文件 **0 行被删除** |
| `SUPPORTED_SITES.md` | +3/−1（净增 1 行） | 用户原文 + P11 追加 | P00 备份 → 现文件 **0 行被删除** |
| `grabber/baozimh.go` | +136 | 用户（P00 前） | 逐字节一致 |
| `grabber/baozimh_test.go` | +4 | 用户（P00 前） | 逐字节一致 |
| `grabber/mangadex.go` | +17 | 用户（P00 前） | 逐字节一致 |
| `packer/pack.go` | +7 | 用户（P00 前） | 逐字节一致 |
| `packer/cbz_test.go` | +33 | 用户（P00 前） | 逐字节一致 |
| `cmd/root.go` | +60/−3 | **P11 新增修改** | 退出码 / bundle / 取消 |
| `downloader/fetch.go` | +75/−5 | **P11 新增修改** | 图片校验 / 重定向校验接线 |
| `grabber/site.go` | +4/−56 | **P11 新增修改** | `IdentifySite` 站点表迁入 `registry.go` |
| `http/proxy.go` | +10/−1 | **P11 新增修改** | 代理兼容 |
| `http/request.go` | +55/−2 | **P11 新增修改** | 请求参数 / 重定向回调 |
| `packer/cbz.go` | +88/−7 | **P11 新增修改** | 路径穿越 / 原子发布 |
| `packer/filename.go` | +14/−1 | **P11 新增修改** | 文件名净化 |

`grabber/site.go` 的 −56 行已确认是**纯迁移**：48 个 `NewXxx(g)` 的硬编码切片被删除，改为 `for _, adapter := range adapters { s := adapter.New(g) }`，站点表移入 `grabber/registry.go`。迁移后顺序与 P00 备份的 `adapter-order.txt` 一致性由 `grabber/registry_test.go` 的金标准测试守护。**VERIFIED**（代码可读、测试存在）。

---

## 3. 9 个"用户原有修改"的恢复情况（用户特别要求核对）

P00 备份 `H:\PersonalComputerSoftware\Code\MangaResources\backups\manga-downloader-p00\files\` 保存了 9 个文件。逐文件 SHA256 对比：

| 文件 | P00 备份 SHA256 前缀 | 当前 SHA256 前缀 | 结论 |
|---|---|---|---|
| `.gitignore` | `3A1765274362` | `3A1765274362` | **逐字节一致** |
| `AGENTS.md` | `08B9377CF594` | `08B9377CF594` | **逐字节一致** |
| `grabber/baozimh.go` | `35F220770EA2` | `35F220770EA2` | **逐字节一致** |
| `grabber/baozimh_test.go` | `D6B5437E48BD` | `D6B5437E48BD` | **逐字节一致** |
| `grabber/mangadex.go` | `BCD59DA05119` | `BCD59DA05119` | **逐字节一致** |
| `packer/pack.go` | `12B48CA9892B` | `12B48CA9892B` | **逐字节一致** |
| `packer/cbz_test.go` | `FCE03F6CA70D` | `FCE03F6CA70D` | **逐字节一致** |
| `README.md` | `BFD9B027240C` | `BD3E6CEBF631` | **变更：纯追加** |
| `SUPPORTED_SITES.md` | `A1CA9EBB17DD` | `F805622C0087` | **变更：纯追加** |

### 3.1 README.md 追加核对（逐行集合比对，非 diff）

- P00 备份：19,813 字节 / 466 行；当前：22,149 字节 / 514 行。
- **"存在于备份但已不在当前文件"的行数 = 0**。
- 即：用户的 466 行原文**一字未删**，P11 只在尾部追加了 48 行（P10/P11 新增能力：`profiles`/`catalog`/`sites`/`search`/`status` 子命令与 4 个通用家族说明）。

### 3.2 SUPPORTED_SITES.md 追加核对

- 备份 115 行 → 当前 116 行，**被删除行数 = 0**，净增 1 行：Keyoapp 家族行（含 14 域名清单与"当前真实可用数 0"的注记）。

**结论：P11 报告"逐字节恢复 9 个用户文件"的说法 —— 7/9 逐字节成立，2/9 为纯追加（未丢内容）。VERIFIED。**
唯一与"逐字节恢复"字面表述不符的是 README.md 与 SUPPORTED_SITES.md，但两者都是用户明确要求的"README 追加修改"，且**没有任何用户内容被删除或覆盖**。不存在需要恢复的用户文件。

---

## 4. 未跟踪文件（P10/P11 的全部新增物）

`git status --porcelain` 共 40 条未跟踪条目，其中 8 个是目录：

| 目录 | 文件数 | 内容 |
|---|---|---|
| `catalog/` | 7 | `schema.go` `store.go` `query.go` `load.go` + 2 测试 + `data/catalog-v1.json.gz`(442 KB) |
| `profile/` | 8 | `profile.go` `store.go` `load.go` `schema.go` `fuzz_test.go` + `data/profiles-v1.json.gz` |
| `internal/` | 2 | `integration/fusion_test.go` `integration/p10_chain_test.go` |
| `dist/` | 15 | 3 个平台 × P03A/P10/P11 + `coverage.out` |
| `docs/` | 28 | 20 个报告 + `p12-audit/` |
| `tools/p11/` | 34 | 度量脚本、`zh_records.json`(358 KB)、`mihon_families.json`(481 KB)、`__pycache__/` |
| `.codex/` | 1 | `config.toml`（58 B） |
| `.dsh/` | 1 | `skills/manga-downloader/SKILL.md`（8.3 KB） |

单文件未跟踪项包括全部 P10/P11 新代码：`grabber/{generic,registry,search,search_native,keyoapp}.go`、`http/{bytes,dial,redirect}.go`、`cmd/{catalog,catalog_store,profiles,profiles_store,search,sites,status,output}.go` 及对应测试。

### 4.1 结构性风险（P2，非业务代码）

**整个 `docs/` 目录、全部分析脚本、全部分度产物均未纳入 Git**（`git ls-files docs` 为空）。这意味着：

- P00–P11 的 20 份报告与 P12 的审计产物**没有任何版本历史**；工作区一旦丢失，P12 将失去全部可追溯证据链。
- `tools/p11/*.py` 与 `tools/p11/zh_records.json` 是 P11 统计口径的原始实现，同样未纳管；后续无法用 `git log` 复核其演进。
- `tools/p11/__pycache__/` 中的 `.pyc` 被一起留在工作区（34 个文件里的 10 个），属构建垃圾。

这是维护性与可追溯性问题，不影响运行时代码。

---

## 5. 构建产物核验（对应 P11"三平台构建通过"）

`dist/p11/` 三个产物与 `SHA256SUMS.txt` **逐一重算一致**：

| 文件 | 大小 | SHA256 | 与清单一致 |
|---|---|---|---|
| `manga-downloader-linux-amd64` | 19,099,810 | `40b34e6d51fb…f2b45b` | 是 |
| `manga-downloader-linux-arm64` | 18,088,098 | `039e8c8383e6…60444` | 是 |
| `manga-downloader-windows-amd64.exe` | 19,789,824 | `e916348c061f…b6be3` | 是 |

二进制内含 `keyoapp` 与 `profile-foolslide` 字符串，版本串 `v1.9.1` —— 证明 P11 产物确实包含 P11 新增内容，而非复用 P10 产物。**VERIFIED**

P11"三平台构建通过" = **VERIFIED**（产物存在、哈希自洽、内容含 P11 特性）。

---

## 6. 测试与静态检查基线（本轮独立执行）

| 命令 | 结果 | 标签 |
|---|---|---|
| `go vet ./...` | exit 0，无输出 | VERIFIED |
| `go test ./... -count=1` | exit 0，10 个包全 ok（`catalog cmd downloader grabber http internal/integration packer packer/imgfmt profile ranges`） | VERIFIED |
| `go test ./... -race -count=1` | exit 0 | VERIFIED |

工具链：Windows 侧无 Go；测试在 WSL 中执行，`/home/larva/.local/go/bin/go` = **go1.26.5 linux/amd64**。

### 6.1 与 P11 报告数字的偏差（P3）

| 项 | P11 报告 | 本轮实测 | 判定 |
|---|---|---|---|
| 测试函数数 | 239（任务书转述）／241（P11 原文） | **240 个 `func Test` + 1 个 `FuzzParse`** | 任务书的 239 来自 `docs/p10-site-validation.md:317` 的表格行号，属误读；P11 原文 241 与实测 240 差 1 |
| 覆盖率 | 38.2%（任务书转述）／38.0%（P11 原文） | **38.0%（2505/6584 语句）** | "38.2" 在整个仓库中不存在；38.0% 成立 |
| Fuzz 目标 | 未提及数量 | **全仓库仅 1 个**：`profile/fuzz_test.go:11 FuzzParse` | P11 未说明覆盖率薄弱面 |

---

## 7. 工作区卫生（P3）

仓库根目录存在与本轮无关的大体量残留物，均未跟踪：

- `一人之下 1-9999 - bundle.cbz` 3.08 GB、`情绪病 …bundle.cbz` 1.16 GB、`电锯人·全彩版….cbz` 387 MB 及其 `.original.cbz`
- `dl-fix.log` / `dl-qingxubing.log` / `dl-zhihuo.log`、旧版 `manga-downloader.exe`

这些不影响构建（`.gitignore` 已覆盖），但会让"工作区是否干净"的判断失真，也让任何全目录哈希/打包动作变得昂贵。建议 P13 清理（不影响功能）。

---

## 8. P12A 结论

| 检查项 | 结论 | 标签 |
|---|---|---|
| HEAD / 分支 / tag 可确定 | `35fbfa8` / `ai/rework` / `v1.9.0` | VERIFIED |
| 存在 tracked 修改 | 16 个，521+/116− | VERIFIED |
| tracked 文件被删除 | 0 | VERIFIED |
| 暂存区 / stash 异常 | 无 | VERIFIED |
| 9 个用户文件完好 | 7 逐字节 + 2 纯追加，0 行用户内容丢失 | VERIFIED |
| README 追加是否为"覆盖式改写" | 否，纯追加 48 行 | VERIFIED |
| P11 新增代码是否只在未跟踪文件 | 否：另有 7 个 tracked 文件被 P11 修改 | VERIFIED |
| P11 三平台产物真实存在且内容正确 | 是 | VERIFIED |
| 测试基线绿（vet/test/race） | 是 | VERIFIED |
| 仓库可离线复现 | 是（Go 1.26.5 + profile/catalog 内嵌数据） | VERIFIED |
| P11 的 239/38.2% 口径 | 数字有误（应为 240/38.0%） | FAILED（仅统计表述） |
| 文档与工具是否有版本历史 | 无，全部未纳管 | P2 风险 |
