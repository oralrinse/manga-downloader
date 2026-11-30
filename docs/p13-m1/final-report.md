# P13-M1「真值基线」最终报告

- 执行日期：2026-11-29
- 仓库：`H:\PersonalComputerSoftware\Code\repository\manga-downloader`，分支 `ai/rework`，HEAD `35fbfa8`（未提交、未推送）
- 工具链：WSL2 + go1.26.5 linux/amd64（`/home/larva/.local/go/bin/go`），`-tags nodynamic`
- 备份目录：`H:\PersonalComputerSoftware\Code\backups\manga-downloader-p13-m1-20261129`
- 结论（先行）：**PASS**（8 项硬门槛全部通过，另取得 1 个真实站点真实图片的完整 CBZ）

---

## 1. B0 备份与基线核验

| 项目 | 结果 |
|---|---|
| 备份方式 | robocopy `/E /COPY:DAT /DCOPY:DAT /R:1 /W:1`，真实文件副本（非仅哈希清单） |
| 备份范围 | 全部源码、`.git`、`docs/`（含 P12 审计与 P13 规划）、`profile/`、`catalog/`、`tools/`、`dist/p10`、`dist/p11`、构建产物、脚本、配置 |
| 排除（体积过大，按用户指示不清理、不迁移） | `登陸未來一萬年/`（3.4 GB）、`downloads/`（8.0 GB）、`*.cbz`（384 个）、`*.log`（3 个） |
| 备份结果 | **501 个文件 / 248.5 MB**；逐文件 SHA256 双向比对：`compared=501 missing=0 mismatch=0` |
| 首次失败与修复 | 首轮误排除 `.git/objects/pack`，重新执行未排除版本，备份包含完整 git 对象库 |
| 证据文件 | `docs/p13-m1/backup-manifest.txt`（501 行 sha256+size+路径）、`docs/p13-m1/backup-verification.md`、`docs/p13-m1/baseline-git-status.txt`、`docs/p13-m1/baseline-tests.txt` |
| 实施后复核 | 以备份清单重算：**477 未变 / 24 变更 / 0 缺失**；变更集全部属于本次 M1 改动（另含 `.git/index`，系 `git status` 刷新 stat 缓存，无暂存内容，`git diff --cached` 为空） |
| 关键只读资产 | `docs/p12-audit/`（16 个文件）、`docs/p13-plan/`（9 个文件）、`AGENTS.md`、`README.md`、`SUPPORTED_SITES.md`、`profile/data/profiles-v1.json.gz`、`catalog/data/catalog-v1.json.gz`、`dist/p10/*`、`dist/p11/*` 全部未变 |
| 基线 | `go build ./...`、`go vet ./...`、`go test ./... -count=1` 全部 exit 0（10 包，约 6s） |
| 恢复方式 | `sha256sum -c docs/p13-m1/backup-manifest.txt` 在备份目录执行，或整目录回拷；详见 `backup-verification.md` |

**没有执行**：`git reset/clean/restore/checkout`、整树 gofmt、commit、push、删除/移动任何用户文件。

---

## 2. 改动清单

### 2.1 总览

| 维度 | 基线 | 现在 |
|---|---|---|
| tracked 修改 | 16 个文件 | 21 个文件（其中 8 个为 M1 之前就存在的用户改动，本次未触碰） |
| tracked diff | +521/−116 | **+2537/−1035** |
| 新增源文件 | — | 33 个（不含 `docs/`、`dist/`、`.codex`、`.dsh`） |
| `Test` 函数 | 242 | **321** |
| `*_test.go` | 61 | **74** |
| `testdata/` 目录 | 0 | **2**（`downloader/testdata`、`internal/integration/testdata`） |
| 暂存区 | 空 | 空 |

### 2.2 M1 实际修改的 tracked 文件（13 个）

