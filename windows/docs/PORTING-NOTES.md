# Windows 移植说明

本文档记录本包相对于上游 [TecharoHQ/anubis](https://github.com/TecharoHQ/anubis) 所做的 Windows 适配改动。Anubis 本体是纯 Go,核心反代/挑战逻辑**未做任何功能性修改**;以下改动只为让它在 Windows / Windows Server 上正确构建与运行。

## 运行时改动

| 模块 | 改动 | 原因 |
| --- | --- | --- |
| Windows 服务 | 新增 `service_windows.go`(及非 Windows 的空实现):自动检测由服务控制管理器(SCM)启动,接管 Stop/Shutdown 控制请求并优雅停机;服务模式下切换工作目录到 exe 所在处、日志写入 `anubis.log` | Windows 服务无控制台、由 SCM 管理生命周期,启动时工作目录为 System32 |
| `.env` 加载 | 由隐式 autoload 改为显式 `godotenv.Load()`,在服务初始化之后执行 | 确保服务模式下能读取 exe 旁的 `.env` |
| Unix 套接字权限 | 仍校验 `socket-mode`,但仅在非 Windows 执行 `os.Chmod` | Windows 10+ 支持 AF_UNIX,但 POSIX 文件权限不适用 |
| 连接拒绝错误码 | 新增 `WSAECONNREFUSED`(10061)判断 | Winsock 的错误码与 POSIX `ECONNREFUSED` 不同,`errors.Is` 匹配不到 |
| 静态资源 URL | 发布版 CSS 路径拼接由 `filepath.Join` 改为 `path.Join` | `filepath.Join` 在 Windows 上生成反斜杠,会导致 CSS 404 |

## 构建改动

| 模块 | 改动 | 原因 |
| --- | --- | --- |
| 资源构建 | 新增 `build-assets.mjs`(Node.js + esbuild/postcss API + zlib),替代上游三个 `build.sh` | 去除对 bash / gzip / zstd / brotli 命令行工具的依赖,Windows 原生可跑 |
| 预压缩变体 | 生成 `.gz` / `.br`,跳过 `.zst` | Node 无内置 zstd;Go 端按需提供该变体,缺失不影响功能(运行时 gzip 仍工作) |
| 代码生成指令 | preact 的 `go:generate ./build.sh` 改为 `node ...build-assets.mjs preact` | 同上,跨平台 |
| 构建脚本 | 新增 `build.ps1`(一键构建)、`install-service.ps1` | Windows 无 make |

## 测试可移植性修复

上游部分测试隐含 Unix 假设,已做跨平台修正(均不改变 Unix 行为):

- `data/embed_test.go`:用 `filepath.ToSlash` 归一化路径(embed.FS 只认正斜杠)。
- `internal/setuplistener_test.go`:`unix://` + 盘符路径在 Windows 无法解析,相关用例跳过;chmod 跳过后不再断言文件权限。
- `internal/ogtags/ogtags_test.go`:两个 `unix://` 套接字测试在 Windows 跳过。
- `lib/config/store_test.go`:bbolt 用例的硬编码 `/tmp/foo` 改为 `t.TempDir()`。
- `lib/store/bbolt`:新增 `Store.Close()`,测试辅助在清理时关闭存储 —— Windows 上内存映射的 bbolt 文件未关闭无法被删除。

## 验证结果

- `go test ./...`(SKIP_INTEGRATION=1):全部通过
- `go vet ./...`:无问题;改动文件 `gofmt` 合规
- `GOOS=linux` 交叉编译:通过(未破坏 Unix 构建)
- 实跑:反代返回 200 + gzip 挑战页;`/healthz` 200;嵌入的 JS/CSS 静态资源正确服务

## 构建本包的命令

```powershell
# 在 anubis 源码目录:
npm ci
go generate ./...
node build-assets.mjs
$v = (Get-Content .\VERSION -Raw).Trim()
go build -buildvcs=false -trimpath -ldflags "-s -w -X 'github.com/TecharoHQ/anubis.Version=$v'" -o .\var\anubis.exe .\cmd\anubis
go build -buildvcs=false -trimpath -ldflags "-s -w -X 'github.com/TecharoHQ/anubis.Version=$v'" -o .\var\robots2policy.exe .\cmd\robots2policy
```

> 注意:**不要运行 `go mod tidy`**。上游打包工具 `TecharoHQ/yeet` 的一个传递依赖 `github.com/kjk/lzma` 已从 GitHub 删除,会导致 tidy 失败;但它与 anubis 本身的构建无关,直接 `go build` 即可。
