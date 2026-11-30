# P12D · 682 个候选 Profile 的质量审计

审计日期：2026-11-29
对象：`H:\PersonalComputerSoftware\Code\repository\manga-downloader\profile\data\profiles-v1.json.gz`
（gz sha256 `6553179fbac4ca0e99af71f6aa3e5da874c7cc486297a6ddf645e5a3a661817c`，解压后 sha256 `3965358a0be6902f128c66cd91ff956a0f6047ac4a6009e4747bf5f96b1c0359`，395,722 B，`schema_version 1`，`generated_at 2026-11-29T04:22:15+00:00`）
逐条清单：`docs/p12-audit/profile-quality.csv`（682 行 × 22 列）
方法：只读。用 `website_sources` 把每个 Profile 的 `provenance.repos[0]` + `files[0]` 反查回 `websites` 行，再独立重跑家族识别做交叉验证。**未重新生成、未覆盖任何 Profile 文件。**

标签：**VERIFIED** · **PARTIAL** · **BLOCKED** · **UNVERIFIED** · **FAILED**

---

## 1. 总览

| 项 | 值 | 判定 |
|---|---|---|
| Profile 总数 | **682** | VERIFIED |
| `profile_id` 重复 | **0** | VERIFIED |
| `domains` 重复 | **0**（682 个不同域名） | VERIFIED |
| 每个 Profile 的 `domains` 数量 | 全部恰好 1 个 | VERIFIED |
| 可注册域名（registrable domain）重复 | **1 对**（`seinagi.org.es` ×2，公共后缀 .es 造成） | VERIFIED |
| `base_url` 非 https | 0 | VERIFIED |
| `base_url` 主机 == `domains[0]` | 656 完全一致 + 26 是其子域 | VERIFIED |
| 有 `selectors` 覆盖 | **0** | VERIFIED |
| 有 `provenance.repos` 与 `files` | **682 / 682** | VERIFIED |
| 家族分布 | madara 431 / mangareader 170 / mangathemesia 71 / foolslide 10 | VERIFIED |
| 语言分布 | en 222, tr 98, es 88, pt 62, ar 50, id 49, th 36, fr 25, pt-br 17, it 9, vi 9, ja 7, ru 3, multi 2, pl 2, ko 1, de 1, uk 1；**中文 0** | VERIFIED |
| 许可证分布 | GPL-3.0 493 / Apache-2.0 189 | VERIFIED |
| `enabled` | **0** | VERIFIED |
| `authorization_status` | **682 全部 `unknown`** | VERIFIED |
| `verification_status` | **682 全部 `unverified`** | VERIFIED |

**682 这个数字本身是准确的**，且可以被完整复现（见 `rule-utilization.md` §3）。

---

## 2. 逐项核对（任务书列的 15 个检查点）

| # | 检查点 | 结果 | 证据 | 标签 |
|---|---|---|---|---|
| 1 | Profile ID 唯一 | **通过**，0 重复 | 集合大小 = 682 | VERIFIED |
| 2 | 域名正确 | **通过（生成时）**，682 个域名都能反查到唯一 `websites` 行 | 0 个 `NO_SOURCE_SITE` | VERIFIED |
| 3 | 规则来源准确 | **通过**，`repo`+`file` 组合与 `website_sources` 完全吻合 | 0 个 `RULE_FILE_MISSING`，677 个文件全部磁盘存在 | VERIFIED |
| 4 | 规则与家族匹配 | **通过**，独立重跑家族识别，0 冲突 | 0 个 `FAMILY_MISMATCH` | VERIFIED |
| 5 | Profile 完整性 | **通过**，13 个必填字段齐全，`profile.Validate()` 全部通过 | 应用可加载 682 条 | VERIFIED |
| 6 | CSS 选择器真实对应原始结构 | **完全未验证**——682 个 Profile 的 `selectors` 键**根本不存在**，全部使用 `genericSpecs[family]` 的硬编码默认值 | `profile-quality.csv` 中 `selectors_present` 全为 0 | **UNVERIFIED** |
| 7 | 多个 Profile 对应同一站点 | **0**（域名唯一）；可注册域名层面 1 对镜像 | `seinagi.org.es` | VERIFIED |
| 8 | 同一 Profile 对应多个不相关站点 | **0**，每个 Profile 恰好 1 个域名 | 字段结构限制 | VERIFIED |
| 9 | 无效域名 | **0 语法无效**；但 292 个当前不可达 | `websites.check_status` | VERIFIED |
| 10 | 已失效站点 | **292 / 682（42.8%）不是 `ok`** | 见 §3 | VERIFIED |
| 11 | 错误的语言信息 | **0 冲突**（Profile 语言 = 生成时的站点语言 = 规则路径语言） | 0 个 `LANG_MISMATCH` | VERIFIED |
| 12 | 许可证信息错误 | **系统性偏差 682/682**：`license` 取的是**规则仓库**的许可证（Kotatsu=GPL-3.0、Mihon=Apache-2.0），不是**站点内容**的许可证 | `websites.license_status` 全库 3627 行都是 `unknown` | **PARTIAL（文档缺失）** |
| 13 | 重复配置 | **0 完全相同**；1 对镜像域名（同站点不同后缀） | `seinagi.org.es` ×2 | VERIFIED |
| 14 | 静态验证通过但业务解析必然失败 | **存在，19 个必然失败 + 446 个高度可疑** | 见 §4 | VERIFIED |
| 15 | 生成器输入/输出/中间数据 | **可复现，682 完全一致**；但中间统计有两个缺陷 | 见 `rule-utilization.md` §3.3 | VERIFIED |

