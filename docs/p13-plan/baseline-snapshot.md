# P13 · B0 基线快照（只记录，不提交）

> 生成时间：2026-11-29 16:4x（Asia/Shanghai）
> 目的：把"P10–P12 全部成果都还在工作区、没有 git 对象"这一事实固化为可复现的证据；
> 后续任何任务开始前先对照本文件，结束时在 §5 追加"变更后哈希"。
> **本文件不含任何 git 写操作**（无 stash / 无 commit / 无 tag）。

---

## 1. Git 状态

| 项 | 值 |
|---|---|
| HEAD | `35fbfa897e464701dcd24f5e469f7c39e0100524` |
| 分支 | `ai/rework` |
| HEAD 提交时间 | `2026-09-09T12:06:43+08:00` |
| `git diff --stat` | **16 files changed, 521 insertions(+), 116 deletions(-)** |
| tracked 文件数 | **144** |
| `git status --porcelain`（默认） | **56 行** = 16 `M` + 40 `??` |
| `git status --porcelain -uall` | **160 行** = 16 `M` + **144** `??` |

关于两个计数的差异（P12 文档里 152/136 与本文件的 160/144）：

- 默认 porcelain 把未跟踪目录折叠成一行（如 `?? docs/`、`?? profile/`），`-uall` 展开到文件。
- 本轮新建的 `docs/p13-plan/` 共 **8 个文件**；因此 P13 之前的基线是 **152 行 / 136 个未跟踪文件**，写入 8 份规划文件后变为 **160 / 144**。这两个数都对，取决于是否包含本轮产出。

### 16 个 tracked 修改（内容已改动、未提交）

```
 M .gitignore          M cmd/root.go            M grabber/mangadex.go     M packer/cbz_test.go
 M AGENTS.md           M downloader/fetch.go    M grabber/site.go         M packer/filename.go
 M README.md           M grabber/baozimh.go     M http/proxy.go           M packer/pack.go
 M SUPPORTED_SITES.md  M grabber/baozimh_test.go M http/request.go         M packer/cbz.go
```

### 40 个未跟踪条目（`-uall` 展开后 144 个文件）

```
.codex/  .dsh/  .mcp.json  catalog/  dist/  docs/  internal/  profile/  tools/p11/
cmd/catalog.go  cmd/catalog_store.go  cmd/output.go  cmd/output_dir_test.go  cmd/output_test.go
cmd/profiles.go  cmd/profiles_store.go  cmd/search.go  cmd/search_test.go  cmd/sites.go  cmd/status.go
downloader/fetch_context_test.go
grabber/foolslide_live_test.go  grabber/generic.go  grabber/generic_page_test.go  grabber/generic_test.go
grabber/keyoapp.go  grabber/keyoapp_test.go  grabber/registry.go  grabber/registry_test.go
grabber/regression_matrix_test.go  grabber/search.go  grabber/search_native.go  grabber/search_native_test.go
http/bytes.go  http/bytes_test.go  http/dial.go  http/dial_test.go  http/redirect.go
packer/cbz_atomic_test.go  packer/filename_test.go
```

> 结论：**P10、P11、P12 的全部代码与文档都不在任何 git 对象里**。一次 `git checkout -- .` / `git clean -fd` / 磁盘故障即永久丢失。这是风险 R01（`risk-register.md`），也是 M1 之前唯一的"非技术"硬前置：**建议用户在本轮结束后自行提交或备份**（本 agent 不执行提交）。

---

## 2. 关键源文件 SHA256（判定"是否被改动"的锚点）

