# Anubis for Windows（官方二进制伴侣 + 图形化控制器）

为 [TecharoHQ/anubis](https://github.com/TecharoHQ/anubis) 打造的 **Windows / Windows Server 开箱即用中文整合包与本地图形化控制器（`anubisctl`）**。

> **架构说明（v2 伴侣模式）**：上游 `TecharoHQ/anubis` 自 `v1.27.0` 起已原生支持 Windows Server 并发布官方 `amd64`/`arm64` 二进制与 `.msi` 安装包。本仓库不再 Fork 上游源码，而是专注于：
> 1. **`anubisctl.exe`**（纯 Go 零依赖）：本地浏览器图形化控制面板（一键启停/重启、可视化编辑 `.env`、实时日志流、健康探针）。
> 2. **中文开箱整合包**：通过 GitHub Actions 自动拉取并校验上游官方 Windows 发布包（`DIGEST.sha256`），组装成自带控制器、一键服务脚本、配置生成器与中文手册的 `anubis-windows-v<版本>-{amd64,arm64}.zip`。

---

## 快速使用（最终用户）

1. 前往 **[Releases](https://github.com/Deepseaon/anubis-windows/releases)** 下载对应架构的 `anubis-windows-v<版本>-amd64.zip`（或 `arm64.zip`）并解压。
2. **图形化管理（推荐）**：双击 **`控制器-Controller.cmd`**，浏览器自动打开 `http://127.0.0.1:7600/`。
3. **前台快速测试**：双击 **`启动-Start.cmd`**。
4. **生产后台服务**：双击 **`安装服务-Install-Service.cmd`**（自动 UAC 提权，兼容官方 `%ProgramData%\Techaro\Anubis\anubis.env` 路径）。
5. **从旧版 `v1.25.0-windows` 升级**：请阅读 [迁移指南](windows/docs/MIGRATION-v1.25-to-v1.29.md)。

---

## 仓库结构

```text
.github/workflows/release.yml   自动/手动同步上游 Release、校验 SHA256 并打包发布
build.ps1                       本地一键打包脚本（仅需 Go 1.24+，无需 Node.js / Rust）
cmd/anubisctl/                  本地浏览器图形化控制器（零外部依赖，纯 Go 标准库）
windows/
├─ docs/                        迁移指南与技术说明
└─ packaging/                   中文脚本、配置模板、使用手册与 config-generator.html
```

---

## 本地构建与测试

仅需 **Go 1.24+**（无需 Node.js、Rust、WSL 或 MSYS）：

```powershell
# 运行单元测试
go test -v ./...

# 自动拉取上游最新稳定版并组装发布 zip（产物在 dist\）
.\build.ps1

# 指定版本或架构
.\build.ps1 -Version v1.29.0 -Arch arm64
```

---

## 已知上游差异提示

- 截至上游 `v1.29.0`，`xess/xess.go` 仍使用 `filepath.Join` 拼接静态 CSS URL（在 Windows 上会输出反斜杠路径），现代浏览器通常会自动规范化 `/`；建议关注上游修复进展。
- 本仓库代码遵循 **MIT License**（见 [LICENSE](LICENSE)）；打包分发的 `anubis.exe` 源自上游 `TecharoHQ/anubis`（同为 MIT License）。
