# P12H 独立安全复核：P11 安全修复的再验证

- 审计角色：独立只读安全审计（P12H），不复用 P11 的测试断言，全部结论来自本地可复现实验。
- 仓库：`H:\PersonalComputerSoftware\Code\repository\manga-downloader`（WSL 路径 `/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader`）
- 基线：`git rev-parse HEAD` = `35fbfa8`，工作区含 P11 未提交改动（`git diff --stat` 显示 16 files changed, 1421 insertions(+), 1016 deletions(-)），本报告针对该工作区状态。
- 工具链：`go version go1.26.5 linux/amd64`（`/home/larva/.local/go/bin/go`），Windows 无 Go，全部命令经 `wsl -e bash -lc` 执行。
- 实验方式：`cp -a` 到 `/tmp/p12h/repo`，在副本中新增一次性测试（`*_audit_p12h_test.go`）与独立 CLI 构建（`/tmp/p12h/md`）；真实仓库除本文件外未新增/修改任何文件（`git status --porcelain -- docs/` 仅显示 `?? docs/`）。
- 实验资产：`C:\Users\larva\AppData\Local\Temp\p12h\`（审计测试源码、fixture 服务器脚本、信号测试脚本）。
- 未对任何第三方服务器发起请求；所有实验均为 localhost 监听、本地 DNS 桩、本地 HTTP 服务。

## 0. 结论摘要（先看这里）

| 控制项 | P11 主张 | P12H 结论 | 等级 |
|---|---|---|---|
| A24 DNS-rebinding TOCTOU（解析一次并钉死 IP） | 已修复 | **VERIFIED**（DNS 桩证明只解析 1 次、拨号使用已校验 IP） | — |
| A24 重定向再校验（scheme/host/私网 IP） | 已修复 | **VERIFIED**（公网源→回环/私网/凭据/非 http 全部拒绝） | — |
| A24 初始图片 URL 的主机校验 | 报告未单独主张 | **FAILED**：页面 HTML 里写死的字面量回环 IP 被直接下载 | **P1** |
| A24 会话 Cookie 域作用域 | 报告未涉及 | **FAILED**：任意 `Domain=com` 被接受并向所有 `.com` 主机回放 | **P2** |
| A26 POST 搜索翻页 | 已修复 | **VERIFIED**（page>1 返回显式错误，不重复请求 page 1） | — |
| A27 SIGINT 中断下载、不产出半个 CBZ、退出码 130 | 已修复 | **VERIFIED**（实测 exit 130，输出目录为空） | — |
| A27 原子发布（同目录 temp + link/rename、不覆盖） | 已修复 | **VERIFIED**（已有目标文件保持原字节，无 `.part` 残留） | — |
| A27 最终 bundle 打包窗口内的 SIGINT | 报告未区分 | **PARTIAL/FAILED**：此窗口 Ctrl+C 完全无效，进程最终 exit 0 | **P3** |
| ZIP 路径穿越（`../`、绝对路径、反斜杠） | 已修复 | **VERIFIED**（全部拒绝） | — |
| ZIP 盘符 / NUL 条目名 | 未主张 | 可写出但 CLI 路径不可达（潜伏缺陷） | **P3** |
| 文件名控制字符 / 结尾点号 | 已修复 | **VERIFIED** | — |
| 文件名 Windows 保留名 / 零宽字符 / 超长 | 未主张 | 未处理（可用性/欺骗风险） | **P3** |
| 公共后缀 / 可注册域处理 | 报告称"org.es 后缀 bug 已修" | **FAILED**：`co.uk` 被当作合法 profile 域，匹配全部 `.co.uk` | **P3** |
| 不可信 profile 的 SSRF / 本地文件 / 代码执行 | 已修复（`allow_private_hosts` 闸门） | 运行时闸门 **VERIFIED**；闸门本身仅靠 JSON 自述状态（P3） | **P3** |
| profile store / catalog 数据竞争 | 未主张 | **VERIFIED**：`-race` 无竞争 | — |

**唯一必须在本轮修掉的问题：A24 字面量回环 IP 的 SSRF（P1）。** P11 在 `http/dial.go:24-26` 的注释里明确把"字面量回环放行"作为设计决定（为了 httptest/本地 fixture），但没有意识到攻击者页面可以在 HTML 里写死 `http://127.0.0.1:PORT/...`，从而让下载器把本机服务的内容写进 CBZ。P11 报告全文没有出现 `127.0.0.1` 或 Cookie 域注入的任何讨论。

## 1. A24：DNS-rebinding / TOCTOU 与 SSRF

### 1.1 逐条回答审计要求（代码 + 实验交叉验证）