| 文件 | 任务 | 改动要点 |
|---|---|---|
| `cmd/root.go` | T2/T3/T5 | `Run`→`runRoot` 返回退出码；`exitOK/exitPartial/exitFailure/exitInterrupt`；成功即保存清单 + 磁盘复核；bundle 部分成功改名 `-partial`；`--allow-partial`；`currentPhase` 改原子（race 修复）；包装/打包传入 ctx |
| `downloader/fetch.go` | T1/T5 | `fetchFileOnce` 接入图片校验与 64 MiB 上限；`FetchFile` 按 `Retryable()` 决定重试；相对页 URL 按 `BaseUrl()` 解析；可选 `AllowPrivateHosts()` 授权；移除重复的 `ValidatePublicRedirect` 默认回调 |
| `downloader/fetch_test.go` | T1 | 整文件重写为真实 PNG 载荷：200-HTML、HTML→图片重试、404 不重试、超限、取消等 |
| `grabber/site.go` | T6 | `plainHTMLAdapterID`；`adapterPasses()` 两遍识别；`IdentifySite` 两遍；`InitFlags` 把 `-c 0`/`-cp 0` 夹到 1 |
| `http/proxy.go` | T4 | 按 `allowPrivate`+proxy 分键的 transport 缓存；30s/15s/90s 超时；连接池上限 |
| `http/request.go` | T4 | 首跳 `checkURL`；`CheckRedirect` 无条件安装并逐跳校验；非 200 返回 `*HTTPStatusError`；cookie 按最终跳存储 |
| `http/session.go` | T4 | cookie Domain 后缀校验、host-only 键分离 |
| `packer/cbz.go` | T3 | `ArchiveCBZ(ctx,...)`；写前/逐页/发布前 ctx 检查；`verifyArchive` 自检（条目数/名字/未压缩大小/读尽触发 CRC32）；`os.Link` 原子 no-clobber；临时文件 0644（D-38） |
| `packer/cbz_test.go` | T3 | 适配 ctx 的新签名 |
| `packer/pack.go` | T3/T5 | `PackSingle/PackBundle` 传 ctx；`templateVariesWithVersion`；无 `{{.Version}}`+目标存在 → 立即失败；版本上限 1000 |
| `packer/raw.go` | T3 | `SaveRaw(ctx,...)`：先 Lstat、写临时目录、完成后二次 Lstat + rename、取消清理 |
| `packer/raw_test.go` | T3 | 取消后不留半目录 |
| `tools/verify-cbz/main.go` | T3 | 逐条目读尽（CRC）、扩展名与内容一致、真实解码（`DecodeConfig`+`Decode`）、`-min-pages`、AVIF 需显式 `-allow-avif` |

### 2.3 新增源文件（33 个）

- `downloader/validate.go`、`downloader/validate_test.go`、`downloader/testdata/tiny.webp`、`downloader/testdata/tiny.avif`
- `http/policy.go`、`http/status.go`、`http/response.go` + `policy_test.go`、`request_test.go`、`redirect_test.go`、`status_test.go`、`cookie_test.go`
- `cmd/exitcode_test.go`（9→10 个 CLI 退出码用例）
- `grabber/identify_test.go`、`grabber/site_test.go`、`grabber/testmain_test.go`
- `packer/pack_test.go`
- `tools/verify-cbz/main_test.go`
- `internal/integration/main_test.go` + `internal/integration/testdata/`（13 个 HTML fixture + `README.md`）

> `packer/cbz_atomic_test.go` 在 B0 之前已存在（用户未提交改动），本次在其上追加 `TestArchiveCBZFileMode`。

### 2.4 新产物（`dist/p13-m1/`）

```
build/manga-downloader-windows-amd64.exe
build/manga-downloader-linux-amd64
build/manga-downloader-linux-arm64
live/Puchigonavis 1 - Chapter 0001 Argonavis Begins.cbz
exitcodes/nonexistent/   (空：失败不落盘)
exitcodes/cancel/        (空：中断不落盘)
SHA256SUMS.txt
```

---

## 3. 各任务状态

