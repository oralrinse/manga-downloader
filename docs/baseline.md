# P00 — 工程基线（manga-downloader）

生成时间：2026-11-29（Asia/Shanghai）
执行者：lead（DSH 会话）
上游根目录：`H:\PersonalComputerSoftware\Code\repository\manga-downloader`
备份目录：`H:\PersonalComputerSoftware\Code\MangaResources\backups\manga-downloader-p00\`

本阶段只做**只读审查、备份、构建与测试**，没有修改任何业务文件。

## 1. 版本与工作区

| 项 | 值 |
| --- | --- |
| HEAD | `35fbfa897e464701dcd24f5e469f7c39e0100524` |
| 提交时间 | 2026-09-09T12:06:43+08:00（"merge: absorb upstream master (24 commits)"） |
| 分支 | `master` |
| 提交总数 | 221 |
| 最新 tag | `v1.9.0` |
| Go 模块 | `github.com/elboletaire/manga-downloader` |
| go.mod | `go 1.26` |
| 许可证 | **AGPL-3.0**（仓库根 `LICENSE`） |

未提交改动（9 个已跟踪文件，166 insertions / 41 deletions）：

```
 .gitignore              |   4 ++
 AGENTS.md               |   2 +-
 README.md               |   2 +-
 SUPPORTED_SITES.md      |   2 +-
 grabber/baozimh.go      | 136 ++++++++++++++++++++++++++++++++++++-----------
 grabber/baozimh_test.go |   4 ++
 grabber/mangadex.go     |  17 +++++-
 packer/cbz_test.go      |  33 ++++++++++++
 packer/pack.go          |   7 ++-
```

预存的未跟踪项：`.codex/`、`.dsh/`、`.mcp.json`（本阶段未触碰）。
本阶段新增的未跟踪项：`catalog/`、`docs/`（P01/P00 产物，非用户文件）。

## 2. 差异分类（逐文件）

| 文件 | 内容 | 分类 | 处置 |
| --- | --- | --- | --- |
| `grabber/baozimh.go` | 新增 `twbzmg.com` 域名；标题解析兼容 `[第N話]` 并去括号；列表选择器增加 `.l-box` 回退；短篇/全一话按顺序编号 | **用户已有生产性修改**（功能增强 + 站点适配） | 保留，不修改 |
| `grabber/baozimh_test.go` | 3 个新增用例覆盖上述解析分支 | 同上（配套测试） | 保留 |
| `grabber/mangadex.go` | API 请求使用独立 UA，规避 MangaDex bot challenge 302 | **历史修复/生产性修改** | 保留 |
| `packer/pack.go` | `PackBundle` 对 Series 名调用 `SanitizeFilename` | 同上（Windows 路径安全修复） | 保留 |
| `packer/cbz_test.go` | Windows 非法字符回归测试 | 配套测试 | 保留 |
| `.gitignore` | 保留 `.dsh` skill 目录，忽略其缓存 | 工具配置 | 保留 |
| `AGENTS.md` / `README.md` / `SUPPORTED_SITES.md` | 文档同步上述行为 | 文档 | 保留 |

结论：**没有发现临时实验或调试残留**。9 个文件构成一组自洽的用户改动（站点增强 + 两处缺陷修复 + 文档/测试），全部原样保留；后续阶段只做增量，不回滚、不重排。

## 3. 备份内容与恢复

`backups\manga-downloader-p00\`：

| 文件 | 用途 |
| --- | --- |
| `HEAD.txt` | 基线 SHA |
| `git-status.txt` | `git status --short` 原始输出 |
| `worktree.patch` | 9 个已跟踪文件的完整 unified diff |
| `diff-stat.txt` | `git diff --stat` |
| `files/` | 9 个改动文件的完整副本（按原相对路径保存） |
| `untracked.txt` | 未跟踪项清单 |
| `adapter-order.txt` | 48 个适配器构造器的注册顺序 |
| `manga-downloader-baseline.exe` | 基线 Windows 构建产物 |

恢复方法（仅在需要回退时）：

```powershell
# 1) 回到基线提交（会丢弃工作区改动，先确认备份存在）
git -C H:\PersonalComputerSoftware\Code\repository\manga-downloader checkout -- .
# 2) 或只恢复某个文件
Copy-Item backups\manga-downloader-p00\files\grabber\baozimh.go `
  H:\PersonalComputerSoftware\Code\repository\manga-downloader\grabber\baozimh.go
# 3) 整组恢复
git -C H:\PersonalComputerSoftware\Code\repository\manga-downloader apply `
  H:\PersonalComputerSoftware\Code\MangaResources\backups\manga-downloader-p00\worktree.patch
