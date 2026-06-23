# Builds Anubis for Windows and assembles a ready-to-ship release package.
#
# Steps: npm deps -> code generation -> web assets -> compile exes ->
#        assemble dist\anubis-windows-v<ver>-amd64\ (+ .zip) from
#        windows\packaging\ plus the freshly built binaries.
#
# Usage:  .\build.ps1 [-SkipDeps] [-SkipGenerate] [-SkipPackage]
param(
    [switch]$SkipDeps,
    [switch]$SkipGenerate,
    [switch]$SkipPackage
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

$version = (Get-Content .\VERSION -Raw).Trim()

if (-not $SkipDeps) {
    Write-Host "==> npm ci" -ForegroundColor Cyan
    npm ci
    if ($LASTEXITCODE -ne 0) { throw "npm ci failed" }
}

if (-not $SkipGenerate) {
    Write-Host "==> go generate ./..." -ForegroundColor Cyan
    go generate ./...
    if ($LASTEXITCODE -ne 0) { throw "go generate failed" }
}

Write-Host "==> building web assets" -ForegroundColor Cyan
node build-assets.mjs
if ($LASTEXITCODE -ne 0) { throw "asset build failed" }

if (-not (Test-Path .\var)) { New-Item -ItemType Directory .\var | Out-Null }

# -buildvcs=false keeps the VERSION-file ldflag from being overridden by the
# VCS pseudo-version; -trimpath + "-s -w" strip paths and debug symbols.
$ldflags = "-s -w -X 'github.com/TecharoHQ/anubis.Version=$version'"

Write-Host "==> go build (version $version)" -ForegroundColor Cyan
go build -buildvcs=false -trimpath -ldflags $ldflags -o .\var\anubis.exe .\cmd\anubis
if ($LASTEXITCODE -ne 0) { throw "go build anubis failed" }

go build -buildvcs=false -trimpath -ldflags $ldflags -o .\var\robots2policy.exe .\cmd\robots2policy
if ($LASTEXITCODE -ne 0) { throw "go build robots2policy failed" }

# anubisctl: the local GUI controller (no version ldflag; it does not import anubis.Version)
go build -buildvcs=false -trimpath -ldflags "-s -w" -o .\var\anubisctl.exe .\cmd\anubisctl
if ($LASTEXITCODE -ne 0) { throw "go build anubisctl failed" }

Write-Host "==> built: .\var\anubis.exe, .\var\robots2policy.exe, .\var\anubisctl.exe" -ForegroundColor Green
.\var\anubis.exe --version

if ($SkipPackage) { return }

# ---- assemble the distributable release package ----
$pkg     = "anubis-windows-v$version-amd64"
$distRoot = Join-Path $PSScriptRoot "dist"
$dist    = Join-Path $distRoot $pkg
Write-Host "==> assembling release package: dist\$pkg" -ForegroundColor Cyan

if (Test-Path $distRoot) { Remove-Item $distRoot -Recurse -Force }
New-Item -ItemType Directory -Force $dist | Out-Null

# binaries
Copy-Item .\var\anubis.exe, .\var\anubisctl.exe, .\var\robots2policy.exe $dist

# packaging assets: launchers (.cmd), scripts (.ps1), controller, manual,
# .env.example and tools\config-generator.html
Copy-Item .\windows\packaging\* $dist -Recurse -Force

# license + version + porting notes
Copy-Item .\LICENSE, .\VERSION $dist
New-Item -ItemType Directory -Force (Join-Path $dist "docs") | Out-Null
Copy-Item .\windows\docs\PORTING-NOTES.md (Join-Path $dist "docs")

# default policy files, extracted straight from the binary for reference
& (Join-Path $dist "anubis.exe") -extract-resources (Join-Path $dist "config-reference") | Out-Null

# zip it
$zip = Join-Path $distRoot "$pkg.zip"
Compress-Archive -Path "$dist\*" -DestinationPath $zip -Force
Write-Host "==> release ready: dist\$pkg.zip" -ForegroundColor Green