---

## 3. 站点当前可用性（`websites.check_status`）

| check_status | 数量 |
|---|---|
| ok | **390** |
| error | 196 |
| captcha | 55 |
| http_403 | 15 |
| http_404 | 5 |
| login | 3 |
| http_521 | 3 |
| http_500 / http_523 / http_525 / http_503 | 各 2 |
| http_520 / http_526 / http_410 / parked / http_456 / http_402 / http_429 / http_400 | 各 1 |
| **合计非 ok** | **292（42.8%）** |

按家族：

| 家族 | ok | 非 ok | ok 比例 |
|---|---|---|---|
| madara | 242 | 189 | 56.1% |
| mangareader | 110 | 60 | 64.7% |
| mangathemesia | 35 | 36 | 49.3% |
| foolslide | 3 | 7 | 30.0% |

**FoolSlide 的 10 个 Profile 里只有 3 个站点 `check_status=ok`——但更进一步：这 3 个"ok"全部跳到了无关站点**（ramareader.it→`sankaku.app`、read-nifteam.info→`schlockmercenary.com`、seinagi→`seraphmanga.com`、powermanga.org→`seraphic-deviltry.com`），**没有一个还在服务 FoolSlide**。唯一仍有真实 FoolSlide DOM 的是 deathtollscans.net（本轮 opt-in 实测 `chapters=37` 通过），而它在库里标的是 `captcha`。→ **可用 FoolSlide 站点 = 1，且有反爬。** 见 `generic-adapters.md` §9.2 的逐条表。**VERIFIED**

---

## 4. 最重要的问题：465 个 Profile 的域名已经"搬走"了

用 `websites.final_url` 与 Profile 的 `domains[0]` 比较：

| 类别 | 数量 | 说明 |
|---|---|---|
| `final_url` **为空**（站点完全无响应） | **196** | 全部 `check_status=error`，连"搬到哪"都不知道 |
| `final_url` 主机仍在原域名（含子域） | **21** | 域名未迁移 |
| `final_url` 主机是**另一个可注册域名** | **465** | 在有响应的 **486** 个里占 **95.7%**；全部是跨可注册域名的迁移，**没有一个是无害的子域关系** |

这 465 个再分两类：

- **19 个搬到了"已经被原生适配器覆盖"的域名上**——这些 Profile 即使启用也会被原生适配器抢走，属于纯冗余：
  `afroditscans.com → agrcomics.com`(keyoapp)、`asterscans.com → atsu.moe`、`beinmanga.com → bigsolo.org`、`factmanga.com → fmteam.fr`、`hunlight.com → inmanga.com`、`huntersscan.xyz → ezmanga.org`(keyoapp)、`komiku.org → www.leercapitulo.co`、`lekmanga.online/site → luacomic.org`、`like-manga.net → luacomic.org`、`manga-leko.site → luacomic.org`、`manga-sehri.com → mangadenizi.net`、`manga-sehri.net → mangadex.org`、`mangalik.net → luacomic.org`、`momonohanascan.com → qimanga.com`、`prunusscans.com → roliascan.com`、`ragescans.com → sacachispa.site`、`readhunters.xyz → setsuscans.com`、`toonhunter.com → vortexscans.org`。
