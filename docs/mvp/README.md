# manga-downloader MVP

本目录是 "MVP 建设——优选站点筛选与快速适配" 这一轮的交付物。
目标不是扩大覆盖率，而是用最低成本把一批站点从入口跑到 CBZ，并留下可复现的证据。

## 一句话结论

从仓库已有资产里筛出 12 个独立内容源（11 个本轮新增 + 1 个既有 LIVE 复验；8 种语言/文字，ADULT 4 + GENERAL 8），
10 个零代码（8 个域无关 `tcb` + 2 个既有中文原生适配器复验），2 个各用小修共享解析器解决；
**12/12 L7、12/12 L8**，每轮 397 页、24 个归档 `verify-cbz` 全部 exit 0，两轮整包 sha256 逐站相同。

## 目录

| 文件 | 内容 |
|---|---|
| `final-report.md` | **先读这个**：结论、12 源证据表、测试、残留风险、复现 |
| `selection-report.md` | 候选池怎么来、38 个候选的结果、为什么选这 12 个、为什么放弃其他 |
| `implementation-report.md` | 实际改了什么代码、为什么、A/B 回归怎么证明零回归 |
| `candidate-ranking.csv` | 424 个候选的 100 分制评分（六维计分，`chapter_discovery` 仅诊断） |
| `mvp-sites.csv` | 最终 12 个源（分类、适配器、路线、作品 URL、备注） |
| `adapter-matrix.csv` | 站点 → 适配器 → 路线 → 页数 → L7/L8 |
| `download-evidence.jsonl` | 每站一次真实下载证据（页数、字节、sha256、verify 退出码） |
| `regression.jsonl` | 两次独立运行的逐条与整包对比（L8 判定依据） |
| `verify-l8-final.md` | 独立验证者（不写生产代码）给出的 12 站证书 |
| `audit/final-audit.md` | 独立审计（只读）结论 |
| `agent-worklog.md` | Agent 编队、文件所有权、任务与产出、命令报错回顾 |
| `SHA256SUMS.txt` | 全部交付物与归档的哈希清单 |
| `probe-homes.jsonl` | 424 个首页探测的原始结果 |
| `sweep.jsonl` | 38 个候选的单章真实下载结果 |
| `squads/` | 每个 Agent 工作组的原始证据与报告 |
| `plan-*.csv` | 各轮下载计划（`plan-final.csv` 是最终 12 源，含 `opts` 列） |

工具在 `tools/mvp/`：`probe.py`、`sweep.py`、`score.py`、`promote.py`、`archive_stats.py`、
`sel_compare.py`（选择器表逐字段比对）、`matrix_check.py`（MVP 源与权威矩阵的一致性自检）、`download-round.sh`。

CBZ 归档：`H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp-20261203\`。

## 复现

```bash
# 必须在仓库根目录，Go 只存在于 WSL
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader
CGO_ENABLED=0 go build -tags nodynamic -o /tmp/md .

# 1) 首页探测（424 个）
python3 tools/mvp/probe.py

# 2) 单章真实下载，38 个候选
python3 tools/mvp/sweep.py

# 3) 评分
python3 tools/mvp/score.py --inventory docs/site-integration/inventory/site-inventory.csv \
    --out docs/mvp/candidate-ranking.csv

# 4) 第一遍下载（最终 12 源）
bash tools/mvp/download-round.sh /tmp/md /tmp/mvp/run1 docs/mvp/plan-final.csv run1

# 5) 第二遍下载（独立目录，等第一遍结束后），然后汇总证据
bash tools/mvp/download-round.sh /tmp/md /tmp/mvp/run2 docs/mvp/plan-final.csv run2
python3 tools/mvp/promote.py --sites docs/mvp/mvp-sites.csv \
    --run1 /tmp/mvp/run1 --run2 /tmp/mvp/run2 \
    --archive /mnt/h/PersonalComputerSoftware/Code/artifacts/manga-downloader-cbz/mvp-20261203 \
    --git-head "$(git rev-parse --short HEAD)" --binary /tmp/md
```

`promote.py` 自己重算页数、字节和 sha256，自己调用 `verify-cbz`，
不信任何上游报告；两次运行的逐页哈希不一致时它写 `l8: false` 并以非零码退出。

`plan-final.csv` 的 `opts` 列会原样附加到 CLI：`mangarama.com.ua` 需要 `-C 2 -r 3`，因为它的媒体 CDN 在更高页并发下返回 429。

## 本轮不做什么

不覆盖全部 3627 个站点，不激活全部 682 个 Profile，不为 Cloudflare / 验证码 / 登录墙 / 付费墙
投入时间，不做前端界面。分类标签是元数据，不是下载授权：ADULT 站点与 GENERAL 站点
走同样的适配与验证流程，实际下载仍受授权与访问资格约束。
每个源只验证了第 1 章——"能下一章"不等于"能下整部"，这条限制写在 `final-report.md` §7。
