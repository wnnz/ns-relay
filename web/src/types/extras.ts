export interface PushConfigView {
  publicBaseUrl: string
  notifyCheckin: boolean
  notifyCookieExpiry: boolean
  notifyKeywords: boolean
  tgConfigured: boolean
  tgChatId: string
  barkConfigured: boolean
  webhookConfigured: boolean
  webPushCount: number
}

export interface WebPushStatus {
  publicKey: string
  subscribedCount: number
}

export interface PushUpdateInput {
  publicBaseUrl: string
  notifyCheckin: boolean
  notifyCookieExpiry: boolean
  notifyKeywords: boolean
  tgBotToken?: string
  tgChatId?: string
  clearTg?: boolean
  barkUrl?: string
  clearBark?: boolean
  webhookUrl?: string
  webhookSecret?: string
  clearWebhook?: boolean
}

export interface WatchRule {
  id: number
  name: string
  category: string
  keywords: string
  excludeKeywords: string
  enabled: boolean
  createdAt: string
}

export interface WatchHit {
  id: number
  ruleId: number
  ruleName?: string
  postId: number
  title: string
  category: string
  author: string
  notified: boolean
  createdAt: string
}

export interface ScanSummary {
  scannedPosts: number
  newHits: number
  notified: number
}

export interface WatchOptions {
  scanWebFeed: boolean
}

export interface MuteRule {
  id: number
  kind: 'keyword' | 'category' | 'author'
  pattern: string
  createdAt: string
}

export interface BuildVersionInfo {
  version: string
  commit: string
  buildTime: string
}

export interface UpdateConfig {
  enabled: boolean
  autoApply: boolean
  notifyNewRelease: boolean
  intervalHours: number
  lastNotifiedTag?: string
}

export interface ReleaseInfo {
  tag: string
  name: string
  body: string
  htmlUrl: string
  publishedAt: string
  assetName?: string
  assetUrl?: string
  checksumUrl?: string
  imageRef: string
}

export interface UpdateStatus {
  current: BuildVersionInfo
  repo: string
  mode: 'binary' | 'webhook' | 'container' | string
  canSelfApply: boolean
  updateAvailable: boolean
  latest?: ReleaseInfo
  checkedAt?: string
  lastError?: string
  config: UpdateConfig
}

export interface UpdateApplyResult {
  applied: boolean
  mode: string
  version: string
  restarting: boolean
  message: string
}
