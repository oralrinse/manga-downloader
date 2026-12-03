"""Append the strike-off accounting to the recovery report."""
import io
import sys

PATH = "docs/mvp2/recovery-report.md"

SECTION = """
## 10. 剃除之后还剩多少站点

按 §8 的判定把「无价值 / 外部阻断 / 明确放弃」的行剃掉，剩余需要决策或加工的行数如下
（`tools/mvp2/remaining_after_strike.py`，数据来自 `remaining-ledger.csv` 与
`agents/unrecognised/triage.csv`）：

| 分组 | 行数 |
|---|---:|
| 全库（台账） | 3,379 |
| 已 LIVE（含 11 个别名行，独立源 210） | 221 |
| 无需再碰：DEAD 1,237 + NO_SERIES 1,057 + BLOCKED 252 + BROKEN 213 + UNREACHABLE 81 + NOT_REACHABLE 21 + OTHER 2 | 2,863 |
| 仍需决策/加工 | **284** |
| 按证据明确剃除（§8 的 7 个） | 7 |
| **剃除后剩余** | **277** |

这 277 行按「工作性质」拆分：

| 性质 | 行数 | 说明 |
|---|---:|---|
| `unknown` | 136 | 只有一次探测结论，需要逐个再看；历史探测命中率约 0.6%（8/1,312），预期产出低 |
| `next-flight` | 39 | Next.js/Nuxt 载荷；其中 20 站载荷已证实可解，写一个共享 Flight 章节解码器即可覆盖 |
| `reader` | 27 | 章节列表可读、阅读页失败，多为选择器/JSON 端点问题 |
| `wall` | 20 | 证据显示 403/429/Cloudflare，按规则应一并剃除（剃后 257） |
| `wordpress` | 19 | Madara 但章节列表走 JS；其中 7 站已由小队证实「读 `window.getChaptersUrl` + 翻页」可解 |
| `chapter-list` | 14 | 系列页可读、章节列表为空，多为选择器或模板差异 |
| `HISTORICAL` | 22 | 历史 LIVE，需要复验而非新适配 |

结论：**真正有具体证据、值得下一轮投入的是 39（Next.js）+ 19（Madara JS 分页）+ 14（章节列表）
+ 27（阅读页）≈ 99 行**；把 20 个已证实被墙的行也剃掉，则「待决策」为 257 行。注意这仍是
**域名行**数，其中含镜像；按别名折叠后的独立内容源会少于这个数。
"""

src = io.open(PATH, encoding="utf-8").read()
if "## 10. 剃除之后还剩多少站点" in src:
    print("already present")
else:
    io.open(PATH, "w", encoding="utf-8", newline="").write(src.rstrip("\n") + "\n" + SECTION)
    print("appended section 10")
