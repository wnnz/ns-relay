export interface Category {
  slug: string
  name: string
  description: string
  accent: string
}

export interface PostSummary {
  id: number
  title: string
  category: string
  categoryName: string
  author: string
  authorUid?: number
  authorAvatar?: string
  summary?: string
  views: number
  replies: number
  isPinned?: boolean
  isFeatured?: boolean
  publishedAt: string
  publishedUnix?: number
  url: string
  source: string
}

export interface FeedResult {
  category: string
  page: number
  hasMore: boolean
  source: string
  fallbackUsed: boolean
  notice?: string
  items: PostSummary[]
}

export interface CommentItem {
  id: string
  floor: number
  author: string
  authorUid?: number
  authorAvatar?: string
  isOp?: boolean
  contentHtml: string
  createdAt: string
}

export interface PostDetail {
  id: number
  title: string
  category: string
  categoryName: string
  author: string
  authorUid?: number
  authorAvatar?: string
  publishedAt: string
  views: number
  replies: number
  rank?: number
  contentHtml: string
  contentMarkdown?: string
  page: number
  totalPages: number
  collected: boolean
  bookmarked: boolean
  source: string
  notice?: string
  url: string
  comments: CommentItem[]
}
