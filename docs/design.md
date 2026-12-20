# NSRelay UI Design System & AI 界面规范 (`docs/design.md`)

> 本文档是 NSRelay 前端界面的**最高优先级设计契约**，与 `AGENTS.md` 具有同等强制约束力。
> 所有 AI 编码代理与开发者在**新增或修改任何 `web/src/**` 页面与组件**前，必须先遵循本文档。
>
> **核心铁律**：
> 1. **禁止即兴发挥**：圆角、Header 高度、控件高度、间距、字号全部查表取值，禁止按感觉手写 Tailwind 魔法值。
> 2. **同心递减原则**：任何内层元素的圆角必须严格小于外层容器圆角（`r_inner = max(6px, r_outer - padding)`），杜绝“小按钮比大卡片还圆”的圆角倒挂。
> 3. **原语优先**：同一类结构（顶部 Header、分段切换条、下拉框、徽章、状态卡片）全站只允许一套规格与组件，禁止跨页面复制改写。

---

## 1. 圆角阶梯（硬性映射，禁止越档）

全站统一采用**清晰圆角矩形**视觉语言，由 `web/src/styles/main.css` 的 `@theme inline` 统一锁死像素值：

| 层级 | 唯一允许 Class | 锁定像素值 | 适用元素（完整清单） |
| :--- | :--- | :---: | :--- |
| **L1 外层表面** | `rounded-2xl` | `16px` | 全部页面顶部 Header、桌面侧边栏、平板导航栏、移动顶/底栏、主卡片、一体式列表容器、弹窗、登录/初始化卡片 |
| **L2 常规交互控件** | `rounded-xl` | `10px` | 主/次按钮（`h-9`/`h-10`）、侧边栏主导航项、社区板块网格按钮、输入框、下拉框、分段切换条外框、大头像（`>=32px`）、卡片内子容器 |
| **L3 紧凑控件 & 子项** | `rounded-lg` | `8px` | 紧凑按钮（`h-7`/`h-8`）、分段切换激活块、下拉选项行、过滤芯片（如「只看楼主」）、小头像（`24~28px`） |
| **L4 标签 & 微型徽标** | `rounded-md` | `6px` | **全站所有 Tag / Badge**（`WEB`、`RSS`、板块标签、`Lv.x`、`已连`、回复数、楼层号、快捷键 `<kbd>`） |
| **白名单圆形** | `rounded-full` | `9999px` | **仅限**：`<=10px` 状态圆点（未读红点）、`Switch` 开关轨道与圆球、纯圆形未读数字微标（高 `16px`） |

### 圆角红线
- ❌ **严禁使用 `rounded-3xl`**（在 `48~56px` 高的短栏上会退化成肥胶囊）。
- ❌ **严禁对以下元素使用 `rounded-full`**：按钮、板块格子、设置分类 Tab、分段切换条、Badge / Tag、回复数胶囊、输入框、卡片。
- ❌ **严禁圆角倒挂**：绝不允许按钮/输入框的圆角 `>= height / 2`（否则会变成胶囊），也绝不允许内层圆角 `>=` 外层容器圆角。

---

## 2. 页面顶部 Header 唯一规格（像素级等高）

全站所有路由页面（广场、帖子详情、消息通知、收藏与足迹、偏好与凭证、用户主页）的顶部 Header **必须像素级等高、结构对齐**，切换路由时顶部栏上下边界不得跳动。

> **组件约束**：应抽离并强制复用 `web/src/components/ui/PageHeader.vue`，业务视图不得自行手写 `<section class="glass-bar ...">` 覆盖高度与内边距。

