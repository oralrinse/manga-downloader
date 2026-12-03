# readfairy — thin Go adapter for the Read Fairy Tail network

Operator: `readfairy-adapter` subagent. Date: 2026-12-03 (Asia/Shanghai).
Repo: `H:\PersonalComputerSoftware\Code\repository\manga-downloader` (WSL
`/mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader`), base commit `517a1d7`.
Verified binary: `/tmp/md9`, built by the Lead from the tree that contains this adapter and its
registry entry. All network requests went through `http://127.0.0.1:10808`.

## 1. Verdict

**The network is servable by a thin adapter and the adapter works end to end.** No JavaScript
execution, no API endpoint, no cookie, no login, no paywall, no captcha and no Cloudflare
challenge is involved in listing chapters or fetching pages. The chapter list is plain
server-rendered HTML on the series page; the reader page holds plain image URLs.

Registered by the Lead as `readfairy` (see §6). Two independent live downloads of the same chapter
produced byte-identical CBZ archives, both verified by `tools/verify-cbz`.

## 2. What the network actually serves

Four apex domains, each 301-redirecting to a `ww<number>` mirror of the same template:

| apex | redirect (captured with `curl -o /dev/null -w '%{http_code} %{redirect_url}'`) | series page probed | series page bytes | chapter links in the list | series title (`h1.my-3`) |
|---|---|---|---|---|---|
| readfairytail.com | 301 → ww9.readfairytail.com | `/manga/fairy-tail/` | 488,216 | 551 | Fairy Tail |
| readkingdom.com | 301 → ww6.readkingdom.com | `/manga/kingdom/` | 801,715 | 937 (938 raw, 1 nav link excluded) | Kingdom |
| read7deadlysins.com | 301 → ww8.read7deadlysins.com | `/manga/nanatsu-no-taizai/` | 369,142 | 402 | Nanatsu no Taizai |
| readjujutsukaisen.com | 301 → ww6.readjujutsukaisen.com | `/manga/jujutsu-kaisen/` | 269,364 | 282 | Jujutsu Kaisen |

Homepages are 72,622 B (fairy tail), 51,428 B (7 deadly sins), 73,340 B (jujutsu kaisen), 46,312 B
(kingdom); they are landing pages and are **rejected by `Test()`** because only `/manga/<slug>/`
and `/chapter/<slug>/` carry useful data.

### 2.1 The earlier "no chapter list" report is wrong

The real series page `https://ww9.readfairytail.com/manga/fairy-tail/` is HTTP 200, **488,216 B**,
and already contains **551 unique `/chapter/` anchors** in the raw HTML; three fetches returned the
same size and the same 551 paths, and the apex URL redirects to the same 488,216 B page. The list is
not paginated even at 937 entries (Kingdom). The `/build/assets/site-*.js` bundle is irrelevant: no
`<script type="application/json">`, no `__NEXT_DATA__`, no XHR is needed to see the list.

Exact payload fragment (from `fixtures/series-fairy-tail.html`):

```html
<div class="bg-bg-secondary p-3 rounded mb-3 shadow">     <div class="grid grid-cols-4 items-center">         <div class="col-span-4 lg:col-span-3">             <a class="text-sm md:text-base font-bold mb-1 text-text-normal"
                href="https://ww9.readfairytail.com/chapter/fairy-tail-chapter-545/">Fairy Tail Chapter 545</a>
```

The same URL is repeated in the row's green "Read" button (`href="...-545/">Read</a>`), so every
chapter appears twice in the DOM and must be deduped by URL path.

### 2.2 Reader pages

`https://ww9.readfairytail.com/chapter/fairy-tail-chapter-545/` = 293,696 B. It contains **93
`img.js-page` nodes but only 47 unique pages**:

- page 1 has a real `src`;
- pages 2..47 are lazy: `<img data-src="https://cdn.readfairytail.com/file/mangap/1166/10545000/2.jpg" src="data:image/gif;base64,R0lG..." class="mb-3 mx-auto js-page lazy-load">`;
- every page is duplicated inside `<noscript><img src="..." class="...js-page"></noscript>`.