| ID | 任务 | 状态 | 说明 |
|---|---|---|---|
| T1 | 图片内容真实校验 | 完成 | 状态码/Content-Type/魔数/尺寸/完整解码/上限/分类诊断；HTML、JSON、ZIP、PDF、纯文本、截断、超限全部拒绝 |
| T2 | 统一 Result 与退出码 | 完成 | 0 全成功 / 3 部分 / 1 失败 / 130 中断；非 bundle 也按真实结果退出；保存文件后再次 `os.Stat` 复核 |
| T3 | CBZ 可中断、自校验、原子发布 | 完成 | 打包前 ctx 检查、逐页检查、发布前重开自检、`os.Link` no-clobber、失败/取消删临时文件；`verify-cbz` 具备独立 CRC/解码能力 |
| T4 | 首跳与逐跳 SSRF | 完成 | 统一 `checkURL`（首跳+每次重定向+图片），解析一次、拨已验证 IP，禁 loopback/私网/链路本地/ULA/CGNAT/IPv4-mapped；请求级与进程级 opt-in 分离 |
| T5 | 取消、模板、重试、收尾 | 完成 | 模板无 `{{.Version}}` 立即报错、版本上限 1000、`-c 0` 夹到 1、404 不重试、取消后不发布也不留 `.part-*` |
| T6 | D-46 适配器优先级 | 完成 | 两遍识别：pass1 全部（含 `plain-html-browser` 先行）→ pass2 仅 `plain-html`；53 条顺序金标与域名唯一性测试保留 |
| E1 | 独立 fixture 与离线链路 | 完成（并入） | `internal/integration/testdata` 13 个 fixture + MANIFEST + 4 族端到端（章节列表/章节页/图片/打包） |

**未纳入 M1（按用户指令留给 M2）**：D-44 MangaReader 真实选择器、D-45 Madara `?style=list` 分页、D-47 MangaThemesia 多选择器、D-48 图片属性、D-49 AES 章节保护、682 个 Profile 激活、断点续传（D-04 的重试级续传）、中文资源路线。

---

## 4. 与 P12 54 项缺陷的映射

| 处置 | 缺陷 |
|---|---|
| **已修复并有用例证明** | D-01 首跳 SSRF、D-02 零图片校验（含 200 HTML/验证码）、D-03 失败仍退出 0、D-05 模板无限循环、D-10 Cookie Domain、D-17 verify-cbz 无 CRC、D-18 无 ResponseHeaderTimeout、D-19 无界 `ReadAll`、D-21 404 重试 3 次、D-38 CBZ 0666、D-39 打包阶段 SIGINT 被吞、D-46 PlainHTML 抢占 |
| **部分缓解（M1 门槛内）** | D-04 中断丢失：现在"中断不发布"，但跨章续传仍未做；D-08 章节 AJAX 未做（仅确认 family 不再被抢占）；D-20 bundle 预取双下载仍在（内存/带宽，非正确性）；D-30 无 testdata：已建 2 个 fixture 目录，但 4 族的选择器级覆盖仍待 M2 扩充 |
| **明确留待 M2** | D-06 Keyoapp 搜索死代码、D-07 witchtoons 域名、D-09/D-13 站点迁移与不可达、D-11 PlainHTML 额外 GET、D-12 `ts_reader.run()`、D-14/D-52 伪造证据、D-15 授权口径、D-22 0-based 页码、D-27 适配器覆盖率、D-28 未跟踪资产、D-44/D-45/D-47/D-48/D-49/D-50、D-51 @Broken、D-53 MaxPages、D-54 僵尸 Profile |
| **未触碰（非 M1 范围）** | D-31~D-37 统计口径、D-40 大文件、D-41~D-43、D-55+（如有） |

---

## 5. 新增/重写测试与断言（321 个 Test）

