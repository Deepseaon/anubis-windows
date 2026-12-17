# Anubis for Windows — 使用手册

**Anubis** 是一个基于 **SHA-256 工作量证明(Proof-of-Work)挑战**的 Web 反向代理,用于保护你的网站/后端服务免受 AI 爬虫和自动化抓取工具的侵扰。访客的浏览器需先完成一道计算挑战(对真人几乎无感),通过后才被放行到后端,从而挡掉绝大多数没有完整 JS 引擎的爬虫。

本包是 [TecharoHQ/anubis](https://github.com/TecharoHQ/anubis) 的 **Windows / Windows Server 官方二进制中文整合包**,开箱即用,无需 WSL、Docker 或编译环境。

---

## 一、包内容

| 文件/目录 | 说明 |
| --- | --- |
| `anubis.exe` | 主程序(反向代理 + 挑战服务) |
| `anubisctl.exe` | 🎛️ 本地控制器:浏览器管理面板,启停/重启 Anubis、改配置、看实时日志 |
| `控制器-Controller.cmd` | 双击启动控制器(自动开浏览器) |
| `anubis-robots2policy.exe` | 辅助工具:把 robots.txt 转成 Anubis 策略 |
| `.env.example` | 配置文件模板(复制为 `.env` 使用) |
| `启动-Start.cmd` | 双击:前台快速启动(测试用,Ctrl+C 停止) |
| `安装服务-Install-Service.cmd` | 双击:安装/卸载为 Windows 服务(自动弹 UAC 请求管理员) |
| `生成密钥-Generate-Key.cmd` | 双击:生成固定签名密钥 |
| `*.ps1` | 上面三个 `.cmd` 各自调用的 PowerShell 脚本(实际逻辑;双击 `.cmd` 即可,无需直接碰它们) |
| `config-reference/` | 内置默认策略文件参考(自定义策略时用) |
| `tools/config-generator.html` | 🖱️ 图形化配置生成器(双击用浏览器打开,可视化生成 .env 和 nginx 配置) |
| `README.md` | 本手册 |
| `LICENSE` | 许可证(MIT) |

**运行要求:** 64 位 Windows 10 / 11 或 Windows Server 2016 及以上。无需安装任何运行库。

---

## 二、5 分钟快速上手

假设你的真实网站/后端跑在 `http://localhost:3000`,想让 Anubis 在 `8923` 端口对外提供带挑战保护的访问。

1. **解压**本包到任意目录,例如 `D:\Anubis`。

2. **编辑配置**:复制 `.env.example` 为 `.env`,把 `TARGET` 改成你的后端地址;裸机直连再把 `USE_REMOTE_ADDRESS=true` 取消注释。
   (也可跳过,首次启动会自动从 `.env.example` 生成 `.env`。)

3. **前台启动**(测试):**双击 `启动-Start.cmd`**。
   > 也可在 cmd 里加参数,如 `启动-Start.cmd --bind :8923 --target http://localhost:3000 --use-remote-address`。

4. **浏览器访问** `http://localhost:8923/`,你会看到 Anubis 的挑战页面,稍候自动跳转到后端内容。

5. 按 **Ctrl+C** 停止(再按任意键关闭窗口)。

确认无误后,建议改用下文的 **Windows 服务**方式长期运行。

---

## ⭐ 图形化管理:控制器(推荐)

包内自带一个**本地控制器** `anubisctl.exe`——一个带后端的管理面板,能直接管理运行中的 Anubis。

**用法:双击 `控制器-Controller.cmd`**(或运行 `.\anubisctl.exe`),浏览器会自动打开 `http://127.0.0.1:7600/`。面板功能:

- 🟢 **状态总览**:运行中/已停止、PID、运行时长、健康状态、版本
- ▶ **一键启停/重启** Anubis(无需装服务,控制器直接以子进程方式管理;重启 < 1 秒优雅完成)
- ⚙️ **可视化改配置**:表单编辑 `.env`(BIND/TARGET/难度/密钥等),一键生成签名密钥,保存自动备份 `.env.bak`
- 📜 **实时日志**:Anubis 的日志实时流式显示在面板里,可自动滚动/清屏
- 📊 一键跳转 Prometheus 指标页

控制器只监听本机(localhost),不对外暴露。它管理同目录的 `anubis.exe`、读写同目录的 `.env`。

> 命令行选项:`.\anubisctl.exe --listen 127.0.0.1:7600 --anubis <exe路径> --dir <配置目录> --open=false`

### 只想生成配置文件?

如果你不想跑控制器,只想可视化**生成** `.env` 和 nginx 配置:**双击 `tools\config-generator.html`**(纯前端,浏览器打开即用),选好部署拓扑后复制/下载生成的配置即可。下面是手写配置的完整说明。

## 三、配置说明

Anubis 的所有配置都可以通过三种方式提供,优先级从高到低:

1. **命令行参数**:`--bind :8923 --target http://localhost:3000`
2. **环境变量**:参数名大写、连字符转下划线,如 `BIND`、`TARGET`、`DIFFICULTY`
3. **`.env` 文件**:放在 `anubis.exe` 同目录,内容为 `键=值`(推荐,服务模式默认读它)

复制 `.env.example` 为 `.env` 后编辑。最常用的几项:

| 配置项 | 默认 | 说明 |
| --- | --- | --- |
| `BIND` | `:8923` | Anubis 对外监听地址(`:端口` 或 `IP:端口`) |
| `TARGET` | `http://localhost:3000` | 受保护的后端地址,验证通过后反代到这里 |
| `DIFFICULTY` | `4` | 挑战难度(前导零位数),越大越耗客户端算力 |
| `METRICS_BIND` | `:9090` | 指标/健康检查监听地址 |
| `USE_REMOTE_ADDRESS` | `false` | 裸机直连(无前置代理)时设 `true` |
| `ED25519_PRIVATE_KEY_HEX` | (随机) | 签名密钥,**生产必设**(见下) |
| `SERVE_ROBOTS_TXT` | `false` | 是否对外提供禁爬 robots.txt |
| `POLICY_FNAME` | (内置) | 自定义策略文件路径 |
| `SLOG_LEVEL` | `INFO` | 日志级别 |

查看全部选项:
```powershell
.\anubis.exe --help
```

### ⚠️ 生产环境必做:设置固定签名密钥

不设置 `ED25519_PRIVATE_KEY_HEX` 时,Anubis 每次启动都用**随机密钥**,一旦重启,所有访客已通过的"通行证"(cookie)立即失效,需要重新做挑战。生成并写入固定密钥:

- **双击 `生成密钥-Generate-Key.cmd`**:打印一个密码学级随机密钥,并询问「是否写入 .env?」,回车 `Y` 即自动写入(会替换 `.env` 里被注释的示例行、原样保留中文注释)。
- 在 cmd 里运行 `生成密钥-Generate-Key.cmd -Apply`:不询问,直接写入/更新 `.env`。

> 也可用**控制器**面板里的「生成密钥」按钮,或 `openssl rand -hex 32`。

---

## 四、安装为 Windows 服务(推荐用于生产)

让 Anubis 开机自启、后台常驻、崩溃自动重启。

1. **双击 `安装服务-Install-Service.cmd`**(会自动弹出 UAC 请求管理员权限,点「是」即可;默认装到 `C:\Program Files\Anubis`)。脚本会拷贝程序、生成默认 `.env`、注册服务并配置崩溃自动重启。

2. **编辑配置**(至少设置 `TARGET`,并设置固定密钥;官方 v1.27+ 服务模式固定读取 `%ProgramData%\Techaro\Anubis\anubis.env`):
   ```cmd
   notepad "C:\ProgramData\Techaro\Anubis\anubis.env"
   ```

3. **启动 / 查看状态**(管理员 cmd):
   ```cmd
   sc start Anubis
   sc query Anubis
   ```

常用管理命令(管理员 cmd):

```cmd
sc stop Anubis & sc start Anubis      :: 改完配置后重启生效
sc stop Anubis                        :: 停止
type "C:\ProgramData\Techaro\Anubis\anubis-startup.log"   :: 查看启动日志
```

卸载服务(保留文件与配置):在 cmd 里执行 `安装服务-Install-Service.cmd -Uninstall`(同样会自动提权)。

自定义程序安装目录:在 cmd 里执行 `安装服务-Install-Service.cmd -InstallDir D:\Anubis`。

> **服务行为说明:** 官方 `anubis.exe` 在服务模式下固定读取 `%ProgramData%\Techaro\Anubis\anubis.env`,启动日志写入 `%ProgramData%\Techaro\Anubis\anubis-startup.log`。如果你是从旧版 `v1.25.0-windows` 升级,新版 `安装服务-Install-Service.cmd` 会自动将旧的 `.env` 迁移到新路径,详见 `docs\MIGRATION-v1.25-to-v1.29.md`。

---

## 五、典型部署架构

Anubis 设计为**夹在前置代理和真实后端之间**,而不是直接裸奔在公网。

### 方式 A:裸机直连(简单,自带 TLS 终止请自行处理)
```
浏览器 ──→ Anubis(:8923, USE_REMOTE_ADDRESS=true) ──→ 后端(:3000)
```
此时设置 `USE_REMOTE_ADDRESS=true`,让 Anubis 从 TCP 连接直接读取客户端真实 IP。

### 方式 B:前置反代之后(推荐,生产标准)
```
浏览器 ──→ IIS ARR / nginx / Caddy(:443, TLS) ──→ Anubis(:8923) ──→ 后端(:3000)
```
- 前置代理负责 HTTPS、证书、域名。
- 前置代理需把客户端真实 IP 通过 **`X-Real-IP`** 或 **`X-Forwarded-For`** 头传给 Anubis。
- 此时 **不要**设 `USE_REMOTE_ADDRESS`(保持默认 false);若前置用的头名不同,用 `CUSTOM_REAL_IP_HEADER` 指定。

**IIS + ARR 示例:** 在站点上用 URL Rewrite 把流量反代到 `http://localhost:8923/`,并在出站规则中传递 `X-Forwarded-For`。

**nginx for Windows 示例:**
```nginx
location / {
    proxy_pass http://127.0.0.1:8923;
    proxy_set_header Host              $host;
    proxy_set_header X-Real-IP         $remote_addr;
    proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
```

---

## 六、监控与健康检查

Anubis 在 `METRICS_BIND`(默认 `:9090`)上提供:

- **健康检查**:`http://localhost:9090/healthz` → 正常返回 `200 OK`
- **Prometheus 指标**:`http://localhost:9090/metrics`

也可用程序自带的健康检查命令(适合做探针):
```powershell
.\anubis.exe --healthcheck   # 退出码 0 表示健康
```

---

## 七、自定义防护策略(进阶)

Anubis 内置了一套合理的默认策略(针对常见 AI 爬虫)。如需自定义(放行某些 UA、对特定路径加严等):

1. 参考 `config-reference\botPolicies.yaml` 及其子目录(`bots/`、`crawlers/` 等)。
2. 复制一份改成你的策略文件,例如 `D:\Anubis\my-policy.yaml`。
3. 在 `.env` 中指向它:
   ```
   POLICY_FNAME=D:\Anubis\my-policy.yaml
   ```
4. 重启 Anubis 生效。

把现有 `robots.txt` 转成策略的起点:
```powershell
.\robots2policy.exe --input robots.txt --output my-policy.yaml
```

策略语法(含 CEL 表达式)详见官方文档:<https://anubis.techaro.lol/docs/admin/policies>

---

## 八、常见问题(FAQ)

**Q:浏览器一直卡在挑战页 / 转圈?**
A:挑战需要客户端执行 JavaScript。确认浏览器启用了 JS;若 `DIFFICULTY` 设得过高(如 >5),低端设备会很慢,建议 4。

**Q:每次重启后用户都要重新做挑战?**
A:你没设固定签名密钥。运行 `生成密钥-Generate-Key.cmd apply`(或用控制器的「生成密钥」按钮)后重启服务。

**Q:后端日志里所有访客 IP 都变成了 127.0.0.1?**
A:这是反代的正常现象。Anubis 会把真实 IP 放在 `X-Real-IP` / `X-Forwarded-For` 头里,让你的后端读取这些头即可;或确认前置代理正确传递了真实 IP。

**Q:服务启动失败 / 起不来?**
A:看安装目录下的 `anubis.log`。最常见是 `.env` 里 `TARGET` 写错或端口被占用。用 `netstat -ano | findstr :8923` 查端口占用。

**Q:为什么要"`.cmd` 启动器 + `.ps1`"两个文件?直接双击 `.ps1` 不行吗?**
A:直接双击 `.ps1` 在 Windows 上默认是用记事本打开,而且系统执行策略为 `Restricted` 时还会被拒绝运行。所以这里用一个极小的 `.cmd` 启动器,内部以 `powershell -ExecutionPolicy Bypass -File xxx.ps1` 调用真正的脚本——`Bypass` 只对这一次调用生效,**不修改系统策略、也不需要管理员**,从而既能双击运行、又能用上 PowerShell 的完整能力(密码学级密钥、正确处理 UTF-8 的 `.env`、自动 UAC 提权)。
唯一例外:若你的电脑在**企业域**里被**组策略(GPO)**强制锁定了执行策略(`AllSigned`/`Restricted`),命令行的 `Bypass` 会被 GPO 压制而失效——这种环境下请让管理员签名脚本或调整策略。普通家庭版/独立服务器无此限制。

**Q:能用 Unix 套接字吗?**
A:Windows 10 17063+ 支持 `BIND_NETWORK=unix` 和 `unix://` 形式的 target,但 `--socket-mode` 文件权限在 Windows 上不生效(会被忽略)。一般用 TCP 即可。

**Q:这是官方版本吗?会和上游有差异吗?**
A:包内的 `anubis.exe` 与 `anubis-robots2policy.exe` **直接来自上游 TecharoHQ/anubis 官方发布包**(并经过 SHA256 校验),与官方完全一致。本整合包在此基础上附加了本地图形化控制器 `anubisctl.exe`、一键中文脚本与配置生成器。

---

## 九、命令速查

```cmd
:: 前台运行(测试)—— 或直接双击 启动-Start.cmd
anubis.exe --bind :8923 --target http://localhost:3000 --use-remote-address

:: 查看版本 / 全部参数
anubis.exe --version
anubis.exe --help

:: 生成签名密钥(双击会询问写入;-Apply 直接写入 .env)
生成密钥-Generate-Key.cmd
生成密钥-Generate-Key.cmd -Apply

:: 安装服务 = 双击 安装服务-Install-Service.cmd(自动提权);之后服务管理(管理员):
sc start anubis
sc query anubis
sc stop anubis
安装服务-Install-Service.cmd -Uninstall

:: 健康检查
anubis.exe --healthcheck
```

---

## 许可证与来源

- 上游项目:<https://github.com/TecharoHQ/anubis>(MIT License,见 `LICENSE`)
- 官方文档:<https://anubis.techaro.lol/docs/>
- 本 Windows 移植说明见 `docs\PORTING-NOTES.md`
