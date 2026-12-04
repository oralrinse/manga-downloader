# 支持的网站列表

该项目支持的漫画/漫画站汇总，按抓取机制分组。来源：`grabber/` 包（`site.go` 注册顺序、`plainhtml.go` 选择器、`plainhtmlbrowser.go` 浏览器域名表及各站点专属 grabber）。

> 说明：
> - **🔒 浏览器** = 该站位于 Cloudflare 或其他反爬后，需要本地 Chrome 渲染（通常还需 `--browser-visible`）。
> - 带「前 xxx」表示站点更名/换域名，旧域名通常已失效，匹配时以新域名为准。

## 站点专属 grabber（独立抓取逻辑）

> 本表是人工维护的说明；`manga-downloader sites` 才是权威目录，它由验证矩阵生成，带内容分级、语言、搜索/下载能力与证据等级。

| 域名 | 对应文件 | 备注 |
| --- | --- | --- |
| inmanga.com | `inmanga.go` | 西语站，API 驱动 |
| mangadex.org | `mangadex.go` | MangaDex，API 驱动，多语言 |
| mangabats.com | `mangabats.go` | 前 mangabat.com |
| mangafire.to | `mangafire.go` | 🔒 React SPA，需浏览器截获签名 API |
| fanfox.net | `fanfox.go` | Manga Fox，P.A.C.K.E.R. JS 反混淆，需 isAdult cookie |
| baozimh.com / twmanga.com / cn.bzmgcn.com / twbzmg.com | `baozimh.go` | 包子漫画，按访问 IP 分流简/繁体，同一套选择器。品牌域 2026-11 起对 Go/curl 回 gatekeeper PoW（`/__gatekeeper_challenge/`「正在验证浏览器」），需 `-x` 挂代理或直接用内容主站 twbzmg.com |
| renrensm.org | `renrensm.go` | 人人涩漫，中文「第N话/第N章」编号，读者页 `img.lazyload[data-original]`，图片在 18senlin.xyz CDN，JPEG/WebP 轮换 |
| mycomic.com | `mycomic.go` | 我的漫畫，系列页自己的章节表 = 唯一 Alpine `chapters:[{id,title}]` JSON（其余 `<a>` 是跨站「最新更新」噪音）；读者页 `img[x-ref=page-N]`，图在 biccam.com CDN 需 mycomic.com Referer |
| jjmhw.cc / jjmhw2.top / mxshm.top / mxs12.cc / ikanhm.top | `jjmhw.go` | 久久漫畫，系列 `/book/<id>`、章节 `/chapter/<id>`，图在 `www.jjmhw13.one`；五个域名同一内容源（同一 CBZ sha256，已记为 MIRROR），内联广告条自动剔除 |
| manwauu.cc / manwadz.cc / manwali.cc / mwuu.cc / manwari.cc | `manwa.go` | 漫蛙 MANWA，公开 JSON API（`page`/`page_size`/`image_source`），响应 AES-256-CBC 解密后为 WebP；章节表带 `isVip`，付费章不做绕过 |
| manhua.zaimanhua.com / www.zaimanhua.com | `zaimanhua.go` | 再漫画，Nuxt 薄壳走开放 JSON API `v4api.zaimanhua.com`（detail 带回整组章节表、chapter/detail 返回 `page_url`），图在 images.zaimanhua.com |
| webtoonoku.org | `webtoonoku.go` | OkuToon，静态目录（单系列 3,839 个 `a.chapter-box`），读者页图在两家 CDN（JPEG + WebP），无 referer/cookie 限制 |
| tonarinoyj.jp | `tonarinoyj.go` | となりのヤングジャンプ，**没有系列 HTML 页**（`/series/{id}` 全 404）：目录靠静态 `/episode/{id}.json` 的 `prevReadableProductUri` 前向链回溯，用 `/rss/series/{id}` 播种；每章一次 JSON，318 话实测 285s，短篇 1–2 次请求 |
| readfairytail.com / read7deadlysins.com / readjujutsukaisen.com / readkingdom.com | `readfairy.go` | 同一 WordPress 网络，四个域名一套适配器。`Test()` 认**请求域名**（apex 会 301 到 `ww*`），章节表限定 `div.bg-bg-secondary` 行（Kingdom 有 938 条锚点，其中一条是 "History Spoilers" 导航，已排除），标题取 `h1.my-3`（首个 `<h1>` 是横幅），小数话 `chapter-082-5` 解析为 82.5；CDN 需 Referer，引擎本来就发 |
| w85.thetowerofgod.com / w14.maid-sama.com | `plainhtml.go`（新增选择器项） | 单系列 WordPress 网络：首页即系列页，章节在 `#Chapters_List`，图在 `div.entry-content`。w85 读者页 113 个 `lazy_placeholder.gif` 双份（`data-src` 是真图、`<noscript>` 是副本），w14 用纯 `src`；新增 `isLazyPlaceholderSrc` 让 `data-src` 优先。`w22…`（只列 259 章中的 102 章）与 `w5…`（另一套模板）**未**纳入，避免静默截断目录 |
| weebcentral.com | `weebcentral.go` | HTMX 站点 |
| leercapitulo.co | `leercapitulo.go` | 西语聚合站，🔒 需浏览器 + localStorage 开关 |
| mangak.io | `mangak.go` | mangabuddy 更名，Next.js，解析 `__NEXT_DATA__` |
| mgeko.cc | `mgeko.go` | 列表仅展示最近 ~50 话 |
| mangapark.page | `mangapark.go` | 同时匹配 mangapark.to（原域名返回 522） |
| guya.moe / guya.cubari.moe / danke.moe | `guya.go` | Guya/Cubari/Danke 阅读器 |
| atsu.moe | `atsumaru.go` | Atsumaru，React SPA + 开放 JSON API，AVIF 图片 |
| vortexscans.org | `vortexscans.go` | |
| bigsolo.org | `bigsolo.go` | 法文聚合站，章节图在 imgchest.com |
| fmteam.fr | `fmteam.go` | 法文站，Vue SPA |
| genzupdates.com | `genztoon.go` | Genz Toon |
| kaynscan.org | `kaynscan.go` | Astro 站点 |
| en-hijala.com | `hijala.go` | 开放 JSON API |
| mangaball.net | `mangaball.go` | JSON chapters API |
| mangataro.org | `mangataro.go` | |
| mangtto.com / mangitto.com | `mangitto.go` | |
| mangalib.me | `mangalib.go` | 俄语站，DDoS-Guard 后，走 api2.mangalib.me |
| mangadenizi.net | `mangadenizi.go` | 土耳其站，读者图平铺打乱（tiled-v1）需还原 |
| roliascan.com | `roliascan.go` | WordPress mangapeak 主题 |
| team-shadowi.com | `teamshadowi.go` | 法文站 |
| taiyo.moe | `taiyo.go` | 葡萄牙语站，Next.js |
| stonescape.xyz | `stonescape.go` | Vue SPA |
| utoon.us | `utoon.go` | WordPress mangaverse 主题（前 utoon.net 已挂） |
| comix.to | `comix.go` | 🔒 虚拟滚动阅读器，需浏览器滚动加载 |
| mkissa.to | `mkissa.go` | 🔒 SvelteKit + GraphQL，读者路由需应用内点按 |
| mangahere.cc | `mangahere.go` | P.A.C.K.E.R. JS 反混淆 |
| flamecomics.xyz | `flamecomics.go` | Next.js SSR |
| qimanga.com / qimanhwa.com / aurorascans.com | `qimanga.go` | 三个域名 301 同后端 |
| bluesolo.org | `bluesolo.go` | Vue SPA，走开放 API |
| luacomic.org | `luascans.go` | Next.js |
| projectsuki.com | `projectsuki.go` | |
| jestful.net | `jestful.go` | |
| Keyoapp 系（14 域名：4uscans.com、agrcomics.com、anteikuscan.fr、arvencomics.com、astrames.fr、edscanlation.fr、ezmanga.org、kenscans.com、kewnscans.org、laidbackscans.org、necroscans.com、reaper-scans.fr、rezoscans.com、starboundscans.com） | `keyoapp.go` | P11 新增。单页章节 + `#pages > img[uid]`；真实图 host 从脚本 `realUrl` 提取后拼 `/uploads/<uid>`。**注：2026-11-29 探测这 14 个域名全部停站/易主/改版，当前真实站点可用数为 0**，仅有 fixture 证据 |
| **任意 Madara WordPress 站** | `tcb.go` | 域名无关，自动匹配 `{base}/manga/{slug}/ajax/chapters` + `div.reading-content img`。已知实例：lhtranslation.net、mangalivre.to、mangasushi.org 等 |

