# 回滚与恢复说明

更新：2026-11-29

## 0. 前置：基线备份

P00 已在研究库保存完整基线，未纳入 Git：

```
H:\PersonalComputerSoftware\Code\MangaResources\backups\manga-downloader-p00\
├── HEAD.txt                HEAD SHA
├── git-status.txt          9 个用户改动的状态
├── worktree.patch          9 个文件的完整 diff
├── diff-stat.txt           diff 统计
├── files\                  9 个文件原样副本（含换行）
├── untracked.txt           未跟踪文件清单
├── adapter-order.txt       48 个原生适配器顺序
└── manga-downloader-baseline.exe   基线 Windows 二进制
```

这一份是恢复用户改动的权威来源。**不要用 `git checkout` 之后不比对就继续开发**，
应逐文件与 `files\` 副本比对哈希。

## 1. catalog 快照回滚（运行时）

```powershell
$env:MANGA_DOWNLOADER_DATA = "$env:USERPROFILE\AppData\Roaming\manga-downloader"

.\manga-downloader.exe catalog history          # 查看已安装快照
.\manga-downloader.exe catalog rollback         # 切回 previous
.\manga-downloader.exe catalog history          # 确认
.\manga-downloader.exe status                   # 确认站点/规则计数
```

- `rollback` 只能回到 `manifest.previous`，且该快照必须仍在 3 份历史内；
- 目标快照损坏或缺失时命令失败，`current` 不变；
- 没有任何 previous 时返回 exit 1；
- 想完全回到嵌入快照：删除 store 目录（默认
  `%APPDATA%\manga-downloader\catalog`，或 `MANGA_DOWNLOADER_DATA` 下的
  `catalog`），下次 `Current()` 回退到 `//go:embed` 的版本。

## 1.1 profile 运行时 store 回滚（P10）

profile 启用/授权/验证记录在独立 JSON 覆盖层，不在 catalog 快照里：

```powershell
.\manga-downloader.exe profiles store            # 路径/摘要/决策数/启用数
.\manga-downloader.exe profiles disable --id <id>
.\manga-downloader.exe profiles store --restore-backup
.\manga-downloader.exe profiles list --enabled
```

- 路径：`MANGA_DOWNLOADER_PROFILE_STORE`，否则
  `%APPDATA%\manga-downloader\profiles.json`；
- 每次保存先把旧文件复制为 `.bak`，再临时文件 + rename；
- `--restore-backup` 先载入 `.bak` 并与嵌入包合并校验，失败则不改当前文件；
- 删除 `profiles.json` 等价于回到“0 启用”，不会影响 catalog 快照或二进制；
- 未知 profile ID 使整包加载失败（fail closed），不会静默忽略。


## 2. 安装失败/中断

`catalog install` 的提交顺序是：校验 → 写 `snapshots/<name>.json.gz` →
写 `current.json.gz`（缓存）→ 写 `manifest.json`（提交点）。

- 进程在写 manifest 前中断：manifest 仍指向旧快照，`Current()` 不会读到半成品；
  孤立的 snapshot 文件不会自动清理，可手工删除。
- 进程在写 manifest 时中断：`writeAtomic` 用临时文件 + rename，旧的
  manifest 仍在；若出现 `corrupt catalog manifest`，说明磁盘层损坏，
  删除 `manifest.json` 并重新 install。
- 锁文件 `.lock`：正常退出会删除；崩溃后最多 2 分钟内会被判定为陈旧锁并自动接管。

## 3. 代码/工作区回滚

### 3.1 只回退本次新增功能

```powershell
cd H:\PersonalComputerSoftware\Code\repository\manga-downloader
# 1) 恢复被改的四个项目文件（site.go/request.go/root.go/downloader/fetch.go）
git checkout -- grabber/site.go http/request.go cmd/root.go downloader/fetch.go
# 2) 删除新增目录与文件
Remove-Item -Recurse -Force catalog, profile, internal
Remove-Item cmd\catalog*.go, cmd\sites.go, cmd\profiles.go, cmd\profiles_store.go, cmd\status.go, cmd\search.go, cmd\output*.go, cmd\search_test.go
Remove-Item grabber\registry*.go, grabber\generic*.go, grabber\search.go, grabber\search_native*.go, grabber\foolslide_live_test.go
Remove-Item http\bytes*.go
```

