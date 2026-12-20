# NSRelay

一款轻盈、现代、可私有自托管的第三方 **NodeSeek** 客户端。基于 **Go 单二进制（`embed.FS` 内嵌前端）+ Vue 3 + shadcn-vue + Tailwind CSS v4 + PostgreSQL** 构建，提供彩透毛玻璃界面与全终端（小屏手机 / 大屏手机 / 平板 / 桌面 / PWA）自适应阅读体验。

> **合规声明**：本项目仅合法使用 NodeSeek 官方公开 RSS（`https://rss.nodeseek.com/`）与用户自行导入的浏览器会话凭证，不包含任何绕过 Cloudflare / Turnstile 人机校验或破解验证码的逻辑。

## 核心特性

- **彩透毛玻璃与个性化外观**：支持浅色 / 深色 / 跟随系统、三档毛玻璃质感、自定义主题色（预设 + 任意 HEX 拾色，自动校准浅深色对比度），适配手机、平板、桌面与 PWA 安装。
- **沉浸阅读与高效交互**：
  - 智能 / 网页 / 官方 RSS 三模式切换，遭遇风控时平滑降级。
  - 全局悬浮搜索框（快捷键 `/`），支持板块 Tag 筛选与最近搜索记录。
  - 帖子详情顶部吸顶工具栏、只看楼主、楼层引用回复、代码块一键复制、站外链接自动解包与图片防盗链代理。
  - 宽幅发帖编辑器，支持设置阅读权限等级、草稿自动暂存与 Markdown 实时预览。
- **官方状态同步**：直接同步 NodeSeek 官方收藏夹（分页查看与增删）、个人空间主题帖与评论回复记录以及站内消息通知（回复我的 / @我 / 站内私信 / 未读角标 / 标为已读）。
- **NodeImage 官方图床集成**：发帖与回复框支持点选、拖拽与 `Ctrl+V` 粘贴截图自动上传并转为 Markdown 链接，内置「我的图库」管理。
- **自动化助手与多通道推送**：
  - **每日自动签到**：按北京时间定时执行随机/固定鸡腿签到并记录日志。
  - **纯 RSS 关键词蹲鸡监控**：每 60 秒低频巡检官方 RSS（零 Cookie、不消耗搜索配额），支持逗号「或」与 `+`「且」规则及排除词。
  - **多通道推送**：支持原生浏览器 **Web Push**（兼容桌面与 iOS PWA）、Telegram Bot、Bark 与通用 Webhook，覆盖签到结果、关键词命中、Cookie 过期与新版本提醒。
  - **多端内容净化**：支持按关键词、作者、板块屏蔽帖子并持久化至 PostgreSQL。
- **版本检查与自动更新**：内置 GitHub Releases 版本巡检，支持独立二进制 SHA-256 校验自更新、Webhook 远程触发以及 Podman `AutoUpdate=registry`。
- **双层安全隔离**：NSRelay 独立门禁账号（`bcrypt` + `HttpOnly` Session）保护私有实例；NodeSeek Cookie / `Copy as cURL` 与第三方密钥均以 `AES-256-GCM` 加密存入 PostgreSQL。

## 🤖 AI 一键部署到服务器（复制即用提示词）

将下面这段提示词直接复制给任意支持终端 / SSH 的 AI 助手（如 Antigravity、Claude Code、Codex、Cursor 等），只需填好服务器和访问地址（也可留空让 AI 询问），即可全自动完成安装与验收：

````text
请帮我将开源项目 NSRelay（https://github.com/wnnz/ns-relay）部署到我的服务器上。

我的信息（没有可留空，缺项请先向我确认）：
- 服务器：<当前本机 / SSH 地址>
- 访问地址：<如 https://ns.example.com，不绑域名可填“仅 IP+端口”>

请按以下原则全自动完成部署：
1. 先探测服务器环境（系统架构、是否已有 Docker/Podman、PostgreSQL、Nginx/Caddy 及端口占用），严禁修改或影响服务器上已有的其他网站、容器、数据库和证书。
2. 结合仓库中的部署模板与 Releases，自动选择最适合当前服务器的部署方式（优先容器，其次 Linux 单二进制 + systemd）与数据库方案（有 PostgreSQL 则新建独立库，没有则自动新建持久化 PostgreSQL）。
3. 自动生成高强度随机数据库密码与 `SECRET_KEY`，配置文件权限设为 `600`，不要在回复中明文打印密码和密钥；HTTPS 访问时设 `COOKIE_SECURE=true`，纯 HTTP 设 `false`。
4. 若我提供了域名，自动配置反向代理与 HTTPS（允许至少 25MB 请求体以支持图床上传，并透传 Host 与 X-Forwarded-* 请求头）。
5. 启动后验证服务运行正常且 `/api/v1/health` 返回 `status: ok`，最后只给我访问地址、配置路径及常用日志/升级命令即可。
````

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
2. 参考 [.env.example](.env.example) 创建 `/opt/nsrelay/runtime.env`（`chmod 600`），配置 `DATABASE_URL`、`SECRET_KEY`、`PUBLIC_BASE_URL` 与 `COOKIE_SECURE=true`。
3. 将 [nsrelay.container](deploy/podman/nsrelay.container) 安装至 `/etc/containers/systemd/nsrelay.container`（默认启用 `AutoUpdate=registry`），执行 `systemctl daemon-reload && systemctl start nsrelay`。
4. 参考 [ns.conf](deploy/podman/ns.conf) 配置 Nginx HTTPS 反向代理。

## 工程规范与 AI 协作

本项目实施严格的文件模块化行数门禁与 UI 设计规范，详见 [AGENTS.md](AGENTS.md)、[docs/design.md](docs/design.md) 与 [docs/ai-guidelines.md](docs/ai-guidelines.md)。