| Tcb 章节分页（Madara 声明 JSON 接口） | `tcb.go` | 当两条 DOM 路径都取不到章节、但页面自证是 Madara 时，读取 `window.getChaptersUrl` 并逐页走 JSON 接口（每页 10 行），页数/页码/行数/重复 slug 任一不一致即拒绝。已用 `clanmanhwa.com` 验证：45 章、95 页，归档与早期 overlay 补丁构建逐字节相同（`8516573f6bcf…`） |
| nextflight 系（20 域名：asuratoons.info、astramanga.org、katamanga.com、kawaiimanga.org、mangamori.dev、monomanga.com.tr、nexusscanlation.com、nuviatoon.org、oremanga.net、philiascans.org、platinumlilyscan.com、punkrecordz.com、renascans.net、revivalscans.com、rocksmanga.com、silentquill.net、toon-hub.com、toongrab.com、yaoflix.fit、yurinekoz.com） | `nextflight.go` | 一适配器覆盖 Next.js Flight 载荷里的五种章节键（`chapters`、`initialChapters`、`episodes`、`capitulos`、`hasPart`），支持数字字符串、小数点与 id 模板，跳过 RSC 引用；显式截断标记直接报错。已验证 6 站 L8；本章节表只覆盖能从载荷里拿到完整列表且读者页可解析的站点 |
## PlainHTML（通用 CSS 选择器抓取，纯 HTTP）

