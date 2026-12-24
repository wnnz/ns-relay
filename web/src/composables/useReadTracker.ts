import { reactive } from 'vue'
import { feedApi } from '@/api/feed'

const readPages = reactive(new Map<number, number>())
let loadedOnce = false
let inflight: Promise<void> | null = null

export function ensureReadHistoryLoaded() {
  if (loadedOnce || inflight) return
  inflight = feedApi
    .history()
    .then((items) => {
      loadedOnce = true
      for (const it of items) {
        if (it.postId > 0) {
          const prev = readPages.get(it.postId) ?? 0
          readPages.set(it.postId, Math.max(prev, it.lastPage || 1))
        }
      }
    })
    .catch(() => {
      // ignore unauthenticated or transient errors
    })
    .finally(() => {
      inflight = null
    })
}

export function getLastReadPage(postId: number): number {
  return readPages.get(postId) ?? 0
}

export function markPostRead(postId: number, page = 1) {
  if (postId <= 0) return
  const prev = readPages.get(postId) ?? 0
  readPages.set(postId, Math.max(prev, Math.max(1, page)))
}

export function clearReadTracker() {
  readPages.clear()
}
