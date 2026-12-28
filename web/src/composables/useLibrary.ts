import { computed, ref } from 'vue'
import { Bookmark, Clock } from 'lucide-vue-next'
import { feedApi } from '@/api/feed'
import { bookmarksCache, historyCache, postCache } from '@/lib/viewCache'
import { clearReadTracker } from '@/composables/useReadTracker'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import type { Bookmark as BookmarkModel, ReadHistoryItem } from '@/types/account'
import { ApiRequestError } from '@/types/api'

export type LibraryTab = 'bookmarks' | 'history'

export function useLibrary() {
  const ns = useNsAccountStore()
  const toast = useToastStore()

  const tab = ref<LibraryTab>('bookmarks')
  const page = ref(1)
  const hasMore = ref(false)
  const loadingBookmarks = ref(false)
  const bookmarkError = ref('')
  const bookmarks = ref<BookmarkModel[]>([])
  const history = ref<ReadHistoryItem[]>([])

  let bookmarkSeq = 0
  let historySeq = 0

  const tabItems = computed(() => [
    {
      value: 'bookmarks' as const,
      label: `官方收藏 (${bookmarks.value.length})`,
      shortLabel: `收藏 (${bookmarks.value.length})`,
      icon: Bookmark,
    },
    {
      value: 'history' as const,
      label: `阅读足迹 (${history.value.length})`,
      shortLabel: `足迹 (${history.value.length})`,
      icon: Clock,
    },
  ])

  async function loadBookmarks(targetPage = page.value, force = false) {
    const seq = ++bookmarkSeq
    if (!ns.account.bound) {
      bookmarks.value = []
      hasMore.value = false
      bookmarkError.value = ''
      loadingBookmarks.value = false
      return
    }
    const key = `p:${targetPage}`
    const cached = bookmarksCache.get(key)
    if (cached && !force) {
      bookmarks.value = cached.data.items
      page.value = cached.data.page
      hasMore.value = cached.data.hasMore
      bookmarkError.value = ''
      loadingBookmarks.value = false
      if (cached.fresh) return
    }

    loadingBookmarks.value = !cached
    bookmarkError.value = ''
    try {
      const res = await feedApi.bookmarks(targetPage)
      bookmarksCache.set(key, res)
      if (seq !== bookmarkSeq) return
      bookmarks.value = res.items
      page.value = res.page
      hasMore.value = res.hasMore
    } catch (err) {
      if (seq !== bookmarkSeq) return
      if (!cached) {
        bookmarkError.value = err instanceof ApiRequestError ? err.message : '同步官方收藏失败'
      }
    } finally {
      if (seq === bookmarkSeq) loadingBookmarks.value = false
    }
  }

  async function loadHistory(force = false) {
    const seq = ++historySeq
    const cached = historyCache.get('all')
    if (cached && !force) {
      history.value = cached.data
      if (cached.fresh) return
    }
    try {
      const res = await feedApi.history()
      historyCache.set('all', res)
      if (seq !== historySeq) return
      history.value = res
    } catch {
      if (seq !== historySeq) return
      if (!cached) history.value = []
    }
  }

  async function removeBookmark(id: number) {
    try {
      await feedApi.removeBookmark(id)
      bookmarks.value = bookmarks.value.filter((item) => item.postId !== id)
      bookmarksCache.clear()
      postCache.invalidatePrefix(`${id}:`)
      toast.push('已从 NodeSeek 官方收藏中移除', { variant: 'success' })
    } catch (err) {
      const msg = err instanceof ApiRequestError ? err.message : '移除失败'
      toast.push('取消收藏失败', { description: msg, variant: 'error' })
    }
  }

  async function clearHistory() {
    try {
      await feedApi.clearHistory()
      history.value = []
      historyCache.clear()
      clearReadTracker()
      toast.push('已清空阅读足迹')
    } catch (err) {
      const msg = err instanceof ApiRequestError ? err.message : '清空失败'
      toast.push('清空足迹失败', { description: msg, variant: 'error' })
    }
  }

  return {
    ns,
    tab,
    page,
    hasMore,
    loadingBookmarks,
    bookmarkError,
    bookmarks,
    history,
    tabItems,
    loadBookmarks,
    loadHistory,
    removeBookmark,
    clearHistory,
  }
}
