# 从 v1.25.0-windows 升级到 v1.29.0-windows 迁移指南

从 **v1.29.0-windows** 起，本项目已从“源码 Fork 移植”转型为**官方原生 Windows 二进制 + 本地 GUI 控制器（`anubisctl`）整合发行版**：
- `anubis.exe` 与 `anubis-robots2policy.exe` 直接来自上游 `TecharoHQ/anubis` 官方发布包（含官方原生 Windows 服务支持、WASM SIMD 加速及全部安全修复）。
- 你的配置和业务基本无需推倒重来，但**Windows 服务模式的配置文件路径有重要变化**，请按你的实际运行方式选择对应步骤。

---

## 升级前必看：与 v1.25.0-windows 的 4 个关键变化

1. **Windows 服务模式的配置文件路径变更（最重要）**
   - 旧版 `v1.25.0-windows` 服务读取：`<安装目录>\.env`（默认 `C:\Program Files\Anubis\.env`）
   - 新版官方 `anubis.exe` 服务读取：`%ProgramData%\Techaro\Anubis\anubis.env`（通常为 `C:\ProgramData\Techaro\Anubis\anubis.env`）
   - **便携/控制器模式不受影响**：双击 `控制器-Controller.cmd` 或 `启动-Start.cmd` 依然读取 `anubis.exe` 同目录的 `.env`。
2. **日志路径变更（服务模式）**
   - 旧版自定义环境变量 `ANUBIS_LOG_FILE` 已失效（官方不识别该变量）。
   - 新版服务启动日志写入 `%ProgramData%\Techaro\Anubis\anubis-startup.log`；如需常规文件日志与轮转，请在策略文件中配置 `logging:`。
3. **动态 Cookie 名称后缀（v1.27.0 破坏性变更）**
   - 新版默认会在 Cookie 名后附加配置哈希（如 `techaro.lol-anubis-auth-347ddb4a`），升级后现有访客会重新做一次挑战（一次性影响）。
   - 如果你的前置代理（如 HAProxy/nginx）硬编码了旧 Cookie 名，请在 `.env` / `anubis.env` 中加上 `DYNAMIC_COOKIE_SUFFIX=false`。
4. **移除 Thoth & 重命名辅助工具**
   - 如旧配置曾用过 `THOTH_URL` / `THOTH_TOKEN`，v1.28.0 起已移除，需改用策略文件中的本地 MaxMind `geoip` 配置。
   - `robots2policy.exe` 已随官方更名为 `anubis-robots2policy.exe`。

---

## 场景一：你当前使用的是「控制器 / 便携目录模式」

假设你原来解压在 `D:\Anubis\`，通过 `控制器-Controller.cmd` 或 `启动-Start.cmd` 运行：

1. **停止运行中的旧版 Anubis**（在控制器点「停止」，并关闭控制器窗口）。
2. **备份配置**：备份 `D:\Anubis\.env` 以及你自定义的策略 `.yaml` 文件（如有）。
3. **覆盖更新**：下载新版 `anubis-windows-v1.29.0-amd64.zip` 解压并覆盖到 `D:\Anubis\`（新版 zip 不含 `.env`，不会覆盖你的现有 `.env`）。
4. **检查并启动**：双击 `控制器-Controller.cmd`，确认顶部版本号已显示 `v1.29.0`，检查配置后点击「启动」，打开健康检查与实时日志确认无报错。

---

## 场景二：你当前使用的是「Windows 服务模式」

假设你原来通过旧版 `安装服务-Install-Service.cmd` 安装在 `C:\Program Files\Anubis`：

### 方式 A（推荐，最省心）：使用新版脚本自动迁移升级
1. **备份旧配置**：先复制一份 `C:\Program Files\Anubis\.env` 留作备份。
2. **下载并解压新版** `anubis-windows-v1.29.0-amd64.zip` 到任意临时目录。
3. **双击新版里的 `安装服务-Install-Service.cmd`**（如果之前自定义过安装目录，则在管理员 cmd 里运行 `安装服务-Install-Service.cmd -InstallDir D:\Anubis`）。
4. 脚本会自动完成以下操作：
   - 停止正在运行的旧服务
   - 覆盖更新 `anubis.exe`、`anubisctl.exe`、`anubis-robots2policy.exe`
   - **自动把旧的 `<安装目录>\.env` 迁移到 `C:\ProgramData\Techaro\Anubis\anubis.env`**
   - 更新服务配置并自动重新启动服务
5. **验证运行状态**（管理员 cmd）：
   ```cmd
   sc query Anubis
   "C:\Program Files\Anubis\anubis.exe" --version
   type "C:\ProgramData\Techaro\Anubis\anubis-startup.log"
   ```
   确认服务处于 `RUNNING` 且访问受保护站点正常通过挑战即可。

### 方式 B：直接切换到官方 MSI 安装包（纯官方路线）
如果你想彻底改用官方 `.msi` 安装包管理服务：
1. 先用旧版脚本卸载旧服务：`安装服务-Install-Service.cmd -Uninstall`（不会删除旧 `.env`）。
2. 从上游 [TecharoHQ/anubis Releases](https://github.com/TecharoHQ/anubis/releases) 下载并安装 `anubis-1.29.0-windows-amd64.msi`。
3. 将旧的 `C:\Program Files\Anubis\.env` 内容合并到 `C:\ProgramData\Techaro\Anubis\anubis.env`（特别注意保留原来的 `ED25519_PRIVATE_KEY_HEX` 与 `TARGET`）。
4. 管理员 PowerShell 执行：
   ```powershell
   Set-Service Anubis -StartupType Automatic
   Start-Service Anubis
   ```
5. 之后仍可用本仓库的 `anubisctl.exe --env "C:\ProgramData\Techaro\Anubis\anubis.env"` 可视化编辑配置文件。

---

## 回滚方法（如遇异常）

1. 停止服务（`sc stop Anubis`）或关闭控制器。
2. 用备份的旧版 `v1.25.0-windows` 的 `anubis.exe` 和 `.env` 还原到原目录。
3. 重新启动即可恢复原状。
