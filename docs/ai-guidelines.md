# AI 协作与代码拆分细则 (`docs/ai-guidelines.md`)

本文档补充 `AGENTS.md`，为 AI 代理提供可直接执行的拆分准则与代码模式。

## 1. 何时必须拆分文件

出现以下任一信号时，**立即拆分**而非继续向原文件追加代码：
- 文件超过建议行数（Go 200 行 / Vue 200 行 / TS 180 行）且还在增长；
- 一个 Vue 组件同时包含：数据拉取 + 弹窗表单 + 列表项渲染；
- 一个 Go 文件同时包含：HTTP Handler + 业务编排 + SQL 或 HTML 选择器；
- 一个函数包含超过 3 层缩进或超过 50 行逻辑。

## 2. 标准拆分范例

### Go 后端分层
```text
internal/
├── api/            # HTTP 路由、参数绑定、统一 JSON 响应
├── auth/           # NSRelay 站点门禁鉴权服务与中间件
├── config/         # 环境变量配置加载
├── crypto/         # AES-256-GCM 凭证加密、bcrypt 密码哈希
├── nodeimage/      # NodeImage 官方图床客户端与图片校验
├── nodeseek/       # NodeSeek RSS / HTML 解析 / 互动接口 / 缓存
├── storage/        # Repository 接口 + postgres 实现 + memory 测试实现
└── webui/          # embed.FS 静态 SPA 托管
```

### Vue 前端分层
```text
web/src/
├── api/            # 每个领域一个文件（feed.ts / post.ts / images.ts ...）
├── components/
│   ├── ui/         # shadcn-vue 原语（CLI 管理，不塞业务逻辑）
│   ├── layout/     # 四端导航壳与环境光背景
│   ├── feed/       # 信息流卡片、分类条、风控提示
│   ├── post/       # 帖子头部、Markdown 渲染、楼层评论、回复框
│   ├── compose/    # 发新帖弹窗与 Markdown 工具栏
│   ├── account/    # Cookie 导入、NodeImage 配置、签到卡片
│   ├── notification/
│   └── user/
├── composables/    # useFeed / usePostDetail / useImageUpload / useTheme ...
├── router/         # 路由表与门禁守卫
├── stores/         # auth / nsAccount / preferences
├── styles/         # tokens.css / glass.css / prose.css / main.css
├── types/          # 按域拆分 TypeScript 接口定义
└── views/          # 精炼的页面级编排视图
```

## 3. 安全与错误处理约定

1. **绝不记录敏感信息**：日志中严禁打印 `Cookie`、`session`、`pjwt`、`X-API-Key`、`SECRET_KEY` 或用户密码明文。
2. **错误显式分类**：上游请求失败必须区分 `UPSTREAM_CHALLENGE`（Cloudflare 质询）、`SESSION_EXPIRED`（登录态过期）、`NOT_BOUND`（未配置凭证）与 `UPSTREAM_UNAVAILABLE`（网络/上游故障），便于前端展示清晰引导或降级 RSS。
3. **Markdown 安全**：前端渲染来自上游的 HTML 或 Markdown 必须经过 `DOMPurify` 清洗，禁止裸用 `v-html`。

## 4. 禁止反模式清单

- ❌ 在 `views/*.vue` 中直接调用 `fetch()` 或手写复杂正则/DOM 操作。
- ❌ 把发帖编辑器与评论编辑器的图片上传逻辑复制粘贴两遍（必须复用 `useImageUpload.ts`）。
- ❌ 在 Go Handler 中直接拼写 SQL 或直接创建 `http.Client{}` 请求上游。
- ❌ 绕过 `scripts/check-file-size.*` 通过压缩换行为单行来规避行数限制。
- ❌ 未经用户明确许可直接向 `main` 主分支执行 `git push`（必须先推送到形如 `v1.2.3` 的版本分支，待用户确认后再合并至 `main`）。