| 槽位 | 强制规格 | 约束说明 |
| :--- | :--- | :--- |
| **容器外壳** | `glass-bar rounded-2xl min-h-[52px] px-3.5 py-2 flex items-center justify-between gap-2` | 单行内容时**严格锁定 `52px` 高**；仅在小屏空间不足时允许 `flex-wrap` 折行，禁止单行状态下自行改为 `py-1.5` 或 `p-3` |
| **左侧标题组** | `flex items-center gap-2 min-w-0` | 顺序固定：`GlassIconBadge(size="sm")`（或返回按钮 `h-8`） + `h1`（`text-[15px] font-semibold leading-none tracking-tight truncate`）+ 可选状态 `Badge`（`h-5 rounded-md`） |
| **禁止撑高** | 单行布局，**严禁在 Header 内堆双行副标题** | 如「管理员：admin」这类辅助信息应使用行内 `Badge` 或放入下方卡片，不得把 Header 撑到 `60px+` |
| **右侧操作组** | `flex items-center gap-1.5 shrink-0` | 所有直接子控件**严格统一 `h-8 (32px)`**：分段切换条 `h-8`、文字按钮 `Button size="sm"`（`h-8`）、图标按钮 `h-8 w-8 rounded-lg` |
| **吸顶定位** | 需随滚动悬浮的 Header（如帖子详情顶部栏）固定使用：`sticky top-[calc(3.5rem+env(safe-area-inset-top))] md:top-3 z-30` | 移动端紧贴 `MobileTopBar` 下方无遮挡，平板与桌面端距顶 `12px` |

---

## 3. 分段切换条唯一规格（`SegmentedTabs`）

广场（`智能 / 网页 / RSS`）、消息通知（`回复我的 / @ 提到我 / 站内私信`）、收藏与足迹（`官方收藏 / 阅读足迹`）、偏好设置（4 个分组）**必须共用同一套高度、字号与同心圆角**（建议封装为 `web/src/components/ui/SegmentedTabs.vue`）：

| 层级 | 强制规格 | 说明 |
| :--- | :--- | :--- |
| 外框容器 | `glass-pill inline-flex h-8 items-center rounded-xl p-[3px] gap-0.5` | 高度固定 `32px`，与 Header 右侧按钮像素对齐 |
| 单个选项 | `inline-flex h-[26px] items-center gap-1.5 rounded-lg px-2.5 text-xs font-medium leading-none whitespace-nowrap transition-colors cursor-pointer` | 高度固定 `26px`；外框 `10px` − `3px` ≈ 内框 `7~8px`（同心圆角） |
| 激活态 | `bg-primary text-primary-foreground shadow-xs` | 清晰圆角矩形高亮块，非椭圆胶囊 |
| 未激活态 | `text-muted-foreground hover:text-foreground` | 悬停平滑提亮 |
| 图标尺寸 | `h-3.5 w-3.5 shrink-0` | 全站统一 `14px` |

- ❌ 禁止在某个页面私改成 `text-[11px] py-0.5` 或 `px-3 py-1.5 rounded-full`。

---

## 4. 侧边栏与四端导航规范

### 桌面端左侧栏（`DesktopSidebar.vue`）
- 外壳：`glass-bar rounded-2xl p-3`（宽 `lg:w-60 xl:w-64`，`sticky top-3 h-[calc(100dvh-1.5rem)]`）。
- **按钮与导航项统一高度与圆角**（杜绝主按钮、导航项、板块按钮三种不同圆角）：
  - 「发布新主题」主按钮：`w-full h-9 rounded-xl text-[13px] font-medium`
  - 主导航项（广场动态 / 站内搜索 / 消息通知 / 收藏与足迹 / 偏好与凭证）：`h-9 rounded-xl px-2.5 text-[13px] font-medium`
  - 「社区板块」2 列网格按钮：`h-9 rounded-xl px-3 text-[13px] font-medium`（与导航项同高、同圆角，视觉对齐利落）
- 底部账号卡容器：`rounded-xl border border-border/60 bg-background/45 p-2.5`；内部签到双按钮统一 `h-7 rounded-lg text-[11px]`。