| 要求 | 结论 | 依据 |
|---|---|---|
| 域名只解析一次并钉死 IP 再拨号？ | 是 | `http/dial.go:41-62`：`LookupIPAddr` 一次，逐候选跳过 `blockedIP`，`dialer.DialContext(ctx, network, net.JoinHostPort(candidate.IP.String(), port))`。DNS 桩实验 `aQueries=1`，第二次应答（127.0.0.1）从未被使用。 |
| TLS SNI / `ServerName` 仍是原主机名？ | 是（代码级） | `http/proxy.go:50` 只设置 `tr.DialContext`，未设置 `TLSClientConfig`/`ServerName`；`http/request.go:120` 用原始 URL 建请求，未改写 `Host`。全仓库 grep 无 `InsecureSkipVerify`、无 `TLSClientConfig`。**未做 TLS 实测，标记 PARTIAL。** |
| `Host` 头保留？ | 是（代码级） | 同上，`req.URL` 未变，`req.Host` 从未赋值；`User-Agent`/`Referer`/`Cookie` 之外不写 `Host`。**未实测，PARTIAL。** |
| 重定向目标在连接前再校验（scheme/host/私网）？ | 是 | `http/request.go:92-104` 在 `CheckRedirect` 中对每个 `req.URL` 先调 `validate`，再判 `len(via) > max`；`http/redirect.go:24-51` 校验 scheme、`target.User`、localhost 名、字面量 `blockedIP`。实测见 1.3。 |
| 重定向跳转是否也走同一个 dialer？ | 是 | 重定向由同一个 `http.Client`（同一 `Transport`）处理，`tr.DialContext = safeDialContext`（`http/proxy.go:50`），无第二条拨号路径（全仓库仅 `http/dial.go:27`、`http/proxy.go:61`、`:69` 三处 dialer）。 |
| 是否存在第二次解析（默认 Transport / browser / proxy / packer）？ | 否（proxy 例外，见 1.4） | grep 结果：所有业务 HTTP 都走本包 `http.Get`；无 `http.DefaultClient`/`DefaultTransport`/`&http.Client{` 直连。 |
| 私网/回环可达性矩阵 | **部分可达（P1）** | 见 1.2：字面量 `127.0.0.1`、`[::1]`、`userinfo@127.0.0.1` 成功；主机名形式被 dialer 拦截。 |

### 1.2 [P1] 字面量回环 IP 可被页面 HTML 注入 → 本机服务内容进入 CBZ

**位置**

- `http/dial.go:34-39`（根因：字面量回环被无条件放行）

```go
if ip := net.ParseIP(host); ip != nil {
    if blockedIP(ip) && !ip.IsLoopback() {
        return nil, fmt.Errorf("%w: %s", errBlockedAddress, ip)
    }
    return dialer.DialContext(ctx, network, addr)
}
```

- `downloader/fetch.go:70-96`（初始 URL 完全未校验，只给"重定向"挂了策略）
- `grabber/plainhtml.go:498-509`（章节页 `<img src>` 原样变 `Page{URL: img}`）
- `grabber/mangak.go:115-121`（站点 JSON 的 `images[]` 原样变 `Page{URL: img}`）

**触发条件**：用户对任意一个"章节图片 URL 由页面 HTML/JSON 提供"的站点执行下载（原生 adapter 或 `plainhtml` 均如此）；站点被入侵、或被投放了用户生成内容、或是恶意/被篡改的镜像站，在章节 HTML 中写入：

```html
<picture><img src="http://127.0.0.1:8080/admin/export"></picture>
```

下载器随后会以 GET 访问本机 8080 端口，把响应字节当作"图片"写进 CBZ。攻击者无需控制 DNS，也不需要重定向——`plainhtml`/`mangak` 提取图片 URL 时不做任何校验，`downloader` 只校验重定向目标，不校验首跳。

**实际证据（命令 + 输出摘录）**

1) 直接对生产路径的端到端复现（真实 `PlainHTML` adapter + 真实 `downloader`，把站点 BaseUrl 设为公网域名以模拟"公网页面引用回环图片"）：

```text
$ go test ./downloader -run TestAuditA24PublicOriginEmbeddingLoopbackImage -v -count=1
=== RUN   TestAuditA24PublicOriginEmbeddingLoopbackImage
    audit_p12h_pub_test.go:52: page origin / BaseUrl is now "https://public-manga.example" (public)
    audit_p12h_pub_test.go:64: adapter accepted page URL "http://127.0.0.1:38301/admin/export"
    audit_p12h_pub_test.go:71: PUBLIC ORIGIN -> LOOPBACK IMAGE FETCHED: 1 file(s),
        body="LOCALHOST-ADMIN-PANEL host=127.0.0.1:38301", loopback hits=1
--- PASS: TestAuditA24PublicOriginEmbeddingLoopbackImage (0.07s)
```

2) 对 `http` 层最小复现（四种形式，同一 localhost 服务）：