Exact fragment:

```html
<img             data-src="https://cdn.readfairytail.com/file/mangap/1166/10545000/2.jpg"
            src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"
            class="mb-3 mx-auto js-page lazy-load"
            alt="Fairy Tail Chapter 545 - Page 2">
```

`https://ww6.readkingdom.com/chapter/kingdom-chapter-800/` = 388,560 B, 21 pages, CDN
`cdn.readkingdom.com`. Chapter pages contain no premium/vip/locked/login/unlock string.

### 2.3 CDN needs a Referer

`https://cdn.readfairytail.com/file/mangap/1166/10545000/2.jpg` without a Referer is HTTP 403
(Cloudflare "Attention Required!", 4,839 B); with `Referer: https://ww9.readfairytail.com/` it is
HTTP 200, 415,069 B `image/jpeg` 2132×1600. The downloader already sends `Referer: site.BaseUrl()`
for every page (`downloader/fetch.go:107-132`), so the adapter sets no headers at all.

## 3. Adapter

Files (all new, within ownership):

- `grabber/readfairy.go` — 358 lines. `ReadFairy` (embeds `*Grabber`), `NewReadFairy(g *Grabber) *ReadFairy`,
  `ReadFairyChapter{Chapter; URL string}`, `Test`, `seriesURLFor`, `seriesDoc`, `FetchTitle`,
  `FetchChapters`, `FetchChapter`, `readFairyChapterNumberFromPath`, `readFairyResolveURL`.
- `grabber/readfairy_test.go` — 263 lines, 5 tests, all offline (a local `httptest` server plus the
  saved fixtures under `docs/mvp2/agents/readfairy/fixtures/`).

Behaviour worth recording:

- **Identification keys on the requested host, never the redirect target.**
  `readFairyHostRe = ^(?:www\.|ww\d+\.)?(?:readfairytail\.com|read7deadlysins\.com|readjujutsukaisen\.com|readkingdom\.com)$`
  and the path must match `^/manga/[a-z0-9][a-z0-9-]*/?$` or `^/chapter/[a-z0-9][a-z0-9.-]*/?$`.
  `Test()` is pure string matching (no network), so `https://readkingdom.com/manga/kingdom/`
  identifies even though the body is served by `ww6.readkingdom.com`. Live proof: the Kingdom and
  7 Deadly Sins runs below were launched with the **apex** URL and worked.
- **Series URL from a reader URL is derived from the slug suffix.** `/chapter/fairy-tail-chapter-082-5/`
  → `/manga/fairy-tail/`; the reader page's navigation cannot be used because it links many
  unrelated series. A reader URL without `-chapter-<n>` is rejected with a clear error.
- **Chapter numbers come from the anchor text** (`Fairy Tail Chapter 82.5` → 82.5,
  `Chapter 437.005` → 437.005), with a URL fallback that tolerates the hyphen-as-decimal spelling
  `chapter-082-5`. `SortOrder` preserves the site's newest-first order.
- **The list is scoped to `div.bg-bg-secondary` rows.** The page navigation also contains
  chapter-shaped links that are not chapters: Kingdom links "History Spoilers" →
  `/chapter/kingdom-history-spoilers-chapter-0` (938 raw chapter links, 937 in the list). Without the
  scope, chapter 0 would be downloaded. The live Kingdom run reports `937 listed chapter(s)`, which
  confirms the filter on the real page.
- **Title needs `h1.my-3`, not the first `<h1>`.** The first h1 is the banner
  "Read Fairy Tail & Eden's Zero & Dead Rock Manga Online"; the series title is the second h1
  (`class="my-3 font-bold text-2xl md:text-3xl"`). A test caught the initial `h1.First()` bug.
  `h1.my-3` is present on all four probed series pages; `<title>` is only a fallback because
  kingdom's is `Kingdom | Read Kingdom Manga Online`.
