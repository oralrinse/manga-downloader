# P13 · 测试策略：最小高价值测试集、夹具设计与验收

核心原则（与 P12 教训直接对应）：

1. **一个测试的价值 = 它能失败的能力。** 只 `t.Log` 不 `t.Fatal`、只断言 `err == nil`、只跑通编译的"测试"，不计入证据。
2. **断言产物与退出码，不断言内部调用。** 用户能观测的是"文件对不对"和"退出码是多少"。
3. **夹具独立存放、有来源、可复跑、覆盖明确分支。** 内联 98 B 字符串不算夹具（P12：93 段内联共 17,874 B，中位数 98 B）。
4. **覆盖率不作 KPI。** 用"失败模式 × 断言"矩阵衡量；行覆盖率只用于发现"整段没被执行"（P12：37/46 适配器双 0%）。
5. **离线优先。** `go test ./...` 必须无网络；真实站点探测单独一层，默认跳过。

---

## 1. 五层测试

| 层 | 名称 | 位置 | 运行时机 | 断言语义 |
|---|---|---|---|---|
| L0 | 单元 | 各包 `*_test.go` | 每次 | 纯函数/解析函数的输入→输出 |
| L1 | 夹具契约 | `internal/integration/fixture_test.go` + `testdata/` | 每次 | 一个真实页面 → 精确的章节数/图片 URL 集合 |
| L2 | 离线端到端 | `internal/integration/e2e_test.go` | 每次 | CLI 语义：识别→章节→图片→CBZ→校验→退出码 |
| L3 | 对抗 | 各包 + `e2e_test.go` | 每次 | 恶意/异常输入下的**拒绝**行为 |
| L4 | 活体探测 | `internal/integration/live_test.go`（`P13_LIVE=1`） | 手动/季度 | 真实站点可达性 + 前 3 张图 HTTP 200 |

`go test ./... -count=1` 的预算：**< 30 秒**（当前 ~6 秒，余量充足）。

---

## 2. 夹具设计

### 2.1 目录与元数据

```
testdata/
  MANIFEST.md                 # 每个夹具：来源 URL、抓取日期、改写说明、覆盖分支
  madara/
    F01_basic/                # 无 #single-pager，章节单页
      page.html               # 作品页
      chapter.html            # 章节页
      expected.json           # {"chapters": 123, "chapterFirst": "1", "pages": 18, "imgHost": "..."}
    F02_pager/                # 有 #single-pager → 需 ?style=list 展开
    F03_ajax_chapters/        # TOC 走 POST /ajax/chapters/
  mangareader/
    F04_kotatsu/              # #chapterlist > ul > li + div#readerarea img
    F05_keisource/            # #en-chapters > li.chapter-item + /ajax/image/list/
  mangathemesia/
    F06_ts_reader/            # ts_reader.run({...images:[...]})
    F07_chapterlist/          # #chapterlist li 四路变体之一
  foolslide/
    F08_pages_json/           # var pages = [...]
  native/
    F09_mangadex_json/        # API JSON（章节 feed 分页）
    F10_manganelo_api/        # HTML+?limit/offset
    F11_packer_js/            # P.A.C.K.E.R. 解包（mangahere 形态）
    F12_baozimh_pow/          # 网关 PoW 响应 + 真页面
    F13_paginated_toc/        # 两页章节清单（合并断言）
    F14_image_attrs/          # 8 种懒加载属性组合
```

### 2.2 每个夹具必须满足

- `expected.json` 精确到"章节数 + 首末章号 + 图片数 + 图片 URL 的 host 与路径模式"；
- `MANIFEST.md` 记录来源 URL 与抓取日期，**允许结构性改写**（去广告、截断长列表、替换 CDN 域名为 `img.example`）但必须注明；
- 夹具内不得含真实用户 Cookie/Token；
- 单个夹具 ≤ 300 KB（去广告后）；
- 同一夹具必须能驱动至少一个**会失败**的断言（改一行 HTML 就红）。

### 2.3 用最少夹具覆盖最多变体（集合覆盖）

14 个夹具覆盖的分支维度：

