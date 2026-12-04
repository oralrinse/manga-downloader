# T2 章节列表与阅读页排查

轮次 `mvp2e-20261204`，起始 HEAD `db2e784`。`unrecognised/triage.csv` 中 `reader` 29 行、`chapter-list` 15 行，共 44 个不同域名。按 CSV 确定范围，原任务所列的 27、14 和「其余 46」与该文件不一致。

## 结果与验收

Windows 执行器调用 WSL 时，枚举发行版和直接启动都返回 `Wsl/.../E_ACCESSDENIED`。`/tmp` 的 Linux 二进制、`identify -list`、Go 测试、双跑和 `verify-cbz` 均受阻。`identify-input.csv` 留有 43 条可用作识别输入的原始记录，`webtoonhentai.org` 的 pentest 样本另列在下表。当前 `identify` 的实现只报告适配器匹配结果，章节数和图片数需用下载器另测。

新增两条 PlainHTML 配置。HTML 静态核验分别得到 `hentaimanga.me` 的 15 条章节链接与第 1 章的 10 张长条图，以及 `fliptru.com.br` 的 10 条章节链接与第 1 章的 25 个图片元素。Fliptru 的配置排除出现 `#chapters-load-more` 的系列页，插入该控件后静态匹配为零。两处仍需真实下载验收。

| 验收项 | 结果 |
| --- | --- |
| 新增 L8 / L7 / 入库 | 0 / 0 / 0 |
| 矩阵 | 基线 279 行，`matrix_check.py` 通过，保留两项既有提示 |
| 台账 | `ledger.py` 成功生成 3,379 行，基线无内容差异 |
| `report_numbers.py` | 基线运行成功，仍为上一轮 `mvp2c-20261203` |
| `build_all.py` / `verify_claims.py` | 基线在隔离输出目录重建并通过断言 |
| `make_sums.py --check` | Windows 直接运行无法解析 41 条 `/mnt/h` 路径。将路径映射到 `H:/` 后，既有清单 767 项逐条哈希全符 |
| Go 构建、测试和验包 | WSL 访问受阻 |

`http.jsonl` 记录代理 GET 原始系列 URL 时的状态、候选链接及 DOM 命中。`followup.jsonl` 和 `readers-extra.jsonl` 记录纠正 URL 与补抓的阅读页。`raw/` 留有 19 份阅读页 HTTP 响应体，均与日志中的 SHA-256 匹配，并受仓库现有忽略规则覆盖。HTTP 200、DOM 图片元素数量和历史日志只用于分类。当前矩阵和台账没有 T2 晋级记录。

## 逐站分类

