import { ref } from 'vue'
import { feedApi } from '@/api/feed'
import { markPostRead } from '@/composables/useReadTracker'
import { getSeededPostSummary, historyCache, postCache } from '@/lib/viewCache'
import type { PostDetail } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

function buildPreviewDetail(postId: number, page: number): PostDetail | null {
  const s = getSeededPostSummary(postId)
  if (!s) return null
  return {
    id: s.id,
    title: s.title,
    category: s.category,
    categoryName: s.categoryName,
    author: s.author,
    authorUid: s.authorUid,
    authorAvatar: s.authorAvatar,
    publishedAt: s.publishedAt,
    views: s.views,
    replies: s.replies,
    rank: s.rank,
    isReadOnly: s.isReadOnly,
    contentHtml: '',
    page,
    totalPages: page,
    collected: false,
    bookmarked: false,
    source: s.source || 'web',
    url: s.url || `https://www.nodeseek.com/post-${postId}-${page}`,
    comments: [],
  }
}

export function usePostDetail() {
  const loading = ref(false)
  const bodyLoading = ref(false)
  const error = ref<string | null>(null)
  const detail = ref<PostDetail | null>(null)

  let requestSeq = 0

  async function load(postId: number, page = 1, opts?: { force?: boolean }) {
    const force = Boolean(opts?.force)
    const key = `${postId}:${page}`
    const cached = postCache.get(key)

    if (cached && !force) {
      detail.value = cached.data
      error.value = null
      loading.value = false
      bodyLoading.value = false
      markPostRead(postId, page)
      if (cached.fresh) {
        return
      }
    } else if (!cached) {
      const preview = buildPreviewDetail(postId, page)
      detail.value = preview
      loading.value = !preview
      bodyLoading.value = Boolean(preview)
    }

    const seq = ++requestSeq
    error.value = null
    if (cached) {
      loading.value = false
      bodyLoading.value = false
    }

    try {
      const fresh = await feedApi.postDetail(postId, page)
      if (seq !== requestSeq) return
      detail.value = fresh
      postCache.set(key, fresh)
      historyCache.invalidate('all')
      markPostRead(postId, fresh.page || page)
    } catch (err) {
      if (seq !== requestSeq) return
      if (!cached) {
        let msg = err instanceof ApiRequestError ? err.message : '加载帖子详情失败'
        const seeded = getSeededPostSummary(postId)
        if (seeded?.rank && seeded.rank > 0 && (msg.includes('更高权限') || msg.includes('404'))) {
          msg =
            seeded.rank === 255
              ? '该帖为作者私有主题，当前账号无权查看'
              : `该帖需要 Lv.${seeded.rank} 及以上阅读权限，请确认已绑定满足等级要求的 NodeSeek 账号`
        }
        error.value = msg
        detail.value = null
      }
    } finally {
      if (seq === requestSeq) {
        loading.value = false
        bodyLoading.value = false
      }
    }
  }

  return { loading, bodyLoading, error, detail, load }
}
