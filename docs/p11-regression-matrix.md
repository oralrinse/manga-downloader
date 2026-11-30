# P11H 适配器回归矩阵

对象：49 个原生适配器 + 4 个声明式家族。P10 只做了"注册顺序 + 类型"回归，
本文件按**证据等级**逐项列出，不用一个注册测试代替全部回归。

证据等级（只升不降）：

| 等级 | 含义 |
|---|---|
| STATIC | 只有注册信息与域名，无该适配器专属测试 |
| UNIT | 有专属测试文件，覆盖部分解析函数（静态 HTML 字符串/纯函数） |
| FIXTURE | 本地 httptest 服务器模拟页面，跑通 标题/章节/图片/错误 等业务链路 |
| LIVE_STRUCT | 真实公开页面结构解析通过（只读，不下载正文） |
| LIVE_CONTENT | 真实授权内容完整下载 + 打包通过 |
| BLOCKED | 有证据但外部条件不可用 |
| FAIL | 测试失败，未修复 |

本轮实测：**没有任何适配器达到 LIVE_STRUCT 新增或 LIVE_CONTENT**。P10 唯一的
LIVE_STRUCT 记录（FoolSlide `reader.deathtollscans.net`）在 2026-11-29 已返回
403 captcha，降级为 BLOCKED。没有对任何未授权站点做批量正文下载。

## 1. 逐适配器矩阵

| # | 适配器 | 模式 | 声明域名 | 证据 | 说明 |
|---:|---|---|---:|---|---|
| 1 | plain-html-browser | browser | 9 | UNIT | 选择器解析单测；浏览器路径无法离线复现 |
| 2 | baozimh | http | 4 | UNIT | 中文；章节/图片解析单测 |
| 3 | renrensm | http | 2 | UNIT | |
| 4 | mycomic | http | 1 | STATIC | 无专属测试 |
| 5 | zaimanhua | api | 2 | FIXTURE | 原生搜索 + 下载用了 httptest（`search_native_test.go`） |
| 6 | weebcentral | http | 1 | STATIC | |
| 7 | leercapitulo | browser | 1 | STATIC | 浏览器路径 |
| 8 | mangak | http | 1 | FIXTURE | httptest 全链路 |
| 9 | manganelo | http | 4 | FIXTURE | httptest 全链路 |
| 10 | mgeko | http | 1 | STATIC | |
| 11 | mangapark | http | 2 | UNIT | |
| 12 | guya | http | 3 | UNIT | |
| 13 | atsumaru | api | 1 | UNIT | |
| 14 | vortexscans | http | 1 | UNIT | |
| 15 | bigsolo | http | 1 | STATIC | |
| 16 | drakecomic | http | 1 | UNIT | |
| 17 | fmteam | http | 1 | UNIT | |
| 18 | genztoon | http | 1 | STATIC | |
| 19 | hivetoons | http | 1 | UNIT | |
| 20 | kaynscan | http | 1 | UNIT | |
| 21 | hijala | api | 1 | STATIC | |
| 22 | mangaball | api | 1 | STATIC | |
| 23 | mangataro | http | 1 | STATIC | |
| 24 | mangitto | http | 2 | STATIC | |
| 25 | mangalib | api | 1 | UNIT | |
| 26 | mangadenizi | http | 1 | UNIT | |
| 27 | roliascan | http | 1 | STATIC | |
| 28 | sacachispa | http | 1 | UNIT | |
| 29 | teamshadowi | http | 1 | STATIC | |
| 30 | taiyo | http | 1 | UNIT | |
| 31 | stonescape | http | 1 | UNIT | |
| 32 | utoon | http | 1 | UNIT | |
| 33 | comix | browser | 1 | UNIT | |
| 34 | mkissa | browser | 1 | STATIC | |
| 35 | witchtoons | http | 1 | UNIT | |
| 36 | mangahere | http | 1 | UNIT | |
| 37 | plain-html | generic | 0 | UNIT | 域无关；选择器/去重/错误处理单测 |
| 38 | inmanga | api | 1 | STATIC | |
| 39 | mangadex | api | 1 | STATIC | |
| 40 | mangafire | browser | 1 | UNIT | |
| 41 | fanfox | http | 2 | UNIT | |
| 42 | flamecomics | http | 1 | STATIC | |
| 43 | qimanga | http | 3 | STATIC | |
| 44 | bluesolo | api | 1 | STATIC | |
| 45 | luascans | http | 1 | UNIT | |
| 46 | projectsuki | http | 1 | UNIT | |
| 47 | tcb | http | 0 | UNIT | 域无关 Madara |
| 48 | jestful | http | 1 | STATIC | |
| 49 | keyoapp | http | 14 | FIXTURE | **P11 新增**；真实站点 0/14（见覆盖文档） |
| 50 | profile-madara | declarative | 0 | FIXTURE | 431 条候选；`TestProfileFullChainAllFamilies` |
| 51 | profile-mangareader | declarative | 0 | FIXTURE | 170 条候选 |
| 52 | profile-mangathemesia | declarative | 0 | FIXTURE | 71 条候选 |
| 53 | profile-foolslide | declarative | 0 | FIXTURE | 10 条候选；搜索路径覆盖测试 |

统计：FIXTURE 8（含 4 家族）、UNIT 26、STATIC 19、LIVE_STRUCT 0、LIVE_CONTENT 0、BLOCKED 1（FoolSlide 真实站点）。

## 2. 矩阵里真正自动化的部分

`grabber/regression_matrix_test.go`（P11 新增）：

- `TestAdapterDomainMatrix`：49 个原生适配器、域名形状（小写、无 scheme/路径）、
  域名重复声明检测（后者永远不可达）、域无关适配器白名单（`plain-html`、`tcb`）、
  声明域名总数下限（防止注册表被截断）。
- `TestAdapterConstructors`：ID 唯一、`New()` 非 nil、元数据完整、`Test()` 不 panic。
- `TestDomainOwnershipSorted`：重复域名稳定报错。

这些是**静态不变量**，不能替代上表的业务链路测试；文档里不把它们混为一谈。

## 3. 已知缺口（不隐瞒）

1. 19 个适配器只有注册信息，没有任何专属测试：mycomic、weebcentral、leercapitulo、
   mgeko、bigsolo、genztoon、hijala、mangaball、mangataro、mangitto、roliascan、
   teamshadowi、mkissa、inmanga、mangadex、flamecomics、qimanga、bluesolo、jestful。
2. 浏览器类适配器（plain-html-browser、leercapitulo、comix、mkissa、mangafire）
   的 JS 挑战路径无法在 CI 中复现，只能静态检查。
3. 原生适配器的图片重定向仍不经过统一 `ValidateRedirect`（见 P11I 遗留项）。
4. 没有任何适配器在本轮取得真实授权内容下载证据；这是外部条件，不是代码缺陷。

## 4. 结论

"49 个原生适配器"是注册表事实；"8 个有 fixture 业务链路（含 4 个声明式家族，原生 4 个）、
26 个有单元测试、19 个只有静态注册"才是回归事实。P11 没有把注册顺序测试当作功能回归，
也没有把候选 Profile 的 fixture 通过算到原生适配器头上。
