# MVP 最终报告 / Final report

**一句话结论**：从既有资源池里筛出 12 个独立内容源（11 个本轮新增 + 1 个既有 LIVE 复验），用「零代码 → 配置 → 小修共享解析器」的顺序适配，
全部完成真实下载验证：**12/12 L7、12/12 L8**，每轮 397 页、24 个归档 `verify-cbz` 全部 exit 0，
两次独立运行整包 sha256 逐个相同。唯一动到共享下载引擎的改动，用 10 个既有站点、11 个归档的改前/改后逐字节对比证明了零回归。

## 1. 漏斗（每个数字都有文件）

| 阶段 | 数量 | 文件 |
|---|---:|---|
| 库存中 ok 但不在既有矩阵里的候选 | 1680 | `docs/site-integration/inventory/site-inventory.csv` |
| 实际探测首页的域名 | 424 | `docs/mvp/probe-homes.jsonl` |
| 首页能给出系列链接的 | 60 | 同上 |
| 去掉重定向别名/正则噪声后的真候选 | 38 | `docs/mvp/candidates.csv` |
| 单章真实 CLI 扫描通过（LIVE） | 10 | `docs/mvp/sweep.jsonl` |
| C0 可直接下载（零代码） | 8 | `docs/mvp/plan-c0.csv` |
| 中文原生适配器复验通过 | 2 | `docs/mvp/plan-zh.csv` |
| 小修共享解析器后通过 | 2 | `plan-final.csv` + 两个 squad 报告 |
| **最终内容源** | **12** | `docs/mvp/mvp-sites.csv` |

扫描另记录了 15 个 `UNRECOGNISED`、7 个 `CHAPTER_FAIL`、4 个 `NO_CHAPTERS`、1 个 `CHAPTER_404`，原因逐条写在 `selection-report.md`。

## 2. 12 个源与证据

两轮独立运行（`/tmp/mvp-final/run1`、`/tmp/mvp-final/run2`），二进制 `sha256 21e8d662d7e6025e706f00388c3e6b619092bf7947b72e63f677398566578d32`，`git_head d5eb54a`。
run1 与 run2 的整包 sha256 逐站相同，ZIP 条目名/顺序/页数相同，24 个归档 `verify-cbz` 全部 exit 0。

| # | 站点 | 分类 | 语言 | 适配器 | 路线 | 页 | 字节 | sha256 | 等级 |
|---|---|---|---|---:|---|---:|---:|---|---|
| 1 | flash-manga.net | GENERAL | 泰 | `tcb` | C0 | 26 | 15,316,392 | `b302db80…53ca` | L8 |
| 2 | hotcabaretscan.com | GENERAL | 葡 | `tcb` | C0 | 21 | 1,699,156 | `dbe8bf9e…47f4` | L8 |
| 3 | inu-manga.net | GENERAL | 英 | `tcb` | C0 | 40 | 6,511,185 | `5e588968…fd60` | L8 |
| 4 | xn--l3c0azab5a2gta.com | GENERAL | 泰 | `tcb` | C0 | 53 | 7,783,199 | `500b0cde…e8ed` | L8 |
| 5 | arbxcomix.com | ADULT | 阿（RTL） | `tcb` | C0 | 46 | 4,517,224 | `51f41083…4cdb` | L8 |
| 6 | asialotuss.com | ADULT | 西 | `tcb` | C0 | 22 | 5,780,828 | `60432637…ea1e3` | L8 |
| 7 | kanzenin.info | ADULT | 印尼 | `tcb` | C0 | 10 | 11,067,075 | `36209c72…6592` | L8 |
| 8 | toomtam-manga.com | ADULT | 泰 | `tcb` | C0 | 18 | 8,300,928 | `96ab9db8…76dc3` | L8 |
| 9 | zaimanhua.com | GENERAL | 中 | `zaimanhua` | C0 既有 LIVE 复验（p18 起） | 21 | 6,961,725 | `0f6df736…0eff` | L8 |
| 10 | twbzmg.com | GENERAL | 中 | `baozimh` | C0 复验（镜像） | 36 | 3,203,428 | `898d4920…5fc57` | L8 |
| 11 | mangadrama.com | GENERAL | 英 | `plain-html` | C2 新选择器 + 加密阅读器 | 17 | 3,898,663 | `087a79c1…da01e` | L8 |
| 12 | mangarama.com.ua | GENERAL | 乌 | `tcb` | C2 manhva-reader + 图片头 | 87 | 26,359,986 | `ac3dbe7a…552ec` | L8 |