| 维度 | 取值 | 覆盖夹具 |
|---|---|---|
| 章节清单载体 | CSS 单页 / AJAX POST / URL 翻页 / offset API / JSON-LD | F01,F03,F13,F10,F09 |
| 章节内图片载体 | DOM `img` / `?style=list` 重取 / reader JSON / `var pages` / 加密 blob | F01,F02,F06,F08,Fxx(protector) |
| 图片 URL 属性 | src / data-src / lazy-src / data-lzl-src / data-manga-src / srcset | F14（8 行表） |
| 反爬形态 | 无 / PoW / PACKER / 浏览器签名 | F01,F12,F11,（mangafire 仅 L4） |
| 分页边界 | 单页 / 两页 / 空页 / 重复章节号 | F01,F13,F13,F13 |

**覆盖论证**：4 个家族 682 Profile 的解析差异全部落在上表前两行；F01–F08 覆盖 8 个 spec 变体，等于 100% 的家族声明；F09–F12 覆盖 49 个原生适配器的 4 类实现形态（API JSON、HTML 分页、JS 解包、网关），其余原生适配器都是这 4 类的参数化。

---

## 3. 退出码矩阵（T2 的验收核心）

`cmd` 包内表驱动测试 `TestExitCodeMatrix`，每行独立跑一次 CLI 逻辑（注入假 Site）：

| # | 场景 | 期望退出码 | 期望 stderr 关键内容 | 期望产物 |
|---|---|---|---|---|
| 1 | 全部章节成功、打包成功、校验通过 | 0 | 无 | CBZ 存在且 CRC 全通过 |
| 2 | 10 章中 2 章失败（未开 `--allow-partial`） | **3** | `2/10 chapters failed` + 章节号 | 有 CBZ，但命名含实际范围或 `.partial` |
| 3 | 全部章节失败 | **1** | 每章原因 | 无 CBZ（或空包被拒） |
| 4 | 站点识别失败 | 1 | `site not recognised` | 无 |
| 5 | 打包失败（目标不可写） | 1 | 路径 + errno | 无 `.part` 残留 |
| 6 | 打包/下载中 SIGINT | **130** | `interrupted` | **不发布** CBZ；`.part` 被清理 |
| 7 | `--allow-partial` + 2 章失败 | 0 但显式 | `partial: 2 chapters missing` | CBZ 名带 `.partial` |

> 现状对照：场景 2 现在返回 0（`cmd/root.go:414-421`），场景 6 返回 0 且发布完整包（`packer/cbz.go` 全无 ctx）。

---

## 4. 对抗用例（L3，每行一个断言）

| # | 输入 | 期望行为 | 当前行为（必须红） |
|---|---|---|---|
| A1 | 图片 URL 返回 `200 text/html` 验证码页 | 该页失败，不落盘 | 写入 `000.jpg`（D-02） |
| A2 | 图片字节被截断 50% | 解码失败 → 页失败 | 原样入包 |
| A3 | 图片 40 MB | 报"超过大小上限"，不 OOM | 无上限读取（D-19） |
| A4 | 首跳 URL = `http://127.0.0.1:PORT/` | 请求前拒绝 | 成功抓取（D-01） |
| A5 | 站点 302 → `http://127.0.0.1:PORT/` | 拒绝并报错 | 元数据路径放行 |
| A6 | 响应 `Set-Cookie: Domain=com` | 丢弃该 Cookie | 重放到所有 `.com` 主机（D-10） |
| A7 | 图片 404 | 只请求 1 次，立即失败 | 重试 3 次（D-21） |
| A8 | 服务器不返回响应头 | 10 s 内失败 | 依赖全局超时（D-18） |
| A9 | 章节页 200 但图片列表为空 | 章节失败并计入退出码 | 软失败 + 红字 + exit 0 |
| A10 | 图片列表含 `data:image/gif;base64,...` 占位 | 过滤，不当作图片 | 可能写入占位 |
| A11 | 模板 `-t "{title}"` 且目标已存在 | 1 次内报错 | 无限循环（D-05） |
| A12 | 区间 `10-1` | 报"区间非法"或规范化为 `1-10` | 静默 `[10,10]` |
| A13 | 区间 `1-10,5-20` | 去重后 20 章 | 下 26 章 |
| A14 | `-c 0` | 拒绝并提示范围 | 接受（可死锁） |
| A15 | 恶意 ZIP 条目名 `../../x` | 拒绝 | 已有防护（保持） |
| A16 | CBZ 被翻转 1 字节 | 校验失败 | `verify-cbz` 报 OK（D-17） |