| 文件 | 字节 | SHA256 |
|---|---|---|
| `cmd/root.go` | 23,170 | `9DBF22B73777F5ABFA4D2F3005363D577A503E5F4DEEA12F1A2FBEF15E600886` |
| `downloader/fetch.go` | 5,845 | `5C4BC143B3705BA3A1B953E277ED02C25EEB78B000B6B6020760B809FBF39720` |
| `packer/cbz.go` | 3,786 | `7F1DB0BD6E550F1F7239F3EDB46043D9080C8F210958C72DB62FE808A14BF4B8` |
| `http/dial.go` | 2,786 | `7886076B6B8B5E37FE0710145A977A8DDE8F489DF0C9C923C7C4E2B465309D84` |
| `http/redirect.go` | 2,081 | `3545E057C71D0757E9B2B200AB9D24D9594183F2B2947B434704874B5B7480C8` |
| `grabber/registry.go` | 11,049 | `F268C6BF606C33C7E89D519BE2A9C0A842AA21AE9603D6BC4B9B627DAB4A3BE7` |
| `grabber/generic.go` | 21,804 | `F8FDFDF6013C470E406ACD04BF4AAC37B50C39AD5FB435A13B54E807EF26370F` |
| `grabber/plainhtml.go` | 24,644 | `992F43688CD87AFE329A6E20E90F8B9B50BB0095152CABA41DB624988ADFC7EE` |
| `grabber/site.go` | 6,661 | `6B69867D9A08205EBE0F92259C9217A5536A3849930CEA4217C90759C159050E` |
| `profile/profile.go` | 12,457 | `F77629B9DE9D3E77698771EBA21C374D34D7D944BD17C444A16848B0106226AE` |

复核命令（WSL 或 Windows 均可）：

```powershell
Get-FileHash -Algorithm SHA256 -LiteralPath grabber/generic.go
```

---

## 3. P12 审计目录（只读冻结）

`docs/p12-audit/` 共 **16 个文件**，其中 `SHA256SUMS.txt` 是 P12 自带的清单（1,391 B）。本轮全部文件哈希：

| 文件 | 字节 | SHA256 |
|---|---|---|
| baseline.md | 10,702 | `E4E43882524EDC7891968588A6BC65FE6AC9E1B06C711DF29E51B2A32D66D997` |
| chinese-resources.csv | 118,615 | `12058400DEA7E89D48AD683C36DEA5608D840BBE303F2836D9181994FEEF4713` |
| chinese-resources.md | 21,492 | `EEBCCF468E0BD547942B4B44A0D8A125F98CD1BD9482ADCE72DA82E458ADC0A2` |
| final-audit.md | 28,575 | `3E49BA64AA1E0576C2F3F5838BEEC148593C4F0678AAD889E1DF40A296840EB5` |
| generic-adapters.md | 27,330 | `4B88CEDDED5782D148B51DB4DE46A8903E6EF997A98758D96C6D01085DDB47EC` |
| native-adapters.csv | 10,838 | `517B64484072B9C7975D528131BA590FC87E5558EE3C1C9B719948E7FDC27211` |
| native-adapters.md | 31,525 | `E9CE1830C8586018FBFC8AEAF94EED7D05CD1F75C3C1DA474414E88C4C8B438F` |
| p13-roadmap.md | 25,490 | `5F304BDBA4FBD4A0C3FAC5C14F13969AAE86A994DF6694F38C7ED4281D4A8F5C` |
| profile-quality.csv | 209,611 | `E9C8F1492EFE822386F3BF72800693CD91813C147158293E2D4957B2CA8B9C03` |
| profile-quality.md | 14,261 | `1B262AFEB338BDF33DA3F72CC0EBC2FD653483AF64E5C8AF43AC46E9F3955A5C` |
| rule-utilization.csv | 961,728 | `DC7BFA76ED2B10223C089BB24C54FC154140FDDC79D2824B39B3F4DD76EF11AA` |
| rule-utilization.md | 16,328 | `7D0264A32C36F8B207E365604B2381D72CE3AFB845EA2D17083D1FB77798BA42` |
| search-download.md | 32,522 | `8A65CDD0251B0AF4FED535AB53855D94D603567EFCC1A0F673449DDF99AC8C08` |
| security-review.md | 32,363 | `04643EB9E71FB5E8979960B4282288A359686CC79F82B2EBEA55B9F53AAB5818` |
| SHA256SUMS.txt | 1,391 | `CF8D92C70FE945B5D244F535BB5EA5C0A81702605A38E8B15AEFD62505FD5FF0` |
| test-quality.md | 36,387 | `0E1EAD0E083C27A17DFDD61C8A9806B0FD0BC53A8A91DBDDDDB1E3F41E93D2F2` |