- **Pages prefer `data-src`, skip `data:`, dedupe, keep document order.** No re-sorting.
- `Language: "en"`; `FetchChapter` errors on zero pages instead of returning an empty chapter.

## 4. Offline tests

```
cd /mnt/h/PersonalComputerSoftware/Code/repository/manga-downloader
PATH=/home/larva/.local/go/bin:$PATH gofmt -l grabber/readfairy.go grabber/readfairy_test.go
PATH=/home/larva/.local/go/bin:$PATH CGO_ENABLED=0 go vet ./grabber/
PATH=/home/larva/.local/go/bin:$PATH CGO_ENABLED=0 go test ./grabber/ -run "TestReadFairy" -count=1 -v
```

Results: gofmt empty; vet clean; all five tests pass.

| test | assertion |
|---|---|
| `TestReadFairyTest` | 7 accepted host/path shapes (apex, `www.`, `ww9`/`ww6`/`ww8`, all four domains), 6 rejected (homepage, `/manga/`, `/manga/x/chapters/`, lookalike host `readfairytail.com.evil.io`, unrelated host, `/chapter/`) |
| `TestReadFairySeriesURLFor` | series URL kept; reader URL → series for `chapter-545`, `chapter-082-5`, kingdom `chapter-800`; suffix-less reader URL errors |
| `TestReadFairySeriesPage` | title `Fairy Tail`; 551 chapters; first 545.5 sort 1; last 1 sort 551; 82.5 and 437.005 parse; first URL absolute `https://ww9...` |
| `TestReadFairyChapterPage` | 47 pages (not 93); all `data:` placeholders dropped; page 1 `.../1.jpg`, page 2 `.../2.jpg` (data-src preferred), page 47 `.../47.jpg` |
| `TestReadFairyChapterListScope` | synthetic Kingdom page: 2 list rows + 1 nav "History Spoilers" link → 2 chapters, none numbered 0 |

No test touches the network; fixtures are the raw pages saved in
`docs/mvp2/agents/readfairy/fixtures/` (home.html 72,622 B; series-fairy-tail.html 488,216 B;
chapter-545.html 293,696 B; chapter-kingdom-800.html 388,560 B), read through a `httptest` server.

Registry tests with the entry in place:

```
go test ./grabber/ -run "TestAdapter|TestIdentifySite|TestDomainOwnership" -count=1
--- PASS: TestAdapterRegistryGoldenOrder / TestAdapterIDsUnique / TestAdapterConstructors /
          TestAdapterDomainMatrix / TestIdentifySiteTwoPassContract / TestDomainOwnershipSorted
ok  github.com/elboletaire/manga-downloader/grabber
```

## 5. Live download evidence

Binary `/tmp/md9` (contains the `readfairy` registry entry). Exact commands:

```bash
# run 1 and run 2: fairy tail chapter 545, independent directories
rm -rf /tmp/rf-live1 && mkdir -p /tmp/rf-live1
/tmp/md9 "https://ww9.readfairytail.com/manga/fairy-tail/" 545 -f cbz -o /tmp/rf-live1 \
  -x http://127.0.0.1:10808 -r 1 --timeout 45s
rm -rf /tmp/rf-live2 && mkdir -p /tmp/rf-live2
/tmp/md9 "https://ww9.readfairytail.com/manga/fairy-tail/" 545 -f cbz -o /tmp/rf-live2 \
  -x http://127.0.0.1:10808 -r 1 --timeout 45s

# sibling host, apex URL (proves Test() keys on the requested domain, not the ww* redirect target)
/tmp/md9 "https://readkingdom.com/manga/kingdom/" 800 -f cbz -o /tmp/rf-kingdom \
  -x http://127.0.0.1:10808 -r 1 --timeout 45s
/tmp/md9 "https://read7deadlysins.com/manga/nanatsu-no-taizai/" 100 -f cbz -o /tmp/rf-7ds \
  -x http://127.0.0.1:10808 -r 1 --timeout 45s

# verification
go run ./tools/verify-cbz "<file.cbz>"   # prints OK <path>, exit 0
```