运行时 store 不会随代码删除而丢失；如需重新开始，删除
`%APPDATA%\manga-downloader\profiles.json` 及其 `.bak`。


`git checkout` 只影响 tracked 文件；`catalog/`、`profile/` 等全部是未跟踪目录，
删除前确认没有手工改动。

### 3.2 完全回到 P00 基线

```powershell
cd H:\PersonalComputerSoftware\Code\repository\manga-downloader
git checkout -- .
# 用备份逐文件恢复用户改动（不要用 git 的历史版本）
Copy-Item -Force H:\PersonalComputerSoftware\Code\MangaResources\backups\manga-downloader-p00\files\* .
# 核对
git status --short   # 应恰好是 9 个 M + 未跟踪目录
```

**不要执行 `git reset --hard` / `git clean -fd`**：前者会丢用户改动，
后者会删未跟踪的 `catalog/`、`docs/`、`dist/`、`.dsh/`。

### 3.3 二进制回退

```powershell
# Windows
Copy-Item H:\PersonalComputerSoftware\Code\MangaResources\backups\manga-downloader-p00\manga-downloader-baseline.exe .\manga-downloader.exe
# 或使用 dist/ 中上一版（SHA256SUMS.txt 有摘要）
```

## 4. 上游 MangaResources 回滚

```powershell
cd H:\PersonalComputerSoftware\Code\MangaResources
# 导出/聚类脚本与产物
Remove-Item scripts\export_catalog.py, scripts\analyze_adapters.py, scripts\build_profiles.py
Remove-Item -Recurse -Force catalog
Remove-Item _meta\adapter_clusters.json
# 两处小改动用 diff 还原
git diff scripts\build_database.py update.ps1
```

数据库本身不删：`database/manga.db` 是 65 仓 / 3,627 站的采集结果，
重建代价高；`PRAGMA user_version=1` 是唯一 schema 标记。

## 5. 本次事故记录（供以后避免）

`gofmt -w cmd catalog grabber http profile internal` 曾把约 140 个 tracked
文件从 CRLF 改为 LF，造成 10k 行噪声 diff。已用
`git checkout -- .` + P00 备份恢复，`git status` 回到 9 个 M。

规则：

1. 只对**新增/未跟踪**文件执行 `gofmt -w`，逐个列文件名；
2. tracked 文件（尤其 `grabber/site.go`、`http/request.go`）用字节级替换，
   保留原换行；
3. 修改 tracked 文件后先 `git diff --stat`，行数异常放大即停止并检查 `file` 的
   CRLF/LF；
4. 任何批量格式化前先提交/备份。

## 6. P11 新增回滚点

- **Profile 包**：P10 版本备份在 `MangaResources/catalog/p10-backup/`
  （`profiles-v1.json` / `.gz` / `.sha256` / meta / csv）。回滚步骤：
  复制回 `MangaResources/catalog/`，再复制 `.gz` 到
  `profile/data/profiles-v1.json.gz`，重新 `go build`；不要手工改 zip 字节。
- **生成器**：`MangaResources/scripts/build_profiles.py` 的 P10 原始版本可由
  git 恢复（该目录是否在版本控制内以实际 `git status` 为准）；重新生成会覆盖
  `catalog/profiles-*` 与 `profiles-candidates.csv`，先备份。
- **构建产物**：`dist/p11/` 为新增目录，回滚即删除该目录；`dist/p10/` 未被覆盖。
- **代码回滚**：P11 修改的 tracked 文件为 `grabber/generic.go`、`grabber/search.go`、
  `grabber/registry.go`、`grabber/registry_test.go`、`grabber/generic_test.go`、
  `cmd/root.go`、`cmd/search.go`、`http/request.go`、`http/proxy.go`、
  `downloader/fetch.go`、`packer/cbz.go`、`profile/profile.go`。需要整体回退时
  按文件 `git checkout -- <file>`（**不要** `git checkout -- .`，会吞掉用户修改）；
  新增文件（`http/dial.go`、`grabber/keyoapp.go`、各 `*_test.go`、`tools/p11/`）
  直接删除即可。
- **临时目录**：`tmp/p11e2e/`、`/tmp/p11-catalog-store`、`/tmp/p11-cfg` 可随时删除。
