# M2.0 抽样 pilot 报告（2026-11-30）

决策门 G2 的输入：用现有 Profile 运行时对 20 个真实可达的 profile 站点跑完整验证链，
测量"泛化解析"到底能覆盖多少站点。

## 1. 方法

1. 取 `profiles list --json` 的 682 个 profile，按族分层等距抽样 90 个候选
   （madara 40 / mangareader 25 / mangathemesia 15 / foolslide 10）。
2. 全部经 `-x http://127.0.0.1:10808` 拉首页（Chrome 141 UA，15 s 超时），
   记录 `200` 且 body > 20 KB 为"站点可达"：**38/90 可达**。
3. 按配额取前 10/5/3/2 个可达 profile，从首页发现一个系列链接。
4. 对每个 profile 跑：
   `md profiles verify --id <id> --url <series> --proxy http://127.0.0.1:10808 --chapters 1 --images 2 --evidence <path> --json`
   （本轮给 verify 新增了 `--proxy`；此前只能直连，会把网络封锁误判成解析失败。）
5. 判定只认 evidence JSON：必须解析出标题、章节数、某章真实页列表并下载 ≥1 张真实图片。

原始记录：`/home/larva/pilot/results.jsonl`（20 行）。

## 2. 结果

**通过 4 / 20 = 20%。**

| profile | 族 | 结果 | 证据 |
|---|---|---:|---:|
| auto-madara-hotcabaretscan.com | madara | PASS | 35 章 / 21 页 / 2 图 |
| auto-madara-manhuaplus.com | madara | PASS | 1000 章 / 12 页 / 2 图 |
| auto-mangathemesia-arabtaku.com | mangathemesia | PASS | 1 章 / 19 页 / 2 图 |
| auto-mangathemesia-athreascans.com | mangathemesia | PASS | 3 章 / 3 页 / 2 图 |
| auto-madara-arhentai.net | madara | 首页无系列链接 | — |
| auto-madara-haremscann.es | madara | 首页无系列链接 | — |
| auto-madara-mangalivre.net | madara | 首页无系列链接 | — |
| auto-mangareader-en-thunderscans.com | mangareader | 首页无系列链接 | — |
| auto-madara-azoramoon.com | madara | 域名不在 profile 域内 | 发现的链接是 `storage.azorafly.com` 的封面图 |
| auto-mangareader-isekaikomik.com | mangareader | 域名不在 profile 域内 | 系列页在 `ch1.isekaikomik.site` |
| auto-madara-cartoonporn.to | madara | 章列表为空 | — |
| auto-madara-gdscans.com | madara | 章列表为空 | — |
| auto-madara-ksgroupscans.com | madara | 章列表为空 | — |
| auto-madara-marmota.me | madara | 章列表为空 | — |
| auto-mangareader-adonisfansub.com | mangareader | 章列表为空 | — |
| auto-mangareader-lavascans.com | mangareader | 章列表为空 | — |
| auto-mangareader-nightsup.net | mangareader | 章列表为空 | — |
| auto-mangathemesia-108read.com | mangathemesia | 章列表为空 | — |
| auto-foolslide-deathtollscans.net | foolslide | 章列表为空 | — |
| auto-foolslide-juinjutsureader.ovh | foolslide | 章列表为空 | — |

分族：madara 2/10、mangathemesia 2/3、mangareader 0/5、foolslide 0/2。

## 3. 失败归因（逐类实测）

| 桶 | 数量 | 实测证据 |
|---|---:|---|
| 首页无系列链接（发现失败） | 4 | 4 个首页均 200 且 >20 KB，但没有 `/manga/`、`/series/` 形态的详情页链接；属 DOM/路由差异，不是网络 |
| 系列页域名迁移 | 2 | azoramoon 的详情页在 `storage.azorafly.com`；isekaikomik 的系列页在 `ch1.isekaikomik.site`；verify 的域名锁直接拒绝 |
| 章列表选择器不匹配 | 10 | 见下 |

章列表不匹配不是"页面没章节"，而是主题改版：

- `gdscans.com/manga/zenryaku/`：0 个 `li.wp-manga-chapter`；页面有 `postid-919` 与 `manga_id:"919"`。
  试 `/manga/<slug>/ajax/chapters` 返回的是完整系列页（86,913 B），不是章节片段；
  试 `POST wp-admin/admin-ajax.php action=manga_get_chapters&manga=919` 返回 **HTTP 400**。
- `cartoonporn.to/series/pokemon/`：0 个 `li.wp-manga-chapter`，但有 22 条 chapter 链接。
- `lavascans.com/manga/...`：0 个 `li.wp-manga-chapter`，但有 71 条 chapter 链接。

也就是说：**页面上明明有章节链接，只是不再用 Madara 默认的 `li.wp-manga-chapter` 结构。**
十个失败站没能在不再逆向单站 API 的前提下统一解析。

## 4. 对 G2 的判定

- 门槛：抽样解析成功率 ≥ 60%，单站成本 ≤ 0.5 pd。
- 实测：**20%（4/20）**，且 madara 族只有 2/10。
- 结论：**G2 不通过**。按 `docs/remaining-plan.md` 的约定，M2 全量激活 682 个 profile 的路线关闭，
  M3（Legado 规则转换）同样关闭——它依赖的就是同一批 profile 数据。

补充说明（避免误读）：

1. 这是"现有泛化运行时"的实测，不是"M2 做完之后"的预测；但 10 个失败里没有一个是缺少
   "一个通用能力"能同时救回的——它们是 10 个各自改版的主题，正是 M2 想用族规范消除的差异。
2. 4 个"首页无系列链接"可以在 ~0.1 pd/站的发现逻辑里补，但补完也只到 8/20 = 40%，仍低于 60%。
3. 2 个域名迁移可以改 profile 的 domains，但站点随时会再迁。
4. 抽样只覆盖"可达站点"；90 个候选里 52 个连首页都不可达，说明 profile 库本身的时效性也差。

## 5. 决策与后续

- 不再推进 M2/M3；不启用 682 个 profile。
- 保留已验证的 4 个 profile（它们在注册表里本来就已启用），以及 `profiles verify/enable/disable` 工具链。
- 主线转为 native + H1：对 54 个已启用适配器做定期复验（H1 变更检测），把"已验证"维持在真值上。
- kencomics 仍等 WAF 解除后补真机 CBZ（W1，0.25 pd）。
- Baozimh cookie spike（W7）不做：twbzmg/twmanga 经代理已可直接下载，cookie 方案没有证据支撑。

## 6. 命令与复现

```bash
# 抽样脚本（本次使用）
python3 /mnt/c/Users/larva/AppData/Local/Temp/pilot.py

# 单站复现
md profiles verify --id auto-madara-hotcabaretscan.com \
  --url https://hotcabaretscan.com/manga/wild-lilies-and-violets/ \
  --proxy http://127.0.0.1:10808 --chapters 1 --images 2 \
  --evidence /tmp/ev/hotcabaret.json --json
```
