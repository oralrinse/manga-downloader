# 第三方许可证与合规清单

更新：2026-11-29

本文件区分三类对象：**本项目代码**、**Go 依赖**、**归档数据与规则**。
任何一类都不包含在运行时加载第三方代码的行为。

## 1. 本项目

| 项 | 值 |
| --- | --- |
| 许可证 | **AGPL-3.0**（`LICENSE`，GNU Affero GPL v3） |
| 分发影响 | 通过网络提供修改版服务也需提供对应源码；闭源再分发不允许 |
| 新增代码 | `catalog/`、`profile/`、`grabber/generic.go` 等均为本项目原创，随项目整体适用 AGPL-3.0 |

## 2. Go 依赖（直接）

| 模块 | 版本 | 许可证（模块内 LICENSE 头） |
| --- | --- | --- |
| `github.com/PuerkitoBio/goquery` | v1.8.0 | BSD-3-Clause |
| `github.com/andybalholm/cascadia`（间接） | v1.3.1 | BSD-2-Clause |
| `github.com/chromedp/chromedp` | v0.16.0 | MIT |
| `github.com/chromedp/cdproto` | 2026-07-14 | MIT |
| `github.com/fatih/color` | v1.13.0 | MIT |
| `github.com/gen2brain/avif` | v0.6.0 | MIT |
| `github.com/ivanpirog/coloredcobra` | v1.0.1 | MIT |
| `github.com/manifoldco/promptui` | v0.9.0 | BSD-3-Clause |
| `github.com/spf13/cobra` | v1.6.1 | Apache-2.0 |
| `github.com/spf13/pflag` | v1.0.5 | BSD-3-Clause |
| `github.com/tcnksm/go-latest` | 2017-03-13 | MIT |
| `github.com/vbauerster/mpb/v8` | v8.7.3 | MIT |
| `github.com/tetratelabs/wazero`（间接） | v1.12.0 | Apache-2.0 |
| `golang.org/x/image` | v0.44.0 | BSD-3-Clause |
| `golang.org/x/term` | v0.43.0 | BSD-3-Clause |

以上均为宽松许可证（MIT/BSD/Apache-2.0），与 AGPL-3.0 兼容；未引入 GPL
运行时库。`gen2brain/avif` 通过 `-tags nodynamic` 以 wazero（WASM）
解码，不分发原生二进制。

## 3. 归档仓库（65 个）

按 GitHub API 的 `license.spdx_id` 统计：

| 许可证 | 仓库数 | 说明 |
| --- | --- | --- |
| 无声明 / `null` | 24 | 未授予明确许可，**不得复制其代码** |
| MIT | 15 | 可复用，需保留版权声明 |
| Apache-2.0 | 13 | 可复用，需 NOTICE/变更说明 |
| GPL-3.0 | 8 | 若复制代码将传染 AGPL-3.0 项目（本项目已 AGPL，兼容但需保留） |
| MPL-2.0 | 2 | 文件级 copyleft，修改 MPL 文件需公开该文件 |
| Unlicense | 1 | 公有领域 |
| NOASSERTION | 1 | 无法识别，按“未授权”处理 |
| AGPL-3.0 | 1 | 与本项目同许可证 |

## 4. 规则数据（4,802 条）

`source_rules.license` 分布：

| 许可证 | 文件数 |
| --- | --- |
| Apache-2.0 | 2,523 |
| GPL-3.0 | 1,263 |
| MIT | 541 |
| unknown / 空 | 475 |

这些文件**只被静态分析**：本项目读取文本、记录路径/SHA256/许可证，不编译、
不解释、不复制其代码。`catalog` 只嵌入站点名、URL、语言、状态等事实字段。

## 5. Profile 的版权边界

`profile` 只包含：

- 站点名称、域名、语言（事实数据，来自 65 个仓库的公开元数据）；
- 家族选择器（如 `li.wp-manga-chapter`，在多个 GPL-3.0/MIT 实现中重复出现的
  功能性结构，未复制实现代码）；
- 来源仓库/文件路径与许可证（可追溯）。

**风险**：GPL-3.0 的 Kotatsu/Mihon 解析器可能主张选择器集合构成实质性部分。
当前缓解：不复制源文件、不复制函数体、不引入运行时；每条 profile 标注
`license` 与 `provenance`，启用前需人工确认。若未来要分发含 GPL 派生选择器的
profile 包，应就此单独做法务评估。

## 6. 明确不做的事

- 不执行仓库中的安装脚本、构建脚本或扩展代码；
- 不加载 JS/Kotlin/Rust/WASM 扩展；
- 不把 APK/JAR/SO 内容反编译或链接进二进制；
- 不把归档站数量当作“已支持站点”宣传；
- 不启用授权状态为 `unknown` 的 profile。

## 7. 交付物清单

| 文件 | 内容 |
| --- | --- |
| `dist/manga-downloader-windows-amd64.exe` | Windows x86_64 |
| `dist/manga-downloader-linux-amd64` | Linux x86_64 |
| `dist/manga-downloader-linux-arm64` | Linux ARM64 |
| `dist/SHA256SUMS.txt` | 三个二进制的 SHA-256 |
| `catalog/data/catalog-v1.json.gz` | 嵌入的目录快照 |
| `profile/data/profiles-v1.json.gz` | 嵌入的候选 profile |
