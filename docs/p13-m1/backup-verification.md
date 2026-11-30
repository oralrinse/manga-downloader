# P13-M1 · B0 实际备份与基线冻结（硬前置）

> 执行时间：2026-11-29 16:49（Asia/Shanghai）
> 结论：**备份已验证（501/501 文件哈希一致，0 缺失 0 不匹配）→ 允许进入业务修改。**
> 本文件只记录事实与命令；不含 git 写操作。

---

## 1. 为什么必须有实际副本（不能只有哈希清单）

`docs/p13-plan/baseline-snapshot.md` 是本 agent 在规划阶段写的**哈希清单**，它只能证明"某个时刻文件长这样"，不能恢复文件。本轮要求把文件**实际复制到项目之外**：

- P10–P12 的 **144 个未跟踪文件**不在任何 git 对象中；
- `docs/p12-audit/`（16 个文件，含 961 KB 的 `rule-utilization.csv`）整体未跟踪；
- 16 个 tracked 修改（+521/−116）只存在于工作区；
- 仓库根还有 4.6 GB CBZ 与日志（分类保留，不纳入备份）。

---

## 2. 备份目标

| 项 | 值 |
|---|---|
| 备份目录 | `H:\PersonalComputerSoftware\Code\backups\manga-downloader-p13-m1-20261129` |
| 位置性质 | **项目目录之外**（`Code\backups\`），不在 git 仓库内 |
| 方式 | `robocopy /E /COPY:DAT /DCOPY:DAT /R:1 /W:1` |
| 排除目录 | `登陸未來一萬年\`（3.4 GB CBZ）、`downloads\`（8.0 GB CBZ） |
| 排除文件 | `*.cbz`、`*.log`（运行时产物，384 个 CBZ + 3 个日志） |
| 包含 | 全部源码、`.git`（含 pack）、`docs/`（P12+P13）、`profile/`、`catalog/`、`tools/`、`dist/`（P10/P11 构建产物 213 MB）、`internal/`、`.dsh/`、`.codex/`、`manga-downloader.exe` |
| 结果 | **501 个文件 / 248.5 MB** |

robocopy 退出码 `1` = "成功复制了文件"（0=无变化，≥8=错误），非错误。

---

## 3. 备份范围核对表

| 要求 | 是否覆盖 | 证据 |
|---|---|---|
| 所有重要未跟踪源文件（144 个） | ✅ | `grabber/generic.go`、`registry.go`、`http/dial.go`、`redirect.go`、`downloader/fetch_context_test.go`、`cmd/*.go` 均可达 |
| 全部 P12 审计报告及 CSV（16 个） | ✅ | `docs/p12-audit/` 含 `rule-utilization.csv` 961,728 B |
| 全部 P13 规划文件（9 个） | ✅ | `docs/p13-plan/` |
| 原有用户修改（16 个 tracked） | ✅ | 工作区文件按现态复制（非 git HEAD 版本） |
| 生成器与辅助脚本 | ✅ | `tools/p11/` 34 个文件 + `tools/probe`、`tools/verify-cbz` |
| 构建/验证产物 | ✅ | `dist/`（213 MB，15 个文件）；**未覆盖 dist/p10、dist/p11** |
| 大型 CBZ/日志 | 分类保留 | 原文件未移动、未删除；仅未复制进备份 |

**未覆盖项（明确接受）**：384 个 CBZ（约 22 GB）与 3 个 `dl-*.log`。它们不是代码或证据，且原文件保持原样。

---

## 4. 逐文件 SHA256 校验（复制后立即执行）

| 项 | 结果 |
|---|---|
| 源侧待备份文件数 | **501** |
| 备份侧文件数 | **501** |
| 实际比对 | **501** |
| 缺失 | **0** |
| 哈希不匹配 | **0** |

校验命令（对每个文件两侧各算一次 SHA256，与 `robocopy` 的 `/COPY:DAT` 相互独立）：

```powershell
$files = Get-ChildItem -LiteralPath $src -Recurse -File -Force | Where-Object {
  $p=$_.FullName
  ($exDirs | Where-Object { $p.StartsWith($_,[StringComparison]::OrdinalIgnoreCase) }).Count -eq 0 -and
  $_.Extension -notin '.cbz','.log' }
foreach($f in $files){ ... Get-FileHash -Algorithm SHA256 ... }
```

完整清单：`docs/p13-m1/backup-manifest.txt`（501 行，`sha256  字节数  相对路径`，57,726 B）。

关键文件抽样（与 `baseline-snapshot.md` §2 一致，证明备份是"当前工作区"而非 HEAD）：

| 文件 | SHA256 |
|---|---|
| `grabber/generic.go` | `F8FDFDF6013C470E406ACD04BF4AAC37B50C39AD5FB435A13B54E807EF26370F` |
| `grabber/registry.go` | `F268C6BF606C33C7E89D519BE2A9C0A842AA21AE9603D6BC4B9B627DAB4A3BE7` |
| `http/dial.go` | `7886076B6B8B5E37FE0710145A977A8DDE8F489DF0C9C923C7C4E2B465309D84` |
| `http/redirect.go` | `3545E057C71D0757E9B2B200AB9D24D9594183F2B2947B434704874B5B7480C8` |
| `packer/cbz.go` | `7F1DB0BD6E550F1F7239F3EDB46043D9080C8F210958C72DB62FE808A14BF4B8` |
| `downloader/fetch.go` | `5C4BC143B3705BA3A1B953E277ED02C25EEB78B000B6B6020760B809FBF39720` |
| `cmd/root.go` | `9DBF22B73777F5ABFA4D2F3005363D577A503E5F4DEEA12F1A2FBEF15E600886` |

---

## 5. 冻结的工程状态

| 项 | 值 |
|---|---|
| HEAD | `35fbfa897e464701dcd24f5e469f7c39e0100524` |
| 分支 | `ai/rework` |
| `git diff --stat` | 16 files changed, **521 insertions(+), 116 deletions(-)** |
| `git status --porcelain -uall` | 162 行（P13 文档 9 + P13-M1 文档 3 + 原 144 未跟踪 + 16 修改） |
| tracked 文件数 | 144 |
| 原有用户修改 | 16 个 tracked（`.gitignore, AGENTS.md, README.md, SUPPORTED_SITES.md, cmd/root.go, downloader/fetch.go, grabber/baozimh.go, grabber/baozimh_test.go, grabber/mangadex.go, grabber/site.go, http/proxy.go, http/request.go, packer/cbz.go, packer/cbz_test.go, packer/filename.go, packer/pack.go`） |
| 完整清单 | `docs/p13-m1/baseline-git-status.txt` |

### 基线构建与测试（WSL，`go1.26.5 linux/amd64`）

| 命令 | 结果 |
|---|---|
| `CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md-p13-baseline .` | **exit 0** |
| `go vet ./...` | **exit 0** |
| `go test ./... -count=1` | **exit 0**，10 个包 ok，约 6 s |
| 日志 | `docs/p13-m1/baseline-tests.txt` |

### 构建产物

| 产物 | 位置 | 说明 |
|---|---|---|
| 基线二进制 | WSL `/tmp/md-p13-baseline` | 未写入仓库；用于对照 |
| dist/p10、dist/p11 | 仓库 `dist/` | **只读，禁止覆盖**（已进备份） |
| 根目录 `manga-downloader.exe` | 仓库根 | 2026-08-16 旧二进制，未改动 |

---

## 6. 纪律（本轮全程生效）

禁止：`git reset --hard`、`git clean -fd`、`git checkout -- .`、`git restore`、提交、推送、无差别 `gofmt -w` 全目录、覆盖 `dist/p10|p11`、修改 `docs/p12-audit/**`、修改 `docs/p13-plan/**`（冻结的规划）、删除/移动根目录 CBZ 与日志。

允许：在 `downloader/`、`cmd/`、`packer/`、`http/`、`grabber/` 内按所有权修改；新增 `testdata/`、`internal/integration/`、`docs/p13-m1/`、`dist/p13-m1/`。

---

## 7. 恢复方法（若后续被破坏）

1. 停止一切修改，**不要**执行任何 git 恢复命令（会删掉未跟踪文件）。
2. 从 `H:\PersonalComputerSoftware\Code\backups\manga-downloader-p13-m1-20261129` 反向复制回项目（同样排除 `*.cbz`/`*.log`，或按需只恢复子目录）。
3. 用 `docs/p13-m1/backup-manifest.txt` 逐行 `sha256sum -c` 校验：
   ```bash
   cd /mnt/h/PersonalComputerSoftware/Code/backups/manga-downloader-p13-m1-20261129
   # manifest 路径为相对路径，可直接校验备份侧
   awk '{print $1"  "$3}' docs/p13-m1/backup-manifest.txt | sha256sum -c -
   ```
4. 校验通过后再由用户决定是否提交。任何不匹配都必须停下报告，不允许"修到看起来对"。
