import { ref } from 'vue'
import { feedApi } from '@/api/feed'
import { usePreferencesStore } from '@/stores/preferences'
import type { FeedResult } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

export function useFeed() {
  const prefs = usePreferencesStore()
  const loading = ref(false)
  const error = ref<string | null>(null)
  const feed = ref<FeedResult>({
    category: 'all',
    page: 1,
    hasMore: false,
    source: 'auto',
    fallbackUsed: false,
    items: [],
  })

  async function load(category: string, page = 1) {
    loading.value = true
    error.value = null
    try {
      feed.value = await feedApi.feed({
        category,
        page,
        source: prefs.feedSource,
      })
    } catch (err) {
      error.value = err instanceof ApiRequestError ? err.message : '加载帖子列表失败'
    } finally {
      loading.value = false
    }
  }

  return { loading, error, feed, load }
}