| run | URL requested | chapter | listed | pages | bytes | sha256 | verify |
|---|---|---|---|---|---|---|---|
| 1 | `https://ww9.readfairytail.com/manga/fairy-tail/` | 545 | 551 | 47 | 8,769,835 | `a045528de5ec0dcdc7e2830fdcb02c635c01902bda2b83f73c6d9f68cfe73413` | OK, exit 0 |
| 2 | same | 545 | 551 | 47 | 8,769,835 | `a045528de5ec0dcdc7e2830fdcb02c635c01902bda2b83f73c6d9f68cfe73413` | OK, exit 0 |
| 3 | `https://readkingdom.com/manga/kingdom/` (301→ww6) | 800 | 937 | 21 | 10,101,262 | `f64a69410c495c3d892ebc3902593fa27217192f76416e68d7dee1dbccdb8371` | OK, exit 0 |
| 4 | `https://read7deadlysins.com/manga/nanatsu-no-taizai/` (301→ww8) | 100 | 402 | 20 | 3,516,952 | `4a6b7d2eb7d0d16f291dbefe3e5e7c3a54df141a3a35164230d3e83aad871a5d` | OK, exit 0 |

Run 1/2 logs:

```
Selected 1 of 551 listed chapter(s): 545
- saved file Fairy Tail 545 - Fairy Tail Chapter 545.cbz
EXIT=0
```

CBZ entry names are `000.jpg`..`046.jpg` (47 entries), matching the adapter's page count; runs 3/4
show `Selected 1 of 937 listed chapter(s): 800` and `Selected 1 of 402 listed chapter(s): 100`.
The two Fairy Tail runs are separate downloads, not a copy: identical bytes and sha256.

### Known content limitation (not an adapter defect)

Chapter 1 of Fairy Tail and of Nanatsu no Taizai cannot be packed: their page 2 is a genuinely
blank white page (`.../10001000/2.jpg`, 1066×1600, 27,392 B, `#ffffff`), and the downloader's
uniform-colour guard rejects it as a site placeholder:

```
- error downloading page 2: image validation failed for https://cdn.readfairytail.com/.../2.jpg:
  uniform-colour placeholder image (1066x1600, ~#ffffff)
No chapter could be downloaded
EXIT=1
```

The image was inspected: it is an all-white page in the source chapter, not a hotlink placeholder
(the same chapter's pages 1, 3, 4, 5 are 242 KB / 232 KB / 77 KB / 114 KB and render normally; with
a Referer the CDN returns the same bytes). Fixing this would require changing the engine's
placeholder policy in `downloader/validate.go`, which is outside this task's file ownership; the
adapter does not bypass validation. Chapters without a pure-white page (545, 800, 100 above)
download and verify normally.

## 6. Registry entry (already added by the Lead)

```go
// readfairytail.com and its three sibling hosts serve the same WordPress
// network: one series page, server-rendered chapter anchors, Referer-gated CDN.
{ID: "readfairy", Name: "Read Fairy Tail network", Ecosystem: "native", Mode: "http",
    Domains: []string{"readfairytail.com", "read7deadlysins.com", "readjujutsukaisen.com", "readkingdom.com"},
    New:     func(g *Grabber) Site { return NewReadFairy(g) }},
```

`grabber/registry.go` places it after `webtoonoku`; `grabber/registry_test.go` carries
`{"readfairy", "*grabber.ReadFairy", "http"}` in the same slot. Both are present in the verified
tree.

## 7. What was not done

- No commit, push, reset or clean (worktree left as found apart from the new adapter/test/report;
  the `plainhtml.go`, `registry.go`, `webtoonoku*` changes visible in `git status` belong to other
  agents).
- No edits to `grabber/registry.go`, `grabber/plainhtml.go`, `downloader/**`, `cmd/**`, `tools/**`
  or `docs/site-integration/**`.
