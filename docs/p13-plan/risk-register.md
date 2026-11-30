# P13 · 风险登记册

评分：概率 P（低/中/高）× 影响 I（1–5）。"触发信号"是**可观测的**判据——没有观测方式的风险不登记。

| ID | 风险 | P | I | 触发信号 | 缓解措施 | 残余风险 |
|---|---|---|---|---|---|---|
| **R01** | 工作区丢失：P10–P12 全部成果是 136 个 untracked 文件 + 16 个未提交修改；一次误操作即不可恢复 | 中 | **5** | `git status --porcelain` 行数从 152 骤降 | ① B0 先记录 HEAD/porcelain/关键文件 SHA256；② 禁止 `reset/clean/checkout --/stash`；③ 建议用户自行提交一次（本轮不做）；④ 关键产物（`grabber/generic.go`、`registry.go`、`http/dial.go`、`redirect.go`、`docs/`）每日拷到仓库外 | 未提交状态下仍有单点：磁盘故障 |
| **R02** | 移除 loopback 例外导致现有测试全红，开发者"为了过测试"放宽生产策略 | 高 | 4 | `http/dial_test.go` 失败，且修复方式是改 `dial.go` 而非测试 | 引入 test-only transport 注入（`NewForTest()`），生产路径无例外；CI 断言"生产 dialer 中不存在 IsLoopback 分支" | 测试注入本身可能被误用于生产 |
| **R03** | 真实站点波动/反爬：实测 `baozimh.com` 403、`mycomic.online` 525、`mangafire.to` 403 | 高 | 3 | F8 完成率 <60% | 只用今日实测 200 的站（zaimanhua/twbzmg/manhuagui）做首期；fixture 离线回放；活体层默认跳过 | 站点随时改版，证据有保质期 |
| **R04** | 内容下载授权缺失：真实 CBZ 验证可能需要许可 | 中 | 4 | 用户未指定可下载站点 | 退化为 HEAD + 前 3 张图 HEAD；M3 决策门按未达标处理 | 无授权时"端到端"仅离线成立 |
| **R05** | `?style=list` 使请求数翻倍触发限流/封禁 | 中 | 3 | 429/403 出现在章节重取 | 仅当 `#single-pager` 存在才重取；同章节两请求间隔 300 ms；失败即回退单页并告警 | 部分站点仍可能限速 |
| **R06** | Madara `#chapter-protector-data` 密钥是 per-site 常量，通用解密器无效 | 中 | 2 | F6 只能解出 1 个站 | 实测 <2 站则 DROP，损失 1 pd；记录为已知不支持 | 该子集永久不可用 |
| **R07** | Legado 规则不可读：155/161 是 `.xbs`（熵 7.97），明文 270 条中 85 条 TOC 为 `:_H006_` 密文 | **已确认** | 4 | L1p 报告显示可转换 <270 且密文全跳过 | L1p 只做 A/B 级转换；把"输入不存在"写进报告；不投解释器 | 可达 116 站中实际可转换可能仅 30–60 |
| **R08** | 夹具冻结错误形状：把当前 bug 的行为写成 expected | 中 | **5** | `expected.json` 与上游规则不一致；"改错 selector 仍绿" | 强制反向验证：每夹具必须证明"改错就红"；夹具来源 URL + 日期入 MANIFEST | 上游本身已改版的站点 |
| **R09** | 家族 spec 修复使 P11 的 19 个合成断言全红 | 高 | 2 | `go test ./grabber` 批量失败 | 这些断言编码的是错误 spec（D-44/45），逐条核对上游后重写并在注释中注明"依据 Kotatsu/Mihon 的哪一行" | 重写时可能引入新的错误期望 |
| **R10** | 注册表顺序是语义（`registry.go:9-13`），调整顺序改变命中 | 高 | 3 | 黄金顺序测试（`registry_test.go:74-98`）失败；某站识别结果变化 | T6 用 `Domains()` 声明而非粗暴后置；一次性重写黄金表并标注每条的理由；对 49 个原生命中做快照对比 | 边缘 URL 的命中仍可能改变 |
| **R11** | 退出码从 0 变 3 破坏用户既有脚本 | 中 | 3 | 用户反馈脚本误判 | 发布说明显著标注；提供 `--exit-zero-always` 逃生阀（默认关）；先在一等公民场景（bundle）生效 | 仍可能影响 CI |
| **R12** | bundle 常驻内存 ~1 GB（D-20）在 50+ 章时 OOM | 低 | 3 | /usr/bin/time 峰值内存 | 本轮不做；在 H3 记录为已知上限；若触发则改流式写入（估 2 pd） | 大规模下载不可用 |
| **R13** | 仓库根 4.6 GB CBZ + 日志 + 136 untracked 干扰操作（git status 慢、误提交） | 高 | 2 | 提交时误含大文件 | 本轮不动（用户明确禁止）；`.gitignore` 已有 exe 规则；H3 中给出清理 SOP | 磁盘与 git 卫生持续恶化 |
| **R14** | 子代理并行改同一热点文件（`generic.go`/`root.go`）互相覆盖 | 高 | 4 | 合并后 `go build` 失败 / 功能回退 | 文件所有权矩阵 + 单写入者规则；共享文件只由 owner 落盘；每次合并后全量回归 | 沟通成本 |
| **R15** | 目标漂移：又回到"增加站点数/适配器数" | 中 | 3 | 出现"新增 N 个站点"的任务提案 | KPI 固定为"已验证可下载站点数"；任何未过证据门的站点不计入；Q3 放弃清单前置 | 外部压力 |
| **R16** | 工具链只在 WSL（Go 1.26.5），Windows 侧无 Go | **已确认** | 2 | `go` 不在 PATH | 所有构建/测试命令显式走 `wsl -e bash -lc 'cd /mnt/h/... && go ...'`；写入 H3 手册 | WSL 重启后 path 变动 |
| **R17** | CBZ 校验过严：真实站点图片常带尾部垃圾字节，zipextract+decode 可能误杀合法包 | 中 | 3 | F8 中"校验失败但图片肉眼可看" | 校验策略分两级：CRC（必须）+ 可解码（`image.DecodeConfig` 只读头，容错尾部）；不要求像素解码完整 | 极端格式 |
| **R18** | 启用 Profile 时把 NSFW/未授权站点放进默认池 | 中 | 4 | `enabled` 列表出现 `nsfw=true` 且无 `--authorization` | F9 保持现有 NSFW 门槛并补"证据哈希"；`md profiles enable` 默认拒绝 nsfw | 用户显式覆盖 |
| **R19** | 决策门被绕过：M2.5 未达标仍继续 M3 | 中 | 4 | 提交记录显示 L1p 先于 F8 完成 | DAG 硬边写入 execution-plan；Lead 每次合并检查依赖顺序 | 人为例外 |
| **R20** | 审计文件被误改（`docs/p12-audit/**` 是历史证据） | 低 | 3 | `git status` 显示该目录变化 | 只读纪律 + Lead 合并前 `git status --porcelain docs/p12-audit` 必须为空 | 无 |