```text
literal-loopback GET SUCCESS: "SECRET host=127.0.0.1:38079 remote=127.0.0.1:39302"
ipv6-loopback  GET SUCCESS: "V6SECRET host=[::1]:38417"
USERINFO-BYPASS GET SUCCESS: "USERINFO-BYPASS host=127.0.0.1:38711 user="
主机名形式（对照，均被拦截）：
  refusing to connect to a non-public address: localhost has no public address
  refusing to connect to a non-public address: localhost. has no public address
  refusing to connect to a non-public address: DESKTOP-O3MSNLI.localdomain has no public address
```

3) 十进制/八进制/短写 IP 形式在 Go 解析器层就被拒（`lookup 2130706433: no such host`、`lookup 127.1: no such host`），`0.0.0.0` 被 dialer 拒绝（`refusing to connect to a non-public address: 0.0.0.0`）。这些**不构成额外缺口**，但说明当前防护只依赖"主机名必须解析且解析结果非私网"这一条线，字面量分支是唯一豁免口。

**影响**：本机/容器内网任意端口的 GET 请求可被触发（本机管理面板、云元数据若为字面量地址、本地开发服务、内网服务的字面量 IP 不可用但回环可用），且响应内容会被持久化进用户下载的 CBZ —— 数据外泄路径（用户分享 CBZ 即泄露）。CVSS 大致 AV:N/AC:L/PR:N/UI:R/S:C/C:H/I:N/A:N，属于"需用户启动一次下载"的可利用 SSRF。

**P11 是否漏报**：是。P11 在 `http/dial.go:24-26` 的注释中把回环放行定义为"本地测试服务器没有 DNS 可被重绑定，所以放行是安全的"，并据此认为 A24 已完成；P11 报告（`docs/p11-final-report.md:39,100`）只提到"回环 fixture 放行"，未评估"页面内容可指定回环 URL"这一注入面。P11 的重定向策略里已经有 `originIsLoopback(origin)` 的源判断（`http/redirect.go:45`），说明作者想到了"源"这一维度，但没有把同样的判断用到**首跳**上。

**建议修复**

1. 在 `downloader/fetch.go` 里对**首跳**做与重定向相同的校验，并且以"章节所在源"为 origin：

```go
if u, err := url.Parse(page.URL); err != nil {
    return err
}
if err := http.ValidateURL(originOfPage, u); err != nil { // 与 CheckRedirect 同一函数
    return fmt.Errorf("page %d: %w", page.Number, err)
}
```

其中 `originOfPage` 应当是站点/章节页的真实 origin（`site.BaseUrl()`），而不是 `page.URL` 自身——当前 else 分支用 `origin := page.URL` 作为 origin 是"自己给自己背书"，这也是 1.2 能成立的原因之一。
2. 更好的方案是把"是否允许回环"从全局 dialer 常量变成**按请求携带的策略**（如 `RequestParams.AllowLoopback bool`，仅当 origin 本身是回环时才置 true），否则 dialer 永远要放行字面量回环。
3. 在 `plainhtml.chapterFromDoc` 与各原生 adapter 的 `Page{URL: img}` 处统一调用 `grabber.ValidateURL`（已有 `checkAllowedURL`，`grabber/generic.go:679`），让"提取"与"拨号"两层口径一致。
4. 回归测试：把本节的 `TestAuditA24PublicOriginEmbeddingLoopbackImage` 收进仓库（预期由 PASS 变成"拒绝"）。

### 1.3 [P2] `Set-Cookie: Domain=公共后缀` 被接受 → 跨站 Cookie 注入

**位置**：`http/request.go:159-165` 与 `http/session.go:37-45,58-75`

```go
for _, c := range resp.Cookies() {
    domain := strings.TrimPrefix(c.Domain, ".")
    if domain == "" {
        domain = req.URL.Hostname()
    }
    SetCookie(domain, c.Name, c.Value)   // 未校验 domain 是否为请求主机的后缀
}
```

`sessionCookies` 仅在 `host == domain || strings.HasSuffix(host, "."+domain)` 时发送。

**触发条件**：下载器访问的任意站点返回 `Set-Cookie: uid=attacker; Domain=com`。之后对**任何** `.com` 站点的请求都会带上该 Cookie（`example.com` 以 `.com` 结尾）。`publicsuffix` 在整个仓库中没有任何运行时使用（grep 无结果），所以裸公共后缀不会被拒。

**实际证据**

```text
$ go test ./http -run TestAuditCookieDomain -v -count=1
    sessionCookies(example.com) after SetCookie("com") = "injected=1"
```

同一测试里 `Domain=.example.com`、无 Domain 的普通 Cookie 行为正常；只有"公共后缀 / 非后缀域"缺少校验。另注意：Cookie 在 `resp.StatusCode != 200` 判断**之前**被采集（`http/request.go:159` 早于 `:167`），404 页面也能种 Cookie。