- `tools/mvp2/promote_pair.py` was not run (promotion is the Lead's step); the two independent
  directories `/tmp/rf-live1` and `/tmp/rf-live2` are ready for it.
- Jujutsu Kaisen was not downloaded live; its series page structure was verified statically
  (269,364 B, 282 chapter links, title `Jujutsu Kaisen`), and its host/path recognition is covered
  by `TestReadFairyTest`.
- No headless browser was used or needed; no captcha/paywall/Cloudflare logic was added.

## 8. 命令报错回顾

1. **`grep` 在 PowerShell 中不可用** — `grep: 术语 'grep' 不会被识别...`，exit 1。原因：在 pwsh 里
   直接调用了 GNU grep。修复：改用 `wsl -e bash -lc '...'` 或内置 grep 工具，重跑成功。
2. **curl 参数按空格拆分导致 URL 被截断** — `curl: (3) URL rejected: Bad hostname`，伴随 503/000；
   其中一次把 138 KB 二进制打进输出并触发 120 s 超时，留下后台任务 `pwsh-b690710572cd4d90`。原因：
   bash `for args in "-A $UA" ...; curl $args` 未加引号，UA 中的空格被当成多个参数。修复：改写为
   `/tmp/probe.sh`，在 `run()` 内用引号传递参数；重跑得到干净结果（仅 UA 403，带 Referer 200
   image/jpeg），并用 `job_kill` 结束后台任务。
3. **首页 curl 未加 `-L` 只得到 162 B** — 原因：`https://readfairytail.com/` 301，未跟随重定向。
   属预期行为；加 `-L` 重跑得到 72,622 B。
4. **编译失败 `chapters[0].GetSortOrder undefined`** — 原因：`Filterable` 接口只有 `GetNumber`/
   `GetTitle`，没有 `GetSortOrder`。修复：测试中先断言 `*ReadFairyChapter` 再调用（`GetSortOrder`
   是 `Chapter` 的方法），`go test` 通过。
5. **`FetchTitle` 断言失败** — `title = "Read Fairy Tail & Eden's Zero & Dead Rock Manga Online"`，
   期望 `Fairy Tail`。原因：系列页第一个 `<h1>` 是站点横幅，第二个（`h1.my-3`）才是系列名。修复：
   选择器改为 `h1.my-3`（四个站点均存在），`h1.Last()` 与 `<title>` 仅作兜底；重跑通过。
6. **一次全量 `go test ./grabber/` 失败** — 失败项为 `TestPlainHTMLAnchoredImagesKept` 与
   `TestPlainHTMLCollectsDataOriginal`。原因：当时另一 agent 正在编辑 `grabber/plainhtml.go`
   （`git status` 可见其未提交修改），与 readfairy 无关。验证：单独运行这两项通过；排除
   `TestReadFairy` 后整套通过；连续 5 次全量 `-count=5` 全部通过（`ok ... 25.6s`）。
7. **Fairy Tail / NNT 第 1 章下载 exit 1** — `page 2: image validation failed ... uniform-colour
   placeholder image (~#ffffff)`。原因：源站第 2 页本来就是纯白页（已下载并用图像查看确认），
   downloader 的占位图校验将其拒绝；不是适配器取错 URL（同章其余页正常、带 Referer 的字节一致）。
   处理：不绕过校验，改用无空白页的 545/800/100 章做端到端证明，并把该内容限制写入 §5。
8. **WSL 每次调用输出 `wsl2.autoMemoryReclaim ...` 警告** — 环境噪声，非命令失败，忽略。
9. **`head -50 docs/mvp2/agents/heavy/report.md` exit 1** — 该文件不存在，仅用于查看报告格式，
   无害；改用 `sweep-family/report.md`。
10. **`find ... report.md`（首次）无输出 exit 1** — `readfairy/report.md` 尚未创建，属预期；本报告
    即为其内容。
