import { ref, type ComputedRef, type Ref } from 'vue'
import { feedApi } from '@/api/feed'
import { bookmarksCache, postCache } from '@/lib/viewCache'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import type { PostDetail } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

export function usePostBookmark(detail: Ref<PostDetail | null>, currentPage: ComputedRef<number>) {
  const ns = useNsAccountStore()
  const toast = useToastStore()
  const collecting = ref(false)

  async function toggleBookmark() {
    if (!detail.value || collecting.value) return
    if (!ns.account.bound) {
      toast.push('请先绑定 NodeSeek Cookie', {
        description: '收藏操作直接同步至 NodeSeek 官方收藏夹',
        variant: 'error',
      })
      ns.cookieModalOpen = true
      return
    }
    collecting.value = true
    try {
      const add = !detail.value.bookmarked
      const res = await feedApi.collectPost(detail.value.id, {
        add,
        syncNs: true,
        title: detail.value.title,
        category: detail.value.category,
        author: detail.value.author,
        summary: detail.value.title,
      })
      detail.value.bookmarked = res.bookmarked
      postCache.set(`${detail.value.id}:${currentPage.value}`, { ...detail.value })
      bookmarksCache.clear()
      toast.push(add ? '已同步至 NodeSeek 官方收藏' : '已从 NodeSeek 官方收藏移除', {
        variant: 'success',
      })
    } catch (err) {
      const msg = err instanceof ApiRequestError ? err.message : '同步官方收藏失败'
      toast.push('收藏操作失败', { description: msg, variant: 'error' })
    } finally {
      collecting.value = false
    }
  }

  return {
    collecting,
    toggleBookmark,
  }
}