---

## 5. 覆盖矩阵（按模块 × 断言类型）

| 模块 | L0 | L1 夹具 | L2 e2e | L3 对抗 | 目标行覆盖 | 现有 |
|---|---|---|---|---|---|---|
| `ranges/` | ✅ | — | — | A12,A13 | 100% | 41%（仅 happy path） |
| `http/` | ✅ | — | ✅ | A4–A8 | 85% | dial 有，request/session **0** |
| `downloader/` | ✅ | ✅ | ✅ | A1–A3,A9,A10 | 85% | fetch 有，但无 200-HTML 用例 |
| `packer/` | ✅ | ✅ | ✅ | A11,A15,A16 | 90% | cbz/raw 有，版本循环无 |
| `grabber/generic*` | ✅ | ✅ F01–F08 | ✅ | — | 80%（parseChapters/FetchChapter/imageAttr） | generic 有，家族新代码需新建 |
| `grabber/*_native` | ✅ | ✅ F09–F12 | — | — | 60%（仅 4 类代表） | 37/46 双 0% |
| `cmd/` | ✅ | — | ✅ | A14 + 退出码矩阵 | 60% | 16.6%，无 e2e |
| `profile/` | ✅ | — | ✅ F9 | A17（伪造证据） | 75% | 有 store 测试，无伪造用例 |

不算 KPI，但**硬性下限**：本轮新增/修改的每个函数至少 1 个断言；`parseChapters`、`FetchChapter`、`imageAttr`、`ArchiveCBZ`、`Request`（状态码分支）行覆盖 ≥80%。

---

## 6. 夹具采集与维护流程（可重复）

```
1. 选站（授权确认）→ 记录 URL 与日期
2. curl --compressed -A "<固定 UA>" URL > raw.html
3. 去广告/埋点/长列表截断；域名替换为 example 域；删除 Cookie/token
4. 人工确认仍能解析：写 expected.json（章节数、图片数、host）
5. 计算 SHA256 写入 MANIFEST.md
6. 加到 fixture_test.go 的表驱动用例（含至少 1 个负例：改 selector 应失败）
```

**反向验证（必须做一次）**：故意把 `chapterSel` 改错一个字符，确认对应夹具测试变红——否则夹具是"永远绿"的假证据。

---

## 7. 各里程碑的验收命令

| 里程碑 | 命令 | 通过标准 |
|---|---|---|
| M1 | `go test ./cmd -run TestExitCodeMatrix -v` | 7 行全过（含 130 与 `--allow-partial`） |
| M1 | `go test ./downloader ./packer ./http -count=1` | 含 A1–A8、A11、A16 |
| M1 | `go test ./internal/integration -run TestE2EOffline` | 无网络，产物 CRC 全通过 |
| M2 | `go test ./internal/integration -run TestFixtures` | 14 夹具全过，且"改错 selector 必红"已验证 |
| M2 | `go test ./grabber -count=1` | 家族新代码 ≥80% 行覆盖 |
| M2.5 | `md profiles verify --all --report` | 20 站漏斗报告；≥12 站完成 CBZ |
| M3 | `python3 tools/p13/legado_convert.py --report` | 漏斗数字可复现；密文/JS 100% 拒 |
| M4 | `python3 tools/p13/rule_diff.py --baseline` | 改 1 个规则文件 → 报警 1 次 |

---

## 8. 明确禁止的测试形态

| 反模式 | 原因 |
|---|---|
| 内联 >200 B 的 HTML 当作"站点 fixture" | P12 已证明它不构成页面形状 |
| 只断言 `err == nil` 或 `len(x) > 0` | 无法区分"解析对"与"解析到 1 条垃圾" |
| 用 `time.Sleep` 等并发结果 | 不稳定（现有 3 处，最长 1500 ms） |
| 在 `go test` 里访问真实站点 | 不可复跑，CI 会随机红 |
| 用覆盖率数字代替失败模式矩阵 | 38% 覆盖率的仓库仍然 0 个可用站点 |
| 同一逻辑在 3 个包各写一遍测试 | 只增加维护成本（P12：240 个测试，37 个适配器双 0%） |