> 任何后续任务若使其中任一哈希变化，即视为违反 R20（纪律事故），必须从备份恢复。

---

## 4. 环境与数据基线

| 项 | 值 |
|---|---|
| Go | 仅 WSL 内：`/home/larva/.local/go/bin/go`，`go1.26.5 linux/amd64` |
| 构建 | `go build ./...` 通过（2026-11-29） |
| 测试 | `go test ./... -count=1` **exit 0**，10 个包全 ok，约 6s |
| 测试文件 | 61 个 `*_test.go`，242 个 `func Test`，`testdata/` **不存在** |
| Go LOC | 25,170 |
| 上游 DB | `H:\PersonalComputerSoftware\Code\MangaResources\database\manga.db`，**10,899,456 B**，`PRAGMA user_version=1`，`journal_mode=delete`，`quick_check=ok` |
| Profile 数据 | `profile/data/profiles-v1.json.gz` 21.6 KB（682 条，0 enabled） |
| Catalog 数据 | `catalog/data/catalog-v1.json.gz` 442 KB |
| 仓库根大文件 | 4.6 GB CBZ + 日志，**本轮与后续均不得移动/清理**（D-40 / R13） |

### 本轮新增（P13 规划，全部为 `??` 未跟踪）

| 文件 | 字节 | SHA256 |
|---|---|---|
| cost-analysis.md | 10,213 | `6F7204001E1866C0E2F22A36FA2385E4252C2A258FCE683E5A1BB718CE076224` |
| dependency-graph.md | 12,234 | `42CFFADA991B3393EF49147EAC4534AFECDE5D08A55CB2791934907EC01BEA98` |
| execution-plan.md | 10,694 | `3572B73C5F95C0DFC2C64313D36A15EDA3F9F3A0056CC8AF7F53D7322725C3D7` |
| final-plan.md | 17,387 | `97ECEEDDBE8BDC7B59DBD4C049C85BDACB4BAAFE5F4BFA7C0800426DE1A214ED` |
| first-principles.md | 13,672 | `C37AFE6CCB79E99B9012DF84620188503A2E1FD85238C27BA429C88281183878` |
| risk-register.md | 7,250 | `68B9A9F41F98C88DB28E382FA60B064EE0BCB5FFE49637C6F83337B2AE4FA354` |
| task-backlog.csv | 13,889 | `E0CA13C5309345653104030E12B478B3F5B9C49C551529A0F47EE851EA22A54D` |
| test-strategy.md | 10,344 | `7B671BA309571275182E9FAE203C94648EC88FBE3E78788A1B32885AD076F392` |

---

## 5. 变更后状态（由各任务完成时追加，禁止预先填写）

格式：`日期 · 任务ID · 文件 · 新 SHA256 · 执行的测试`

| 日期 | 任务 | 文件 | SHA256 | 测试 |
|---|---|---|---|---|
| — | — | — | — | — |

---

## 6. 恢复方法（只写步骤，不执行）

如果工作区被误操作破坏（R01 触发）：

1. **不要** `git reset --hard` / `git clean`（会删除 144 个未跟踪文件，即 P10–P12 全部成果）。
2. 从 `MangaResources/backups/`（16 个备份）或用户自己的快照恢复 `docs/p12-audit/`、`profile/`、`catalog/`。
3. 用本文件 §2 的哈希逐个校验恢复结果；不匹配即停止并报告，不要"修到看起来对"。
4. 代码侧（16 个 tracked 修改）可从 `git diff` 重新生成；`??` 的 Go 源文件没有第二份副本，只能依赖备份。
5. 全部校验通过后，再由用户决定是否提交。
