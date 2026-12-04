$ErrorActionPreference = 'Stop'
$work = 'H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\mvp2\agents\codex\win3'
$root = Join-Path $env:TEMP 'win3'
$exe = Join-Path $root 'bin\manga-downloader-windows-amd64.exe'
$verify = Join-Path $root 'bin\verify-cbz.exe'
$profile = Join-Path $root 'profile-smoke'
$outdir = Join-Path $root 'smoke'
New-Item -ItemType Directory -Path $profile, $outdir -Force | Out-Null
$env:USERPROFILE = $profile
$url = 'https://manhua.zaimanhua.com/details/29015'
$args = @('-x','http://127.0.0.1:10808','-o',$outdir,$url,'1')
"`r`n===== smoke download =====`r`nCOMMAND: .\manga-downloader-windows-amd64.exe -x http://127.0.0.1:10808 -o `"$outdir`" $url 1" | Add-Content -LiteralPath (Join-Path $work 'transcript.log') -Encoding utf8
$output = & $exe @args 2>&1 | Out-String
$ec = $LASTEXITCODE
$output | Add-Content -LiteralPath (Join-Path $work 'transcript.log') -Encoding utf8
"EXIT_CODE: $ec" | Add-Content -LiteralPath (Join-Path $work 'transcript.log') -Encoding utf8
Get-ChildItem -LiteralPath $outdir | Format-List Name,Length,FullName | Out-String | Add-Content -LiteralPath (Join-Path $work 'transcript.log') -Encoding utf8
$cbz = Get-ChildItem -LiteralPath $outdir -Filter '*.cbz' | Select-Object -First 1
if ($null -ne $cbz) {
  $vout = & $verify $cbz.FullName 2>&1 | Out-String
  $vec = $LASTEXITCODE
  "VERIFY COMMAND: .\verify-cbz.exe `"$($cbz.FullName)`"`r`n$vout`r`nVERIFY_EXIT_CODE: $vec" | Add-Content -LiteralPath (Join-Path $work 'transcript.log') -Encoding utf8
}
Get-Content -LiteralPath (Join-Path $work 'transcript.log') -Tail 80
