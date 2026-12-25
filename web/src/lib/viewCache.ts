import { feedApi } from '@/api/feed'
import type { CollectionResult, NotificationResponse, ReadHistoryItem, UserProfile } from '@/types/account'
import type { FeedResult, PostDetail, PostSummary } from '@/types/feed'

interface CacheEntry<T> {
  data: T
  updatedAt: number
}

export class ViewCache<T> {
  private readonly store = new Map<string, CacheEntry<T>>()

  constructor(
    private readonly maxEntries: number,
    private readonly freshMs: number,
    private readonly staleMs: number,
  ) {}

  get(key: string): { data: T; fresh: boolean } | null {
    const hit = this.store.get(key)
    if (!hit) return null
    const age = Date.now() - hit.updatedAt
    if (age > this.staleMs) {
      this.store.delete(key)
      return null
    }
    // Refresh LRU order
    this.store.delete(key)
    this.store.set(key, hit)
    return { data: hit.data, fresh: age <= this.freshMs }
  }

  set(key: string, data: T) {
    if (this.store.has(key)) {
      this.store.delete(key)
    } else if (this.store.size >= this.maxEntries) {
      const oldest = this.store.keys().next().value
      if (oldest !== undefined) this.store.delete(oldest)
    }
    this.store.set(key, { data, updatedAt: Date.now() })
  }

  invalidate(key: string) {
    this.store.delete(key)
  }

  invalidatePrefix(prefix: string) {
    for (const k of this.store.keys()) {
      if (k.startsWith(prefix)) this.store.delete(k)
    }
  }

  clear() {
    this.store.clear()
  }
}

export const feedCache = new ViewCache<FeedResult>(32, 2 * 60_000, 15 * 60_000)
export const searchCache = new ViewCache<FeedResult>(32, 15 * 60_000, 30 * 60_000)
export const postCache = new ViewCache<PostDetail>(40, 60_000, 10 * 60_000)
export const userProfileCache = new ViewCache<UserProfile>(24, 2 * 60_000, 10 * 60_000)
export const notificationsCache = new ViewCache<NotificationResponse>(6, 45_000, 5 * 60_000)
export const bookmarksCache = new ViewCache<CollectionResult>(12, 60_000, 10 * 60_000)
export const historyCache = new ViewCache<ReadHistoryItem[]>(2, 20_000, 5 * 60_000)

const postSummaryMap = new Map<number, PostSummary>()
const MAX_SUMMARIES = 250

export function seedPostSummaries(items: PostSummary[]) {
  for (const item of items) {
    if (postSummaryMap.has(item.id)) postSummaryMap.delete(item.id)
    postSummaryMap.set(item.id, item)
  }
  while (postSummaryMap.size > MAX_SUMMARIES) {
    const oldest = postSummaryMap.keys().next().value
    if (oldest === undefined) break
    postSummaryMap.delete(oldest)
  }
}

export function getSeededPostSummary(postId: number): PostSummary | undefined {
  return postSummaryMap.get(postId)
}

export function listSeededPostSummaries(limit = 18): PostSummary[] {
  const all = Array.from(postSummaryMap.values())
  return all.slice(-limit).reverse()
}

const inflightPrefetch = new Set<number>()

export function prefetchPost(postId: number) {
  if (postId <= 0 || inflightPrefetch.has(postId)) return
  const key = `${postId}:1`
  const cached = postCache.get(key)
  if (cached?.fresh) return
  inflightPrefetch.add(postId)
  void feedApi
    .postDetail(postId, 1)
    .then((detail) => {
      postCache.set(key, detail)
    })
    .catch(() => {
      // ignore silent prefetch errors
    })
    .finally(() => {
      inflightPrefetch.delete(postId)
    })
}

export function clearAllViewCaches() {
  feedCache.clear()
  searchCache.clear()
  postCache.clear()
  userProfileCache.clear()
  notificationsCache.clear()
  bookmarksCache.clear()
  historyCache.clear()
  postSummaryMap.clear()
}