### 平板侧栏（`TabletNavRail.vue`）与移动端导航（`MobileTopBar` / `MobileBottomNav`）
- `MobileTopBar`：外壳 `glass-bar h-11 rounded-2xl px-2.5`，右侧按钮统一 `h-8 rounded-lg`。
- `MobileBottomNav`：外壳 `glass-bar rounded-2xl p-1`，单项 `min-h-[44px] rounded-xl`（满足移动端最小触控热区 `44×44px`）。
- `TabletNavRail`：外壳 `glass-bar rounded-2xl py-3 px-1.5`，导航按钮 `w-13 h-12 rounded-xl`。

---

## 5. 控件高度梯队与表单对齐契约

**铁律：同一水平行（`flex` / `grid`）内的所有表单控件（`Input` / `GlassSelect` / `Button` / `SegmentedTabs`）必须处于同一高度档位。**

| 档位 | 高度 | 圆角 | 适用场景 | 组件用法 |
| :--- | :---: | :---: | :--- | :--- |
| **`xs`** | `h-7` (`28px`) | `rounded-lg` | 极紧凑内联操作（帖子翻页跳页、通知单条已读、侧栏底部签到） | `Button size="sm" class="h-7"` / `GlassSelect size="xs"` |
| **`sm`** | `h-8` (`32px`) | `rounded-lg` | **所有 Header 工具栏控件**、定时签到时间选择器、弹窗次要操作 | `Button size="sm"` / `GlassSelect size="sm"` / `SegmentedTabs` |
| **`md`** | `h-9` (`36px`) | `rounded-xl` | **全站默认表单行高**（设置页规则添加、NodeImage Key、推送通道、发帖标题与板块/权限选择、侧边栏按钮） | `Input class="h-9"` / `GlassSelect size="md"` / `Button class="h-9"` |
| **`lg`** | `h-10` (`40px`) | `rounded-xl` | 独立认证页（登录页、初始化页）主表单输入框与主提交按钮 | `Input` 默认 / `Button` 默认 |

### 表单交互与安全约束
- **下拉框唯一实现**：全站严禁使用原生 `<select>`，必须使用 `web/src/components/ui/GlassSelect.vue`（基于 `reka-ui`）。
- **防浏览器自动填充**：
  - 仅真实登录与改密表单（`LoginView` / `SetupView` / `PasswordUpdateCard`）允许使用 `type="password"`，且必须显式声明 `autocomplete="current-password"` 或 `autocomplete="new-password"`。
  - 所有第三方密钥（NodeImage API Key、Telegram Token、Bark URL、Webhook URL/Secret）必须使用 `<Input secret name="..." />`（渲染为 `type="text"` + `.secret-input` 遮罩 + 全量防填充属性）。
  - 所有搜索框、帖子标题、关键词、屏蔽规则输入框必须加 `no-autofill` 与语义 `name`。

---

## 6. 间距节奏、卡片、列表与弹窗规格

### 页面与卡片间距
| 元素 | 强制规格 | 说明 |
| :--- | :--- | :--- |
| 路由视图根容器 | `space-y-3` (`12px`) | 全站所有 `views/*.vue` 唯一垂直节奏，禁止混用 `space-y-2.5` 与 `space-y-4` |
| 独立内容卡片（设置/正文/资料） | `glass-card rounded-2xl p-4 sm:p-5 space-y-3.5` | 卡片头：`flex items-center justify-between gap-2`，左侧图标 + `h2(text-sm font-semibold)`，右侧状态 `Badge` |
| 一体式列表容器（广场/通知/收藏/评论） | `glass-card rounded-2xl divide-y divide-border/55 overflow-hidden` | 列表优先用一体式玻璃容器 + 细分割线，避免把几十行拆成独立悬浮碎卡 |
| 列表单行内边距 | `px-3.5 py-2.5 sm:px-4 sm:py-3` | 悬浮态统一 `hover:bg-accent/35 transition-colors` |
| 状态卡片（加载/空态/报错/未绑定） | `glass-card rounded-2xl p-8 text-center space-y-3` | 建议复用 `StateCard.vue`，禁止有的 `p-5`、有的 `p-6`、有的 `p-8` |
| 底部翻页栏 | `flex items-center justify-between pt-0.5` | 左右 `Button size="sm" variant="secondary"`，中间 `font-mono text-xs text-muted-foreground` |

