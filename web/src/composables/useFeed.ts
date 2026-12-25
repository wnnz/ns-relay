import { ref } from 'vue'
import { feedApi } from '@/api/feed'
import { feedCache, seedPostSummaries } from '@/lib/viewCache'
import { usePreferencesStore } from '@/stores/preferences'
import type { FeedResult } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

export function useFeed() {
  const prefs = usePreferencesStore()
  const loading = ref(false)
  const refreshing = ref(false)
  const error = ref<string | null>(null)
  const feed = ref<FeedResult>({
    category: 'all',
    page: 1,
    hasMore: false,
    source: 'auto',
    fallbackUsed: false,
    items: [],
  })

  let requestSeq = 0

  async function load(category: string, page = 1, opts?: { force?: boolean }) {
    const force = Boolean(opts?.force)
    const key = `${category}:${page}:${prefs.feedSource}`
    const cached = feedCache.get(key)

    if (cached && !force) {
      feed.value = cached.data
      error.value = null
      loading.value = false
      if (cached.fresh) {
        return
      }
    }

    const seq = ++requestSeq
    const hasDisplayData = Boolean(cached) || (feed.value.category === category && feed.value.page === page && feed.value.items.length > 0)
    loading.value = !hasDisplayData
    refreshing.value = true
    error.value = null

    try {
      const fresh = await feedApi.feed({
        category,
        page,
        source: prefs.feedSource,
        force,
      })
      if (seq !== requestSeq) return
      feed.value = fresh
      feedCache.set(key, fresh)
      seedPostSummaries(fresh.items)
    } catch (err) {
      if (seq !== requestSeq) return
      if (!hasDisplayData) {
        error.value = err instanceof ApiRequestError ? err.message : '加载帖子列表失败'
      }
    } finally {
      if (seq === requestSeq) {
        loading.value = false
        refreshing.value = false
      }
    }
  }

  return { loading, refreshing, error, feed, load }
}