- **downloader（29 个）**：`TestValidateImageAcceptsRealImages`（png/jpeg/gif/webp/avif）、`TestValidateImageRejectsNonImages`（13 子例：空、垃圾、HTML、验证码 HTML、JSON、XML、ZIP、PDF、纯文本、截断 PNG/JPEG、HTML 冒充 `image/png`、PNG 声明 `text/html`）、`TestImageValidationErrorDiagnostics`（含 `?token=` 不泄漏）、`TestImageSizeCap`、`TestIsRetryable`、`TestFetchFile_Rejects200HTMLPage`（断言仅 1 次请求）、`TestFetchFile_DoesNotRetry404`、`TestFetchFile_RejectsBodyOverLimit`、`TestFetchChapterContextRejectsLargeHTMLPage`（5 KB，排除"只是被 64 B 下限拦住"）、`TestFetchChapterContextResolvesRelativePageURL`、`TestFetchChapterContextCancelMidDownload` 等。
- **packer（31 个）**：`TestPackFailsFastWithoutVersionPlaceholder`（2s 内返回、旧文件不被覆盖、无 `.part-*`）、`TestPackBumpsVersionPlaceholder`、`TestPackCancelledBeforeStartCreatesNothing`、`TestPackCancelledDuringPackingPublishesNothing`、`TestVerifyArchiveRejectsWrongSize`、`TestVerifyArchiveRejectsBadCRC`、`TestArchiveCBZFileMode`（0644）、`TestSaveRawCancelledLeavesNoHalfDirectory` 等。
- **http（35 个）**：策略/首跳/重定向/rebinding/状态码/cookie 六组，含 `TestFirstHopDialPolicy`（首跳被拦时服务端命中 0 次）、`TestRedirectChainToPrivateBlocked`、`TestRebindDialRevalidatesEveryLookup`（首次公网、后续 127.0.0.1 → 拦截）、`TestRedirectPerRequestOptInFollowed`、`TestCookieDomainSuffixPolicy`（7 子例）。
- **cmd（28 个，其中 10 个为新增退出码矩阵）**：全成功=0、单章失败=3、全失败=1、200 HTML=1、伪 JPEG=1、打包失败=1、中断=130、bundle 完整=0、bundle 部分=3 且名字含 `partial`、`--allow-partial`=0；每个用例都检查归档条目数与"每一条都能完整解码"。
- **grabber（138 个）**：新增 `TestIdentifySitePlainHTMLNeverPreemptsFamily`、`TestIdentifySitePassOneSkipsPlainHTMLFetch`、`TestIdentifySiteTwoPassContract`、`TestAdapterRegistryNoDuplicateDomains`、`TestInitFlagsClampsZeroConcurrency`。
- **verify-cbz（10 个）**：翻转 IDAT 字节（断言报 `decodable`）、截断图片、损坏 CRC（翻中央目录 +16 字节，断言报 `checksum`）、截断归档、扩展名与内容不符、HTML、页数不足、空条目、AVIF 需显式允许。
- **fixture 独立性**：`internal/integration/testdata/README.md` 记录来源（依据 `genericSpecs` 与 P12 审计人工合成，不含真实受版权内容）、覆盖表、预期结果与新增规则；`downloader/testdata/` 为真实编码器产出的 webp/avif 小图。

---

## 6. 16 类对抗性测试结果

