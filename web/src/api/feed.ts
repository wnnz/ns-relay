import { apiRequest } from './http'
import type {
  Category,
  CommentReactionAction,
  CommentReactionResult,
  FeedResult,
  PostDetail,
} from '@/types/feed'
import type { CollectionResult, ReadHistoryItem } from '@/types/account'

export const feedApi = {
  categories: () => apiRequest<Category[]>('/categories'),
  feed: (params: { category: string; page: number; source: string; force?: boolean }) => {
    const q = new URLSearchParams({
      category: params.category,
      page: String(params.page),
      source: params.source,
    })
    if (params.force) q.set('force', '1')
    return apiRequest<FeedResult>(`/feed?${q.toString()}`)
  },
  search: (keyword: string, page = 1, category = 'all', force = false) => {
    const q = new URLSearchParams({ q: keyword, page: String(page) })
    if (category && category !== 'all') q.set('category', category)
    if (force) q.set('force', '1')
    return apiRequest<FeedResult>(`/search?${q.toString()}`)
  },
  postDetail: (id: number, page = 1) => apiRequest<PostDetail>(`/posts/${id}?page=${page}`),
  createPost: (payload: {
    title: string
    content: string
    category: string
    rank?: number
    hidden?: string
  }) =>
    apiRequest<Record<string, unknown>>('/posts', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  editPost: (postId: number, payload: { title: string; content: string; rank: number }) =>
    apiRequest<Record<string, unknown>>(`/posts/${postId}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  createComment: (postId: number, content: string) =>
    apiRequest<Record<string, unknown>>(`/posts/${postId}/comments`, {
      method: 'POST',
      body: JSON.stringify({ content }),
    }),
  editComment: (postId: number, commentId: number, content: string) =>
    apiRequest<Record<string, unknown>>(`/posts/${postId}/comments/${commentId}`, {
      method: 'PUT',
      body: JSON.stringify({ content }),
    }),
  reactComment: (postId: number, commentId: number, action: CommentReactionAction) =>
    apiRequest<CommentReactionResult>(`/posts/${postId}/comments/${commentId}/react`, {
      method: 'POST',
      body: JSON.stringify({ action }),
    }),
  pinComment: (postId: number, commentId: number, pinned: boolean) =>
    apiRequest<{ pinned: boolean; message?: string }>(`/posts/${postId}/comments/${commentId}/pin`, {
      method: 'POST',
      body: JSON.stringify({ pinned }),
    }),
  collectPost: (
    postId: number,
    payload: { add: boolean; syncNs: boolean; title: string; category: string; author: string; summary: string },
  ) =>
    apiRequest<{ bookmarked: boolean; synced: boolean; syncNote?: string }>(`/posts/${postId}/collect`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  bookmarks: (page = 1) => apiRequest<CollectionResult>(`/library/bookmarks?page=${page}`),
  removeBookmark: (postId: number) =>
    apiRequest<{ ok: boolean }>(`/library/bookmarks/${postId}`, { method: 'DELETE' }),
  history: () => apiRequest<ReadHistoryItem[]>('/library/history'),
  clearHistory: () => apiRequest<{ ok: boolean }>('/library/history', { method: 'DELETE' }),
}
