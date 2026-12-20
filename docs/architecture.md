# NSRelay 系统架构说明 (`docs/architecture.md`)

## 1. 运行形态

- **单二进制交付**：Vue 前端构建至 `internal/webui/dist`，通过 Go `//go:embed` 编译进单个无 CGO 二进制。
- **无状态容器**：运行于 Rootless Podman / Docker 容器，所有持久状态（门禁用户、会话、加密 NodeSeek/NodeImage 凭证、收藏缓存与阅读记录）均存储于外部 PostgreSQL 实例。
- **双层安全模型**：
  1. **门禁层（Gate Auth）**：保护私有部署实例，首次启动在 `/setup` 创建管理员账号密码（`bcrypt`），登录后颁发 `HttpOnly` 会话 Cookie。
  2. **上游凭证库（Secret Vault）**：NodeSeek Cookie 与 NodeImage API Key 经 `AES-256-GCM`（由环境变量 `SECRET_KEY` 派生 32 字节密钥）加密后存入 PostgreSQL `kv_secrets` 表，永不以明文返回前端。

## 2. REST API 契约 (`/api/v1`)

| 路径 | 方法 | 说明 |
| :--- | :--- | :--- |
| `/health` | `GET` | 健康检查（含数据库连接探活），免鉴权 |
| `/auth/status` | `GET` | 查询是否需要首次初始化及当前门禁登录态 |
| `/auth/setup` | `POST` | 首次创建门禁管理员账号 |
| `/auth/login` | `POST` | 门禁用户名/密码登录 |
| `/auth/logout` | `POST` | 销毁当前门禁会话 |
| `/auth/password` | `PUT` | 修改门禁密码 |
| `/account/status` | `GET` | 查询 NodeSeek 绑定状态与基本信息 |
| `/account/cookie` | `POST` | 智能解析 Cookie / `Copy as cURL`、探活并加密保存 |
| `/account/cookie` | `DELETE` | 解除 NodeSeek 凭证绑定 |
| `/account/checkin` | `POST` | 执行每日签到（支持随机/固定鸡腿模式） |
| `/categories` | `GET` | 获取官方板块列表 |
| `/feed` | `GET` | 获取帖子列表（`category`, `page`, `source=auto|web|rss`） |
| `/search` | `GET` | 站内搜索（`q`, `page`） |
| `/posts/{id}` | `GET` | 获取帖子详情、分页楼层与本地书签态 |
| `/posts` | `POST` | 发布新主题 |
| `/posts/{id}/comments` | `POST` | 发表评论/回复 |
| `/posts/{id}/collect` | `POST` | 同步上游收藏并更新本地书签 |
| `/notifications` | `GET` | 获取未读计数及回复/@/私信列表 |
| `/users/{uid}` | `GET` | 获取用户主页信息与近期动态 |
| `/library/bookmarks` | `GET` / `DELETE` | 本地书签管理 |
| `/library/history` | `GET` / `DELETE` | 本地阅读历史管理 |
| `/images/config` | `GET` / `POST` / `DELETE` | NodeImage API Key 配置状态、校验保存与清除 |
| `/images/upload` | `POST` | 上传图片中继至 NodeImage，返回直链与 Markdown |
| `/images` | `GET` | 查询 NodeImage 个人图床列表 |
| `/images/{id}` | `DELETE` | 删除 NodeImage 图床图片 |

## 3. PostgreSQL 数据表

迁移脚本位于 `internal/storage/postgres/migrations/001_init.sql`，启动时自动执行：
- `schema_migrations`：版本化迁移记录。
- `admin_users`：门禁管理员账号与 `bcrypt` 哈希。
- `gate_sessions`：门禁会话 Token 哈希与过期时间。
- `kv_secrets`：AES-256-GCM 密文存储（`nodeseek_cookie`、`nodeimage_api_key`）及脱敏元信息 `JSONB`。
- `local_bookmarks`：本地收藏书签。
- `read_history`：本地阅读进度与历史记录。
