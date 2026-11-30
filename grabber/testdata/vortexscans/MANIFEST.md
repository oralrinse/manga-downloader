# vortexscans QA fixtures（独立抓取）

- 抓取者：`vortex-qa`（独立于 `vortex-impl` 与 squad 的 `fixtures/`）
- 抓取时间：2026-11-29 22:10 +08:00（WSL2）
- 出口：`http://127.0.0.1:10808`（直连被 Cloudflare WAF 403；见 `site-spec.md` §1）
- 目标：`https://vortexscans.org/series/60-frames-ahead`（postId `732`）
- 脱敏：**无 Cookie、无 `cf_clearance`、无 Authorization/Token、无账号信息**。仅对页面里的第三方公开配置做了占位替换：
  - Sentry DSN → `https://REDACTED@example.invalid/0`（含 `\/` 转义副本）
  - GA id `G-V9G135K1M6` → `G-REDACTED`
  - AdSense `pub-1686453183188544` → `pub-REDACTED`
  - 图片 URL 本身无签名参数（`storage.vortexscans.org/...webp`，无 `?` query）
- 原始响应逐字节保存，未裁剪 DOM；上面三处替换是唯一改动。

## 文件清单

| 文件 | 来源 URL（均经代理 GET） | 字节 | sha256 | 覆盖分支 |
|---|---|---:|---|---|
| `api-post-60-frames-ahead.json` | `https://api.vortexscans.org/api/post?postSlug=60-frames-ahead` | 3010 | `1f0ebe175e6054a8efc02d0b3542b60393336e8c594fc0927c2dbe047ad38c51` | 正常标题/章数；`totalChapterCount=5`、`firstChapter=1`、`lastChapter=6` |
| `api-chapters-60-frames-ahead.json` | `https://api.vortexscans.org/api/chapters?postId=732` | 3141 | `591e49a2275f24544e40e84c204e7e652f4b8ae9f2834898be24d288f54a28ac` | 真实章节数组（5 条：6,4,3,2,1；chapter-6 锁）；号段 1,2,3,4,6（缺 5） |
| `api-chapter-35252.json` | `https://api.vortexscans.org/api/chapter?chapterId=35252` | 7021 | `44621c089066efe789d58230673601352e0274187ce6f5385380e000c486b255` | 章图片 `images[]` 30 条，`order` 0..29（页面图数交叉核对用） |
| `reader-chapter-2.html` | `https://vortexscans.org/series/60-frames-ahead/chapter-2` | 173810 | `cace05195a9e451e58f5f5f1262afcc25695d0be694faeefde9557b9f07592df` | 未锁章阅读页，30 个 `img[data-reader-page-image]` |
| `reader-chapter-6-locked.html` | `https://vortexscans.org/series/60-frames-ahead/chapter-6` | 143860 | `49e76f0002bfbbf104ee8b4c655346abe7f7f48165ae8e415541fc6a328c7f0c` | 锁章阅读页 200 但 0 个 `img[data-reader-page-image]` |
| `api-post-missing-title.json` | 由 `api-post-60-frames-ahead.json` 派生 | 2981 | `c1e5f506568378de962fc0ee53f9450b2534ca76e3039ded4422a26a391705ca` | 缺 `post.postTitle`（派生：删除该键，其余字节语义不变） |
| `api-post-missing-id.json` | 同上派生 | 3002 | `28ae101a320960d289550adca2a7881fc7715868b62f02a86754e4c866e76098` | 缺 `post.id`（派生：删除该键） |
| `api-chapters-empty.json` | 派生 | 25 | `f51270bcaf010b28223ae653ed411703b7584458fb1f6888a1d55ddde94c41ee` | `{"post":{"chapters":[]}}` 空数组 |
| `api-post-malformed.json` | 派生（真实响应前缀截断） | 30 | `c60189bd45775012d83b48cdf6c481adea2e089b7475cfde275017f80320c7b1` | 非 JSON（截断的 `post` 对象） |

## 现场数据与冻结 spec 的差异（重要）

`site-spec.md` §3 第 34 行与 §6.1 写 `/api/chapters` 返回 **6 条、号段 1…6**。2026-11-29 22:10 实测：

```
/api/post        : totalChapterCount=5, firstChapter={1}, lastChapter={6}
/api/chapters    : 5 条 -> chapter-6, chapter-4, chapter-3, chapter-2, chapter-1
                   号段 {1,2,3,4,6}（chapter-5 不存在）
/chapter-5       : HTTP 404
系列页锚点        : chapter-1/2/3/4/6（5 个）
```

即：**数组条数 = 5，数组本身与 `totalChapterCount=5` 一致；"6" 来自 `lastChapter.number`，不是数组条数**。`site-spec.md` 所说"6 条"在当前采集时刻不成立（可能采集时 chapter-5 犹在、或把 `lastChapter.number` 当成了条数）。验收以 `/api/chapters` 数组为准：5 条，号段 1,2,3,4,6（缺 5 是站点数据缺口，非适配器缺陷）。本目录 fixture 原样保留该状态。

## 复现命令

```bash
P=http://127.0.0.1:10808
curl -sS -x $P -H 'Accept: application/json' 'https://api.vortexscans.org/api/post?postSlug=60-frames-ahead' -o api-post-60-frames-ahead.json
curl -sS -x $P -H 'Accept: application/json' 'https://api.vortexscans.org/api/chapters?postId=732' -o api-chapters-60-frames-ahead.json
curl -sS -x $P -H 'Accept: application/json' 'https://api.vortexscans.org/api/chapter?chapterId=35252' -o api-chapter-35252.json
curl -sS -x $P 'https://vortexscans.org/series/60-frames-ahead/chapter-2' -o reader-chapter-2.html
curl -sS -x $P 'https://vortexscans.org/series/60-frames-ahead/chapter-6' -o reader-chapter-6-locked.html
```
