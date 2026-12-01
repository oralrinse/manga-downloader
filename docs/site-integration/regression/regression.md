# 回归记录

判定标准：同一站点、同一作品、同一章节，重新执行

```bash
manga-downloader -o <dir> -l en <series-url> <chapter>
tools/verify-cbz <cbz>
```

只有 **退出码 0 且 verify-cbz 退出码 0** 才算通过。任何一次修复后都必须重跑本表。

## 全量回归（2026-11-29，FIX-05 之后）

下表是**最终**回归结果：17 个去重站点（镜像已归并）全部 `exit 0` + `verify 0`。
其中前 11 行是 FIX-01 之后跑过的原生站点，后 8 行是 D-44/D-45/Profile 激活与原生适配器
修复后的站点；每一行都由 lead 或 worker 至少独立跑过两次。

| 站点 | 适配器 | 作品/章节 | exit | verify | 条目数 | 原始字节 |
|---|---|---|---|---:|---:|---:|---:|
| aurorascans.com | Qimanga | the-weakest-awakened… / 22 | 0 | 0 | 12 | 6,839,356 |
| qimanga.com | Qimanga | the-level-1-hunter… / 24 | 0 | 0 | 14 | 10,249,851 |
| qimanhwa.com | Qimanga（镜像） | the-weakest-awakened… / 22 | 0 | 0 | 12 | 6,839,356 |
| mgeko.cc | Mgeko | zkut-it-seems-being… / 4 | 0 | 0 | 17 | 2,370,910 |
| mangadenizi.net | Mangadenizi | one-piece / 1193 | 0 | 0 | 16 | 32,497,321 |
| drakecomic.net | Drakecomic | global-class-change… / 31 | 0 | 0 | 14 | 11,919,543 |
| kaynscan.org | Kaynscan | madness-in-the-martial-world / 57 | 0 | 0 | 7 | 9,509,131 |
| mangak.io | Mangak | chapter-718 / 719 | 0 | 0 | 102 | 216,443,271 |
| weebcentral.com | WeebCentral | sentai-taboo / 47 | 0 | 0 | 21 | 8,981,069 |
| projectsuki.com | Projectsuki | book/159270 / 51 | 0 | 0 | 3 | 5,074,808 |
| mangataro.org | Mangataro | doujin-work / 76 | 0 | 0 | 24 | 6,302,272 |
| www.mangaread.org | ProfileAdapter（Madara） | kukuku… / 1 | 0 | 0 | 33 | 19,232,957 |
| rokaricomics.com | ProfileAdapter（MangaReader） | ugly-wife / 1 | 0 | 0 | 8 | 31,172,792 |
| en-hijala.com | Hijala | fog-land / 66 | 0 | 0 | 36 | 10,071,749 |
| sacachispa.site | Sacachispa | boku-no-seito-wa-otona-gal / 29 | 0 | 0 | 23 | 3,631,801 |
| ezmanga.org | Keyoapp→Ezmanga | a-despicable-marriage / 71 | 0 | 0 | 6 | 3,663,040 |
| luacomic.org | Luascans | behind-his-kind-mask / 103 | 0 | 0 | 13 | 14,185,987 |
| utoon.us | Utoon | baby-tyrant / 100 | 0 | 0 | 10 | 10,436,206 |
| manhua.zaimanhua.com | Zaimanhua | details/81759 / 1 | 0 | 0 | 15 | 6,646,956 |

**17/17 站点通过（19 次运行，含镜像与 bundle 样本），0 回归。**
原始记录：`raw/regression.jsonl` 与 `raw/downloads.jsonl`（每条含 exit/verify/sha256/entries）。

补充的通过样本：

- 再漫画 `search 火影` → 3 条真实结果 → 章节 1 下载 4 页 541,829 B、sha256 `1d89d99b…`；
  `-b 1-3` bundle 1,719,871 B、11 条目（`Chapter 0001/000.jpg` … `Chapter 0003/002.jpg`）、
  sha256 `45ee11cb…`，两次 `verify-cbz` 均 OK。这条同时验证了**搜索 → 详情 → 章节 → 下载 → 打包**整链。

说明：

- `aurorascans.com` 与 `qimanhwa.com` 的 CBZ 字节数与内容一致，判定为同一后端的镜像；
  统计站点数时只计 `qimanga.com` 一次（见 `site-test-matrix.csv` 的 `MIRRORS` 归并）。
