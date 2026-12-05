[CmdletBinding()]
param(
    [switch]$SkipBuild,
    [string]$Version
)

$ErrorActionPreference = "Stop"

$DeployRoot = (Resolve-Path -LiteralPath $PSScriptRoot).Path
$ProjectRoot = (Resolve-Path -LiteralPath (Join-Path $DeployRoot "..")).Path
$ArtifactsRoot = Join-Path $DeployRoot "artifacts"
$ConfigPath = Join-Path $ProjectRoot "build\config.yml"

if (-not $Version) {
    $config = Get-Content -Raw -LiteralPath $ConfigPath
    $match = [regex]::Match($config, '(?m)^\s+version:\s*"([^"]+)"')
    if (-not $match.Success) {
        throw "Unable to read the application version from $ConfigPath"
    }
    $Version = $match.Groups[1].Value
}

$wails = Get-Command wails3 -ErrorAction SilentlyContinue
if (-not $wails) {
    $goBin = Join-Path (go env GOPATH) "bin\wails3.exe"
    if (Test-Path -LiteralPath $goBin) {
        $wailsCommand = $goBin
    } else {
        throw "wails3 was not found. Install it with: go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0"
    }
} else {
    $wailsCommand = $wails.Source
}

if (-not $SkipBuild) {
    Push-Location $ProjectRoot
    try {
        & $wailsCommand task build
        if ($LASTEXITCODE -ne 0) {
            throw "Wails build failed with exit code $LASTEXITCODE"
        }
    } finally {
        Pop-Location
    }
}

$Executable = Join-Path $ProjectRoot "bin\jarvis.exe"
if (-not (Test-Path -LiteralPath $Executable)) {
    throw "Build output not found: $Executable"
}

New-Item -ItemType Directory -Path $ArtifactsRoot -Force | Out-Null
$ReleaseName = "Jarvis-$Version-windows-amd64"
$ReleaseDirectory = Join-Path $ArtifactsRoot $ReleaseName
$ResolvedArtifacts = [System.IO.Path]::GetFullPath($ArtifactsRoot)
$ResolvedRelease = [System.IO.Path]::GetFullPath($ReleaseDirectory)
if (-not $ResolvedRelease.StartsWith($ResolvedArtifacts, [System.StringComparison]::OrdinalIgnoreCase)) {
    throw "Refusing to replace a release directory outside deploy\artifacts"
}

if (Test-Path -LiteralPath $ReleaseDirectory) {
    Remove-Item -LiteralPath $ReleaseDirectory -Recurse -Force
}
New-Item -ItemType Directory -Path $ReleaseDirectory | Out-Null

Copy-Item -LiteralPath $Executable -Destination (Join-Path $ReleaseDirectory "Jarvis.exe")
Set-Content -LiteralPath (Join-Path $ReleaseDirectory "VERSION.txt") -Value $Version -Encoding utf8
Set-Content -LiteralPath (Join-Path $ReleaseDirectory "README.txt") -Encoding utf8 -Value @"
Jarvis $Version - Windows x64 portable preview

1. Install Microsoft Edge WebView2 Runtime if it is not already present.
2. Run Jarvis.exe.
3. Click the desktop pet to open chat.

This preview uses a user-configured OpenAI-compatible provider and is not code-signed.
Windows 10 transparency support has not yet been validated.
"@

$ZipPath = Join-Path $ArtifactsRoot "$ReleaseName.zip"
if (Test-Path -LiteralPath $ZipPath) {
    Remove-Item -LiteralPath $ZipPath -Force
}
Compress-Archive -Path (Join-Path $ReleaseDirectory "*") -DestinationPath $ZipPath -CompressionLevel Optimal

$ExecutableHash = (Get-FileHash -LiteralPath (Join-Path $ReleaseDirectory "Jarvis.exe") -Algorithm SHA256).Hash
$ZipHash = (Get-FileHash -LiteralPath $ZipPath -Algorithm SHA256).Hash
$Checksums = @(
    "$ZipHash  $ReleaseName.zip",
    "$ExecutableHash  $ReleaseName/Jarvis.exe"
)
Set-Content -LiteralPath (Join-Path $ArtifactsRoot "SHA256SUMS.txt") -Value $Checksums -Encoding utf8

Write-Host "Release directory: $ReleaseDirectory"
Write-Host "Portable archive:   $ZipPath"
Write-Host "Checksums:          $(Join-Path $ArtifactsRoot 'SHA256SUMS.txt')"
