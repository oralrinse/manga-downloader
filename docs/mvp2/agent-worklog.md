
## 重启记录（2026-12-03 20:0x，按用户指示）

上一轮的九个并发 agent 在 17:32 前后集体失败（data-identity、unrecognised-triage、sweep-probe-b、hard-sites、integrity-qa、product-cli、sweep-probe-a）。其中 integrity-qa 与 product-cli 的产出经 Lead 审查后已经并入 `04f8756` / `a19d84e`；sweep-probe-b 的剩余任务被 Lead 自己跑的 `sweep2.py` 全量扫描（1,312 行）取代；data-identity 的产物由审计核对后进入 `docs/mvp2/data/`。

**仍未完成、本轮重启的三条线**（每条一个 agent，文件所有权互不重叠，Lead 保留 `grabber/registry.go`）：

| 线 | agent | 目标 | 文件所有权 |
|---|---|---|---|
| A | `plainhtml-clusters` | `w-number` 单系列 WP 网络（`w85.thetowerofgod.com` 等）+ `hentaireader.org` | `grabber/plainhtml.go`、`grabber/plainhtml_*_test.go` |
| B | `readfairy-adapter` | `readfairytail` / `read7deadlysins` / `readjujutsukaisen` / `readkingdom` 网络 | 新文件 `grabber/readfairy*.go` |
| C | `heavy-unrecognised` | `webtoonoku.org`(3841 章锚点)、`tonarinoyj.jp`(919)、`dashumanhua.com`、`pie.co.jp` | 新文件 `grabber/<site>.go` |

依据来自 `docs/mvp2/agents/unrecognised/_work/signals*.jsonl` 的 89 行指纹：63 行是 Cloudflare（不追）、2 行需要 JS、剩下 13 行的首页能直接看到章节链接。四条线都只允许新增文件/只追加 selector，不允许改共享引擎，不允许绕过任何访问控制。

### 重启线的结果（`mvp2b-20261203`）

| 线 | agent | 结果 |
|---|---|---|
| A | `plainhtml-clusters` | `w-number` 网络：新增 1 个选择器项 + `isLazyPlaceholderSrc`，`w85.thetowerofgod.com` 113 页、`w14.maid-sama.com` 30 页，均 L8。`hentaireader.org` 判为 blocked-by-runtime（`#readerarea` 空、画廊由 `reader-blob.js` 生成）。`w22…`/`w5…` 明确不纳入并写明原因。 |
| B | `readfairy-adapter` | 新增 `readfairy` 适配器，覆盖 4 域名；Fairy Tail 551 话、47 页 L8，Kingdom 937 话、21 页 L8，Nanatsu 402 话、20 页 L8。第 1 话因站点本身第 2 页是纯白图被占位图校验拒收——未绕过。 |
| C | `heavy-unrecognised` | 新增 `webtoonoku`（3,839 话）与 `tonarinoyj`（prev-chain JSON）两个适配器，均 L8；`dashumanhua`/`manhuagui` 判为需 JS，`pie.co.jp` 外链付费，`matogrosso.jp` 已停更。 |

三个 agent 都只写自己的文件；`grabber/registry.go` 与两个 golden 测试由 Lead 改（原生适配器数 55 → 58）。7 条证据由 Lead 自己用 `/tmp/md11` 跑了两轮（独立目录、独立进程）后经 `tools/mvp2/promote_pair.py` 落盘，未直接采信 agent 的单次结果。
