[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$Binary,

    [Parameter(Mandatory = $true)]
    [string]$OutRoot,

    [string[]]$Targets,

    [switch]$AllowSkip
)

$ErrorActionPreference = 'Stop'

$defaultTargets = @(
    'manwauu.cc'
    'jjmhw.cc'
    'flash-manga.net'
    'inu-manga.net'
    'asuratoons.info'
    'readfairytail.com'
    'webtoonoku.org'
    'tonarinoyj.jp'
    'hentaimanga.me'
    'manhwabuddy.com'
    'mangadrama.com'
    'zazamanga.com'
)

if (-not $Targets -or $Targets.Count -eq 0) {
    $Targets = $defaultTargets
} elseif ($Targets.Count -eq 1 -and $Targets[0].Contains(',')) {
    $Targets = @($Targets[0].Split(',', [System.StringSplitOptions]::RemoveEmptyEntries))
}
$Targets = @($Targets | ForEach-Object {
    $value = $_.Trim().ToLowerInvariant()
    if ($value.StartsWith('www.')) { $value.Substring(4) } else { $value }
})

$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..'))
$binaryPath = if ([System.IO.Path]::IsPathRooted($Binary)) {
    [System.IO.Path]::GetFullPath($Binary)
} else {
    [System.IO.Path]::GetFullPath((Join-Path (Get-Location) $Binary))
}
$outRootPath = if ([System.IO.Path]::IsPathRooted($OutRoot)) {
    [System.IO.Path]::GetFullPath($OutRoot)
} else {
    [System.IO.Path]::GetFullPath((Join-Path (Get-Location) $OutRoot))
}

if (-not (Test-Path -LiteralPath $binaryPath -PathType Leaf)) {
    throw "Binary not found: $binaryPath"
}
New-Item -ItemType Directory -Path $outRootPath -Force | Out-Null

$evidenceByHost = @{}
$rawRoot = Join-Path $repoRoot 'docs\site-integration\raw'
Get-ChildItem -LiteralPath $rawRoot -Filter 'downloads-*.jsonl' -File |
    Sort-Object Name |
    ForEach-Object {
        Get-Content -LiteralPath $_.FullName | ForEach-Object {
            if ([string]::IsNullOrWhiteSpace($_)) { return }
            $record = $_ | ConvertFrom-Json
            $siteHost = ([string]$record.host).Trim().ToLowerInvariant()
            if ($siteHost.StartsWith('www.')) { $siteHost = $siteHost.Substring(4) }
            $evidenceByHost[$siteHost] = $record
        }
    }

function Remove-CleanDirectory {
    param([Parameter(Mandatory = $true)][string]$Path)

    $resolvedRoot = [System.IO.Path]::GetFullPath($outRootPath).TrimEnd('\') + '\'
    $resolvedTarget = [System.IO.Path]::GetFullPath($Path)
    if (-not $resolvedTarget.StartsWith($resolvedRoot, [System.StringComparison]::OrdinalIgnoreCase)) {
        throw "Refusing to clean path outside OutRoot: $resolvedTarget"
    }
    if (Test-Path -LiteralPath $resolvedTarget) {
        Remove-Item -LiteralPath $resolvedTarget -Recurse -Force
    }
    New-Item -ItemType Directory -Path $resolvedTarget -Force | Out-Null
}

function Invoke-Downloader {
    param(
        [Parameter(Mandatory = $true)][string]$Executable,
        [Parameter(Mandatory = $true)][string[]]$Arguments,
        [Parameter(Mandatory = $true)][string]$LogPath
    )

    $startInfo = [System.Diagnostics.ProcessStartInfo]::new()
    $startInfo.FileName = $Executable
    $startInfo.UseShellExecute = $false
    $startInfo.CreateNoWindow = $true
    $startInfo.RedirectStandardOutput = $true
    $startInfo.RedirectStandardError = $true
    foreach ($argument in $Arguments) { $startInfo.ArgumentList.Add($argument) }

    $process = [System.Diagnostics.Process]::new()
    $process.StartInfo = $startInfo

    try {
        if (-not $process.Start()) { throw 'Failed to start downloader process' }
        $stdoutTask = $process.StandardOutput.ReadToEndAsync()
        $stderrTask = $process.StandardError.ReadToEndAsync()
        $timedOut = $false
        if (-not $process.WaitForExit(900000)) {
            $timedOut = $true
            $process.Kill($true)
            $process.WaitForExit()
        }
        $process.WaitForExit()
        $stdout = $stdoutTask.GetAwaiter().GetResult()
        $stderr = $stderrTask.GetAwaiter().GetResult()
        [System.IO.File]::WriteAllText(
            $LogPath,
            $stdout + $stderr,
            [System.Text.UTF8Encoding]::new($false)
        )
        if ($timedOut) { return 124 }
        return $process.ExitCode
    } finally {
        $process.Dispose()
    }
}

$checked = 0
$failures = 0
$skipped = 0

foreach ($siteHost in $Targets) {
    if (-not $evidenceByHost.ContainsKey($siteHost) -or
        [string]::IsNullOrWhiteSpace([string]$evidenceByHost[$siteHost].series_url) -or
        [string]::IsNullOrWhiteSpace([string]$evidenceByHost[$siteHost].cbz_sha256)) {
        Write-Output "SKIP $siteHost (no recorded series_url)"
        $skipped++
        if (-not $AllowSkip) { $failures++ }
        continue
    }

    $record = $evidenceByHost[$siteHost]
    $chapter = if ([string]::IsNullOrWhiteSpace([string]$record.chapter)) { '1' } else { [string]$record.chapter }
    $want = ([string]$record.cbz_sha256).Substring(0, 16).ToLowerInvariant()
    $siteDirectory = Join-Path $outRootPath $siteHost
    $logPath = Join-Path $outRootPath "$siteHost.log"
    Remove-CleanDirectory -Path $siteDirectory
    if (Test-Path -LiteralPath $logPath) { Remove-Item -LiteralPath $logPath -Force }

    $arguments = @(
        [string]$record.series_url
        $chapter
        '-f'
        'cbz'
        '-o'
        $siteDirectory
        '-x'
        'http://127.0.0.1:10808'
    )
    $exitCode = Invoke-Downloader -Executable $binaryPath -Arguments $arguments -LogPath $logPath
    $checked++
    $archive = Get-ChildItem -LiteralPath $siteDirectory -Filter '*.cbz' -File -Recurse |
        Sort-Object FullName |
        Select-Object -First 1

    if ($exitCode -ne 0 -or $null -eq $archive) {
        Write-Output "FAIL $siteHost exit=$exitCode (no archive)"
        if (Test-Path -LiteralPath $logPath) {
            Get-Content -LiteralPath $logPath -Tail 3 | ForEach-Object { Write-Output "    $_" }
        }
        $failures++
        continue
    }

    $got = (Get-FileHash -LiteralPath $archive.FullName -Algorithm SHA256).Hash.Substring(0, 16).ToLowerInvariant()
    $bytes = $archive.Length
    if ($got -eq $want) {
        Write-Output "SAME $siteHost $got $bytes B"
    } else {
        Write-Output "DIFF $siteHost got=$got want=$want ($bytes B)"
        $failures++
    }
}

Write-Output "gate: $checked checked, $failures failure(s), $skipped skipped"
if ($failures -gt 0) { exit 1 }
exit 0
