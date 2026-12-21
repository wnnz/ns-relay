# NodeSeek 与 NodeImage 官方上游对接说明 (`docs/nodeseek-upstream.md`)

## 1. NodeSeek 官方接口与路由映射

NodeSeek 未提供公开 OpenAPI 规范，本中继仅合法使用官方公开源及官方网页端原有路由与内部 JSON 接口：

| 功能 | 上游路径 | 方式 | 数据格式 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| 官方 RSS 订阅 | `https://rss.nodeseek.com/` | `GET` | RSS 2.0 XML | 公开可读，免登录，同时作为遭遇风控时的兜底数据源 |
| 广场 / 板块列表 | `/page-{n}`、`/categories/{slug}/page-{n}` | `GET` | SSR HTML | 由 `internal/nodeseek/parser_list.go` 解析 |
| 帖子详情与楼层 | `/post-{id}-{page}` | `GET` | SSR HTML | 由 `internal/nodeseek/parser_post.go` 解析并提取页面 `csrf-token` |
| 用户资料 | `/api/account/getInfo/{uid}`、`/space/{uid}` | `GET` | JSON / HTML | 由 `internal/nodeseek/parser_user.go` 解析 |
| 每日签到 | `/api/attendance?random={true|false}` | `POST` | JSON | 需已绑定用户 Cookie |
| 发表评论 | `/api/content/new-comment` | `POST` | JSON | 需 Cookie + 16 位随机字母数字 `csrf-token` Header |
| 编辑评论 | `/api/content/edit-comment` | `POST` | JSON | `{ commentId, content, mode: "edit-comment" }` |
| 楼层互动 | `/api/statistics/{upvote,like,dislike}` | `POST` | JSON | `{ commentId, action: "add" }`（点赞 / 投喂鸡腿 / 点踩） |
| 发布新帖 | `/api/content/new-discussion` | `POST` | JSON | 需 Cookie + 16 位随机字母数字 `csrf-token` Header |
| 编辑主贴 | `/api/content/edit-discussion` | `POST` | JSON | `{ postId, title, content, rank, mode: "edit-discussion" }` |
| 收藏列表 | `/api/statistics/list-collection?page={n}` | `GET` | JSON | 返回官方分页 `collections` |
| 收藏操作 | `/api/statistics/collection` | `POST` | JSON | `{ postId, action: "add" | "remove" }` |
| 站内通知 | `/api/notification/{reply-to-me,at-me,message}/list`、`/api/notification/unread-count`、`markViewed` | `GET`/`POST` | JSON | 未读数、回复、@提及、私信列表与已读标记 |

### 登录鉴权说明
- 官方登录接口受 Cloudflare Turnstile 强校验且绑定 `nodeseek.com` 域名。
- 本项目不实现任何验证码破解/绕过逻辑，仅通过用户自行在官方站点登录后导出的 Cookie 或 `Copy as cURL` 进行会话复用。
- 内置令牌桶限流（默认 2 RPS）+ 短 TTL 缓存 + `singleflight` 合并，避免频繁请求上游。

## 2. NodeImage 官方图床接口

| 功能 | 上游路径 | 方式 | 鉴权 |
| :--- | :--- | :--- | :--- |
| 上传图片 | `https://api.nodeimage.com/api/upload` | `POST` (`multipart/form-data`, 字段 `image`) | Header `X-API-Key` |
| 图片列表 / 校验 Key | `https://api.nodeimage.com/api/v1/images` | `GET` | Header `X-API-Key` |
| 删除图片 | `https://api.nodeimage.com/api/v1/delete/{id}` | `DELETE` | Header `X-API-Key` |