### 弹窗宽度档位（`GlassDialog` / 独立浮层）
| 档位 | 宽度与最大高度 | 适用弹窗 |
| :--- | :--- | :--- |
| **紧凑型** | `max-w-lg` | 快捷命令面板（`Ctrl+K`）、二次确认弹窗 |
| **标准型** | `max-w-2xl max-h-[84dvh]` | 全局悬浮搜索框、Cookie 导入、我的图库 |
| **宽幅创作型** | `w-[calc(100%-1.5rem)] sm:w-[92vw] max-w-4xl max-h-[92dvh]` | 发布新主题等长文编辑器弹窗（编辑区最小高度 `min-h-[280px] sm:min-h-[380px]`） |

---

## 7. 毛玻璃材质、双层彩透图标与色彩规范

### 5 级语义毛玻璃表面（定义于 `tokens.css` & `glass.css`）
| 语义类 | 视觉层次 | 唯一适用场景 |
| :--- | :--- | :--- |
| `.glass-panel` | 内嵌轻雾面 | 卡片内部统计格、预览区、内联提示盒 |
| `.glass-card` | 主内容磨砂面 | 页面主卡片、列表容器、帖子正文（可点击卡片叠加 `.glass-card-interactive`） |
| `.glass-bar` | 高亮导航磨砂面 | 页面顶部 Header、桌面侧边栏、移动顶/底栏、吸顶操作条 |
| `.glass-overlay` | 高透悬浮磨砂面 | 模态弹窗、悬浮搜索框、下拉菜单 Portal、登录/初始化卡片 |
| `.glass-pill` | 轻量控件底托 | 分段切换条外框、`Button variant="secondary"`、筛选标签底色 |

### 双层彩透图标（`GlassIconBadge.vue`）语义色盘
- `blue`：品牌标识、广场、悬浮搜索、阅读足迹
- `emerald`：消息通知、健康在线状态、签到成功
- `amber`：官方收藏、每日定时签到、鸡腿/积分
- `violet`：偏好设置、蹲鸡监控、内容净化、NodeImage 图床
- `rose`：门禁安全密码、危险操作、Cookie 过期告警

### 材质与可访问性红线
- ❌ 业务组件（`views/`、`components/<domain>/`）严禁出现硬编码 `rgba(...)`、`hsla(...)` 或零散 `backdrop-blur-*`，必须统一通过 `tokens.css` + `glass.css` 语义类控制。
- ❌ 严禁使用 Emoji 替代功能图标，全站图标统一来自 `lucide-vue-next`。
- ✅ 浅色模式与深色模式必须同时验收，正文与次要文本均须满足 **WCAG AA ≥ 4.5:1** 对比度。

---

## 8. 排版尺度、图标尺寸与 `z-index` 分层

### 排版与图标尺度
| 语义角色 | 字号 / 字重 / 行高 | 配套图标尺寸 |
| :--- | :--- | :---: |
| 页面 Header 标题 (`h1`) | `text-[15px] sm:text-base font-semibold leading-none tracking-tight` | `GlassIconBadge size="sm"` (`24px`) 或 `h-4 w-4` |
| 卡片区块标题 (`h2`) | `text-sm font-semibold leading-snug` | `h-4 w-4` 或 `GlassIconBadge size="sm"` |
| 帖子列表标题 / 正文 | `text-[13.5px] sm:text-[14.5px] font-medium leading-snug` | `h-3.5 w-3.5` |
| 导航项 / 表单输入 / 正文说明 | `text-xs sm:text-[13px] leading-relaxed` | `h-3.5 w-3.5` |
| 元数据 / 相对时间 / 统计数字 | `text-[11px] font-mono text-muted-foreground` | `h-3 w-3` |
| 徽章 / Tag 文字 | `text-[10.5px] sm:text-[11px] font-medium leading-none` | `h-3 w-3` |