**影响**：一个站点可以给自己的"同名 Cookie"打上对其他站点生效的作用域。对本工具而言，攻击面是"用户先下载 A 站、再下载 B 站"：A 站可向 B 站注入 `PHPSESSID`/CSRF 之类字段，造成会话固定/串号，或把超长 Cookie 注入请求头造成 B 站请求异常。等级 P2（需要先访问恶意站点，且本工具自身不保存用户密码）。

**P11 是否漏报**：是，报告完全未涉及 Cookie 域作用域。

**建议修复**：采集时校验 `domain == host || strings.HasSuffix(host, "."+domain)`，并用 `golang.org/x/net/publicsuffix` 拒绝 `domain` 等于公共后缀（`publicsuffix.PublicSuffix(domain) == domain`）；同时在非 2xx 响应上跳过 Cookie 采集。

### 1.4 [P3] 代理模式与浏览器模式的信任边界（已知设计，需明示）

- `http/proxy.go:55-72`：HTTP/HTTPS 代理模式把 `tr.DialContext` 换成裸 `net.Dialer`，目标校验被交给代理；SOCKS5/SOCKS5h 用 `x/net/proxy`、DNS 在代理解析。两者都只能由 CLI `--proxy` 启用，属于运维显式授权，**不是漏洞**，但应在文档写明"代理模式下 A24 目标校验失效"。
- `browser/browser.go`：chromedp 驱动的 Chrome 对 `Navigate(rawURL)` 不做任何私网校验（`harvestSession` 还把所有浏览器 Cookie 用未校验的 domain 注入会话）。浏览器仅用于 JS 渲染站点、不用于图片下载，但"首跳 SSRF"在浏览器模式下同样存在，且 Chrome 不走 Go dialer。建议在 `browser.Navigate` 前复用 `ValidateURL`，并把 `--proxy` 传给 Chrome 时视同 1.4 的信任边界。

## 2. A26：POST 搜索翻页

**结论：VERIFIED（adapter 层实测；CLI 汇总层为 PARTIAL，仅代码阅读）。**

**代码**：`grabber/search.go:81-90`——POST 分支在**发请求之前**判断 `page > 1` 并返回 `ErrSearchNoPagination`；GET 分支 `grabber/search.go:111-118` 以 `paged=%d` 拼接，`sep` 根据是否已有 `?` 选择 `&`。`cmd/search.go:114-117` 只有在"所有 provider 都失败且失败数减掉 NoPagination 后仍等于 provider 数"时才整体报错；`cmd/search.go:143-146` 把 NoPagination 降级为警告 `(page %d unavailable, only page 1 exists)`。

**实际证据**（真实 `ProfileAdapter` + `httptest`，请求日志由 fixture 服务器记录）：

```text
$ go test ./grabber -run TestAuditA26 -v -count=1
    page 1 returned 1 result(s), requests=[POST /search/ form=search=dragon]
    page 2 err=provider search has no pagination results=0
        requests=[POST /search/ form=search=dragon]          <- 请求数未增加，未重复请求 page 1
    GET requests observed: [GET /?s=dragon&post_type=wp-manga
                            GET /?s=dragon&post_type=wp-manga&paged=2
                            GET /?s=dragon&post_type=wp-manga&paged=3]
    page 0/-1/101 -> err=invalid search page，无 HTTP 请求
--- PASS
```

- 无 off-by-one：page 1 只请求一次，page 2 是 `paged=2`。
- 不可翻页的 POST adapter：显式错误，不静默返回第 1 页，不产生重复结果。
- 最后一页丢结果：GET 路径无"提前 break 丢页"逻辑；结果上限 50 条（`grabber/search.go` 结果截断）是显式设计，不是静默丢页。CLI 层"页 2 报 NoPagination 但页 1 有结果 → 只告警不失败"的行为由代码保证，本轮未跑 CLI 端到端（**PARTIAL**）。

**P11 是否漏报**：否，P11 的主张与实际一致。

## 3. A27：SIGINT 与半成品 CBZ

**结论：核心控制 VERIFIED；"最终 bundle 打包期间可被 Ctrl+C 中断" FAILED（P3）。**

### 3.1 实测矩阵（真实进程 + 真实信号，本地 fixture 服务器）

| 场景 | 信号 | 退出码 | 输出目录 | 结论 |
|---|---|---|---|---|
| 下载中（图片服务器写 1KB 后 sleep 120s） | SIGINT | **130** | 完全为空（无 `.cbz`、无 `.part`） | VERIFIED |
| 下载中 | SIGTERM | 130 | 空 | VERIFIED（注：语义上应为 143，见 3.3） |
| 正在写 CBZ（80 页×2MB×3 章） | SIGKILL | 137 | 只剩隐藏文件 `.Audit Manga 2 - Chapter 2.cbz.part-2901839964`（3.5MB，`-rw-------`），`find -name '*.cbz'` 为空 | VERIFIED（最终名从未出现半成品） |
| 最终 bundle 打包（251MB，`-b`） | SIGINT | **0** | 正常产出 `Audit Manga 1-3 - bundle.cbz`（251751502 bytes） | **FAILED（P3）** |