| # | 类别 | 用例 | 结果 |
|---|---|---|---|
| 1 | 200 + HTML 冒充图片 | `TestFetchFile_Rejects200HTMLPage`、`TestRunRootHTMLPageIsFailure` | 拒绝，退出 1，0 归档 |
| 2 | 验证码页 | `TestValidateImageRejectsNonImages/captcha` | 拒绝，诊断含 `html page instead of image` |
| 3 | 伪 JPEG（声明合法、字节非法） | `TestRunRootFakeJPEGIsFailure`、`/notimage` | 拒绝，退出 1，0 归档 |
| 4 | 截断图片 | `TestValidateImageRejectsNonImages` 截断 PNG/JPEG、`TestVerifyCBZRejectsTruncatedPage` | 解码失败 |
| 5 | 超大响应体 | `TestFetchFile_RejectsBodyOverLimit`（65 MiB 流，1 次请求）、`TestImageSizeCap` | 永久错误、不重试 |
| 6 | CBZ 内字节翻转 | `TestVerifyCBZRejectsFlippedPixelByte` | 报"不可解码" |
| 7 | CBZ CRC 损坏 | `TestVerifyCBZRejectsCorruptCRC`、`TestVerifyArchiveRejectsBadCRC` | 报 CRC/checksum |
| 8 | 截断 ZIP | `TestVerifyCBZRejectsTruncatedArchive` | 报错 |
| 9 | Ctrl+C 中断 | `TestRunRootInterruptExit130` + 真实 CLI（35 章 bundle，6s 后 SIGINT） | 退出 130，输出目录**空** |
| 10 | bundle 部分失败 | `TestRunRootBundlePartialIsNamedPartial` | 退出 3，名字含 `-partial`，缺章清单打印 |
| 11 | 打包失败 | `TestRunRootPackFailureIsNotSuccess`（`{{.NotAField}}`） | 退出 1 |
| 12 | 模板无 `{{.Version}}` 且目标存在 | `TestPackFailsFastWithoutVersionPlaceholder` | 立即报错，2s 内返回，无死循环 |
| 13 | 首跳 SSRF（127.0.0.1/::1/RFC1918/IPv4-mapped） | `TestFirstHopDialPolicy`、`TestPolicyCheckHostIPLiterals` | 拦截且服务端 0 命中 |
| 14 | 重定向 SSRF / 跳转链 | `TestRedirectToLoopbackBlocked`、`TestRedirectChainToPrivateBlocked`、`TestRedirectHostnameResolvingPrivateBlocked` | 逐跳拦截，目标 0 命中 |
| 15 | DNS rebinding | `TestRebindDialRevalidatesEveryLookup` | 二次解析到私网即拒绝，且断言至少 2 次解析 |
| 16 | 适配器抢占 | `TestIdentifySitePlainHTMLNeverPreemptsFamily`、`TestIdentifySitePassOneSkipsPlainHTMLFetch` | 返回 `*ProfileAdapter`，pass1 不触发 PlainHTML 请求 |
| 附 | Cookie 域越权 | `TestCookieDomainSuffixPolicy`、`TestCookieHarvestE2E` | `.good.com` 只进子域，`com` 公后缀拒绝 |

---

## 7. `go vet` / `go test` / `-race` 实际输出

见 `docs/p13-m1/verify-final.txt`：

```
VET_EXIT=0
go test ./... -count=1        → 11 包 ok，TEST_EXIT=0
CGO_ENABLED=1 go test ./... -count=1 -race → 11 包 ok，RACE_EXIT=0
```

覆盖率（`go test ./... -cover`）：downloader **87.8%**（P12 基线 34.4%）、packer **81.3%**、http **74.3%**、profile 74.8%、ranges 86.4%、catalog 71.8%、verify-cbz 69.1%、imgfmt 100%、cmd **33.3%**（基线 16.6%）、grabber 35.0%。

`-race` 需 `CGO_ENABLED=1`；WSL 登录 shell 的 PATH 需含 `/usr/bin`（gcc），属环境事实。

---

## 8. 三平台构建

| 目标 | 结果 | SHA256 |
|---|---|---|
| windows/amd64 | exit 0 | `0b9d24fe1e4fb075cfd561ed44cca7960282d72e1c1dc9e1a01c4ab9b318e16b` |
| linux/amd64 | exit 0 | `2be42ce7c21451fb70df2fa31ac9a0dae9e19a5f43cf41a7e08f28f02422711f` |
| linux/arm64 | exit 0 | `06b5ed4b558d9ada0a1b1f38995c796b6fa06e3e0eb0d4b9a0d42b68b5fa093d` |

清单：`dist/p13-m1/SHA256SUMS.txt`。

---

