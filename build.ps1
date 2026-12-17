# 本地一键构建并组装 Anubis for Windows 发布包（方案 C：复用上游官方二进制 + 编译 anubisctl）。
# 仅需 Go 1.24+，无需 Node.js / Rust / WSL / MSYS。
#
# 用法:
#   .\build.ps1                           # 自动拉取上游最新稳定版并打包 amd64
#   .\build.ps1 -Version v1.29.0          # 指定上游版本
#   .\build.ps1 -Arch arm64               # 打包 arm64
#   .\build.ps1 -SkipDownload             # 复用 cache\ 下已下载的官方 zip
param(
    [string]$Version = "",
    [ValidateSet("amd64", "arm64")]
    [string]$Arch = "amd64",
    [switch]$SkipDownload
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

New-Item -ItemType Directory -Force cache, dist | Out-Null

if (-not $Version) {
    Write-Host "查询上游 TecharoHQ/anubis 最新稳定版..." -ForegroundColor Cyan
    $rel = Invoke-RestMethod -Uri "https://api.github.com/repos/TecharoHQ/anubis/releases/latest" -Headers @{ "User-Agent" = "anubis-windows-builder" }
    $Version = $rel.tag_name
}
if (-not $Version.StartsWith("v")) {
    $Version = "v$Version"
}
$verNum = $Version.TrimStart("v")
$winTag = "$Version-windows"

$upZipName = "anubis-$verNum-windows-$Arch.zip"
$upZipPath = Join-Path "cache" $upZipName
if (-not $SkipDownload -or -not (Test-Path $upZipPath)) {
    $url = "https://github.com/TecharoHQ/anubis/releases/download/$Version/$upZipName"
    Write-Host "下载官方二进制包: $url" -ForegroundColor Cyan
    Invoke-WebRequest -Uri $url -OutFile $upZipPath
}

$unpackDir = Join-Path "cache" "unpack-$verNum-$Arch"
if (Test-Path $unpackDir) { Remove-Item $unpackDir -Recurse -Force }
Expand-Archive -Path $upZipPath -DestinationPath $unpackDir -Force

$stageName = "anubis-windows-$Version-$Arch"
$stageDir = Join-Path "dist" $stageName
if (Test-Path $stageDir) { Remove-Item $stageDir -Recurse -Force }
New-Item -ItemType Directory -Force (Join-Path $stageDir "config-reference"), (Join-Path $stageDir "docs") | Out-Null

$anubisExe = Get-ChildItem -Path $unpackDir -Recurse -Filter "anubis.exe" | Select-Object -First 1
if (-not $anubisExe) { throw "在官方 zip 中未找到 anubis.exe" }
Copy-Item $anubisExe.FullName (Join-Path $stageDir "anubis.exe") -Force

$robotsExe = Get-ChildItem -Path $unpackDir -Recurse -Filter "anubis-robots2policy.exe" | Select-Object -First 1
if ($robotsExe) { Copy-Item $robotsExe.FullName (Join-Path $stageDir "anubis-robots2policy.exe") -Force }

$policyYaml = Get-ChildItem -Path $unpackDir -Recurse -Filter "botPolicies.yaml" | Select-Object -First 1
if ($policyYaml) { Copy-Item $policyYaml.FullName (Join-Path $stageDir "config-reference\botPolicies.yaml") -Force }

$dataDir = Get-ChildItem -Path $unpackDir -Recurse -Directory -Filter "data" | Select-Object -First 1
if ($dataDir) { Copy-Item (Join-Path $dataDir.FullName "*") (Join-Path $stageDir "config-reference") -Recurse -Force }

Write-Host "编译 anubisctl.exe ($Arch)..." -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = $Arch
& go build -trimpath -ldflags "-s -w -X main.ctlVersion=$winTag" -o (Join-Path $stageDir "anubisctl.exe") ./cmd/anubisctl

Copy-Item "windows\packaging\*" $stageDir -Recurse -Force
Copy-Item "windows\docs\*.md" (Join-Path $stageDir "docs") -Force
Copy-Item "LICENSE" (Join-Path $stageDir "LICENSE") -Force

$outZip = Join-Path "dist" "$stageName.zip"
if (Test-Path $outZip) { Remove-Item $outZip -Force }
Compress-Archive -Path $stageDir -DestinationPath $outZip -CompressionLevel Optimal

Write-Host "[完成] 已生成: $outZip" -ForegroundColor Green
