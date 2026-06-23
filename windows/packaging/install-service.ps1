# 将 Anubis 安装为 Windows 服务(开机自启、崩溃自动重启)。
# 一般通过右键/双击「安装服务-Install-Service.cmd」运行,脚本会自动请求管理员权限。
#
# 用法:
#   安装服务-Install-Service.cmd                       # 安装到 C:\Program Files\Anubis
#   安装服务-Install-Service.cmd -Uninstall            # 卸载服务(保留文件)
#   安装服务-Install-Service.cmd -InstallDir D:\Anubis # 自定义安装目录
param(
    [string]$InstallDir = "$env:ProgramFiles\Anubis",
    [string]$ServiceName = "anubis",
    [switch]$Uninstall
)

$ErrorActionPreference = "Stop"
$here = $PSScriptRoot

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
        Write-Host "服务 '$ServiceName' 已删除(安装目录 $InstallDir 中的文件已保留)。" -ForegroundColor Green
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

# 拷贝程序与参考配置到安装目录
New-Item -ItemType Directory -Force $InstallDir | Out-Null
Copy-Item $exeSource (Join-Path $InstallDir "anubis.exe") -Force
$robots = Join-Path $here "robots2policy.exe"
if (Test-Path $robots) { Copy-Item $robots (Join-Path $InstallDir "robots2policy.exe") -Force }
$cfgRef = Join-Path $here "config-reference"
if (Test-Path $cfgRef) { Copy-Item $cfgRef (Join-Path $InstallDir "config-reference") -Recurse -Force }

# 生成 .env(若不存在):优先复制随附的 .env.example
$envFile = Join-Path $InstallDir ".env"
if (-not (Test-Path $envFile)) {
    $envExample = Join-Path $here ".env.example"
    if (Test-Path $envExample) {
        Copy-Item $envExample $envFile -Force
    } else {
        $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
        $default = @("BIND=:8923", "BIND_NETWORK=tcp", "TARGET=http://localhost:3000", "DIFFICULTY=4", "METRICS_BIND=:9090")
        [System.IO.File]::WriteAllLines($envFile, $default, $utf8NoBom)
    }
    Write-Host "[提示] 已生成默认配置:$envFile" -ForegroundColor Yellow
    Write-Host "       请先编辑它(至少设置 TARGET 和 ED25519_PRIVATE_KEY_HEX)再启动服务。" -ForegroundColor Yellow
}

$exePath = Join-Path $InstallDir "anubis.exe"
$existing = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($null -eq $existing) {
    New-Service -Name $ServiceName `
        -BinaryPathName "`"$exePath`"" `
        -DisplayName "Anubis Web AI Firewall" `
        -Description "Anubis 工作量证明反爬虫反向代理 (TecharoHQ/anubis)" `
        -StartupType Automatic | Out-Null
    Write-Host "[完成] 服务 '$ServiceName' 安装成功。" -ForegroundColor Green
} else {
    Write-Host "服务 '$ServiceName' 已存在,仅更新了程序文件。" -ForegroundColor Yellow
}

# 配置崩溃自动重启:5s / 15s / 60s
& sc.exe failure $ServiceName reset= 86400 actions= restart/5000/restart/15000/restart/60000 | Out-Null

Write-Host ""
Write-Host "下一步:" -ForegroundColor Cyan
Write-Host "  notepad `"$envFile`"        # 编辑配置"
Write-Host "  sc start $ServiceName          # 启动服务"
Write-Host "  sc query $ServiceName          # 查看状态"
Write-Host "  日志:$InstallDir\anubis.log"
Read-Host "按回车退出"
