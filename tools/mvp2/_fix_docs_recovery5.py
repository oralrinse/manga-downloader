"""Fifth recovery-round doc refresh, anchored on the real headings."""
import io
import sys

ENGINEERING = """## 9b. Recovery round: two generic parser fixes and two new sources

The restarted site lines exposed two defects in shared code rather than in the
sites.

`Tcb.Test()` matched `manga\\/(.*)\\/$`, which requires a trailing slash, so a
Madara host that serves `/manga/<slug>` and 308-redirects to the slash-less form
never identified — `zazamanga.com` answered "site not recognised" while an
`-overlay` patched build downloaded the same series. The slug is now
`([^/?#]+)` with an optional trailing slash, which also stops
`/manga/<slug>/chapter-1/` from being read as a series called "chapter-1". The
chapter-row lookup accepts `div.wp-manga-chapter` as well as
`li.wp-manga-chapter`, because some skins wrap rows in a div.

`PlainHTML.appendPageImages` concatenated `Grabber.BaseUrl()` with a
reader-relative candidate, and `BaseUrl()` is `scheme://host` with no trailing
slash. `oremanga.net`'s Next.js reader hands back the attribute words `width`,
`height`, `blurhash`, `src`, `saver` and `puzzle` as image candidates, so the old
code requested `https://www.oremanga.netwidth`. Candidates carrying neither a
path separator nor an extension are now dropped with a warning, and real paths go
through `joinImageURL()`.

Both were proved by rebuilding from the commit (`1534841`) and downloading twice
into separate directories: `zazamanga.com` 152 pages / 10,726,030 B
(`4419cfeb7456e594…`, the same sha as the squad's overlay-patched proof) and
`oremanga.net` 120 pages / 24,783,352 B (`6ea731861158f825…`), both `verify-cbz`
exit 0. A nine-site regression over the recorded evidence (flash-manga, hentai1,
jjmhw, mangadrama, manwauu, readfairytail, tonarinoyj, webtoonoku, zazamanga)
reproduced every archive byte for byte.

## 10. Final gate at the shipped tree"""

WORKLOG = """## 恢复轮（2026-12-03 21:0x–21:5x）

两条只读小队把扫描只描述过、从未验证的簇做完了。

`madara-squad`（`docs/mvp2/agents/madara2/`）抽样 25 个「站点未被识别」的主机，股票 `tcb`
适配器 **0/25** 命中：1 个是股票 Madara、被 `Test()` 的技术细节挡住（`zazamanga.com`），
7 个是章节列表只存在于 `window.getChaptersUrl` + `data.last_page` 之后的 Madara，
6 个是 WordPress 但不是股票 Madara 系列页，10 个不是 WordPress 或已停，1 个在 Cloudflare 后。
它用 `-overlay` 补丁构建（未改任何共享文件）证明了三份可下载档案——正是这些证据使
slug 正则修法值得落地，而不是猜测。

`nextflight-squad`（`docs/mvp2/agents/nextflight/`）两处推翻了任务假设：簇是 40 个主机而不是
31 个；且 `grabber/flight.go` **没有章节列表解码器**，只有 `nextFlightStream`、
`extractBalancedJSON`、`FlightImages`。40 个今天全部不可用；20 个在解码器存在后可解，
14 个需要 `__NEXT_DATA__.pageProps` 或锚点推导，6 个纯 JS 或被墙。它用自带静态 harness
证明 `asuratoons.info`、`yaoiflix.fit` 可下载——这是未来写解码器时优先适配的对象，
不是「当前二进制能下载」的说法。

## 重启记录（2026-12-03 20:0x，按用户指示）"""

EDITS = [
    ("docs/mvp2/engineering.md", "## 10. Final gate at the shipped tree", ENGINEERING),
    ("docs/mvp2/agent-worklog.md", "## 重启记录（2026-12-03 20:0x，按用户指示）", WORKLOG),
]

for path, anchor, replacement in EDITS:
    src = io.open(path, encoding="utf-8").read()
    if anchor not in src:
        sys.exit("anchor not found in %s: %r" % (path, anchor))
    io.open(path, "w", encoding="utf-8", newline="").write(src.replace(anchor, replacement, 1))
    print("patched", path)