## 9. 独立 CBZ 校验（工具与手工双路径）

- `tools/verify-cbz` 在真实归档上：`OK`（逐条目 CRC32 + `DecodeConfig` + 完整 `image.Decode` + 扩展名一致 + 页数 ≥3）。
- 手工复核（python `zipfile`）：11 个条目、11 个互不相同的哈希、命名 `000.jpg`…`010.png`，与站点章节页数（11）一致。
- 工具本身新增负向用例：翻转字节、截断、CRC 损坏、改名不匹配、HTML、页数不足、空条目全部为红。

---

## 10. SSRF / 网络边界验证

- 首跳：`request()` 在 `NewRequest` 之前 `checkURL`；`TestFirstHopDialPolicy` 断言被拦时 httptest 服务端一次都没被命中。
- 重定向：`CheckRedirect` 无条件安装，逐跳 `checkURL`；默认上限 10；`file:`/`ftp:`/凭据 URL 直接拒绝。
- 拨号：`resolveHost` 返回全部地址，任一私网即拒绝；只拨已验证 IP，避免二次解析；`TestSafeDialContextDialsValidatedIP` 证明拨号目标与校验结果一致。
- 请求级 opt-in（`RequestParams.AllowPrivateHosts`）与进程级开关（`SetAllowPrivateHosts`）分离，`TestRedirectPerRequestOptInFollowed` 证明只有请求级 opt-in 时才跟随 loopback 跳转。
- 反向验证（变异）：把 `blockedIP` 改为 `return false` → 14 个 http/downloader/cmd 测试立刻变红，随后已还原（sha256 一致）。

---

## 11. 真实站点验收

| 项目 | 内容 |
|---|---|
| 站点 / 适配器 | MangaDex（`grabber/mangadex.go`，P12 中唯一"LIVE_STRUCTURE_VERIFIED"的原生适配器） |
| 作品 | *Puchigonavis*，`https://mangadex.org/title/d4748f4c-72f5-4b53-81a5-038c8fd7e013` |
| 时间 | 2026-11-29 17:09（Asia/Shanghai） |
| 命令 | `manga-downloader -o dist/p13-m1/live -l en <url> 1` |
| 结果 | 退出码 **0**；11 页全部通过内容校验；CBZ 5,375,265 字节 |
| 独立校验 | `verify-cbz` → `OK`；条目数 11 |
| SHA256 | `1718fd5391117179e0ca45a48b09675d988886c9b86554ec5ae33b64fd914453`（两次独立构建/下载后保持一致） |
| 合规 | 未绕过验证码、未登录、未使用付费/墙内容；只取 1 章；未批量抓取 |

补充的退出码实测：

- 不存在的章节号 → `No chapters found for the specified ranges`，退出 **1**，目录空。
- 35 章 bundle 运行 6s 后 SIGINT → `Interrupted: no incomplete archive was kept`，退出 **130**，目录**空**（无 `.part-*`、无 CBZ）。
- 200 HTML / 伪 JPEG / 打包失败 / 全章失败 → 单元级 CLI 用例断言退出 1。

---

## 12. 未解决问题

1. **D-04 跨章续传仍未实现**：中断后整次重跑；M1 只保证"中断不发布、不谎报"。
2. **D-44/D-45/D-47/D-48 未做**：family 现在能获得识别机会，但真实站点解析仍与上游规则不一致（M2）。
3. **682 个 Profile 仍全部禁用**：`ProfileAdapter.Test` 要求 `Enabled && auth≠unknown && verify≠unverified`，激活属 M2。
4. **`SaveRaw` 目录发布非严格原子**：POSIX 上目录 rename 无法 no-clobber，已用二次 `Lstat` 缩小窗口并在注释注明；`ArchiveCBZ` 走 `os.Link` 是严格的。
5. **AVIF 只做 `DecodeConfig`**：完整解码成本高（WASM），截断检测弱于 jpg/png/gif/webp。
6. **代理侧 DNS 不可控**：socks5/socks5h 与 HTTP(S) 代理在代理端解析，本地只能校验 URL 主机与本地解析结果。
7. **`chmod` 在 Windows DrvFs 上无效**：`/mnt/h` 下所有文件恒为 0777；0644 的有效性由 `/tmp`（ext4）上的 `TestArchiveCBZFileMode` 证明。
8. **`decor.Any` 进度条文案**：`currentPhase` 已原子化，但 mpb 的其它统计仍由库内部并发处理（未发现竞争）。
9. **`gofmt -l` 仍报 `cmd/profiles_store.go`、`grabber/mangadex.go`**：均为 M1 之前就未格式化的用户文件，本次按"只格式化自己改的文件"原则未动。