信号场景 1 的 stderr 原文：

```text
- error downloading page 2: context canceled
- error downloading chapter Chapter 1: context canceled

Interrupted: no incomplete archive was kept
EXITCODE=130
```

信号场景 3（SIGKILL）中观察到 `.part` 出现：

```text
part file appeared: .Audit Manga 2 - Chapter 2.cbz.part-2901839964 (3507341 bytes)
EXITCODE=137
```

### 3.2 原子发布与不覆盖：VERIFIED

`packer/cbz.go:40` 在同目录 `CreateTemp(".name.cbz.part-*")` → `zip.Writer` → `tmp.Sync()`（`:75`）→ `tmp.Chmod(0666)`（`:78`）→ `Close` → `os.Link(tmpName, filename)`（`:85`）。硬链接失败且目标不存在时才退化为 `Lstat`+`Rename`（`:89-97`，Unix 上存在极窄 TOCTOU，但两步都在同一函数内、且目标存在会返回 `fs.ErrExist`）。

实测：

```text
second ArchiveCBZ on existing destination:
  link .../.existing.cbz.part-469917923 .../existing.cbz: file exists
existing.cbz content = "ORIGINAL"        <- 未被覆盖
no .part leftovers: (none)
失败中途（第 2 个条目非法）：error，无最终文件，无 .part 残留
```

`packer/pack.go` 的同名文件处理：
```text
first="Audit 1 - Chapter 1.cbz" second="Audit 1 - Chapter 1 v2.cbz"
```

### 3.3 [P3] 三个残留问题

1. **bundle 打包窗口吞掉 Ctrl+C**（`cmd/root.go:409-412` 之后到 `:439` `packer.PackBundle` 完成之间没有任何 `ctx` 检查；`signal.NotifyContext` 的 handler 在整个进程生命周期内有效，后续 SIGINT 只是向已取消的 ctx 重复投递，不会触发默认终止）。用户面对 251MB 的打包只能 SIGKILL。修复：把 ctx 传进 `ArchiveCBZ`/`PackBundle`（在每页 `progress` 回调里检查并返回），或在打包阶段起一个 `go func(){ <-ctx.Done(); exit(130) }()`。
2. **SIGKILL 残留 `.part` 永不清理，也无锁**：`packer/cbz.go:48-53` 的 defer 对 SIGKILL 无效；下一次运行不会清理（实测第二次运行 exit 0 且残留仍在）。没有锁文件，因此**不存在"陈旧锁接管"问题**，但会累积隐藏垃圾（P3）。修复：启动时/打包前清理同名 `.*.part-*`（需注意多进程并发，可用 O_EXCL 锁）。
3. **发布权限 0666 绕过 umask**：`packer/cbz.go:78` 显式 `Chmod(0666)`，实测 `published archive mode = -rw-rw-rw- world-writable=true`。多用户机器上任何本地用户可改写已下载漫画（P3，完整性）。修复：改 `0644`（或不 chmod，让 `CreateTemp` 的 0600 保留）。
4. SIGTERM 也返回 130（`cmd/root.go:411` 硬编码），与 shell 约定的 128+15=143 不符，脚本难以区分"用户 Ctrl+C"与"被编排系统终止"（P3）。

## 4. ZIP 路径穿越

**结论：`../`、绝对路径、反斜杠、空段全部 VERIFIED 拒绝；盘符与 NUL 字节未被拒，但当前 CLI 路径不可达（P3 潜伏）。**

