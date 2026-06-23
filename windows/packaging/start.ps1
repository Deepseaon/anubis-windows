# 前台快速启动 Anubis(测试/调试用,Ctrl+C 停止)。
# 一般通过双击「启动-Start.cmd」运行;也可直接附加 anubis 原生参数,例如:
#   启动-Start.cmd --bind :8923 --target http://localhost:3000 --use-remote-address
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Passthru
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

$exe = Join-Path $PSScriptRoot "anubis.exe"
if (-not (Test-Path $exe)) {
    Write-Host "[错误] 未找到 anubis.exe,请确认脚本在解压目录里。" -ForegroundColor Red
    exit 1
}

if (-not (Test-Path ".\.env") -and (Test-Path ".\.env.example")) {
    Copy-Item ".\.env.example" ".\.env"
    Write-Host "[提示] 已从 .env.example 生成 .env,可按需编辑。" -ForegroundColor Yellow
}

Write-Host "启动 Anubis(按 Ctrl+C 停止)..." -ForegroundColor Cyan
if ($Passthru) {
    & $exe @Passthru
} else {
    & $exe
}
