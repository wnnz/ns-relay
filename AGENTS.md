# NSRelay AI Engineering Rules (`AGENTS.md`)

> 本文件是面向所有 AI 编码代理与开发者的**最高优先级工程规范**。在修改或新增任何代码前必须先遵守本规范；**修改任何前端代码前还必须同步必读并严格遵守 [docs/design.md](docs/design.md)**（锁定圆角阶梯、Header 等高、控件高度与静态门禁）。

## 1. 项目概览与技术栈

- **后端**：Go（纯 Go 无 CGO，单二进制 `embed.FS` 内嵌前端），路由 `chi/v5`，数据库 `PostgreSQL (pgx/v5)`，HTML 解析 `goquery`。
- **前端**：Vue 3 (`<script setup lang="ts">`) + Pinia (Setup Store) + Vue Router + `shadcn-vue` (Reka UI) + Tailwind CSS v4 + `lucide-vue-next`。
- **部署**：无状态 Rootless Podman / Docker 容器或单二进制，复用已有 PostgreSQL 实例。
- **合规红线**：严禁引入任何绕过 Cloudflare/Turnstile 人机校验、打码平台或伪造身份的代码。上游接口仅合法使用官方 RSS 与用户自行导入的会话凭证。

## 2. 硬性代码拆分与文件行数红线（严禁大型文件）

禁止将多职责逻辑塞入单个大文件，必须按领域与职责拆分模块：

| 文件类型 | 建议上限 | **硬性上限（门禁阻断）** | 拆分策略 |
| :--- | :---: | :---: | :--- |
| Go 源码 (`*.go`, 非测试) | ≤ 200 行 | **300 行** | 按子域拆分为 `handler` / `service` / `parser` / `repo` / `models`；单函数建议 ≤ 50 行，嵌套 ≤ 3 层 |
| Vue SFC (`*.vue`) | ≤ 200 行 | **280 行** | `views/` 仅做编排；业务逻辑入 `composables/`；区块拆入 `components/<domain>/`；禁止在视图直接 `fetch` |
| TypeScript (`*.ts`) | ≤ 180 行 | **250 行** | 按接口域、类型域、Store 域拆分，禁止 `utils.ts` 大杂烩 |
| CSS 样式 (`*.css`) | ≤ 180 行 | **250 行** | 按 `tokens.css` / `glass.css` / `prose.css` / `main.css` 拆分 |

- 例外目录：仅允许 `web/src/components/ui/**`（`shadcn-vue` CLI 生成组件）与 `**/testdata/**`（测试夹具）豁免行数检查。
- 每次修改完成后**必须运行体积门禁**：
  - Windows: `pwsh -File scripts/check-file-size.ps1`
  - Linux/macOS: `bash scripts/check-file-size.sh`

## 3. 分层架构约束

### Go 后端 (`cmd/` & `internal/`)
1. `internal/api/`：**薄路由层**，仅负责参数解析、调用 Service、输出统一 JSON 响应，不写 SQL、不解析 HTML。
2. `internal/auth/`：NSRelay 门禁账号鉴权（用户名/密码 + HttpOnly Session），与 NodeSeek 上游 Cookie 严格隔离。
3. `internal/nodeseek/`：上游 RSS、HTML 解析、内部 API 转发、限流、缓存与 `Copy as cURL` 解析，每个解析目标独立文件。
4. `internal/nodeimage/`：NodeImage 官方图床上传与校验独立封装，不耦合进帖子逻辑。
5. `internal/storage/`：先定义 `interfaces.go`，再在 `postgres/` 提供生产实现（含内嵌 SQL 迁移）及 `memory/` 测试实现。

### Vue 前端 (`web/src/`)
1. `api/`：纯请求定义，经由 `api/http.ts` 统一处理凭证、错误码与拦截。
2. `stores/`：使用 Pinia Setup Store（`defineStore('id', () => { ... })`），仅保存跨页面共享状态。
3. `composables/`：封装副作用、上传队列、分页、主题与视口响应逻辑。
4. `components/<domain>/`：高内聚、低耦合的展示与交互子组件，优先组合 `components/ui/` 中的 `shadcn-vue` 原语。
5. `views/`：路由级页面壳，严格保持精炼。

## 4. UI 与毛玻璃规范（强制遵循 `docs/design.md`）

- 修改或新增任何 `web/src/**` 页面与组件前，**必须先遵守 [docs/design.md](docs/design.md)** 中锁定的圆角阶梯、Header 等高契约（`52px`）、控件高度梯队、分段切换条规格与防自动填充规范。
- 必须使用 `web/src/styles/glass.css` 与 `tokens.css` 定义的语义类与变量（`.glass-panel` / `.glass-bar` / `.glass-card` / `.glass-overlay` / `.glass-pill`），禁止在业务组件中散落硬编码 `rgba(...)` 颜色，禁止使用原生 `<select>` 与 `rounded-3xl`。
- 始终同时验证**浅色与深色模式**下的文字对比度（≥ WCAG AA 4.5:1）。
- 遵循移动优先与四端断点：小屏手机 (`<390px`)、大屏手机 (`390-767px`)、平板 (`768-1023px`)、桌面 (`>=1024px`)，严禁出现横向滚动条溢出。
- 所有图标统一使用 `lucide-vue-next`，严禁用 Emoji 替代功能图标。

## 5. Git 分支管理与发版红线（强制遵守）

- ❌ **严禁直接推送到主分支（`main`）**：任何代码修改、修复或新功能，AI 代理均不得直接执行 `git push origin main`。
- ✅ **必须先推送到版本分支**：统一采用语义化版本命名 `v<major>.<minor>.<patch>`（例如 `v1.0.0`、`v1.2.3`）。提交代码前应先切换/创建对应版本分支（如 `git checkout -b v1.2.3`）并仅推送到该版本分支（`git push -u origin v1.2.3`）。
- ✅ **人工确认后才合并主分支与发版**：只有在用户明确指示「合并到主分支 / 合并 main / 发版」后，才允许将版本分支合并回 `main`、推送 `main`，并按需创建并推送 `vX.Y.Z` 标签触发 GitHub Actions 自动发版（多平台二进制 + GHCR 容器镜像）。

## 6. 完成任务前的必跑检查

1. `pwsh -File scripts/check-file-size.ps1`（或 `bash scripts/check-file-size.sh`）
2. `pwsh -File scripts/check-design-rules.ps1`（或 `bash scripts/check-design-rules.sh`）
3. `go vet ./...`
4. `go test -race ./...`（无 CGO 环境用 `go test -count=1 ./...`）
5. `npm --prefix web run type-check && npm --prefix web run build`

更多细则请参阅 [docs/design.md](docs/design.md)、[docs/ai-guidelines.md](docs/ai-guidelines.md) 与 [docs/architecture.md](docs/architecture.md)。
