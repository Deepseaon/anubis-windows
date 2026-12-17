# 将官方原生 Anubis 安装/升级为 Windows 服务(开机自启、崩溃自动重启)。
# 一般通过双击「安装服务-Install-Service.cmd」运行,脚本会自动请求管理员权限。
#
# 注意(v1.27+ 官方 Windows 服务规范):
#   官方 anubis.exe 在 Windows 服务模式下固定读取:
#     %ProgramData%\Techaro\Anubis\anubis.env
#   日志默认写入:
#     %ProgramData%\Techaro\Anubis\anubis-startup.log (及策略配置的 anubis.log)
#   若检测到旧版 v1.25.0-windows 的 <InstallDir>\.env,本脚本会自动迁移过去。
#
# 用法:
#   安装服务-Install-Service.cmd                       # 安装到 C:\Program Files\Anubis
#   安装服务-Install-Service.cmd -Uninstall            # 卸载服务(保留文件与配置)
#   安装服务-Install-Service.cmd -InstallDir D:\Anubis # 自定义程序安装目录
param(
    [string]$InstallDir = "$env:ProgramFiles\Anubis",
    [string]$ServiceName = "Anubis",
    [switch]$Uninstall
)

$ErrorActionPreference = "Stop"
$here = $PSScriptRoot
$dataDir = Join-Path $env:ProgramData "Techaro\Anubis"
$serviceEnvFile = Join-Path $dataDir "anubis.env"

# ---- 自动提权:非管理员则以管理员身份重新运行自己 ----
$principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Host "需要管理员权限,正在请求提升(UAC)..." -ForegroundColor Yellow
    $a = @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "`"$PSCommandPath`"",
        "-InstallDir", "`"$InstallDir`"", "-ServiceName", "`"$ServiceName`"")
    if ($Uninstall) { $a += "-Uninstall" }
    try {
        Start-Process powershell -Verb RunAs -ArgumentList $a
    } catch {
        Write-Host "[错误] 提权被取消或失败:$($_.Exception.Message)" -ForegroundColor Red
        Read-Host "按回车退出"
    }
    exit
}

if ($Uninstall) {
    $svc = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if ($null -eq $svc) {
        Write-Host "服务 '$ServiceName' 未安装。"
    } else {
        if ($svc.Status -eq "Running") { Stop-Service -Name $ServiceName -Force }
        & sc.exe delete $ServiceName | Out-Null
        Write-Host "服务 '$ServiceName' 已删除(程序目录 $InstallDir 与配置目录 $dataDir 中的文件已保留)。" -ForegroundColor Green
    }
    Read-Host "按回车退出"
    exit 0
}

$exeSource = Join-Path $here "anubis.exe"
if (-not (Test-Path $exeSource)) {
    Write-Host "[错误] 未找到 anubis.exe(应与本脚本在同一目录)。" -ForegroundColor Red
    Read-Host "按回车退出"
    exit 1
}

# 若服务正在运行,先停止以便覆盖 anubis.exe
$existing = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
$wasRunning = $false
if ($null -ne $existing -and $existing.Status -eq "Running") {
    $wasRunning = $true
    Write-Host "检测到服务 '$ServiceName' 正在运行,先停止以更新程序文件..." -ForegroundColor Yellow
    Stop-Service -Name $ServiceName -Force
    Start-Sleep -Seconds 1
}

# 拷贝程序与参考配置到安装目录
New-Item -ItemType Directory -Force $InstallDir | Out-Null
New-Item -ItemType Directory -Force $dataDir | Out-Null
Copy-Item $exeSource (Join-Path $InstallDir "anubis.exe") -Force

foreach ($aux in @("anubisctl.exe", "anubis-robots2policy.exe", "robots2policy.exe")) {
    $src = Join-Path $here $aux
    if (Test-Path $src) { Copy-Item $src (Join-Path $InstallDir $aux) -Force }
}
$cfgRef = Join-Path $here "config-reference"
if (Test-Path $cfgRef) { Copy-Item $cfgRef (Join-Path $InstallDir "config-reference") -Recurse -Force }

# 迁移或生成官方服务配置文件: %ProgramData%\Techaro\Anubis\anubis.env
$legacyEnv = Join-Path $InstallDir ".env"
$localEnv = Join-Path $here ".env"
if (-not (Test-Path $serviceEnvFile)) {
    if (Test-Path $legacyEnv) {
        Copy-Item $legacyEnv $serviceEnvFile -Force
        Write-Host "[迁移] 已自动将旧版配置 $legacyEnv 迁移至:" -ForegroundColor Green
        Write-Host "       $serviceEnvFile" -ForegroundColor Green
    } elseif (Test-Path $localEnv) {
        Copy-Item $localEnv $serviceEnvFile -Force
        Write-Host "[迁移] 已将同目录 .env 复制至官方服务配置路径:" -ForegroundColor Green
        Write-Host "       $serviceEnvFile" -ForegroundColor Green
    } else {
        $envExample = Join-Path $here ".env.example"
        if (Test-Path $envExample) {
            Copy-Item $envExample $serviceEnvFile -Force
        } else {
            $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
            $default = @("BIND=:8923", "BIND_NETWORK=tcp", "TARGET=http://localhost:3000", "DIFFICULTY=4", "METRICS_BIND=:9090")
            [System.IO.File]::WriteAllLines($serviceEnvFile, $default, $utf8NoBom)
        }
        Write-Host "[提示] 已生成默认配置: $serviceEnvFile" -ForegroundColor Yellow
        Write-Host "       请先编辑它(至少设置 TARGET 和 ED25519_PRIVATE_KEY_HEX)再启动服务。" -ForegroundColor Yellow
    }
}

$exePath = Join-Path $InstallDir "anubis.exe"
if ($null -eq $existing) {
    New-Service -Name $ServiceName `
        -BinaryPathName "`"$exePath`"" `
        -DisplayName "Anubis Web AI Firewall" `
        -Description "Anubis 工作量证明反爬虫反向代理 (TecharoHQ/anubis)" `
        -StartupType Automatic | Out-Null
    Write-Host "[完成] 服务 '$ServiceName' 安装成功。" -ForegroundColor Green
} else {
    & sc.exe config $ServiceName binPath= "`"$exePath`"" start= auto | Out-Null
    Write-Host "[完成] 服务 '$ServiceName' 已更新为最新版程序文件。" -ForegroundColor Green
}

# 配置崩溃自动重启:5s / 15s / 60s
& sc.exe failure $ServiceName reset= 86400 actions= restart/5000/restart/15000/restart/60000 | Out-Null

if ($wasRunning) {
    Write-Host "正在重新启动服务 '$ServiceName'..." -ForegroundColor Cyan
    Start-Service -Name $ServiceName
    Write-Host "[完成] 服务已重启并运行。" -ForegroundColor Green
}

Write-Host ""
Write-Host "配置与管理:" -ForegroundColor Cyan
Write-Host "  配置文件: $serviceEnvFile"
Write-Host "  启动日志: $dataDir\anubis-startup.log"
Write-Host "  编辑配置: notepad `"$serviceEnvFile`""
Write-Host "  图形编辑: `"$InstallDir\anubisctl.exe`" --env `"$serviceEnvFile`""
Write-Host "  启停服务: sc start $ServiceName  /  sc stop $ServiceName  /  sc query $ServiceName"
Read-Host "按回车退出"