- 条目数与 `verify-cbz` 的 `MinPages=3` 不冲突：`mangataro.org` 第 290 章在源站确实只有 1 页，
  已改用第 76 章（24 页）作为该站的验收样本，并保留“单页章节”这一事实记录。
- `projectsuki.com` 第 51 章只有 3 页，是本轮修复后最小的通过样本，用于防止“只跑大章节”的假验证。

## 执行方式

```bash
# 从已验证记录生成回归计划（去重、只取第一次成功）
python3 - <<'PY'
import json
seen={}
for l in open("docs/site-integration/raw/downloads-2026-11-29.jsonl"):
    r=json.loads(l); d=r["domain"]
    if r["exit"]==0 and r["verify_exit"]==0 and d not in seen: seen[d]=r
for d,r in seen.items(): print(f"{d}\t{r['url']}\t{r['chapter']}")
PY
```

逐条跑完后把结果追加到 `raw/regression.jsonl`。这是后续每一轮修复的强制门禁：
**任何新增站点通过之前，先确认本表仍然 11/11。**

## 未纳入回归的站点

- 82 个原生适配器域名中，21 个本轮识别即失败（403 / DNS / 无适配器匹配），
  不具备回归条件，记录在 `site-errors.csv` 的 E03/E01 行。
- 682 个 Profile 域名全部未启用（`profile.Enabled()` 要求 authorization + verify），
  本轮只有家族 worker 打通后才可能加入回归表。

## L8 独立复跑（2026-11-30，P14 执行轮）

判定比单章回归更严：同一站点、同一作品、同一章节，**不同批次**各下一遍
（不复用旧 CBZ），比较**页名集合与逐页 sha256**；整包字节因 zip 时间戳不稳定
不作比较依据。原始记录见 `raw/regression-p14-2026-11-30.jsonl`。

| 站点 | 页数（两遍） | 页名集合一致 | 差异页 |
|---|---|---|---|
| genzupdates.com | 26 / 26 | 是 | 0 |
| stonescape.xyz | 20 / 20 | 是 | 0 |
| hivetoons.org | 29 / 29 | 是 | 0 |
| mangaread.org | 33 / 33 | 是 | 0 |
| rackusreads.com | 72 / 72 | 是 | 0 |
| violetmanga.com | 60 / 60 | 是 | 0 |
| rokaricomics.com | 8 / 8 | 是 | 0 |

结论：7 个站点达到 **L8**。其余 10 行本轮 L7（bluesolo、guya 两域、kewnscans、
mangalib、mangapark1、renrensm 两域、twbzmg、twmanga）尚未做第二批次，
按 L7 计、不计入 L8。

复跑方法（不读旧 CBZ，比对页面哈希）：

```bash
# 每个站点换一个新的输出目录与 run_id，重跑同一章节
manga-downloader -o /tmp/l8/<site>/run2 -c 1 -C 4 "<series-url>" <chapter>
tools/verify-cbz -min-pages 1 -allow-avif "<run2>/<name>.cbz"
# 逐页比对
python3 tools/site-matrix/compare_runs.py <run1.cbz> <run2.cbz>
```

## L8 独立复跑（2026-11-30，P15 执行轮）

对上轮仍是 L7 的 10 行做第二批次复跑（新目录、新 run_id、不复用旧 CBZ），
用 `tools/site-matrix/compare_runs.py` 比对页名集合与逐页 sha256。
原始记录见 `raw/regression-p15-2026-11-30.jsonl`。

| 站点 | 页数（两遍） | 页名集合一致 | 差异页 |
|---|---|---|---|
| bluesolo.org | 18 / 18 | 是 | 0 |
| guya.moe | 5 / 5 | 是 | 0 |
| guya.cubari.moe | 5 / 5 | 是 | 0 |
| kewnscans.org | 31 / 31 | 是 | 0 |
| mangalib.me | 52 / 52 | 是 | 0 |
| mangapark1.com | 26 / 26 | 是 | 0 |
| twbzmg.com | 9 / 9 | 是 | 0 |
| twmanga.com | 9 / 9 | 是 | 0 |

到这轮为止 **L8 = 15**（上面 8 个 + P14 的 7 个）。

**明确不宣称 L8 的两行**：`renrensm.com` 与 `renrensm.org`。同章 24 页在
`pica.18senlin.xyz` / `picc.18senlin.xyz` 两个 CDN 镜像间随机分发，两遍
分别有 12/24、15/24 页字节不同（解码后像素等价，是 CDN 重编码）。除非引入像素
容差比较——那会把"同图不同编码"也算通过，口径太松——否则只能保持 L7。

