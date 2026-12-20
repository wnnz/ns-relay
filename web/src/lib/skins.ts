export type SkinId = 'default' | 'codex' | 'claude' | 'antigravity'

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

const CODEX_FAVICON = svgDataUri(
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="16" fill="#111111"/><path d="M20 22l10 10-10 10M34 42h12" fill="none" stroke="#ffffff" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/></svg>',
)

const CLAUDE_FAVICON = svgDataUri(
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="16" fill="#d97757"/><g stroke="#faf9f5" stroke-width="4.5" stroke-linecap="round"><line x1="32" y1="14" x2="32" y2="50"/><line x1="14" y1="32" x2="50" y2="32"/><line x1="19" y1="19" x2="45" y2="45"/><line x1="45" y1="19" x2="19" y2="45"/></g></svg>',
)

const ANTIGRAVITY_FAVICON = svgDataUri(
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#4f86ff"/><stop offset="100%" stop-color="#6d5dfc"/></linearGradient></defs><rect width="64" height="64" rx="16" fill="url(#g)"/><path d="M32 14L48 48h-8l-8-17-8 17h-8L32 14z" fill="#ffffff"/></svg>',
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
    id: 'codex',
    name: 'Codex 桌面版',
    shortName: 'Codex',
    description: '极简黑白代码工作台伪装',
    brandName: 'Codex',
    brandSub: 'Workspace · main',
    tabSuffix: 'Codex',
    ctaLabel: 'New thread',
    sectionTitle: 'WORKSPACES',
    nav: {
      search: 'Quick search',
      feed: 'Threads',
      notifications: 'Inbox',
      library: 'Saved',
      settings: 'Settings',
    },
    swatchLight: '#171717',
    swatchDark: '#e5e5e5',
    faviconHref: CODEX_FAVICON,
  },
  {
    id: 'claude',
    name: 'Claude 桌面版',
    shortName: 'Claude',
    description: '暖米纸张与陶土色伪装',
    brandName: 'Claude',
    brandSub: 'Projects · Desktop',
    tabSuffix: 'Claude',
    ctaLabel: 'New chat',
    sectionTitle: 'PROJECTS',
    nav: {
      search: 'Search chats',
      feed: 'Recents',
      notifications: 'Updates',
      library: 'Starred',
      settings: 'Settings',
    },
    swatchLight: '#c96442',
    swatchDark: '#da7756',
    faviconHref: CLAUDE_FAVICON,
  },
  {
    id: 'antigravity',
    name: '反重力 桌面版',
    shortName: 'Antigravity',
    description: 'Antigravity IDE 工程伪装',
    brandName: 'Antigravity',
    brandSub: 'Agent Workspace',
    tabSuffix: 'Antigravity',
    ctaLabel: 'New task',
    sectionTitle: 'WORKSPACES',
    nav: {
      search: 'Find in workspace',
      feed: 'Conversations',
      notifications: 'Activity',
      library: 'Pinned',
      settings: 'Preferences',
    },
    swatchLight: '#3b6cf5',
    swatchDark: '#6aa4ff',
    faviconHref: ANTIGRAVITY_FAVICON,
  },
]

export function normalizeSkin(input?: string): SkinId {
  if (input === 'codex' || input === 'claude' || input === 'antigravity') return input
  return 'default'
}

export function getSkinMeta(id: SkinId): SkinMeta {
  return SKINS.find((s) => s.id === id) ?? SKINS[0]
}
