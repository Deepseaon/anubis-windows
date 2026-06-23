# Anubis for Windows(Windows 移植版)

[TecharoHQ/anubis](https://github.com/TecharoHQ/anubis) —— 基于 SHA-256 工作量证明挑战的反爬虫 / 反 AI 抓取反向代理 —— 的 **Windows / Windows Server** 移植版。开箱即用,无需 WSL、Docker 或 MSYS。

> 上游核心是纯 Go,逻辑无需改动即可在 Windows 编译;本移植补齐了构建链、Windows 服务、socket/错误码/路径等平台适配,并新增了一个本地图形化控制器。详见文末「改动一览」与 [`windows/docs/PORTING-NOTES.md`](windows/docs/PORTING-NOTES.md)。

---

## 我是最终用户,只想用

1. 到本仓库的 **Releases** 下载 `anubis-windows-v<版本>-amd64.zip` 并解压。
2. 双击 **`控制器-Controller.cmd`** 打开浏览器管理面板,启停 Anubis、改配置、看实时日志;或双击 **`启动-Start.cmd`** 直接前台运行。
3. 完整中文使用手册见包内 `README.md`(源文件:[`windows/packaging/README.md`](windows/packaging/README.md))。

---

## 目录结构

```
build.ps1                 一键构建 + 组装发布包(产物在 dist\)
build-assets.mjs          跨平台 Web 资源构建(替代上游 bash 脚本)
cmd/anubis/               主程序(含 service_windows.go 等移植文件)
cmd/anubisctl/            本地图形化控制器(新增)
windows/
├─ packaging/             打包进 release 的全部素材
│  ├─ *.cmd / *.ps1       启动器 + 脚本(双击 .cmd,内部调 .ps1)
│  ├─ README.md           中文使用手册(进 zip 根目录)
│  ├─ .env.example        配置模板
│  └─ tools/              config-generator.html 图形化配置生成器
└─ docs/PORTING-NOTES.md  移植技术细节
```

构建产物 `var\` 与 `dist\` 已在 `.gitignore` 中,不入库;发布二进制走 GitHub Releases。

---

## 从源码构建

依赖:**Go 1.24+**、**Node.js 18+(推荐 22)**、git。无需 WSL / MSYS / make。

```powershell
.\build.ps1
```

`build.ps1` 会:装 npm 依赖 → `go generate` → 构建 Web 资源 → 编译 `anubis.exe` / `robots2policy.exe` / `anubisctl.exe` → 从 `windows\packaging\` 组装出 `dist\anubis-windows-v<版本>-amd64\` 并打成 `.zip`。

常用开关:`-SkipDeps`(跳过 npm ci)、`-SkipGenerate`(跳过 go generate)、`-SkipPackage`(只编译不打包)。

手动等价步骤:

```powershell
npm ci
go generate ./...
node build-assets.mjs
go build -o var\anubis.exe .\cmd\anubis
```

---

## 运行(前台,源码树内)

```powershell
.\var\anubis.exe --bind :8923 --target http://localhost:3000 --use-remote-address
```

浏览器访问 `http://localhost:8923`,通过挑战后会被反代到 `--target`。配置可用命令行旗标、环境变量(旗标名大写下划线,如 `BIND`、`TARGET`),或工作目录下的 `.env`,详见上游文档 <https://anubis.techaro.lol/docs/admin/installation>。

## 安装为 Windows 服务

发布包里**双击 `安装服务-Install-Service.cmd`**(自动弹 UAC 提权)即可;脚本会拷贝程序、生成默认 `.env`、注册服务并配置崩溃自动重启。详细步骤见使用手册。

- 配置:服务读取安装目录下的 `.env`。
- 日志:`<安装目录>\anubis.log`(`ANUBIS_LOG_FILE` 可覆盖);服务模式无控制台,所有 slog 写入该文件。
- 停止请求触发与 SIGTERM 相同的优雅停机(5 秒内排空连接);已配置失败后 5s/15s/60s 自动重启。
- 生产务必设固定签名密钥 `ED25519_PRIVATE_KEY_HEX`(否则重启后已发放的通行 cookie 全失效),用控制器的「生成密钥」或 `生成密钥-Generate-Key.cmd`。

---

## 改动一览(相对上游)

| 文件 | 改动 |
| --- | --- |
| `build-assets.mjs`(新增) | 用 Node.js(esbuild + postcss API + zlib)替代 `web`/`xess`/`preact` 三个 bash 构建脚本,不再依赖 gzip/zstd/brotli 命令行;生成 `.gz`/`.br` 预压缩,跳过 `.zst` |
| `cmd/anubis/service_windows.go`(新增) | Windows 服务支持:检测 SCM 启动,接管 Stop/Shutdown 优雅停机;服务模式切工作目录到 exe 旁、日志写 `anubis.log` |
| `cmd/anubis/service_other.go`(新增) | 非 Windows 平台空实现 |
| `cmd/anubis/main.go` | 接入服务钩子;`.env` 由隐式 autoload 改为显式 `godotenv.Load()` |
| `cmd/anubisctl/`(新增) | **本地图形化控制器**:HTTP 管理面板,以子进程方式启停/重启 Anubis、表单改 `.env`、SSE 实时日志、健康探测;仅监听 localhost |
| `internal/setuplistener.go` | Windows 跳过 unix socket 的 chmod(AF_UNIX 支持但 POSIX 权限不适用) |
| `internal/ogtags/errors_windows.go`(新增) | 连接拒绝错误映射 `WSAECONNREFUSED`(10061,来自 `golang.org/x/sys/windows`) |
| `xess/xess.go` | URL 拼接 `filepath.Join` → `path.Join`(修 Windows 反斜杠 URL 导致 CSS 404) |
| `lib/challenge/preact/preact.go` | `go:generate` 改为 `node ../../../build-assets.mjs preact` |
| `package.json` | `assets` 脚本改为跨平台 `node build-assets.mjs` |
| `build.ps1`(新增) | 一键构建 + 组装发布包 |
| 多个 `*_test.go` | 修正原本假设 Unix 的可移植性问题(详见移植说明) |

---

## Windows 已知差异

- **Unix domain socket**:Windows 10 17063+ 支持 `--bind-network unix` / `unix://` target,但 `--socket-mode` 权限在 Windows 上被忽略。
- **预压缩静态资源**:不生成 `.zst` 变体(运行时 gzip 不受影响)。
- **服务**:用 Windows 服务替代 systemd 单元;`--healthcheck` 等同样可用。

## 测试

```powershell
$env:SKIP_INTEGRATION = "1"; go test ./...
```

集成测试(Playwright)需 Docker/Podman,Windows 下建议在 WSL 中运行或跳过。

---

## 许可

随上游为 **MIT**(见 [`LICENSE`](LICENSE))。本移植在其基础上新增 Windows 适配代码与打包脚本,版权与许可不变。