`packer/cbz.go:111-125` 的实现：先把 `\` 换成 `/`，再拒空名、`path.IsAbs`/前导 `/`、任一段为 `""`/`"."`/`".."`。

实测（直接调 `ArchiveCBZ`，观察写出的 zip 条目）：

```text
../etc/passwd                      -> ERROR unsafe zip entry name
/etc/passwd                        -> ERROR absolute zip entry name
..\..\windows\system32\x           -> ERROR unsafe zip entry name
a/../../b                          -> ERROR unsafe zip entry name
a//b                               -> ERROR unsafe zip entry name
\\server\share\x.jpg               -> ERROR unsafe zip entry name / absolute
C:/evil.jpg                        -> 接受，条目原样为 "C:/evil.jpg"
C:\evil.jpg                        -> 接受，条目为 "C:/evil.jpg"
C:evil.jpg                         -> 接受，条目为 "C:evil.jpg"
a\x00b.jpg                         -> 接受（NUL 未被拒）
CON/001.jpg, a/COM1                -> 接受
```

**可达性分析**：真实调用方只有 `packer/pack.go`，条目名由 `namePages` 生成 `%03d.<ext>`、目录由 `SanitizeFilename("Chapter N")` 生成；`SanitizeFilename` 已把 `:` 换成 `;`（`packer/filename.go:77`），因此 `C:` 前缀与任一段保留名**无法经 CLI 构造**。`tools/verify-cbz` 只 `zip.OpenReader` 读取并用 `http.DetectContentType` 嗅探，从不落地解压，没有解压侧 sink。故定为 P3（纵深防御）。

**P11 是否漏报**：P11 只覆盖了 `../`/绝对路径（其测试也是这几类），未提盘符与 NUL。

**修复**：`safeZipEntryName` 增加 `strings.ContainsRune(name, 0)` 拒绝，并用 `^[A-Za-z]:` 正则拒绝盘符前缀；对每段做 Windows 保留名检查（`CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9]`，忽略扩展名）。

## 5. 文件名净化

**结论：控制字符与结尾点号 VERIFIED；Windows 保留名、零宽/RTL、超长未处理（P3）。**

`packer/filename.go:74-95`：`/`→`_`、`\`→`_`、`:`→`;`、`?`→`¿`、`"`→`'`，剔除 `<0x20` 与 `0x7f`，最后 `TrimRight(" .")`。

实测：

```text
CON -> CON        NUL -> NUL        COM1 -> COM1      LPT1 -> LPT1      CON.cbz -> CON.cbz
chapter. -> chapter        "chapter. . " -> chapter
a/b\c:d?e"f -> a_b_c;d¿e'f
ctrl\x01\x1f\x7fchars -> ctrlchars
zero\u200bwidth -> zero​width（零宽字符保留）
rtl\u202eoverride -> rtl‮override（RTL override 保留）
".." / "." / "   " -> ""（空名）
260 字符名 -> 260 字符（不截断）；200×"é" -> 400 字节（不按字节截断）
```

影响：站点标题为 `CON` 时最终文件 `CON.cbz` 在 Windows 上是设备名，`os.Link` 目标可能失败或指向设备（该章下载报错/异常），属可用性缺陷；零宽/RTL 用于伪装扩展名或文件名（钓鱼），属欺骗风险；超长名在 Windows 上可能触发 `MAX_PATH` 失败。等级 P3。

**修复**：保留名后追加 `_`；剔除 `U+200B-200F`、`U+202A-202E`、`U+2066-2069` 等格式字符；按 rune 截断到约 120，并保证总路径可控。

## 6. 公共后缀 / 可注册域

**结论：FAILED（P3）——`co.uk` 这类公共后缀被当作合法 profile 域，且 `MatchesHost` 完全不做 PSL 判断。**

- `profile/profile.go:51` 的 `domainRe` 只要求"至少两个 label"，`Validate`（`:166-176`）不做任何 PSL 校验。
- `profile/profile.go:271-281` 的 `MatchesHost` 只做 `host == d || strings.HasSuffix(host, "."+d)`，没有截断逻辑，因此"多标签 TLD 被错误截断"的问题**不存在**；真正的缺陷是**过宽信任**。

实测：

```text
Validate(domain="co.uk") = nil            <- 被接受
Validate(domain="com")   = profile "audit-prof": invalid domain "com"
MatchesHost("co.uk") 对 domain="co.uk": [example.co.uk other.co.uk a.b.example.co.uk co.uk
                                         notexample.co.uk] 全部 true
domain="example.co.uk": 仅 example.co.uk 与其子域匹配（无 evil-example.com 陷阱）
```

影响：一个声明 `co.uk` 的 profile 会被用于**所有** `.co.uk` 站点的匹配与 Cookie 作用域判断（配合 1.3 的 Cookie 缺陷可放大），也会让 `IdentifySite` 把任意英国站点误认成该适配器。之所以只给 P3：profile 需要用户显式安装（bundle/overlay），不是远程可注入。

P11 报告称"org.es 公共后缀生成器 bug 已修"，那属于 profile **生成工具**的一处字符串处理，与运行时的域匹配无关；运行时根本没有引入 `publicsuffix`。

**修复**：`Validate` 中用 `publicsuffix.PublicSuffix(d)`，若 `ps == d` 则拒绝；`MatchesHost` 保持"精确或点后缀"即可，但可额外要求 `d` 不是公共后缀。

## 7. 不可信 profile 与运行时闸门

**结论：`allow_private_hosts` 闸门在运行时有效（VERIFIED）；但闸门只依赖 profile JSON 自述状态，不是信任边界（P3）。**

实测（`ProfileAdapter` + fixture 状态）：

