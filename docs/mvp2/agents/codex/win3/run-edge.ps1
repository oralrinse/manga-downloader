$ErrorActionPreference = 'Stop'
$work = 'H:\PersonalComputerSoftware\Code\repository\manga-downloader\docs\mvp2\agents\codex\win3'
$base = Join-Path $env:TEMP ('win3\run-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
$bin = Join-Path $env:TEMP 'win3\bin'
$exe = Join-Path $bin 'manga-downloader-windows-amd64.exe'
$verify = Join-Path $bin 'verify-cbz.exe'
$profile = Join-Path $base 'profile'
New-Item -ItemType Directory -Path $base, $profile -Force | Out-Null
$env:USERPROFILE = $profile
$url = 'https://guya.cubari.moe/read/manga/Oshi-no-Ko/'
$proxy = 'http://127.0.0.1:10808'
$log = Join-Path $work 'transcript.log'
"===== test session 2026-12-04 =====`r`nBINARY: $exe`r`nVERIFIER: $verify`r`nUSERPROFILE: $profile" | Set-Content -LiteralPath $log -Encoding utf8

function Add-Line([string]$s) { $s | Add-Content -LiteralPath $log -Encoding utf8 }
function Run-Native([int]$Case, [string]$Label, [string]$Program, [string[]]$NativeArgs) {
  Add-Line "`r`n===== case $Case : $Label ====="
  $display = '.\' + [IO.Path]::GetFileName($Program) + ' ' + (($NativeArgs | ForEach-Object { if ($_ -match '[\s\p{IsCJKUnifiedIdeographs}]') { '"' + $_ + '"' } else { $_ } }) -join ' ')
  Add-Line "COMMAND: $display"
  $out = & $Program @NativeArgs 2>&1 | Out-String
  $ec = $LASTEXITCODE
  Add-Line $out.TrimEnd()
  Add-Line "EXIT_CODE: $ec"
  return @{ Output=$out; ExitCode=$ec; Command=$display }
}
function Download([int]$Case,[string]$Label,[string]$Out,[string]$Range='1',[string[]]$Extra=@()) {
  New-Item -ItemType Directory -Path $Out -Force | Out-Null
  $args = @('-x',$proxy,'-o',$Out) + $Extra + @($url,$Range)
  return Run-Native $Case $Label $exe $args
}
function Inventory([int]$Case,[string]$Path) {
  Add-Line "FILES case $Case :"
  if (Test-Path -LiteralPath $Path -PathType Container) {
    Get-ChildItem -LiteralPath $Path -Force -Recurse | Select-Object FullName,Length,Attributes | Format-Table -AutoSize | Out-String | Add-Content -LiteralPath $log -Encoding utf8
  } else { Add-Line "PATH TYPE: $((Get-Item -LiteralPath $Path -Force).GetType().FullName)" }
}

$null = Run-Native 0 'list sites for quick start' $exe @('sites')
$null = Run-Native 0 'search for quick start' $exe @('search','One Piece')

$out1 = Join-Path $env:TEMP 'win3\我的 漫画\out'
$r1 = Download 1 'CJK + spaces output' $out1
Inventory 1 $out1

$long = Join-Path $base 'long'
while ($long.Length -le 275) { $long = Join-Path $long 'segment0123456789' }
Add-Line "LONG_OUTPUT_LENGTH: $($long.Length)"
$r2 = Download 2 'long output path >260' $long
Inventory 2 $long

$out3a = Join-Path $base 'reserved-con'
$r3a = Download 3 'reserved CON title' $out3a '1' @('-t','CON {{.Number}}')
Inventory 3 $out3a
$out3b = Join-Path $base 'reserved-aux'
$r3b = Download 3 'reserved AUX path component' $out3b '1' @('-t','{{.Series}}/aux {{.Number}}')
Inventory 3 $out3b

$out4 = Join-Path $base 'existing'
$r4a = Download 4 'existing file first run' $out4
$hashBefore = Get-ChildItem -LiteralPath $out4 -Filter '*.cbz' | Get-FileHash -Algorithm SHA256
$r4b = Download 4 'existing file second run' $out4
$hashAfter = Get-ChildItem -LiteralPath $out4 -Filter '*.cbz' | Get-FileHash -Algorithm SHA256
Add-Line ('HASHES BEFORE: ' + (($hashBefore | ForEach-Object Hash) -join ','))
Add-Line ('HASHES AFTER: ' + (($hashAfter | ForEach-Object Hash) -join ','))
Inventory 4 $out4

$out5 = Join-Path $base 'readonly'
New-Item -ItemType Directory -Path $out5 -Force | Out-Null
& attrib.exe '+R' $out5
Add-Line "ATTRIB_BEFORE: $(& attrib.exe $out5)"
$r5 = Download 5 'read-only directory attribute' $out5
Add-Line "ATTRIB_AFTER: $(& attrib.exe $out5)"
Inventory 5 $out5
& attrib.exe '-R' $out5

$file6 = Join-Path $base 'afile.txt'
Set-Content -LiteralPath $file6 -Value 'existing file' -Encoding utf8
$r6 = Run-Native 6 'output path existing file' $exe @('-x',$proxy,'-o',$file6,$url,'1')
Inventory 6 $file6

$out7 = Join-Path $base 'resume-delete'
$r7a = Download 7 'resume baseline' $out7
$deleted7 = Get-ChildItem -LiteralPath $out7 -Filter '*.cbz' | Select-Object -First 1
if ($null -eq $deleted7) { throw 'case 7 baseline produced no CBZ' }
Add-Line "DELETE: $($deleted7.FullName)"
Remove-Item -LiteralPath $deleted7.FullName -Force
$r7b = Download 7 'resume after archive deletion' $out7 '1' @('--resume')
Inventory 7 $out7

$out8 = Join-Path $base 'resume-truncated'
$r8a = Download 8 'truncated resume baseline' $out8
$cbz8 = Get-ChildItem -LiteralPath $out8 -Filter '*.cbz' | Select-Object -First 1
$orig8 = $cbz8.Length
$new8 = [int64]($orig8 * 0.6)
$fs = [IO.File]::Open($cbz8.FullName,[IO.FileMode]::Open,[IO.FileAccess]::Write,[IO.FileShare]::None); $fs.SetLength($new8); $fs.Dispose()
Add-Line "TRUNCATED: $($cbz8.FullName) FROM $orig8 TO $new8"
$r8b = Download 8 'resume with truncated CBZ' $out8 '1' @('--resume')
Inventory 8 $out8

$valid9 = Get-ChildItem -LiteralPath $out1 -Filter '*.cbz' | Select-Object -First 1
$trunc9 = Join-Path $base 'verify-truncated.cbz'; Copy-Item -LiteralPath $valid9.FullName -Destination $trunc9
$len9 = (Get-Item -LiteralPath $trunc9).Length
$fs = [IO.File]::Open($trunc9,[IO.FileMode]::Open,[IO.FileAccess]::Write,[IO.FileShare]::None); $fs.SetLength([int64]($len9 * 0.6)); $fs.Dispose()
$fake9 = Join-Path $base 'verify-fake.cbz'; Set-Content -LiteralPath $fake9 -Value 'not a zip' -Encoding utf8
$empty9 = Join-Path $base 'verify-empty.cbz'; [IO.File]::WriteAllBytes($empty9,[byte[]]@())
$r9a = Run-Native 9 'verify valid CBZ' $verify @($valid9.FullName)
$r9b = Run-Native 9 'verify truncated CBZ' $verify @($trunc9)
$r9c = Run-Native 9 'verify non-zip renamed CBZ' $verify @($fake9)
$r9d = Run-Native 9 'verify empty CBZ' $verify @($empty9)

$out10 = Join-Path $base 'emoji'
$r10 = Download 10 'Unicode emoji filename template' $out10 '1' @('-t','{{.Series}} 😀 {{.Number}}')
Inventory 10 $out10
$emoji10 = Get-ChildItem -LiteralPath $out10 -Filter '*.cbz' | Select-Object -First 1
if ($emoji10) { $r10v = Run-Native 10 'verify emoji CBZ' $verify @($emoji10.FullName) }

$rangeRoot = Join-Path $base 'ranges'
foreach ($range in @('1','1-2','2,4','4-2','0','999','abc')) {
  $safe = $range -replace '[^0-9A-Za-z]','_'
  $r11 = Download 11 "range $range" (Join-Path $rangeRoot $safe) $range
}

$out12 = Join-Path $base 'bundle'
$r12 = Download 12 'bundle chapters 1-2' $out12 '1-2' @('-b')
Inventory 12 $out12
$bundle12 = Get-ChildItem -LiteralPath $out12 -Filter '*.cbz' | Select-Object -First 1
if ($bundle12) { $r12v = Run-Native 12 'verify bundle' $verify @($bundle12.FullName) }

Add-Line "`r`n===== case 13 : interrupt handling ====="
Add-Line 'NOT-TESTED: no reliable way in this noninteractive harness to inject a real console Ctrl+C; force-kill is not equivalent.'
Add-Line 'EXIT_CODE: N/A'

Add-Line "`r`n===== run summary inventory ====="
Add-Line "SCRATCH_ROOT: $base"
Get-Content -LiteralPath $log -Tail 40
