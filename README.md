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

如果你正在使用支持终端 / SSH 操作的 AI 编码助手（如 Antigravity、Claude Code、Codex、Cursor 等），可以直接复制下方提示词发给 AI，将开头参数替换为你的服务器信息即可全自动完成环境探测、数据库初始化、容器/二进制安装、HTTPS 反向代理与健康验收：

````text
请帮我将开源项目 NSRelay（https://github.com/wnnz/ns-relay）部署到我的 Linux 服务器上。

【我的部署信息（如未填写请先向我确认后再执行改动）】
- 服务器连接方式：<例如：ssh root@你的服务器IP，或直接在本机执行>
- 访问域名：<例如：https://ns.example.com；若暂不绑域名请填：仅 IP+端口>
- 部署方式偏好：<自动探测（优先 Podman Quadlet -> Docker Compose -> 单二进制 systemd）>
- PostgreSQL 数据库：<自动探测（优先复用服务器已有 PostgreSQL，否则新建独立 PostgreSQL 容器）>
- 反向代理方式：<自动探测（复用已有 Nginx / Caddy，否则仅提示配置）>
- 可选上游代理：<不需要则留空，例如 http://127.0.0.1:7890 或 socks5://...>

【严格执行步骤】
1. 环境只读探测（先检查，禁止盲目覆盖已有服务）
   - 检查系统架构（amd64/arm64）、可用运行时（podman / docker / systemctl）、已有 PostgreSQL 实例/容器、已有反代（nginx / caddy）及 8083 端口占用情况。
   - 若 8083 端口已被占用，自动顺延选择空闲本地端口（如 8084）。

2. 准备 PostgreSQL 数据库（NSRelay 启动后会自动执行内嵌 SQL 迁移，无需手动建表）
   - 若服务器已有 PostgreSQL：创建独立最小权限账号 `nsrelay`（使用 `openssl rand -hex 20` 生成强密码）和专属数据库 `nsrelay`（UTF8），参考仓库 `deploy/podman/init-db.sql`。
   - 若无已有 PostgreSQL：启动独立的 `postgres:16-alpine` 容器并挂载持久化数据卷，仅在内部网络或 `127.0.0.1` 暴露，不对外网开放 5432 端口。

3. 生成安全运行配置（`/opt/nsrelay/runtime.env`，权限 `chmod 600`）
   - 必填环境变量：
     - `PORT=8080`
     - `TZ=Asia/Shanghai`
     - `DATABASE_URL=postgres://nsrelay:<随机密码>@<DB主机>:5432/nsrelay?sslmode=disable`
     - `SECRET_KEY=<用 openssl rand -hex 32 生成的 64 位随机十六进制密钥>`
     - `PUBLIC_BASE_URL=<最终公网访问地址，不含末尾斜杠>`
     - `COOKIE_SECURE=true`（若未启用 HTTPS 仅用 HTTP 访问则改为 `false`）
     - `DEV_IN_MEMORY_STORE=false`
   - 如填写了上游代理，写入 `UPSTREAM_PROXY=<代理地址>`。

4. 安装并启动 NSRelay（按以下优先级自动选择）
   - 方案 A（Podman Quadlet，首选）：
     - 优先拉取官方多架构镜像 `ghcr.io/wnnz/ns-relay:latest`；若拉取失败或尚未发版，则克隆仓库并用 `Containerfile` 本地构建 `localhost/nsrelay:latest`。
     - 参考仓库 `deploy/podman/nsrelay.container` 安装 `/etc/containers/systemd/nsrelay.container`（非 root `10001:10001`、`ReadOnly=true`、`DropCapability=ALL`、`NoNewPrivileges=true`、仅映射 `127.0.0.1:<端口>:8080`、与 PostgreSQL 共享网络或通过 `host.containers.internal` 连接、启用健康检查 `/app/nsrelay healthcheck`）。
     - 执行 `systemctl daemon-reload && systemctl enable --now nsrelay`。
   - 方案 B（Docker / Docker Compose）：
     - 参考仓库 `deploy/podman/compose.yaml` 在 `/opt/nsrelay/compose.yaml` 部署 `ghcr.io/wnnz/ns-relay:latest`（同样启用非 root `10001:10001`、`read_only: true`、`cap_drop: [ALL]`、仅绑定 `127.0.0.1:<端口>:8080`），启动并设置 `restart: unless-stopped`。
   - 方案 C（Linux 单二进制 + systemd，支持 Web 界面一键自更新）：
     - 从 `https://github.com/wnnz/ns-relay/releases/latest` 下载对应架构的 `nsrelay-linux-<amd64|arm64>` 与 `checksums.txt`，执行 `sha256sum -c` 校验通过后安装至 `/opt/nsrelay/nsrelay`（`chmod +x`）。
     - 创建独立低权限系统用户 `nsrelay`（拥有 `/opt/nsrelay` 目录写权限以支持自更新）及 `/etc/systemd/system/nsrelay.service`（加载 `EnvironmentFile=/opt/nsrelay/runtime.env`，`Restart=always`），执行 `systemctl daemon-reload && systemctl enable --now nsrelay`。

5. 配置 HTTPS 反向代理（当提供了域名时）
   - 参考仓库 `deploy/podman/ns.conf` 配置反代至 `http://127.0.0.1:<端口>`：
     - 设置 `client_max_body_size 25m`（支持 NodeImage 图床中继上传）；
     - 透传 `Host`、`X-Real-IP`、`X-Forwarded-For`、`X-Forwarded-Proto`；
     - 保持 HTTPS 有效证书（浏览器的 `COOKIE_SECURE=true` 与 Web Push 推送均要求 HTTPS）；
     - 先做配置语法检查（如 `nginx -t`）无误后再 reload，严禁影响服务器上其他站点。

6. 自动化验收与交付
   - 确认服务状态为 running / active，且无启动报错日志。
   - 执行 `curl -fsS http://127.0.0.1:<端口>/api/v1/health`（以及若绑定了域名则执行 `curl -fsS https://<域名>/api/v1/health`），确认返回 `{"data":{"status":"ok",...}}`。
   - 输出简洁交付清单：访问地址、部署模式、配置文件路径、常用启停/日志/升级命令，并提醒我首次打开页面创建 NSRelay 门禁管理员账号，随后在设置页导入 NodeSeek Cookie / Copy as cURL。

【安全红线】
- 严禁修改、覆盖或删除服务器上已有的其他网站配置、容器、数据库与 SSL 证书。
- 严禁在回复中明文打印 `SECRET_KEY` 或 PostgreSQL 密码。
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