```text
allow_private_hosts=false + BaseURL=http://127.0.0.1:PORT
  -> Test() ok=false err=profile audit-prof: private address rejected
allow_private_hosts=true  + AuthorizationStatus=test-fixture + VerificationStatus=fixture-verified
  -> 请求确实到达回环（err=... no chapters found on 127.0.0.1，说明已连上）
Validate 组合：
  {documented, live-verified} + allow_private_hosts -> allow_private_hosts is restricted to verified test fixtures
  {test-fixture, unverified}  + allow_private_hosts -> cannot be enabled before authorization and verification
  {test-fixture, fixture-verified} -> nil（允许）
```

其他 profile 攻击面（均为 VERIFIED 或被代码排除）：

- `base_url` 必须是 http/https 且无 userinfo（`profile/profile.go:177-180`）→ 不能 `file://` 读本地文件。
- `selectors` 长度 ≤200 且禁 NUL/CR/LF（`:203-211`）；`search_path` 必须是相对路径、禁 `..`、`\`、`//`、`:`（`:212-217`）→ 不能把请求拼到别的主机。
- 全仓库无 `os/exec`/`exec.Command`（grep 无结果）→ profile 不能执行代码。
- profile 的图片/分页 URL 在**提取阶段**已过 `resolveSafeURL`（`grabber/generic.go:276,294,342`），最终到 `checkAllowedURL`（`:679-705`）；再叠加 dialer 的单次解析，profile 路径的 SSRF 面比原生 adapter 小。
- `catalog.Install` 的文件名是 `catalog-v%d-%s.json.gz`，`Digest` 为 hex sha256（`catalog/load.go:100`）→ 无路径穿越；`profile idRe` 禁 `/`，evidence 路径安全。

**P3 结论**：`allow_private_hosts` 的放行条件是 profile JSON 里两个自述字段（`authorization_status`/`verification_status`），任何能提供 bundle 的人都能声明 `test-fixture` + `fixture-verified`。这符合"fixture 测试"的设计意图，但不构成对不可信数据的防线；建议在文档中明确"安装第三方 profile bundle 等于信任其作者"，并提供 `--allow-private-hosts` 的显式 CLI 开关作为第二因素。

## 8. 数据竞争

**结论：VERIFIED（无竞争）。**

```text
$ go test -race -count=1 ./http ./profile ./catalog ./packer ./downloader
ok github.com/elboletaire/manga-downloader/profile
ok github.com/elboletaire/manga-downloader/catalog
ok github.com/elboletaire/manga-downloader/packer
ok github.com/elboletaire/manga-downloader/downloader
FAIL github.com/elboletaire/manga-downloader/http   <- 仅因为本轮故意写的 Cookie 断言失败，非 race
```

代码侧：`profile/store.go`、`catalog/store.go` 无 `go func`/共享可变全局；`grabber/generic.go:562` 的 `privateDNSCache` 是 `sync.Map`；`http/session.go` 的全局 Cookie 表有 `sync.RWMutex`。唯一的 goroutine 并发点（`downloader/fetch.go` 的 page worker、`cmd/root.go` 的 chapter worker）在 `-race` 下无告警。

## 9. 验证矩阵（claim → 测试方式 → 结果）

