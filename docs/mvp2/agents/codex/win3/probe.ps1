$ErrorActionPreference = 'Stop'
$repo = 'H:\PersonalComputerSoftware\Code\repository\manga-downloader'
$work = Join-Path $repo 'docs\mvp2\agents\codex\win3'
$scratch = Join-Path $env:TEMP 'win3'
$bin = Join-Path $scratch 'bin'
New-Item -ItemType Directory -Path $work, $bin -Force | Out-Null
Copy-Item -LiteralPath 'H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp2-dist-119734f\manga-downloader-windows-amd64.exe' -Destination (Join-Path $bin 'manga-downloader-windows-amd64.exe') -Force
Copy-Item -LiteralPath 'H:\PersonalComputerSoftware\Code\artifacts\manga-downloader-cbz\mvp2-dist-119734f\verify-cbz.exe' -Destination (Join-Path $bin 'verify-cbz.exe') -Force
$exe = Join-Path $bin 'manga-downloader-windows-amd64.exe'
$verify = Join-Path $bin 'verify-cbz.exe'
$log = Join-Path $work 'transcript.log'
"===== probe setup =====`r`nPowerShell $($PSVersionTable.PSVersion); NativePassing=$PSNativeCommandArgumentPassing" | Set-Content -LiteralPath $log -Encoding utf8
Get-FileHash -LiteralPath $exe, $verify -Algorithm SHA256 | Format-Table -AutoSize | Out-String | Add-Content -LiteralPath $log -Encoding utf8
foreach ($args in @(@('--help'), @('sites'), @('search','One Piece'))) {
    "`r`nCOMMAND: .\$([IO.Path]::GetFileName($exe)) $($args -join ' ')" | Add-Content -LiteralPath $log -Encoding utf8
    $out = & $exe @args 2>&1 | Out-String
    $ec = $LASTEXITCODE
    $out | Add-Content -LiteralPath $log -Encoding utf8
    "EXIT_CODE: $ec" | Add-Content -LiteralPath $log -Encoding utf8
}
Get-Content -LiteralPath $log -Raw
