# 生成一个 32 字节(64 位 hex)的 ed25519 签名密钥,用于 .env 的
# ED25519_PRIVATE_KEY_HEX。生产环境务必设固定密钥,否则 Anubis 每次重启
# 都会换密钥,导致所有已发放的通行 cookie 失效。
#
# 用法:
#   双击「生成密钥-Generate-Key.cmd」  -> 打印密钥,并询问是否写入 .env
#   生成密钥-Generate-Key.cmd -Apply   -> 直接写入/更新 .env,不询问
param([switch]$Apply)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

# 密码学级随机数(CSPRNG),比 cmd 的 %random% 强得多
$bytes = New-Object 'System.Byte[]' 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$key = -join ($bytes | ForEach-Object { '{0:x2}' -f $_ })

Write-Host ""
Write-Host "ED25519_PRIVATE_KEY_HEX=$key" -ForegroundColor Cyan
Write-Host ""

# 未带 -Apply 时,交互询问是否写入(方便双击使用)
if (-not $Apply) {
    $ans = Read-Host "是否写入/更新同目录 .env? (Y/N)"
    if ($ans -match '^[Yy]') { $Apply = $true }
}

if ($Apply) {
    $envFile = Join-Path $PSScriptRoot ".env"
    if (-not (Test-Path $envFile)) {
        $example = Join-Path $PSScriptRoot ".env.example"
        if (Test-Path $example) { Copy-Item $example $envFile } else { New-Item -ItemType File $envFile | Out-Null }
    }

    # 以 UTF-8 读入,替换已有(含被注释的)行,否则追加;保留中文注释
    $lines = @(Get-Content -LiteralPath $envFile -Encoding UTF8)
    $newline = "ED25519_PRIVATE_KEY_HEX=$key"
    if ($lines -match '^\s*#?\s*ED25519_PRIVATE_KEY_HEX=') {
        $lines = $lines -replace '^\s*#?\s*ED25519_PRIVATE_KEY_HEX=.*$', $newline
    } else {
        $lines += $newline
    }

    # 写回 UTF-8 无 BOM(避免 .env 首行出现 BOM 影响解析)
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllLines($envFile, $lines, $utf8NoBom)
    Write-Host "[完成] 已写入 $envFile" -ForegroundColor Green
}