| 域名 | 桶 | 结论 | 依据 |
| --- | --- | --- | --- |
| allmanga.to | reader | 样本失效 | 输入是 `.js` 资源，带与不带尾斜杠均返回 404，需重取系列 URL。 |
| artlapsa.com | chapter-list | 需新能力 | 系列有 8 个 `/read/` 章节，阅读器使用 Livewire。快照声明 35 页、允许读，HTML 图片为页面资产。 |
| comicaso.co | reader | 墙 | 去掉系列 URL 尾斜杠后目录可读。阅读页 HTTP 200，响应为人机验证模板。 |
| comichubfree.com | reader | 样本失效 | 台账样本以 `.jpg` 结尾，带与不带尾斜杠均为 404。 |
| comiz.net | chapter-list | 需新能力 | 样本只有 58、59 两章，原扫描请求第 1 章。第 58 章以 20 个 `canvas[data-src]` 承载阅读器。 |
| copy3000.com | reader | 样本失效 | 现有系列 URL 404。旧记录另有客户端渲染限制，需有效样本确认。 |
| copy4000.com | reader | 样本失效 | 现有系列 URL 404。 |
| copy5000.com | reader | 样本失效 | 现有系列 URL 404。 |
| crotpedia.net | reader | 样本失效 | 所选系列带与不带尾斜杠均为 404。历史 Themesia 标记不足以确认现站模板。 |
| darthsanddroids.net | reader | 样本失效 | `.aspx` URL 去掉尾斜杠仍为 404，需重取入口。 |
| doujinshell.net | reader | 连接受阻 | 系列页现测 408，旧 Madara AJAX 请求也记录 408。 |
| fliptru.com.br | reader | 可修，已加配置 | 无尾斜杠系列页 200，10 条静态章节；第 1 章 25 张页图。分页系列需要单独补能力。 |
| hentai20.lol | chapter-list | 可用目录，CDN 失败 | HTML 有 123 条章节链接与 344 个阅读区图片元素，历史失败为图片 CDN 500。 |
| hentaimanga.me | chapter-list | 可修，已加配置 | `ol#chapter-list` 命中 15 章，第 1 章阅读区有 10 张长条图；旧选择器匹配章行但读错图片容器。 |
| houbunsha.co.jp | reader | 样本为出版目录 | 去尾斜杠后的 `index.html` 是出版社新刊目录，需另找公开阅读入口。 |
| ikanhm.top | chapter-list | 镜像候选，换样本 | 15 条 `/chapter/` 链接，旧扫描跳至同一 JJMHW CDN 并遇到占位图。当前原生适配器未枚举该域。 |
| ikanmh.cc | chapter-list | 镜像候选，换样本 | 同一 JJMHW 书目、章号及历史 CDN 占位图错误。当前原生适配器未枚举该域。 |
| jjaptoon008.com | reader | 连接受阻 | 当前读超时，旧记录 HTTP 522。 |
| jjmh.cc | chapter-list | 镜像候选，换样本 | 同一 JJMHW 书目、章号及历史 CDN 占位图错误。当前原生适配器未枚举该域。 |
| jjmhw.cc | chapter-list | 已有 L8，样本有缺陷 | canonical 台账已有 L8。当前样本有 15 章，阅读页返回 200；旧扫描拒绝其中的均色占位图。 |
| jjmhw2.top | chapter-list | 原生镜像，换样本 | 已枚举在 JJMHW 适配器。系列有 15 章，旧扫描遇到均色占位图。 |
| kalango.org | reader | 样本失效 | 系列带与不带尾斜杠均为 404，旧 sweep 也发现首页陈旧系列入口。 |
| kitsunedawn.com | reader | 需新能力 | 与 Art Lapsa 同类 Livewire 阅读页，快照声明 25 页、允许读。旧扫描抓到了 SVG 图标。 |
| kuragebunch.com | reader | 样本失效 | 原路径为 404，无尾斜杠形式重定向至 `/series/kuragebunch`。需重取具体作品入口。 |
| laviniafansub.my | reader | 需核实 AJAX 与阅读页 | 系列 HTML 有 Madara 空 holder，旧记录仅产出 1 张图，页数证据不足。 |
| laviniafansub.shop | reader | 输入复用，需独立样本 | 此行 CSV 的 URL 指向 `.my`，当前 HTTP 探测仅确认 `.my` 页面。 |
| manga-gai.net | reader | 样本为目录 | HTTPS 返回非 TLS 响应，HTTP 无尾斜杠版可读，为漫画街原创漫画目录。 |
| mangamura.me | chapter-list | 需新能力 | URI 编码后系列可读，日文列表有章号；第 1 章只有两个页面资产图并加载 `read.min.js`。 |
| manhwabuddy.com | chapter-list | 可用目录，CDN 失败 | 50 条章节链接、第 1 章阅读区 68 个图片元素，旧扫描记录图片 CDN 500。 |
| mundomanhwa.com | reader | 可修，重复章号 | `chapter-1/` 和带作品名的 `capitulo-1/` 同列。前者只命中站标图，后者实有 18 个 `data-src`，现有 Tcb 选择器可覆盖后者。需要查明重复链接语义再改。 |
| mxs12.cc | chapter-list | 镜像候选，换样本 | 同一 JJMHW 书目、章号及历史 CDN 占位图错误。当前原生适配器未枚举该域。 |
| mxshm.top | chapter-list | 原生镜像，换样本 | 已枚举在 JJMHW 适配器。系列有 15 章，旧扫描遇到均色占位图。 |
| noxsubs.net | reader | 需核实阅读数据 | `#readerarea` 空，正文两张是 SVG 占位图及其 fallback。旧记录只有两张图。 |
| ohjoysextoy.com | reader | 样本失效 | `favorites` 带与不带尾斜杠均为 404，需重取真实漫画入口。 |
| onemanga.info | reader | 样本失效 | 所选系列带与不带尾斜杠都为 404。 |
| outcatscans.net | reader | 墙 | 阅读容器没有页图，正文明确要求账号角色。 |
| readmanga18.com | chapter-list | 可用目录，CDN 失败 | `#chapterlist` 命中 37 条，第 1 章返回 200，历史失败为图片 CDN 404。 |
| tiraninha.world | chapter-list | 需新能力 | 系列有 12 条静态 Madara 章节行，目录还暴露第 66 章入口。第 1 章是空的自定义阅读容器，需核实目录分页和公开阅读数据。 |
| tonizu.top | reader | 墙 | 阅读区只含一张提示图，正文明确要求审核通过的会员资格。 |
| toonhunter.com | reader | 需复核真实短章 | `ts_reader.run` 有 `images`，现有 PlainHTML 已有同类提取逻辑。旧记录真实页数为 2，未达入库门槛。 |
| umimanga.com | reader | 停更线索不足，样本为演示页 | 阅读 URL 返回 200，但正文明确说明为 DEMO，列出仅有的四个页面。 |
| webnewtype.com | reader | 样本失效 | 原系列 URL 为 404，无尾斜杠版本重定向到 HTTP 原路径。 |
| webtoonhentai.org | reader | 输入需核实 | 样本路径标为 pentest，未请求该样本，旧台账为 500。 |
| webtoontr.net | reader | 阅读链接失效 | 目录有 Madara 章行，当前选中的 `bolum-108/` 与历史抽到的侧篇链接分别返回 404。 |