## L8 独立复跑（2026-12-01，P16 执行轮）

同一站点用**不同进程、不同批次**再跑一次（不复用旧 CBZ），比对页名集合与逐页
sha256。本轮三个站点两遍产出**整包字节相同**的归档，等价于页级全同。
原始记录见 `raw/regression-p16-20261201.jsonl`。

| 站点 | 页数（两遍） | 页名集合一致 | 差异页 | CBZ sha256（前 12） |
|---|---|---|---|---|
| mangahere.cc | 42 / 42 | 是 | 0 | 90019e38899a |
| manhuaplus.com | 12 / 12 | 是 | 0 | 0c5b9dea2821 |
| komiku.org | 20 / 20 | 是 | 0 | a9cf10d1c458 |

到这轮为止 **L8 = 18**。komiku.org 的第二遍在空的 `XDG_CONFIG_HOME` 下运行，
只执行了文档化的 profiles verify + profiles enable 两步——这是本轮唯一
依赖运行时状态（本地 overlay）才可复现的站点，`docs/profile-overrides.md`
写明了复现命令。

## L8 独立复跑（2026-12-01，P19 执行轮）

本轮没有新增 L8：6 个新 LIVE 都只有一个批次。`flamecomics.xyz` 上一次
被记成 UNREACHABLE，所以它连“旧批次”都没有，谈不上两次独立成功。

| 站点 | 批次 1 | 批次 2 | 结果 |
|---|---|---|---|
| flamecomics.xyz | p19 29 页 | — | 仍 L7 |
| anikiga.com | p19 47 页 | — | 仍 L7 |
| animeshinigami.com | p19 25 页 | — | 仍 L7 |
| beyondtheataraxia.com | p19 21 页（代理） | — | 仍 L7 |
| en-thunderscans.com | p19 26 页 | — | 仍 L7 |
| mgeko.cc | p19 21 页 | 更早的 P13 批次（不同代码版本） | 不计 L8 |

判据不变：两次独立运行、页名集合相同且逐页 sha256 相同才算 L8
（`tools/site-matrix/compare_runs.py`）。

## L8 独立复跑（2026-12-01，P18 执行轮）

本轮把矩阵里 24 个 LIVE 全部在**当前代码**上重跑（22 个由三个并行 Agent
执行，manhuaplus.com 与 komiku.org 已在 P16 于同一代码版本验证过，未重复）。
每个站点至少一章真实下载并通过 `tools/verify-cbz`；有归档 run1 的站点按
页名集合 + 逐页 sha256 比对，整包字节相同则视为页级全同。原始记录见
`raw/regression-2026-12-01.jsonl`。

本轮**首次**拿到第二批次证据、因此升入 L8 的 5 行：

| 站点 | 页数（两遍） | 页名集合一致 | 差异页 | CBZ sha256（前 12） |
|---|---|---|---|---|
| komikstation.org | 57 / 57 | 是 | 0 | 09629e56ef9b |
| madarascans.net | 24 / 24 | 是 | 0 | fb4db50bdb3e |
| mangahot.org | 8 / 8 | 是 | 0 | 34dd88136e1a |
| manhua.zaimanhua.com | 17 / 17 | 是 | 0 | 56635b81250e |
| genztoons.org | 26 / 26 | 是 | 0 | 3f3c6a51dd48 |

`genztoons.org` 是 `genzupdates.com` 现在的规范域名，两者产出的 CBZ 逐字节
相同；原生适配器在 P18 接受新域名后直连即可下载（不再需要代理）。

**仍然不宣称 L8**：`renrensm.com` / `renrensm.org`（两 CDN 镜像随机重编码，
页名相同但字节不同）；`mangaread.org`（本轮只有一个批次——站点按请求的
`Accept` 返回 webp 并重新编码，同一章两次下载字节不同。它的 L8 来自更早
的批次，是历史事实，不代表现在可逐字节复现）。

**本轮回归失败**：`bluesolo.org` 直连与代理都返回 `523`（Cloudflare origin
unreachable）。矩阵保留其 P15 的 L7/L8 证据，但 `latest_result` 明确记为
`blocked @ p18-2026-12-01`，汇总里单列 "LIVE but last attempt failed"。

到这轮为止 **L8 = 23**。