```

注意：`worktree.patch` 基于基线 HEAD 生成；若后续阶段在同一文件上叠加改动，恢复前先另存当前工作区。

## 4. 适配器注册顺序（基线，48 项）

完整清单见 `backups\manga-downloader-p00\adapter-order.txt`，顺序即 `grabber/site.go:98-167` 的构造器调用顺序：

```
NewPlainHTMLBrowser → 各站点专用（Baozimh, Renrensm, Mycomic, Zaimanhua, …,
Comix, Mkissa, Witchtoons, Mangahere）→ NewPlainHTML（第 37 项）
→ Inmanga, Mangadex, Mangafire, Fanfox, Flamecomics, Qimanga, Bluesolo,
  Luascans, Projectsuki, Tcb, Jestful
```

P02 的 golden test 以此为唯一基准；重构后必须逐项一致（含构造器语义，而不是仅名称集合）。

## 5. 测试与构建基线

```powershell
wsl -e bash -lc "cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader && go test ./..."
```

结果（2026-11-29）：

```
ok  github.com/elboletaire/manga-downloader/cmd
ok  github.com/elboletaire/manga-downloader/downloader
ok  github.com/elboletaire/manga-downloader/grabber
ok  github.com/elboletaire/manga-downloader/packer
ok  github.com/elboletaire/manga-downloader/packer/imgfmt
ok  github.com/elboletaire/manga-downloader/ranges
```

其余包 `no test files`。工具链：WSL `go1.26.5 linux/amd64`，`CGO_ENABLED=0`，tags `nodynamic`（与 makefile / release.yaml 一致）。

| 目标 | 产物 | 大小 | SHA256 |
| --- | --- | --- | --- |
| linux/amd64 | `dist/manga-downloader-linux` | 25,552,180 B | `dd1f86942f20524992314311a3bbef8bf71d70570803c4062816bb6a92a319f4` |
| windows/amd64 | `backups\...\manga-downloader-baseline.exe` | 26,227,712 B | `dfe1e3cbd40884606996b7c2f6bd0c3c8b5b32a4183db1b3e9ccfdc7388cf2d4` |

Windows 产物冒烟：`manga-downloader-baseline.exe help` 退出码 0。

## 6. 已知边界

- Windows 主机没有 Go 工具链；所有构建/测试经 WSL 执行（项目文档原本就要求 Linux 构建）。
- WSL 启动时出现 `wsl: 检测到 localhost 代理配置…` 与 `autoMemoryReclaim` 解析警告，属宿主配置提示，不影响构建。
- 仓库历史被压平为单个提交（上游镜像特性），无法做逐行引入溯源；P00 因此以工作区补丁 + 文件副本作为可恢复基线。
- `go vet ./...` 未纳入基线门禁（历史代码存在既有告警），后续阶段如需引入需单列计划。

## 7. P00 结论

- 基线可恢复：补丁、逐文件副本、构建产物、适配器顺序齐全。
- 用户改动全部保留，未做任何格式化或重排。
- 测试全绿、Windows/Linux 均可构建。
- P01 可以在此基线上叠加新包与新命令；任何对 `grabber/site.go`、`cmd/root.go` 的改动将在 P02 单独提交/记录，并保持默认行为不变。
