# MVP 实现报告 / Implementation report

本文只讲**这一轮改了什么代码、为什么改、怎么验证的**。选站过程见 `selection-report.md`，
最终结论见 `final-report.md`，独立审计见 `audit/final-audit.md`。

## 1. 改动范围

四个生产文件，两个新测试文件，其余都是工具与文档：

| 文件 | 行数 | 谁写的 | 作用 |
|---|---:|---|---|
| `downloader/fetch.go` | +14/−2 | Lead | 图片请求补三个 Fetch Metadata 头 |
| `downloader/fetch_accept_test.go` | +47 | Lead | 断言图片请求带齐三个头 |
| `grabber/tcb.go` | +167 | squad-madara-images | 支持 `MANHVA_READER_CONFIG` 阅读器；失败回落原 DOM 路径 |
| `grabber/tcb_manhva_test.go` | 新增 | squad-madara-images | 3 个 fixture/replay 测试 |
| `grabber/plainhtml.go` | 重构 + 1 条目 + 加密阅读器 | squad-plainhtml | 选择器表提为包级；接受"列表转圈"的 Madara；mangadrama 条目 + PBKDF2/AES 解密 |
| `grabber/plainhtml_squad_fixtures_test.go` | 新增 | squad-plainhtml | 6 个 fixture 测试 |

**没有做的事**：没有新增注册项（`grabber/registry.go` 一行未动），没有新增适配器家族，没有改下载引擎的并发/重试/校验逻辑，
没有为了某个站点降低 `verify-cbz` 门槛，没有任何 cookie/token 注入或挑战求解。

## 2. 三处改动的理由

### 2.1 `downloader/fetch.go`：补浏览器加载图片时必发的三个头

mangarama.com.ua 的正文图片 CDN 对"不像浏览器的请求"一律 403。squad 用二分法证明：请求带齐
`Sec-Fetch-Dest: image`、`Sec-Fetch-Mode: no-cors`、`Sec-Fetch-Site: same-site` 时返回 200 `image/webp`；
少任何一个、或全不带，都返回 403；Referer / User-Agent / Accept 无论怎么改都不影响结果。

这三个头是浏览器加载 `<img>` 时的**请求元数据**，描述"这个请求要什么"，不携带身份，也不参与任何挑战。
我们的客户端此前漏发了它们，属于请求保真度缺口，因此在 Lead 独占的共享文件里补上，并加测试钉住。
取舍写在代码注释里：这是全局改动，所以要靠第 4 节的全站 A/B 回归来证明没有副作用。

### 2.2 `grabber/tcb.go`：阅读器把图片放进 JS 配置而不是 DOM

mangarama 的章节页 DOM 里没有任何正文 `<img>`（只有隐藏的 `#wp-manga-current-chap`），
真实图片由 `window.MANHVA_READER_CONFIG` 里 endpoint/postId/token 组成的 REST 响应给出（87 个签名 URL）。
适配器现在读这个配置、调用该 endpoint、校验并编号 URL；配置缺失或调用失败时**原样回落到旧 DOM 路径**，
所以对不使用该插件的 Madara 站点行为不变。

### 2.3 `grabber/plainhtml.go`：两个真实问题 + 一个模板

1. 选择器表从 `Test()` 局部变量提为包级 `var siteSelectors`，顺序与内容不变（见 §3 的机器比对）。
2. 某些 Madara 站点的 `#manga-chapters-holder` 初始只有转圈动画，行数要到 `POST /ajax/chapters` 才有；
   过去的 `Test()` 因为"行数为 0"直接拒绝，于是这类站点落到更靠后的 Tcb 或被判 `Site not recognised`。
   现在只要识别出这个容器、且站点选择器就是 Madara 的 `li.wp-manga-chapter`，就先接受，让 `FetchChapters` 去发那个 POST。
3. mangadrama.com 的选择器条目，以及它真正的阅读器：页面给出 `InitMangaEncryptedChapter` + `decryption_key` 时，
   图片地址是密文，代码走 PBKDF2-HMAC-SHA512(999 次, 32 字节) → AES-CBC → PKCS#7 解出。
   不满足条件时这段代码不会被进入。

## 3. 选择器表重构没有偷改任何既有条目（机器比对）

大段代码被移动位置时，"看起来一样"不算证据。`tools/mvp/sel_compare.py` 把两份源码里的
`[]SiteSelector` 字面量逐字段解析成集合再比对：

