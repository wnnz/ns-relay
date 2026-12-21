# NSRelay

一款轻盈、现代、可私有自托管的第三方 **NodeSeek** 客户端。基于 **Go 单二进制（`embed.FS` 内嵌前端）+ Vue 3 + shadcn-vue + Tailwind CSS v4 + PostgreSQL** 构建，提供彩透毛玻璃界面与全终端（小屏手机 / 大屏手机 / 平板 / 桌面 / PWA）自适应阅读体验。

> **合规声明**：本项目仅合法使用 NodeSeek 官方公开 RSS（`https://rss.nodeseek.com/`）与用户自行导入的浏览器会话凭证，不包含任何绕过 Cloudflare / Turnstile 人机校验或破解验证码的逻辑。

## 界面预览

| 浅色毛玻璃（桌面端） | 深色毛玻璃（桌面端） |
| :---: | :---: |
| ![浅色毛玻璃桌面端](docs/screenshots/desktop-light.png) | ![深色毛玻璃桌面端](docs/screenshots/desktop-dark.png) |

| 帖子详情与楼层讨论 | 全局悬浮毛玻璃搜索 |
| :---: | :---: |
| ![帖子详情页](docs/screenshots/post-detail.png) | ![悬浮搜索框](docs/screenshots/search-overlay.png) |

| 桌面伪装工作区（Antigravity 模式） | 移动端 / PWA 自适应 |
| :---: | :---: |
| ![Antigravity 伪装桌面模式](docs/screenshots/antigravity-skin.png) | <img src="docs/screenshots/mobile-view.png" alt="移动端自适应界面" width="220" /> |

## 核心特性

- **彩透毛玻璃与个性化外观**：支持浅色 / 深色 / 跟随系统、三档毛玻璃质感、自定义主题色（预设 + 任意 HEX 拾色，自动校准浅深色对比度）以及桌面端专属 **Antigravity 伪装工作区模式**，适配手机、平板、桌面与 PWA 安装。
- **沉浸阅读与高效交互**：
  - 智能 / 网页 / 官方 RSS 三模式切换，遭遇风控时平滑降级。
  - 全局悬浮搜索框（快捷键 `/`），支持板块 Tag 筛选与最近搜索记录。
  - 帖子详情顶部吸顶工具栏、只看楼主、楼层引用回复、代码块一键复制、站外链接自动解包与图片防盗链代理。
  - 宽幅发帖与**编辑自己主题帖**编辑器，支持设置/修改阅读权限等级、草稿自动暂存与 Markdown 实时预览。
- **官方状态同步**：直接同步 NodeSeek 官方收藏夹（分页查看与增删）、个人空间主题帖与评论回复记录以及站内消息通知（回复我的 / @我 / 站内私信 / 未读角标 / 标为已读）。
- **NodeImage 官方图床集成**：发帖与回复框支持点选、拖拽与 `Ctrl+V` 粘贴截图自动上传并转为 Markdown 链接，内置「我的图库」管理。
- **自动化助手与多通道推送**：
  - **每日自动签到**：按北京时间定时执行随机/固定鸡腿签到并记录日志。
  - **纯 RSS 关键词蹲鸡监控**：每 60 秒低频巡检官方 RSS（零 Cookie、不消耗搜索配额），支持逗号「或」与 `+`「且」规则及排除词。
  - **多通道推送**：支持原生浏览器 **Web Push**（兼容桌面与 iOS PWA）、Telegram Bot、Bark 与通用 Webhook，覆盖签到结果、关键词命中、Cookie 过期与新版本提醒。
  - **多端内容净化**：支持按关键词、作者、板块屏蔽帖子并持久化至 PostgreSQL。
- **版本检查与自动更新**：内置 GitHub Releases 版本巡检，支持独立二进制 SHA-256 校验自更新、Webhook 远程触发以及 Podman `AutoUpdate=registry`。
- **双层安全隔离**：NSRelay 独立门禁账号（`bcrypt` + `HttpOnly` Session）保护私有实例；NodeSeek Cookie / `Copy as cURL` 与第三方密钥均以 `AES-256-GCM` 加密存入 PostgreSQL。

