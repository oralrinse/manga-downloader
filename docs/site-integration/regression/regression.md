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
for l in open("docs/site-integration/raw/downloads.jsonl"):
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