---

## 高风险三项的展开

### R01（工作区丢失）——唯一"一次事故即全损"的风险
当前状态：`git diff --stat` = 16 files +521/−116；untracked 136；HEAD `35fbfa8`。
P10–P12 的全部代码（`generic.go` 682 行级、`registry.go` 53 条、`http/dial.go`、`redirect.go`、`profile/`、`catalog/`、`tools/p11/`）**都不在 git 对象里**。
处置：B0 快照（0.25 pd）+ 每日外拷 + 用户授权后由用户自己提交（本轮禁止提交）。

### R08（夹具冻结错误）——最隐蔽
如果夹具是从"当前能解析的页面"抓的，而当前解析本身就是错的（D-44/D-45），夹具会锁定错误。
处置：夹具的 `expected.json` 必须与**上游规则**（Kotatsu `MangaReaderParser.kt:175`、`MadaraBase.kt:379-381`）对齐，而不是与 Go 当前输出对齐；每条断言注明依据行号。

### R19（绕过决策门）——最常见的组织性风险
P12 的 M3 之所以估到 15–20 pd，是因为"Legado 有 196 个站点"这个数字先行；本轮先做 L1p 的 3 pd 探针再决定，若绕过则重演。
处置：把决策门写进 `execution-plan.md` §2 的硬门槛，并在 `final-plan.md` 的停止条件中重复；Lead 在合并 L1p 前必须看到 `verification-report.md` 的通过率数字。