| # | 主张 | 测试方式 | 结果 |
|---|---|---|---|
| 1 | 域名只解析一次并钉死 IP | 本地 DNS 桩（`net.DefaultResolver` 指向 127.0.0.1:UDP），两次应答不同 IP，记录 A 查询次数与拨号目标 | **VERIFIED**（`aQueries=1`；拨号到首个应答 `203.0.113.9` 并超时，未用第二次应答） |
| 2 | 解析结果含私网时拒绝 | 同上，应答 `[127.0.0.1, 203.0.113.7]` | **VERIFIED**（`refusing to connect ... has no public address`） |
| 3 | SNI/ServerName 保持原主机名 | 代码阅读（无 `TLSClientConfig`/`InsecureSkipVerify`，URL 未改写） | **PARTIAL**（未做 TLS 本地 CA 实测） |
| 4 | Host 头保留 | 同上 | **PARTIAL** |
| 5 | 重定向目标连接前校验 scheme/host/私网 | 直接调 `ValidatePublicRedirect`（公网源 + 8 类目标）+ 真实 downloader 重定向 | **VERIFIED**（回环/私网/元数据/凭据/ftp 全拒；https 公网 CDN 放行） |
| 6 | 重定向也走同一 dialer | 代码（单一 Transport）+ 场景 5 实测连通 | **VERIFIED** |
| 7 | 首跳图片 URL 受主机校验 | 真实 `PlainHTML`+`downloader`，公网 BaseUrl + 回环 img | **FAILED（P1）**（成功取回本机内容） |
| 8 | 主机名解析到回环被拦 | 真实 downloader，`localhost`/`localhost.`/`ip6-localhost`/机器 FQDN | **VERIFIED**（均 `has no public address`，hits=0） |
| 9 | 字面量回环/`[::1]`/userinfo 被拦 | 真实 downloader + http 层 | **FAILED（P1）**（三者均成功） |
| 10 | 十进制/八进制/0.0.0.0 被拦 | http 层 | **VERIFIED**（`no such host` / `refusing to connect`） |
| 11 | Cookie 域作用域限制 | 单测：`SetCookie("com")` 后 `sessionCookies("example.com")` | **FAILED（P2）**（返回 `injected=1`） |
| 12 | POST 搜索 page>1 显式报错且不发请求 | 真实 `ProfileAdapter` + 请求日志 | **VERIFIED**（`provider search has no pagination`，请求数不增） |
| 13 | GET 分页无 off-by-one | 同上，记录 3 页请求串 | **VERIFIED**（`paged=2/3`，页 1 仅一次） |
| 14 | 非分页 provider 不静默返回页 1 | 同上 | **VERIFIED** |
| 15 | SIGINT 中断、exit 130、无半成品 | 真实 CLI + SIGINT + 输出目录清点 | **VERIFIED** |
| 16 | SIGTERM 同样干净退出 | 同上 | **VERIFIED**（130，非 143） |
| 17 | SIGKILL 后最终名无半成品 | 真实 CLI + SIGKILL + 目录清点 | **VERIFIED**（仅隐藏 `.part`） |
| 18 | bundle 打包期可中断 | 真实 CLI + SIGINT | **FAILED（P3）**（exit 0，完成打包） |
| 19 | 目标已存在不覆盖 | 两次 `ArchiveCBZ` 同名 + 内容校验 | **VERIFIED**（原内容保留，`file exists`） |
| 20 | 失败不留 `.part` | 非法条目中途失败 | **VERIFIED** |
| 21 | `../`/绝对/反斜杠穿越被拒 | 直接构造条目名 | **VERIFIED** |
| 22 | 盘符/NUL 条目被拒 | 同上 | **FAILED（P3，CLI 不可达）** |
| 23 | 控制字符/结尾点号被清洗 | 直接调 `SanitizeFilename` | **VERIFIED** |
| 24 | Windows 保留名/零宽/超长被处理 | 同上 | **FAILED（P3）** |
| 25 | 公共后缀不被当作域 | `Validate("co.uk")` + 5 个 host 匹配 | **FAILED（P3）** |
| 26 | `allow_private_hosts` 运行时生效 | `ProfileAdapter.Test()` 到 127.0.0.1 | **VERIFIED**（`private address rejected`） |
| 27 | profile 不能读本地文件/执行代码 | 校验规则 + `os/exec` grep | **VERIFIED**（无 sink） |
| 28 | profile/catalog 无数据竞争 | `go test -race` 5 个包 | **VERIFIED** |

## 10. 修复优先级建议

1. **P1（必须）**：在 `downloader/fetch.go` 对每个 `page.URL` 做"以站点 origin 为基准"的首跳校验；origin 不得使用 `page.URL` 自身。同时把 `plainhtml`/`mangak` 等原生 adapter 的图片 URL 提取接入 `grabber.ValidateURL`。补一条"公网页面引用 `http://127.0.0.1/...` 必须被拒"的回归测试。
2. **P2（应修）**：Cookie 采集校验 Domain 后缀 + PSL；非 2xx 不采集。
3. **P3（建议）**：bundle 打包期可中断；`Chmod(0644)`；启动清理陈旧 `.part`；`safeZipEntryName` 拒 NUL/盘符/保留名；`SanitizeFilename` 处理保留名、零宽/RTL、超长；profile 域用 PSL 校验；代理/浏览器模式在文档中标注信任边界。

## 11. 复现方式

```bash
# 仓库副本（真实仓库只读）
cp -a /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader /tmp/p12h/repo

# A24 http 层 + 端到端
cp /mnt/c/Users/larva/AppData/Local/Temp/p12h/audit_http_test.go      /tmp/p12h/repo/http/audit_p12h_test.go
cp /mnt/c/Users/larva/AppData/Local/Temp/p12h/audit_downloader2_test.go /tmp/p12h/repo/downloader/audit_p12h_pub_test.go
export PATH=/home/larva/.local/go/bin:$PATH
cd /tmp/p12h/repo && go test ./http ./downloader -run 'TestAudit' -v -count=1

# A26 / A27 / packer / profile
go test ./grabber ./packer ./profile -run 'TestAudit' -v -count=1
bash /mnt/c/Users/larva/AppData/Local/Temp/p12h/sig_run.sh    # SIGINT mid-download -> 130
bash /mnt/c/Users/larva/AppData/Local/Temp/p12h/kill_run.sh   # SIGKILL during pack -> .part only
```
