export interface GateAuthStatus {
  needsSetup: boolean
  authenticated: boolean
  username?: string
}

export interface AccountInfo {
  bound: boolean
  verified: boolean
  uid?: number
  username?: string
  avatar?: string
  rank?: number
  coin?: number
  hasSession: boolean
  updatedAt?: string
  statusNote?: string
}

export interface CheckinResult {
  success: boolean
  message: string
  gain?: number
  current?: number
}

export interface AutoCheckinConfig {
  enabled: boolean
  random: boolean
  hour: number
  minute: number
  lastRunDate?: string
  lastStatus?: string
  lastMessage?: string
  lastGain?: number
  lastRunAt?: string
  updatedAt?: string
}

export interface AutoCheckinLog {
  id: number
  runDate: string
  triggerType: 'auto' | 'manual' | string
  random: boolean
  success: boolean
  gain?: number
  message: string
  createdAt: string
}

export interface AutoCheckinState {
  config: AutoCheckinConfig
  nextRunAt?: string
  timezone: string
  logs: AutoCheckinLog[]
}

export interface UserProfile {
  uid: number
  username: string
  avatar?: string
  rank: number
  coin: number
  postCount: number
  commentCount: number
  bio?: string
  readme?: string
  joinedAt?: string
}

export interface UserDiscussionItem {
  postId: number
  title: string
  category?: string
  categoryName?: string
  rank?: number
  createdAt?: string
}

export interface UserDiscussionResult {
  uid: number
  page: number
  hasMore: boolean
  items: UserDiscussionItem[]
}

export interface UserCommentItem {
  postId: number
  postTitle: string
  rank?: number
  floor: number
  page: number
  excerpt: string
  createdAt?: string
}

export interface UserCommentResult {
  uid: number
  page: number
  hasMore: boolean
  items: UserCommentItem[]
}

export interface NotificationItem {
  id: string
  rawId?: number
  type: string
  actor: string
  actorUid?: number
  actorAvatar?: string
  postId?: number
  floor?: number
  page?: number
  postTitle?: string
  excerpt: string
  read: boolean
  createdAt: string
}

export interface NotificationCounts {
  unreadTotal: number
  reply: number
  at: number
  message: number
}

export interface NotificationResponse {
  unreadTotal: number
  counts?: NotificationCounts
  kind: string
  items: NotificationItem[]
}

export interface DirectMessageItem {
  id: number
  senderId: number
  senderName: string
  avatar?: string
  fromMe: boolean
  content: string
  isMarkdown: boolean
  viewed: boolean
  createdAt: string
}

export interface DirectMessageThread {
  peerUid: number
  peerName: string
  peerAvatar?: string
  messages: DirectMessageItem[]
}

export interface Bookmark {
  postId: number
  title: string
  rank?: number
  category?: string
  author?: string
  summary?: string
  createdAt?: string
}

export interface CollectionResult {
  page: number
  hasMore: boolean
  source: string
  items: Bookmark[]
}

export interface ReadHistoryItem {
  postId: number
  title: string
  category: string
  lastPage: number
  readAt: string
}

export interface NodeImageStatus {
  configured: boolean
  source?: string
  updatedAt?: string
}

export interface UploadedImage {
  imageId: string
  filename: string
  size: number
  directUrl: string
  markdown: string
}

export interface HostedImage {
  id: string
  filename: string
  url: string
  markdown?: string
  size?: number
  createdAt?: string
}