## 🤖 AI 一键部署（复制即用）

直接复制下面这段话发给任意支持终端 / SSH 的 AI 助手（Antigravity、Claude Code、Codex、Cursor 等）即可：

````text
请参考 https://github.com/wnnz/ns-relay 将 NSRelay 部署到我的服务器上（缺少服务器地址或域名请先问我）：
1. 自动探测环境并选择最合适的部署方式（容器或单二进制）和 PostgreSQL 数据库（优先复用已有库），不要影响服务器上现有服务。
2. 自动生成随机密码和 SECRET_KEY（不要明文输出），如提供域名请一并配置 HTTPS 反向代理。
3. 启动后验证 `/api/v1/health` 返回正常，最后告诉我访问地址与常用维护命令。
````

## Windows 单文件（`.exe`）使用指南

在 [GitHub Releases](https://github.com/wnnz/ns-relay/releases) 下载 `nsrelay-windows-amd64.exe`（单文件已内嵌前端页面，无需安装 Node.js 或 Go）。

> **注意**：`nsrelay-windows-amd64.exe` 是一个后台 Web 服务程序，启动时读取系统环境变量（不会自动读取同目录 `.env` 文件）。**直接双击 `.exe` 会因缺少必填环境变量而闪退**，请按下方两种方式之一通过 PowerShell 或 `.bat` 脚本启动。

### 方式一：零数据库快速体验（无需 PostgreSQL）

适合首次试用界面与浏览体验（数据仅存放在内存中，关闭窗口后配置与登录态会重置）：

```powershell
$env:DEV_IN_MEMORY_STORE="true"
$env:COOKIE_SECURE="false"
$env:PORT="8080"
# 如需走本地代理访问 NodeSeek，可取消下一行注释（支持 http:// 与 socks5://）
# $env:UPSTREAM_PROXY="http://127.0.0.1:7890"

.\nsrelay-windows-amd64.exe
```

### 方式二：长期持久化运行（连接 PostgreSQL）

适合日常长期使用（保存门禁账号、加密 Cookie、定时签到、屏蔽规则与监控配置）：

1. 准备本地或远程 PostgreSQL 数据库，参考 [init-db.sql](deploy/podman/init-db.sql) 创建数据库 `nsrelay`（程序首次启动会自动执行建表迁移）。
2. 在 `nsrelay-windows-amd64.exe` 同目录下新建 `start-nsrelay.bat`，写入以下内容后双击该 `.bat` 即可启动：

```bat
@echo off
chcp 65001 >nul
set PORT=8080
set DATABASE_URL=postgres://nsrelay:你的数据库密码@127.0.0.1:5432/nsrelay?sslmode=disable
set SECRET_KEY=请替换为至少32位随机字符串_切勿随意更改
set COOKIE_SECURE=false
REM 如需走本地代理访问 NodeSeek，取消下一行注释：
REM set UPSTREAM_PROXY=http://127.0.0.1:7890

"%~dp0nsrelay-windows-amd64.exe"
pause
```

> 可在 PowerShell 中直接生成 64 位随机 `SECRET_KEY`（无需安装 OpenSSL）：
> ```powershell
> $b = New-Object byte[] 32; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); ($b | ForEach-Object { $_.ToString('x2') }) -join ''
> ```

### 常用环境变量配置说明

| 环境变量 | 是否必填 | 默认值 | 说明与示例 |
| :--- | :---: | :---: | :--- |
| `DATABASE_URL` | 持久化必填 | 无 | PostgreSQL 连接串，如 `postgres://nsrelay:密码@127.0.0.1:5432/nsrelay?sslmode=disable` |
| `SECRET_KEY` | 持久化必填 | 无 | 至少 32 字符随机主密钥，用于 `AES-256-GCM` 加密存储 Cookie 与第三方密钥（**请妥善保存，勿随意更换**） |
| `COOKIE_SECURE` | 本机建议修改 | `true` | 本机 `http://127.0.0.1` 或局域网 HTTP 访问必须设为 `false`；前方套了 HTTPS 反向代理时设为 `true` |
| `PORT` | 可选 | `8080` | Web 服务监听端口（端口冲突时可改为 `18080` 等） |
| `DEV_IN_MEMORY_STORE` | 可选 | `false` | 设为 `true` 时启用零数据库内存预览模式（无需 `DATABASE_URL` 与 `SECRET_KEY`，重启后数据清空） |
| `UPSTREAM_PROXY` | 可选 | 空 | 访问 NodeSeek 上游的代理地址，支持 `http://127.0.0.1:7890` 或 `socks5://127.0.0.1:7890` |
| `RATE_LIMIT_RPS` | 可选 | `2` | 请求上游 NodeSeek 的每秒限流阈值，建议保持默认值避免触发风控 |
| `NODEIMAGE_API_KEY` | 可选 | 空 | 预置 NodeImage 官方图床 API Key（也可启动后直接在 Web「偏好与凭证」页加密填写） |
| `UPDATE_REPO` | 可选 | `wnnz/ns-relay` | 检查新版本的 GitHub 仓库，一般无需修改 |

### 启动后访问与常见问题

- **访问入口**：看到终端输出 `NSRelay listening on :8080` 后，浏览器打开 `http://127.0.0.1:8080` 完成管理员初始化，并在「偏好与凭证」中导入 NodeSeek Cookie（推荐 `Copy as cURL`）。
- **本机无法保持登录态**：通过 `http://127.0.0.1` 或局域网 HTTP 访问时，`COOKIE_SECURE` 必须设为 `false`（默认 `true` 仅在 HTTPS 反代下生效）。
- **Windows SmartScreen 拦截提示**：可执行文件未附带商业代码签名，首次运行若弹出保护提醒，点「更多信息 → 仍要运行」即可；也可下载同版本 `checksums.txt` 并执行 `Get-FileHash .\nsrelay-windows-amd64.exe -Algorithm SHA256` 校验一致性。
- **健康检查**：可在另一终端运行 `.\nsrelay-windows-amd64.exe healthcheck` 或浏览器打开 `http://127.0.0.1:8080/api/v1/health`。

## 快速本地开发

```powershell
# 1. 启动后端（本地零数据库预览模式）
$env:DEV_IN_MEMORY_STORE="true"
$env:COOKIE_SECURE="false"
go run ./cmd/nsrelay

# 2. 另开终端启动前端热更新（自动代理 /api -> 127.0.0.1:8080）
npm --prefix web run dev
```

## 单二进制内嵌构建

```powershell
# 构建当前平台二进制
pwsh -File scripts/build.ps1

# 交叉编译 Linux amd64 二进制
pwsh -File scripts/build.ps1 -GOOS linux -GOARCH amd64 -Output bin/nsrelay-linux-amd64 -Version v1.0.0
```

## 容器部署（Podman Quadlet / Docker Compose）

GitHub Actions 发版时会自动构建并推送多架构（`linux/amd64`、`linux/arm64`）镜像至 `ghcr.io/wnnz/ns-relay:latest` 及对应版本标签。

参考 `deploy/podman/` 目录：
1. 在已有 PostgreSQL 中执行 [init-db.sql](deploy/podman/init-db.sql) 创建专用角色与数据库 `nsrelay`。
2. 参考 [.env.example](.env.example) 创建 `/opt/nsrelay/runtime.env`（`chmod 600`），配置 `DATABASE_URL`、`SECRET_KEY` 与 `COOKIE_SECURE=true`（公网域名会在首次登录后自动识别并持久化，无需手动配置）。
3. 将 [nsrelay.container](deploy/podman/nsrelay.container) 安装至 `/etc/containers/systemd/nsrelay.container`（默认启用 `AutoUpdate=registry`），执行 `systemctl daemon-reload && systemctl start nsrelay`。
4. 参考 [ns.conf](deploy/podman/ns.conf) 配置 Nginx HTTPS 反向代理。