合计：**397 页 / 轮**，**101,399,789 字节**，**8 种语言/文字**（泰、葡、英、阿、西、印尼、中、乌），ADULT 4 + GENERAL 8。
12 个源里 **11 个是本轮首次进入矩阵的站点**；`zaimanhua.com` 从 p18 起已经是 `LIVE_DOWNLOAD_VERIFIED`，本轮是复验而非新增（见 §6 的矩阵自检结论）。
归档副本：`H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp-20261203\`（12 个文件）。
逐站两轮对照与独立验证者的证书：`docs/mvp/verify-l8-final.md`。

## 3. 适配路线分布（按简报的 C0→C4 优先级）

- **C0 零代码：10 个**。8 个走域无关的 `tcb`（结构性 Madara 匹配：`/manga/<slug>/` + `POST /ajax/chapters` + `li.wp-manga-chapter`），
  2 个是既有中文原生适配器（`zaimanhua`、`baozimh`，后者用的是可用镜像 twbzmg.com）。
- **C1 纯配置：0 个**。本轮没有启用任何 declarative profile——不是因为不行，而是这 12 个源都不需要。
- **C2 小修共享解析器：2 个**。`grabber/tcb.go` 支持反序列化 `window.MANHVA_READER_CONFIG`；`grabber/plainhtml.go` 新增 mangadrama 选择器并支持它的加密阅读器。
- **C3 新适配器：0 个**。**C4 新通用运行时：0 个**。没有为了覆盖率造新引擎。

## 4. 唯一的共享引擎改动与回归

`downloader/fetch.go` 给图片请求补了浏览器加载 `<img>` 时必发的三个 Fetch Metadata 头
（`Sec-Fetch-Dest/Mode/Site`）。这是 mangarama 的媒体 CDN 对非浏览器请求返回 403 的唯一缺口，squad 用二分法证明过。

代价必须用回归证明，不能靠推理：改动前后的二进制跑同一批站点，**10 个站点产出的 11 个归档逐字节相同**
（7 个 PlainHTML 站——mangapill 一章产出两个归档——加 3 个 Tcb 站；含 P25.1 恢复的三个成人 LIVE）。
详见 `implementation-report.md` §4。这同时证明 `plainhtml.go` 接受"列表转圈"页面没有把站点从 Tcb 抢走。

## 5. 质量门槛

- `verify-cbz` 的门槛一行没改：每章至少 3 页、逐张图片解码、扩展名与内容一致。`toonhunter.com` 每章确实只有 2 页，
  被 `verify-cbz` 以 "only 2 image entries, expected at least 3" 拒绝，**宁可从 12 个源里拿掉也没有降 `-min-pages`**。
- 没有 cookie 注入、没有 token 复用、没有验证码识别、没有 Cloudflare 挑战求解。mycomic.com 的 Cloudflare 403、
  starzmanga.net 的 UA 级 WAF、yurinekoz 的登录墙都按纪律记录为阻断，未尝试绕过。
- 分类标签只用于统计与展示：ADULT 4 个源与 GENERAL 8 个源走完全相同的验证流程，没有因为成人标签降低或提高门槛。
- 别名不重复计数：`natsu.id`→`natsu.one`、`inu-manga.com`→`inu-manga.net`、`asurascans.us`→`mangapark.tv` 等重定向在候选阶段就折叠了。

## 6. 测试与构建

| 项 | 结果 |
|---|---|
| `gofmt -l content catalog cmd grabber profile downloader` | 无输出 |
| `go vet ./...` | 通过 |
| `CGO_ENABLED=0 go test ./... -count=1` | 全部包通过 |
| `CGO_ENABLED=1 go test -race ./... -count=1` | 全部包通过 |
| 平台构建 | `CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md-mvp-final .` 通过，27,504,697 B |
| 新增测试 | 11 个（1 图片加载头 + 4 Tcb manhva/回退 + 6 PlainHTML fixture）；选择器表一致性由 `tools/mvp/sel_compare.py` 比对，不是 Go 测试 |
| 真实站点回归 | 10 个既有 LIVE 站点、11 个归档逐字节零差异；`3asq.online` 改前改后同为 `exit 1`（既有问题，未修） |
| 矩阵自检 | `python3 tools/mvp/matrix_check.py` → exit 0：无重复域名、无别名充当新源、无状态矛盾 |
| 平台构建 | 另做了 `GOOS=windows GOARCH=amd64` 交叉构建，产物 28,206,080 B |

矩阵自检（`tools/mvp/matrix_check.py`）按可注册域而不是字符串比对，发现一处**既有矩阵缺陷**：
`zaimanhua.com` 在基线里有 `UNREACHABLE` 的旧行，而同一站点的 `manhua.zaimanhua.com` 自 p18 起是 `LIVE_DOWNLOAD_VERIFIED`——
矩阵把同一个站点记了两次，一次活的、一次死的。自检把它报成 `note`（与本轮证据不矛盾），没有为了让检查变绿去改历史基线；
这条与 P25.1 查到的 `check_results` 错配是同一类问题（状态字段不能当真相，下载证据才能）。

## 7. 残留风险与未做的事

1. 每个源只验证了**第 1 章**。章节列表能到几十至上百章，但逐章下载没有验证，因此"能下一章"不等于"能下整部"。
2. `downloader/fetch.go` 是全局改动：10 站 11 归档零差异不等同于覆盖所有图床。回滚成本是删掉三行。
3. `plainhtml.go` 的"转圈页面先接受"策略会改变少数 Madara 站点的识别归属（从 Tcb 变 PlainHTML）。三个 Tcb 站点无变化，但不能外推到全部。
4. `mangarama.com.ua` 依赖 `-C 2 -r 3`；默认并发会被媒体 CDN 429。
5. `hotcabaretscan.com` 的章节标题在本轮内被站点改过一次（归档内容未变，仅输出文件名变），说明标题不是稳定标识。
6. 108read.com、hentai20.ink、renrensm.org 已验证可用但未纳入 12 个源：前两个是名额与同质化取舍，renrensm 是 CDN 重编码导致整包 sha 不稳定（L7）。
7. 中文源只有 2 个，且都是既有适配器；本轮没有新写中文站解析器。

## 8. 独立审计与缺陷处置

独立只读审计（`docs/mvp/audit/final-audit.md`，369 行）复核了哈希、`verify-cbz`、CSV 一致性、证书与代码 diff，
结论是**数值核心可完美复现**（36/36 哈希、12/12 归档、397 页/101,399,789 B），但指出 11 处缺陷——全部是文档措辞与一处诊断泄漏，
没有发现降低验证门槛、复用 cookie/token 或绕过验证码/WAF 的行为。逐条处置：

| # | 审计结论 | 处置 |
|---|---|---|
| S1 | 108read 排除理由错（写成 21.6 MB、中文站） | 已改：第 12 章 60 页 / 10,881,165 B / 泰译聚合站，理由改为名额与同质化 |
| S2 | `manhvaReaderPages` 非 200 时错误信息带 token | 已修：新增 `scrubSecret` 把 token 及其 URL 转义形式替换为 `REDACTED`，并加测试断言 |
| S3 | `agent-worklog.md` 残留 8 站/236 页、renrensm 哈希来源未标、重复标题 | 已改：12 站/397 页、标注 `/tmp/sq3` 来源、删重复标题 |
| S4 | "9 种语言"实为 8 | 已改：三处全部改为 8 并列出语言 |
| S5 | "11 个新测试"里含一个不存在的选择器测试 | 已改：1 + 4 + 6 = 11，选择器比对明确写成 `sel_compare.py` 工具 |
| S6 | hentai20 排除理由里出现"成人站" | 已改：改为名额与语言重复，并注明分类不是取舍依据 |
| S7 | "11 个站点"实为 10 站 11 归档 | 已改：全文统一为 10 站 11 归档（mangapill 一章两个归档） |
| S8 | PlainHTML 抢占风险已被两趟识别抵消 | 已改：风险描述改为"注册顺序已抵消"，保留不确定性说明 |
| S9 | NO_CHAPTERS 与 §5 的 60/50 页矛盾未标注 | 已改：加注说明扫描用第 1 章、真实章节号重跑后 exit 0 |
| S10 | 回退路径无测试、注释说 RestNonce 必需 | 已修：新增 `TestTcbManhvaReaderAPIErrorFallsBackToDOM`；注释改为 RestNonce 可选 |
| S11 | `docs/mvp/`、两个新测试文件、`tools/mvp/` 未跟踪 | 已修：本轮一并提交（提交后哈希见 `git log`） |

## 9. 复现

```bash
# 构建
wsl -e bash -lc 'cd /mnt/h/.../manga-downloader && CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md-mvp .'

# 两轮独立下载（第二轮请在另一个目录、另一进程，且等第一轮结束）
bash tools/mvp/download-round.sh /tmp/md-mvp /tmp/run1 docs/mvp/plan-final.csv run1
bash tools/mvp/download-round.sh /tmp/md-mvp /tmp/run2 docs/mvp/plan-final.csv run2

# 生成证据 + 复制归档 + 逐站比对
python3 tools/mvp/promote.py --sites docs/mvp/mvp-sites.csv --run1 /tmp/run1 --run2 /tmp/run2 \
    --archive /mnt/h/.../artifacts/manga-downloader-cbz/mvp-20261203 \
    --git-head "$(git rev-parse --short HEAD)" --binary /tmp/md-mvp
```

`mangarama.com.ua` 在 `plan-final.csv` 的 `opts` 列里带 `-C 2 -r 3`，这是站点限流要求，不要改成默认并发。
