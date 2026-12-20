import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { feedApi } from '@/api/feed'
import { listSeededPostSummaries, seedPostSummaries } from '@/lib/viewCache'
import { useSearchHistory, type RecentSearchItem } from '@/composables/useSearchHistory'
import { useNsAccountStore } from '@/stores/nsAccount'
import type { FeedResult, PostSummary } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

export function useSearchOverlay() {
  const router = useRouter()
  const ns = useNsAccountStore()
  const history = useSearchHistory()

  const inputEl = ref<HTMLInputElement | null>(null)
  const keyword = ref('')
  const category = ref('all')
  const loading = ref(false)
  const searched = ref(false)
  const error = ref('')
  const result = ref<FeedResult | null>(null)
  const recentPosts = ref<PostSummary[]>([])

  const categoryTags = computed(() =>
    ns.categories.map((c) => ({ slug: c.slug, name: c.slug === 'all' ? '全部板块' : c.name })),
  )

  const activeCategoryName = computed(
    () => categoryTags.value.find((c) => c.slug === category.value)?.name ?? '全部板块',
  )

  watch(
    () => ns.searchModalOpen,
    async (open) => {
      if (!open) return
      category.value = ns.searchCategory || 'all'
      recentPosts.value = listSeededPostSummaries(18)
      if (ns.searchQuery.trim()) {
        keyword.value = ns.searchQuery
        ns.searchQuery = ''
        void runSearch()
      }
      await nextTick()
      inputEl.value?.focus()
      inputEl.value?.select()
    },
  )

  async function runSearch() {
    const q = keyword.value.trim()
    if (!q) return
    history.add(q, category.value, activeCategoryName.value)
    loading.value = true
    searched.value = true
    error.value = ''
    try {
      result.value = await feedApi.search(q, 1, category.value)
      seedPostSummaries(result.value.items)
    } catch (err) {
      error.value = err instanceof ApiRequestError ? err.message : '搜索失败'
    } finally {
      loading.value = false
    }
  }

  function selectCategory(slug: string) {
    category.value = slug
    ns.searchCategory = slug
    if (keyword.value.trim() && searched.value) void runSearch()
  }

  function applyRecent(item: RecentSearchItem) {
    keyword.value = item.keyword
    category.value = item.category || 'all'
    ns.searchCategory = category.value
    void runSearch()
  }

  function clearInput() {
    keyword.value = ''
    searched.value = false
    result.value = null
    error.value = ''
    inputEl.value?.focus()
  }

  function openPost(postId: number) {
    ns.searchModalOpen = false
    void router.push(`/post/${postId}`)
  }

  return {
    ns,
    history,
    inputEl,
    keyword,
    category,
    loading,
    searched,
    error,
    result,
    recentPosts,
    categoryTags,
    activeCategoryName,
    runSearch,
    selectCategory,
    applyRecent,
    clearInput,
    openPost,
  }
}