---

## 13. 新风险

| 风险 | 影响 | 处置 |
|---|---|---|
| 默认禁止私网导致自托管/内网用户不可用 | 少数合法场景被拦 | `AllowPrivateHosts` 请求级 opt-in 已留出；生产需显式授权，绝不因页面内容开启 |
| 进程级 `SetAllowPrivateHosts(true)` 作用域过宽 | 打开期间所有请求放宽 | 仅测试/显式授权使用；cmd 生产路径未调用 |
| 全量 `image.Decode` 增加 CPU | 大批量下载略慢 | 单页 1–2 MB，实测 11 页 <1s；必要时可只对 JPEG/PNG 全解码 |
| 默认 `MaxRedirects` 从"无限"改为 10 | 超长跳转链被截断 | 与浏览器一致；如遇站点需要可显式提高 |
| 两遍识别使 PlainHTML 在最坏情况下多一次 GET | 少量额外请求 | 仅 pass1 全失败时发生；换来的是不再抢占 |
| `-c 0` 被夹到 1 | 语义变化 | 原本会死锁，夹到 1 是修复；已在 `InitCommand` 测试中锁定 |
| 真实站点速率限制 | 大 bundle 可能 429 | 重试策略已按 429 可重试；本次只取 1 章 |

---

## 14. 回滚方法

1. 源码：`H:\PersonalComputerSoftware\Code\backups\manga-downloader-p13-m1-20261129` 内为 B0 完整副本；将需要回滚的路径回拷即可（无需 git 历史）。
2. 校验：回拷后在备份根执行 `sha256sum -c docs/p13-m1/backup-manifest.txt`（相对路径一致时）或逐文件比对 `sha256-after.txt`。
3. 产物：删除 `dist/p13-m1/` 即撤销本次构建与验收产物；`dist/p10`、`dist/p11` 未被改动。
4. 文档：`docs/p13-m1/` 可整体删除；`docs/p12-audit/`、`docs/p13-plan/` 未被修改。
5. 由于未 commit，回滚不需要任何 git 写操作；`git status` 仍是 21 个修改 + 57 个未跟踪条目。

---

## 15. 最终 Git 状态

```
分支：ai/rework      HEAD：35fbfa8 merge: absorb upstream master (24 commits)
git status --porcelain：78 行（21 modified + 57 untracked）
git diff --stat：21 files changed, 2537 insertions(+), 1035 deletions(-)
git diff --cached：空（无暂存）
```

完整清单：`docs/p13-m1/final-git-status.txt`；逐文件哈希：`docs/p13-m1/sha256-after.txt`（57 行：24 MODIFIED + 33 NEW）。

**未执行**：commit、push、tag、reset、clean、restore、checkout、stash。

---

## 16. 独立复审记录与最终判定

### 16.1 复审方式

- 不只读子代理汇报：逐个阅读 `downloader/fetch.go`、`downloader/validate.go`、`packer/cbz.go`、`packer/pack.go`、`http/policy.go`、`http/dial.go`、`http/request.go`、`grabber/site.go`、`grabber/generic.go`、`cmd/root.go` 的实际代码段。
- 亲自执行 4 组**变异测试**（改坏实现→跑测试→确认变红→按 sha256 还原）：