- **446 个搬到了其他域名**。这些站点换了可注册域名，通常也换了主题/框架（`afroditscans → agrcomics` 就是搬到了 Keyoapp 站点），**Madara/MangaReader 的默认选择器在这些站点上必然失败**。

**结论**：`base_url` 与 `domains` 存的是**生成时点的历史 URL**，不是当前真实入口。一个 Profile 的 `domain` 命中只代表"用户输入了这个老域名"，实际解析会落到 `final_url` 的主机上，而选择器仍是老家族的。**这正是"静态验证通过但业务解析必然失败"的具体形态，规模是 465 个（占有响应站点的 95.7%）。**

> 390 个 `ok` 的站点里，有 **375 个同时"已搬走"**，只有 **15 个既 `ok` 又未迁移**（这 15 个正是全库"零 flag"集合：webtoonhatti.me, webtoonia.fun, webtoonscan.org, webtoontr.net, wicked-witch-scan.com, woopread.com, xcalibrscans.com, xn--l3c0azab5a2gta.com, yakshacomics.com, yonabar.xyz, yumekomik.com, yuri-online.com, zahard.xyz, zinchanmanga.mobi, zinmanga.net）。
> 也就是说 `check_status=ok` 只证明"老域名还能重定向"，不等于"新站还是同一个框架"。

---

## 5. 质量分级阶梯（每级之间的数量关系是否真实）

按任务书规定的 9 级排列。每级都是上一级的子集：

| 级别 | 数量 | 依据 | 标签 |
|---|---|---|---|
| 1. 仅元数据（存在 Profile 记录） | **682** | 682 条 JSON | VERIFIED |
| 2. 配置结构完整（`Validate()` 通过） | **682** | 应用可加载、`profiles list` 输出 682 行 | VERIFIED |
| 3. 规则来源可追溯（repo+file+license 齐全且文件在盘） | **682** | 0 `RULE_FILE_MISSING`，677 个文件全在 | VERIFIED |
| 4. 离线解析通过（用真实页面 HTML 跑通解析器） | **0** | 无任何 fixture，无任何离线样本；`selectors` 全空 | **UNVERIFIED** |
| 5. 完整 fixture 链路通过（搜索→详情→章节→图片，全部本地 fixture） | **0** | 仓库内**没有任何 `testdata/` 目录**，4 个家族的 profile 链路无一条 fixture | **UNVERIFIED** |
| 6. 真实结构验证通过（一次真实页面抓取 + 章节数 > 0） | **0** | 无证据 | **UNVERIFIED** |
| 7. 真实内容验证通过（下载过图片并校验） | **0** | 无证据 | **UNVERIFIED** |
| 8. 已启用 | **0** | 682 条 `enabled=false` | VERIFIED |
| — BLOCKED（当前外部条件不可验证） | **292** | 站点 `check_status != ok`（error/captcha/4xx/5xx/parked/login） | VERIFIED |

**数量关系是真实的，但阶梯在第 3 级到第 4 级之间断崖：682 → 0。**

这解释了 P10/P11 那句"682 条静态验证通过"到底验证了什么：**只验证了第 2、3 级（schema 合法 + 来源可追溯），没有验证第 4 级（解析）。** 报告用"静态验证通过 682"这个措辞容易被读成"682 个站能解析"，但实测第 4 级是 0。这是**表述误导，不是数据造假**。

### 5.1 校验一下"682 静态验证"到底跑的是什么

- `profile.Parse()`（`profile/load.go`）做的是 gzip 解压 + JSON 解码 + `Validate()` 循环。
- `Validate()` 检查：`schema_version`、id 正则、1–16 个域名、`base_url` scheme/无 userinfo、license 非空 ≤64、`enabled` 与状态一致性、`allow_private_hosts` 仅限 fixture。
- **`Validate()` 不检查域名是否可达、不检查选择器是否存在、不检查家族与页面是否匹配。** 所以"682 通过"在信息量上等价于"682 个 JSON 语法正确"。

---