```
old table entries: 29
new table entries: 30
ADDED (1):
  Title h1#manga-title / Rows div.chapter-list > div.uk-position-relative:has(a[href*="/chapter-"]) /
  Link a.uk-button[href*="/chapter-"] / Chapter div.uk-flex-none / ChapterTitle div.uk-flex-none /
  Image #chapter-content img
standalone entries in new file: 1 (madaraAjaxSelector)
table selector sets identical (其余 29 条)
```

即：**29 条既有选择器逐字段完全一致，新增的只有 mangadrama 一条**。

## 4. 全站 A/B 回归：改动前后逐字节对比

改动前的二进制（P25.1 收尾的 `d5eb54a` 构建）与改动后的 `/tmp/md-mvp-final`
跑同一批站点、同一章、同一代理，比较整包 sha256。

**PlainHTML 组（7 个站、8 个包）**：

| 站点 | 改前 sha256 | 改后 sha256 | 结果 |
|---|---|---|---|
| mangapill.com（两个 group） | `79c1a1b6…` / `b62ecbb6…` | 同 | 一致 |
| asurascans.com | `fdbcf0d2…` | 同 | 一致 |
| demonicscans.org | `184011f8…` | 同 | 一致 |
| mangakatana.com | `7d20d16f…` | 同 | 一致 |
| natsu.one | `3bbbd62c…` | 同 | 一致 |
| manhwaus.net | `8ff5fa72…` | 同 | 一致 |
| komikindo.click | `67c657a7…` | 同 | 一致 |

**Tcb 组（3 个站，也正是 P25.1 恢复的三个成人 LIVE）**：

| 站点 | 改前 | 改后 |
|---|---|---|
| hentai1.io | `429eee21…` | `429eee21…` |
| nhentaiyaoi.com | `609d6ffc…` | `609d6ffc…` |
| yurionair.top | `cf581e64…` | `cf581e64…` |

11 个归档**逐字节相同**。这同时证明两件事：补图片请求头没有改变任何站点的字节；
`plainhtml.go` 接受"列表转圈"的 Madara 页面之后，并没有把原本属于 Tcb 的站点抢走。
`3asq.online` 在改前改后都是 `exit 1 No chapters found for the specified ranges`（章节号选择问题，与本轮改动无关，未修）。

## 5. 测试

| 命令 | 结果 |
|---|---|
| `gofmt -l content catalog cmd grabber profile downloader` | 无输出 |
| `go vet ./...` | 通过 |
| `CGO_ENABLED=0 go test ./... -count=1` | 全部通过（含新增 11 个测试） |
| `CGO_ENABLED=1 go test -race ./... -count=1` | 见 `final-report.md` §测试 |
| 新增测试 | `TestFetchChapterSendsFetchMetadataHeaders`（1）、`tcb_manhva_test.go`（4）、`plainhtml_squad_fixtures_test.go`（6） |

## 6. 已知残留风险

1. **全局图片头**：如果某个图床对未知请求头敏感（实际极罕见，浏览器一直在发这些头），会受影响。
   回归覆盖了 10 个站点、11 个归档零差异，但不可能穷举。回滚只需删掉 `downloader/fetch.go` 里那三行。
2. **PlainHTML 抢先识别**：`plainhtml` 在 `tcb` 之前注册，接受"转圈"页面意味着理论上少数 Madara 站点会先被 PlainHTML 认领。
   实际风险已被注册顺序抵消：`grabber/site.go` 的两趟识别里 PlainHTML 只在第二趟运行，Tcb 已先判定；
   三个 Tcb 站点的改前/改后归档逐字节相同也印证了这一点。残留的只是"我们自己的假设"层面的不确定性。
3. **mangarama 依赖站点限流**：`-C 2 -r 3` 才稳定，`-C 10` 会被 429。这是站点限制，不是代码缺陷；已写进 `mvp-sites.csv` 的 notes。
4. **hotcabaretscan 的章节标题会漂移**：同一份图片，标题从 `Wild Lilies and Violets` 变成 `The Demon of Vengeance`（站点自身改名），
   归档内文件名随之变化，因此该站的 L8 只对本轮两次运行成立，不保证跨日复现。
5. **加密阅读器只对 mangadrama 验证过**：PBKDF2/AES 路径在别的站点是否同形，未知；不是通用能力。
