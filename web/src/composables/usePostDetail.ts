import { ref } from 'vue'
import { feedApi } from '@/api/feed'
import type { PostDetail } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

export function usePostDetail() {
  const loading = ref(false)
  const error = ref<string | null>(null)
  const detail = ref<PostDetail | null>(null)

  async function load(postId: number, page = 1) {
    loading.value = true
    error.value = null
    try {
      detail.value = await feedApi.postDetail(postId, page)
    } catch (err) {
      error.value = err instanceof ApiRequestError ? err.message : '加载帖子详情失败'
    } finally {
      loading.value = false
    }
  }

  return { loading, error, detail, load }
}