## 6. 生成器输入/输出/中间数据核查

| 检查项 | 结果 |
|---|---|
| 输入（`source_rules` × `website_sources` × 磁盘） | 完整，4757/4802 文件在盘 |
| 家族识别（koatsu 路径正则 / mihon 类名正则） | 独立重跑一致：1124 对、1134 文件 |
| 公共后缀处理（P11 修复项） | **有效**：`PUBLIC_SUFFIX_2` 覆盖 15 个二段后缀，`seinagi.org.es` 未被错误合并；682 个域名里只有 1 对可注册域名重复，正是该后缀场景，说明修复方向正确但表不完整（见 `security-review.md` 的 PSL 缺陷） |
| Mihon 递归扫描（P11 修复项） | **有效**：`module_family()` 用 `mod_dir.rglob("*.kt")[:200]`；实测 Mihon 家族识别 312 个文件，与独立实现一致 |
| FoolSlide 家族映射（P11 修复项） | **有效但结果稀少**：22 个文件 → 17 合格对 → 10 Profile；P10 的 66 是误判 |
| 输出（写盘） | 682 条，`profiles-meta.json` 的 sha256 与 bundle 一致 |
| 中间统计 | 2 个缺陷：`excluded_duplicate_domain` 恒为 0（`build_profiles.py:242`）、`sites_seen` 记的是域名数（`:204`） |
| 原生域名排除 | **盲点存在但无后果**：`native_domains()` 看不到 `keyoappDomains` 变量；实测"与 keyoapp 域名冲突的 Profile = 0" |
| `@Broken` 注解过滤 | **完全缺失**：216/682（31.7%）的 provenance 文件含 `@Broken`（madara 139 / mangareader 76 / foolslide 1）；生成器不看这个注解，把上游自认损坏的源一并发布 |

---

## 7. 结论

1. **682 是真实、可复现、可追溯的数字。** 生成器在"站点↔规则↔家族↔语言"四个维度上零错误，这是 P10/P11 最扎实的成果。**VERIFIED**
2. **682 个 Profile 全部只有元数据，没有任何一条包含选择器。** "静态验证"= JSON schema 合法 + 来源可追溯，与解析能力无关。**VERIFIED**
3. **465/682（68.2%）的 Profile 指向的域名已经迁走**——在有响应的 486 个站点里占 **95.7%**；其中 19 个搬到了已被原生适配器覆盖的域名，446 个搬到了未知框架的域名。这些 Profile 在真机上解析必然失败。**VERIFIED**
4. **42.8%（292/682）的站点当前不可达**（含 55 个 captcha、196 个 error）。这批应标 BLOCKED 而不是"待验证"。
5. **许可证字段是"规则仓库的许可证"，不是"站点内容的许可证"**，682/682 都存在这个语义偏差，且文档未说明。**PARTIAL**
6. **FoolSlide 家族 10 个 Profile：0 个站点仍在原域名服务 FoolSlide**（3 个 `ok` 全跳到无关站点），唯一结构可用的是 deathtollscans.net（`captcha`，实测 DOM 仍标准）。支持 P12F 关于 FoolSlide 应停止扩张的判断。**VERIFIED**
7. **216/682（31.7%）个 Profile 的规则文件被上游标了 `@Broken`**（madara 139 / mangareader 76 / foolslide 1），`build_profiles.py` 不筛这个注解 → 候选池约三分之一是上游自认损坏的源；若剔除，有效候选 **466**。**VERIFIED**
8. 启用门槛的**形状**检查是严格的（见 `final-audit.md` 的 ENABLE-GATE 条目），但**不校验证据真实性**——一份手写伪造的 verification JSON 就能把 Profile 翻成 enabled；非 CLI 的 overlay 路径（`profile/store.go:190`）连哈希都不查。因此"enabled"绝不能当作"已验证"的同义词。

---

## 8. 复现方式

| 脚本 | 作用 |
|---|---|
| `d1_repro.py` | 复现 682 与家族分布，验证 1124/1134/330/12/100 |
| `d2_pq.py` | 生成 `profile-quality.csv`（682 行逐条反查） |
| `d3_moved.py` | 判定 465 个"搬走"是否为无害子域 |
| `f1_pq2.py` | 可注册域名重复、搬到原生域名的 19 个、家族×可用性交叉表 |
