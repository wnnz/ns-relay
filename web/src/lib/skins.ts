export type SkinId = 'default' | 'antigravity' | 'codex'

export interface SkinMeta {
  id: SkinId
  name: string
  shortName: string
  description: string
  brandName: string
  brandSub: string
  tabSuffix: string
  ctaLabel: string
  sectionTitle: string
  nav: {
    search: string
    feed: string
    notifications: string
    library: string
    settings: string
  }
  swatchLight: string
  swatchDark: string
  faviconHref: string
}

function svgDataUri(svg: string): string {
  return `data:image/svg+xml,${encodeURIComponent(svg)}`
}

const ANTIGRAVITY_FAVICON = svgDataUri(
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="16" fill="#1f2328"/><path d="M32 13L50 51h-8.5l-4.2-9.5H26.7L22.5 51H14L32 13zm0 14.5-3.4 7.8h6.8L32 27.5z" fill="#ffffff"/></svg>',
)

const CODEX_FAVICON = svgDataUri(
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="15" fill="#141416"/><path d="M18 23l11 9-11 9" fill="none" stroke="#ececec" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/><path d="M33 41h13" fill="none" stroke="#3b82f6" stroke-width="5" stroke-linecap="round"/></svg>',
)

export const SKINS: SkinMeta[] = [
  {
    id: 'default',
    name: '默认毛玻璃',
    shortName: '默认',
    description: 'NSRelay 液态磨砂质感',
    brandName: 'NSRelay',
    brandSub: 'NodeSeek 私人中继',
    tabSuffix: 'NSRelay',
    ctaLabel: '发布新主题',
    sectionTitle: '社区板块',
    nav: {
      search: '站内搜索',
      feed: '广场动态',
      notifications: '消息通知',
      library: '收藏与足迹',
      settings: '偏好与凭证',
    },
    swatchLight: '#1d5fa7',
    swatchDark: '#38bdf8',
    faviconHref: '/icon.svg?v=2',
  },
  {
    id: 'antigravity',
    name: '反重力 桌面版',
    shortName: 'Antigravity',
    description: 'Antigravity 2.0 桌面工作台伪装',
    brandName: 'Antigravity',
    brandSub: 'Agent Workspace',
    tabSuffix: 'Antigravity',
    ctaLabel: '新建会话',
    sectionTitle: '项目',
    nav: {
      search: '搜索会话',
      feed: '自动化',
      notifications: '插件通知',
      library: 'Powertools',
      settings: '设置',
    },
    swatchLight: '#2c313a',
    swatchDark: '#6aa4ff',
    faviconHref: ANTIGRAVITY_FAVICON,
  },
  {
    id: 'codex',
    name: 'Codex 桌面版',
    shortName: 'Codex',
    description: 'OpenAI Codex 桌面端 1:1 伪装',
    brandName: 'Codex',
    brandSub: 'Workspace',
    tabSuffix: 'Codex',
    ctaLabel: '新聊天',
    sectionTitle: '项目',
    nav: {
      search: '代码审查',
      feed: '自动化',
      notifications: '插件',
      library: '资料空间',
      settings: '技能与设置',
    },
    swatchLight: '#18181b',
    swatchDark: '#3b82f6',
    faviconHref: CODEX_FAVICON,
  },
]

export const CODEX_BOARD_TITLES: Record<string, string> = {
  all: '全局工作区动态巡检',
  daily: '日常构建与社区日志',
  tech: '技术架构与运维排障',
  info: '情报订阅与版本通告',
  review: '测评基准与链路分析',
  trade: '交易配额与实例流转',
  carpool: '拼车集群与共享节点',
  promotion: '推广发布与资源看板',
  life: '生活节律与日常状态',
  dev: '开发模块编译与联调',
  'photo-share': '贴图快照与视觉产物',
  photo: '贴图快照与视觉产物',
  expose: '曝光审计与异常追踪',
  inside: '内版受限上下文调阅',
  sandbox: '沙盒环境隔离验证',
}

export function isWorkspaceSkin(id: SkinId): boolean {
  return id === 'antigravity' || id === 'codex'
}

export function normalizeSkin(input?: string): SkinId {
  if (input === 'antigravity' || input === 'codex') return input
  return 'default'
}

export function getSkinMeta(id: SkinId): SkinMeta {
  return SKINS.find((s) => s.id === id) ?? SKINS[0]
}