### `z-index` 严格分层（禁止随意写 `z-[999]`）
| 层级 | Class | 归属元素 |
| :--- | :---: | :--- |
| 背景层 | `-z-10` | `AmbientBackdrop` 环境光球 |
| 吸顶栏层 | `z-30` | `MobileTopBar`、帖子详情吸顶操作栏 |
| 固定壳层 | `z-40` | `MobileBottomNav`、`ScrollToTop` |
| 浮层弹窗层 | `z-50` | `GlassDialog`、`SearchOverlayModal`、`CommandPalette` |
| 弹窗内菜单层 | `z-[70]` | `GlassSelect` Portal 下拉菜单 |
| 全局提示层 | `z-[80]` | `ToastHost` 消息提示 |

---

## 9. 四端响应式断点规范

| 断点名称 | 宽度范围 | 布局与验收要点 |
| :--- | :--- | :--- |
| 小屏手机 | `< 390px` | 单栏流式布局；顶栏文字可省略只留图标；严禁出现横向滚动条 |
| 大屏手机 | `390px – 767px` | 顶部 `MobileTopBar` + 底部 `MobileBottomNav`；底部预留 `pb-20` 避让安全区 |
| 平板 | `768px – 1023px` | 左侧 `TabletNavRail (68px)` + 右侧单主栏 |
| 桌面 | `>= 1024px` | 左侧合并式 `DesktopSidebar (240~256px)` + 右侧单主栏（`max-w-[960px]`） |

---

## 10. 常见漂移反模式对照表（AI 必看）

| 反模式（❌ 禁止） | 正确做法（✅ 必须） |
| :--- | :--- |
| 不同页面 Header 各自写 `py-1.5`、`py-2`、`p-3` | 统一复用 `PageHeader` 或严格 `min-h-[52px] px-3.5 py-2 rounded-2xl` |
| Header 里塞双行副标题导致比广场 Header 矮/高一截 | Header 永远单行，次要状态改用行内 `Badge` |
| 按钮用 `rounded-xl (18px)` 变成全胶囊、Tag 用 `rounded-full` | 严格走圆角阶梯：容器 `16px` > 按钮 `10px` > 小项 `8px` > Tag `6px` |
| 广场和通知的分段切换条字号、高度、padding 不一致 | 全部复用统一 `h-8 / h-[26px]` 的 `SegmentedTabs` |
| 同一行表单里 `Input (h-10)` 配 `GlassSelect (h-9)` 配 `Button (h-8)` | 同一行统一为 `h-9`（表单行）或 `h-8`（Header 工具栏） |
| 第三方 API Key 用 `type="password"` 导致浏览器自动填管理员账号 | 改用 `<Input secret />`，并在相邻普通输入框加 `no-autofill` |
| 业务组件里写原生 `<select>` 或硬编码 `rgba(...)` | 改用 `<GlassSelect />` 与 `glass.css` 语义类 |

---

## 11. AI 交付前视觉一致性自检清单

每次修改前端页面或组件后，**提交前必须逐条核对**：

- [ ] **Header 等高**：本页顶部栏是否为 `min-h-[52px] px-3.5 py-2 glass-bar rounded-2xl`，且右侧按钮/切换条全为 `h-8`？
- [ ] **圆角单调递减**：全文件是否无 `rounded-3xl`？是否无白名单外的 `rounded-full`？按钮与 Tag 是否均为清晰圆角矩形？
- [ ] **同行等高**：所有水平排布的表单/工具栏控件高度是否完全一致？
- [ ] **原语复用**：下拉框是否全部为 `GlassSelect`？密钥与关键词输入框是否已防自动填充？
- [ ] **双主题 & 四端**：浅色/深色模式对比度是否达标？375px / 430px / 820px / 1440px 四端是否均无横向溢出？
- [ ] **门禁通过**：已运行 `scripts/check-file-size.*`、`scripts/check-design-rules.*` 与 `npm --prefix web run type-check && npm --prefix web run build`。
