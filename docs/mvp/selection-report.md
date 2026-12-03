# MVP 选站报告 / Site selection report

## 摘要

本轮不扩大扫描面，只从仓库已有资产中筛出成本最低、结构最清晰的站点。候选池来自
`docs/site-integration/inventory/site-inventory.csv`（3379 行），其中 1833 行技术状态可用
（`check_status=ok` 且 `excluded_reason` 为空或 `no-adapter-no-profile`）；扣除已在 233 行权威矩阵里的站点，
1680 行从未被测试过。对其中的家族站点与普通站点抽样做首页探测（424 个域名），60 个首页能解析出作品链接，
38 个进入真实 CLI 单章下载，10 个 LIVE。最终 8 个以零代码改动（C0）纳入 MVP。

分类只作为元数据：ADULT 站点与 GENERAL 站点走完全相同的适配与验证流程，
没有任何站点因为 `content_rating=ADULT` 被降权或排除。

## 1. 候选池是怎么来的

| 步骤 | 数量 | 说明 |
|---|---:|---|
| DB websites | 3627 | `MangaResources/database/manga.db`，只读 |
| 库存行 | 3379 | 规范化域名后，含 248 行别名折叠 |
| 技术可用 | 1833 | `check_status=ok` |
| 已进矩阵 | 153 | 233 行矩阵中落在本池的部分 |
| 未测试 | 1680 | 其中 214 行有家族标签，1466 行为 F 类（无适配器） |
| 首页探测 | 424 | 214 家族行 + 每 7 个普通行取 1 |
| 有作品链接 | 60 | 首页正则匹配 `/manga/`、`/comic/`、`/series/`、`/manhwa/`、`/webtoon/` |
| 进入下载 | 38 | 去掉重定向别名与正则噪声后 |

探测分布：200 × 282、503 × 59、403 × 46、连接失败 × 23、500 × 4、523 × 3、404 × 2、401 × 1。
503/403 大量集中在 Cloudflare 后面，本轮按纪律直接放弃，不投入绕过。

被探测剔除的别名（`final_url` 的注册域与请求域不同）：
asurascans.us→mangapark.tv、diamondfansub→zinmanga.art、keikomik→verncomics、
natsu.id→natsu.one、inu-manga.com→inu-manga.net。其中 natsu.one 已经是矩阵里的 LIVE，
所以 natsu.id 不能算新内容源。

## 2. 评分模型

`tools/mvp/score.py`，六个计分维度合计 100：

| 维度 | 权重 | 取值依据 |
|---|---:|---|
| 可达性 accessibility | 25 | 首页状态、是否 Cloudflare/WAF |
| 作品发现 series_discovery | 20 | 首页作品链接的数量与一致性 |
| 图片下载 image_access | 20 | 真实下载出 CBZ 才给满分 |
| 能力复用 adapter_reuse | 15 | 现成适配器 > 家族 Profile > 通用 Madara |
| 结构清晰度 structure | 10 | 单一已知模板 > 混合信号 > 自定义 DOM |
| 维护成本 maintenance | 10 | 声明式 Profile > 结构适配器 > JS 渲染 |

`chapter_discovery` 只作为诊断列输出，不参与计分——`image_access` 已经要求章节链跑通，
两者相加会重复计分并把总分推过 100。同一轮的早期版本确实犯过这个错（出现 118 分），
已在 `tools/mvp/score.py` 修正并重算全部 424 行，最高 98 分。

准入：≥75 选、60–74 备用、<60 不投入。

## 3. 38 个候选的真实结果

| 结果 | 数量 | 站点 |
|---|---:|---|
| LIVE | 10 | flash-manga.net, hotcabaretscan.com, inu-manga.net, xn--l3c0azab5a2gta.com, arbxcomix.com, asialotuss.com, kanzenin.info, toomtam-manga.com, toonhunter.com, natsu.id |
| CHAPTER_404 | 1 | webtoontr.net（Tcb 解析出 `Bölüm 134`，章节 URL 404） |
| CHAPTER_FAIL | 7 | 1668manga.com, mangarama.com.ua, sleepytranslations.com, speed-manga.com, onemanga.info, manga18x.net, manhwatoon.com |
| NO_CHAPTERS | 4 | 108read.com, hentai20.ink, tiraninha.world, truyentranhdammyy.site |

> 注：`NO_CHAPTERS` 里的 108read.com 与 hentai20.ink 是**扫描时的章节范围产物**——扫描用第 1 章，而这两站的第 1 章不存在或编号不同。用真实存在的章节号重跑后两者都 `exit 0`（108read 第 12 章 60 页、hentai20 第 123 章 50 页），见 §5。表中保留原始扫描结果，不做追溯修改。
| UNRECOGNISED | 15 | 其中 starzmanga.net 是 WAF（curl 200 / Go 403），其余无适配器匹配 |
| FAILED | 1 | tsundoku.com.br（exit 3，产出 1–7 页的碎片归档，不满足页数门槛） |

### 为什么是这 8 个

- 8 个站点全部由**同一个**域无关 Madara 适配器 `tcb` 跑通，零代码改动，这就是 C0 的定义。
- 覆盖 5 种语言（英/泰/西/阿/印尼式 punycode 站）、ADULT 4 个、GENERAL 4 个，没有按分类做区别对待。
- 章节图片数量真实：10–53 页，全部 `verify-cbz` exit 0。

