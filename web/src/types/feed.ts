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
  rank?: number
  isPinned?: boolean
  isFeatured?: boolean
  isReadOnly?: boolean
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

export type CommentReactionAction = 'upvote' | 'like' | 'dislike'

export interface CommentReactionResult {
  action: CommentReactionAction
  current: number
  coin?: number
  message?: string
}

export interface CommentItem {
  id: string
  commentId?: number
  floor: number
  author: string
  authorUid?: number
  authorAvatar?: string
  isOp?: boolean
  isMe?: boolean
  isHot?: boolean
  isPinned?: boolean
  markdown?: string
  contentHtml: string
  createdAt: string
  editedAt?: string
  upvoteCount?: number
  likeCount?: number
  dislikeCount?: number
  upvoted?: boolean
  liked?: boolean
  disliked?: boolean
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
  isReadOnly?: boolean
  opCommentId?: number
  collectionCount?: number
  upvoteCount?: number
  likeCount?: number
  dislikeCount?: number
  upvoted?: boolean
  liked?: boolean
  disliked?: boolean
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