来自 `grabber/plainhtml.go` 的 `SiteSelector` 列表：

- tcbonepiecechapters.com（前 tcbscans.com）
- asurascans.com（前 asuratoon.com）
- sanascans.com
- zonatmo.org（前 zonatmo.com，TuMangaOnline）
- mangapill.com
- demonicscans.org
- mangakatana.com
- rawkuma.net（日文生肉）
- dynasty-scans.com
- mangaread.org
- manhuaplus.com
- silentquill.net（Armageddon Scanlation）
- lagoonscans.com
- rokaricomics.com
- violetscans.org
- witchscans.com
- hivetoons.org（VoidScans/HiveToons）
- templetoons.com（Temple Scan）
- furyosociety.com（法文，FoOlSlide）
- reader.deathtollscans.net（FoOlSlide 阅读器）
- elftoon.com
- asmotoon.com（Asmodeus Scans）
- madarascans.com / madarascans.org
- ritharscans.com
- writerscans.com（Writers' Scans）
- mistscans.com（前 Arven Scans 成员）
- en-thunderscans.com

> 注：部分此类站点（mangastream/themesia 主题，如 witchscans、rokari 等）会把最新话放到金币付费墙后，测试时用较早的免费章节。

## PlainHTMLBrowser（浏览器渲染 + 域名匹配）

来自 `grabber/plainhtmlbrowser.go` 的 `BrowserSiteSelector` 列表，🔒 多数在 Cloudflare 后：

- toongod.org
- dragontea.ink
- manhuaus.com
- toonily.com
- setsuscans.com
- kappabeast.com
- sushiscan.net（法文）
- drakecomic.org（Drake Scans）
- mangakakalot.gg
- natomanga.com
- mangahub.io
- manhuatop.org

## 曾评估但暂不支持（含证据，避免重复调查）

| 站点 | 阻断原因 |
| --- | --- |
| komiic.com / komiic.cc | Vue SPA + GraphQL（`POST /api/query`）。匿名仅能取元数据；页面图片 `/api/image/{kid}` 匿名返回 400 `www-authenticate: JWT realm=prod zone`，需登录 `komiic-access-token` cookie（经 `/auth/refresh` 续期）——登录墙 |
| m.g-mh.org（G社漫畫） | 章节/章节信息为纯 JSON（`v2.apikk.top/api/v2/...`），但每话图片 URL 藏在**客户端混淆解码器**（`/assets/runtime/chapter-decoder.js`，obfuscator.io + `location.hostname` 白名单防离线复用）里，`images` 字符串须在浏览器内 `window.__cimg.r()` 解码后才得到 `{order,url}` 再拼 `6wm.top` 主机——纯 Go 不可复现，逐话浏览器收割过重 |
| www.vomicmh.com | 系列页 SSR 可列章节，但读者 `/chapter/...` 是登录墙（实测「请先登录」，10KB 空壳、0 SSR 图） |
| www.copy3000.com | 拷贝漫画克隆引擎；读者数据 `comic_content_pass` = webpack + 客户端 AES 解密；且境内直连 000、仅代理 200——客户端 AES + 代理双墙 |
| manhuagui.com / dashumanhua.com | 读者页 200 但**零个 `<img>`**（manhuagui 6,675 B），页面只有 `window["\x65\x76\x61\x6c"](…)` 打包加载器与 `icon_loading.gif` 占位——需在浏览器内执行 JS 才能拼出图址，纯 Go 不可复现 |
| hentaireader.org | `#readerarea` 在 200 响应里是空的，画廊由混淆的 `reader-blob.js` 生成；CSS 背景图路径（`.page_speed_NNN` → `library/<id>/<sha>.webp`）虽然可推导，但现有 `SiteSelector` 没有读 CSS 背景的能力，没有为它加浏览器运行时 |
| pie.co.jp | WordPress 静态页，但 48 个"章节"全部外链到 `yondemill.jp/contents/…?view=1` 与 Amazon——没有可下载的免费目录 |
| matogrosso.jp | 站点已停止更新（首页即「サイト更新停止のご案内」），全部链接跳往 comic-porta.com / eastpress.co.jp |