### 明确放弃的

| 站点 | 原因 |
|---|---|
| toonhunter.com | 每章确实只有 2 页，`verify-cbz` 以 "only 2 image entries, expected at least 3" 拒绝。降 `-min-pages` 等于降标准，不做；用 inu-manga.net 替换。 |
| natsu.id | 与已 LIVE 的 natsu.one 是同一个站，按纪律不能算新内容源。 |
| tsundoku.com.br | 单章产出 1–2 页，属于站点结构问题（章节即单页），不是我们的 bug。 |
| 15 个 UNRECOGNISED | 无匹配模板，需要新解析器；其中 starzmanga.net 是 WAF，按纪律不绕。 |
| 59 个 503 / 46 个 403 | Cloudflare 等外部阻断，本轮不投入。 |

## 4. 备注：一个被数据库写错的站点

`inu-manga.net` 在库存里是 `check_status=captcha` / `excluded_reason=dead`（S1147），
但本轮真实下载拿到 40 页并打包成功。同一域名的 `inu-manga.com`（S1146）反而是 `ok`。
这与 P25.1 审计发现的 `check_results` 错位同源——**库存状态是下界，不是事实**。
本报告与证据以真实下载为准，并在 `mvp-sites.csv` 的 notes 里写明。

## 5. 选定的 12 个源

| # | 站点 | 分类 | 语言/地区 | 路线 | 来源 |
|---|---|---|---|---|---|
| 1 | flash-manga.net | GENERAL | 泰语 | C0 `tcb` | 本轮真实下载 |
| 2 | hotcabaretscan.com | GENERAL | 葡语 | C0 `tcb` | 本轮真实下载 |
| 3 | inu-manga.net | GENERAL | 英语 | C0 `tcb` | 本轮真实下载（库存写它 captcha/dead，实测可用） |
| 4 | xn--l3c0azab5a2gta.com | GENERAL | 泰语 | C0 `tcb` | 本轮真实下载 |
| 5 | arbxcomix.com | ADULT | 阿拉伯语（RTL） | C0 `tcb` | 本轮真实下载 |
| 6 | asialotuss.com | ADULT | 西班牙语 | C0 `tcb` | 本轮真实下载 |
| 7 | kanzenin.info | ADULT | 印尼语 | C0 `tcb` | 本轮真实下载 |
| 8 | toomtam-manga.com | ADULT | 泰语 | C0 `tcb` | 本轮真实下载 |
| 9 | zaimanhua.com | GENERAL | 中文 | C0 原生适配器复验 | squad-zh-native |
| 10 | twbzmg.com | GENERAL | 中文 | C0 原生适配器（baozimh 镜像） | squad-zh-native |
| 11 | mangadrama.com | GENERAL | 英语 | C2 新增 PlainHTML 选择器 + 加密阅读器 | squad-plainhtml |
| 12 | mangarama.com.ua | GENERAL | 乌克兰语 | C2 `tcb` 的 manhva-reader 路径 + 图片请求头 | squad-madara-images |

12 个源覆盖 8 种语言/文字系统（泰、葡、英、阿、西、印尼、中、乌），ADULT 4 个、GENERAL 8 个，全部保留各自的分类标签，没有因为"能下载"而改标签。

### 验过但没进 MVP 的（附原因）

| 站点 | 证据 | 为什么没进 |
|---|---|---|
| 108read.com | PlainHTML 路线，第 12 章 60 页 exit 0，10,881,165 B | 名额已满，且它与已选站点同属泰译聚合站、同属 PlainHTML 能力范围；能力已由 mangadrama 那条新选择器路径单独证明 |
| hentai20.ink | 第 123 章 50 页 exit 0，实际路由到 `tcb` | 名额已满：`tcb` 能力已被 8 个 C0 站点覆盖，且它的语言/地区与已选站点重复（分类不是取舍依据） |
| renrensm.org | 40 页 exit 0，两次运行 40 个 webp 中 20 个字节不同 | CDN 重新编码导致整包 sha 不稳定，只到 L7；按纪律不为了凑 L8 降低标准，记录为"可用但证据等级 L7" |
| sleepytranslations.com | 章节页是纯文字（`chapter-type-text`），正文零 `<img>` | 站点本身没有图片可下；写选择器也只能拿到 0 页 |
| toonhunter.com | 每章 2 页 | `verify-cbz` 拒绝；降 `-min-pages` 等于降标准 |
| natsu.id | 301 到 natsu.one | 同站不同域名，不能算新内容源 |
| mycomic.com | Cloudflare 403 | 外部阻断，不绕 |

## 6. 这个集合的边界

- 全部 12 个源都只取了**第 1 章**作为证据；章节列表能解析到几十到上百章，但没有逐章验证。
- 4 个 ADULT 源都属公开可访问、无登录/付费/年龄验证墙的站点；分类标签按上游或主机名信号给出，已单独统计，没有转成下载权限。
- 语言覆盖不等于内容质量：泰语站占 3 个，是筛选结果的真实分布，不是刻意凑数。
