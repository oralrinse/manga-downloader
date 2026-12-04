# Windows 快速开始

本文只写本次候选 EXE 实际跑过的功能。测试站点为公开、免登录的 Guya/Cubari。

## 安装

把这两个文件放在同一文件夹，例如 `D:\Tools\manga-downloader`：

- `manga-downloader-windows-amd64.exe`
- `verify-cbz.exe`

在该文件夹空白处打开 PowerShell。PowerShell 默认不从当前目录找程序，所以要写 `\.\`：

```powershell
.\manga-downloader-windows-amd64.exe --help
```

## 查站点

```powershell
.\manga-downloader-windows-amd64.exe sites
$LASTEXITCODE
```

`verified` 表示构建记录中有近期实测证据；`identified` 只表示适配器能识别该域名，当前下载能力尚无验证证据。`sites` 自己也提示：历史 `download=yes` 不保证网站此刻可访问。

## 搜索

```powershell
.\manga-downloader-windows-amd64.exe search "One Piece"
$LASTEXITCODE
```

本次搜索返回了再漫画条目，同时某个自动搜索源报 403；主命令仍退出 0。搜索结果不等于下载已验证。

## 下载单章

```powershell
$url = 'https://guya.cubari.moe/read/manga/Oshi-no-Ko/'
.\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 $url 1
$LASTEXITCODE
```

本次输出：`- saved file Oshi no Ko 1 - Mother and Child.cbz`，退出码 0。

## 下载区间

```powershell
.\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 $url 1-2
.\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 $url 2,4
```

`4-2` 本次会自动按 `2-4` 下载。`0` 和 `999` 会以退出码 1 报“没有匹配章节”，不是下载全部。

## 选择输出目录

路径含空格或中文时加双引号：

```powershell
$out = "$env:TEMP\win3\我的 漫画\out"
.\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 -o $out $url 1
```

本次已在该中文路径成功写入 CBZ。超过 260 字符的嵌套输出路径也成功，但旧软件是否能打开这种路径未验证。

## 断点续传

```powershell
.\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 -o $out --resume $url 1
```

本次验证：CBZ 被删除后会重新下载；CBZ 截断到约 60% 后，会改名为 `.cbz.corrupt` 并重新下载，不会把坏包当完成。

## 校验 CBZ

```powershell
.\verify-cbz.exe "$out\Oshi no Ko 1 - Mother and Child.cbz"
$LASTEXITCODE
```

有效包输出 `OK`、退出 0。截断包、伪装成 `.cbz` 的文本文件和空文件都输出 `FAIL ... cannot open as zip: zip: not a valid zip file`、退出 1。

## 代理

本次所有实时下载都使用：

```powershell
.\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 $url 1
```

`-x` 接受本机代理地址；代理未运行时会连接失败。不要把账号、Cookie 或私有代理凭据写进命令历史。

## 打包多个章节

```powershell
.\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 -b $url 1-2
.\verify-cbz.exe '.\Oshi no Ko 1-2 - bundle.cbz'
```

本次生成一个 58,015,043 字节的包，校验为 `OK`。

## 常见错误

- `Error: cannot create output directory "...afile.txt"...`：`-o` 指向了已有文件。改为不存在的目录或真实目录。
- `No chapters found for the specified ranges "0"...`：范围语法能解析，但站点没有第 0 话。改用 `1` 或站点实际编号。
- `Error parsing ranges: invalid range "abc": "abc" is not a number`：范围必须是数字、逗号或连字符组合。
- `FAIL ... cannot open as zip: zip: not a valid zip file`：CBZ 不是完整 ZIP；重新下载，或用 `--resume` 让程序隔离坏包。
- `image validation failed ... uniform-colour placeholder image`：本次另一个 Guya 系列的真实全白页被防占位检查拒绝，整章未生成。换章节/来源并保留错误日志；不要把失败输出当成路径问题。

## 常见问题

**为什么 `sites` 里很多站点是 `identified`，不是 `verified`？**  
`identified` 仅说明构建知道域名和适配器；没有该候选构建的近期实时下载证据。站点随时会改版、403 或下线。

**为什么有的章节只有 2 页？**  
可能是短篇、拆分页、预告或站点只返回了部分页面。仅凭“命令成功”不能证明完整；先运行 `verify-cbz.exe` 检查结构，再与网页显示的页数对照。本次没有验证“2 页章节”的完整性，因此不作保证。

**Ctrl+C 后能否无残留续跑？**  
本次非交互测试环境无法可靠注入真正的 Ctrl+C，未验证。不要把强制结束进程视为等价测试。