| 变异 | 预期被抓 | 实测 |
|---|---|---|
| 把 `validateImage` 改为 `return nil` | HTML/伪图/超限用例变红 | **11 个测试失败**（downloader 10 + cmd 1） |
| 允许无 `{{.Version}}` 进版本循环 | 无限循环用例超时 | **1 个测试失败**（`TestPackFailsFastWithoutVersionPlaceholder`） |
| `partialOutcome` 恒返回 0 | 部分失败用例变红 | **3 个测试失败** |
| `blockedIP` 恒返回 false | SSRF 用例变红 | **14 个测试失败** |

- 真实 CLI 交叉验证：成功（0）、找不到章节（1）、SIGINT（130）三条路径均实测。
- 备份清单反查：477 未变 / 24 变更 / 0 缺失，确认未误改 P12、P13 文档与 `dist/p10`、`dist/p11`。

### 16.2 复审中发现并修复的问题

1. **真实数据竞争**（`go test -race` 抓到）：`cmd/root.go` 的 `currentPhase` 被 mpb 渲染 goroutine 读取、被下载 goroutine 写入。改为 `atomic.Value` + `setPhase()`，`-race` 全绿。
2. **`chmod 0666`（P12 D-38）**：CBZ 世界可写；改为 0644 并新增 `TestArchiveCBZFileMode`（在无 Unix 权限的文件系统上自动 skip）。
3. **测试里的死 fixture**：`cmd/exitcode_test.go` 的 `/notimage` 端点从未被使用；补 `TestRunRootFakeJPEGIsFailure`，把"声明 image/jpeg、内容非图片"纳入 CLI 级验收。
4. **profile 私有目标被首跳拦截**：`grabber/generic.go` 的 `fetchDocBytes` 未传 `AllowPrivateHosts`，已补一行（仅 profile 显式授权时生效）。
5. **`.git/index` 变更**：`git status` 刷新 stat 缓存所致，无内容暂存；已在报告中标注，不属于代码改动。

### 16.3 8 项硬门槛

| # | 门槛 | 证据 | 判定 |
|---|---|---|---|
| 1 | 六种失败场景退出非 0 | 200 HTML=1、全失败=1、伪 JPEG=1、打包失败=1、找不到章节=1、部分失败=3、中断=130 | PASS |
| 2 | HTML/验证码永不入 CBZ | 单元 + CLI 用例均断言 0 归档 | PASS |
| 3 | 翻转图片字节可被检出 | `TestVerifyCBZRejectsFlippedPixelByte` | PASS |
| 4 | Ctrl+C 不发布半成品 | 真实 CLI：退出 130、目录空；`TestPackCancelledDuringPackingPublishesNothing` | PASS |
| 5 | 无无限模板循环 | 立即失败 + 上限 1000；变异测试证明用例有效 | PASS |
| 6 | D-46 修复且顺序受保护 | 两遍识别 + 3 个新用例 + 53 条金标 + 域名唯一性 | PASS |
| 7 | 关键测试具备真实断言 | 321 个 Test；4 组变异共 29 个用例变红 | PASS |
| 8 | 首跳与重定向 SSRF 用例通过 | http 35 个用例 + 变异验证 14 个变红 | PASS |
| 额外 | 一个真实站点的真实 CBZ（或 BLOCKED） | MangaDex *Puchigonavis* 第 1 章，11 页，`verify-cbz OK`，退出 0 | PASS（非 BLOCKED） |

### 16.4 最终判定

**PASS**。M1「真值基线」的 8 项硬门槛全部通过，并额外取得真实站点的真实图片 CBZ；未发现被掩盖的失败、被删除的安全检查、被弱化的断言或新增死锁；`go vet`、`go test`、`go test -race`、三平台构建全部通过。

仍需在 M2 完成的能力（不计入本次失败）：family 真实选择器与分页（D-44/D-45/D-47/D-48）、Profile 激活、章节 AJAX、断点续传、中文资源融合。
