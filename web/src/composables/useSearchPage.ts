import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { feedApi } from '@/api/feed'
import { searchCache, seedPostSummaries } from '@/lib/viewCache'
import { useSearchHistory, type RecentSearchItem } from '@/composables/useSearchHistory'
import { useNsAccountStore } from '@/stores/nsAccount'
import type { FeedResult } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

function emptyResult(category = 'all'): FeedResult {
  return {
    category,
    page: 1,
    hasMore: false,
    source: 'web',
    fallbackUsed: false,
    items: [],
  }
}

export function buildSearchQuery(q: string, category: string, page = 1): Record<string, string> {
  const out: Record<string, string> = {}
  const trimmed = q.trim()
  if (trimmed) out.q = trimmed
  if (category && category !== 'all') out.category = category
  if (trimmed && page > 1) out.page = String(page)
  return out
}

export function useSearchPage() {
  const route = useRoute()
  const router = useRouter()
  const ns = useNsAccountStore()
  const history = useSearchHistory()

  // Freeze route-derived parameters while navigated away (e.g. viewing a post detail underneath swipe stack)
  const activeQuery = ref(typeof route.query.q === 'string' ? route.query.q.trim() : '')
  const activeCategory = ref(
    typeof route.query.category === 'string' && route.query.category ? route.query.category : 'all',
  )
  const currentPage = ref(Math.max(1, Number(route.query.page || 1)))

  watch(
    () => [route.name, route.query.q, route.query.category, route.query.page] as const,
    ([name, q, cat, p]) => {
      if (name !== 'search') return
      activeQuery.value = typeof q === 'string' ? q.trim() : ''
      activeCategory.value = typeof cat === 'string' && cat ? cat : 'all'
      currentPage.value = Math.max(1, Number(p || 1))
    },
    { immediate: true },
  )

  const draftKeyword = ref(activeQuery.value)
  const loading = ref(false)
  const refreshing = ref(false)
  const error = ref('')
  const result = ref<FeedResult>(emptyResult(activeCategory.value))
  const loadedKey = ref('')

  let requestSeq = 0
  let inflightKey = ''

  const activeCategoryName = computed(() => {
    if (activeCategory.value === 'all') return '全部板块'
    return ns.categories.find((c) => c.slug === activeCategory.value)?.name ?? '全部板块'
  })

  watch(activeQuery, (q) => {
    draftKeyword.value = q
  })

  async function loadSearch(opts?: { force?: boolean; showSkeleton?: boolean }) {
    const q = activeQuery.value
    const cat = activeCategory.value
    const page = currentPage.value
    if (!q) {
      result.value = emptyResult(cat)
      loadedKey.value = ''
      error.value = ''
      loading.value = false
      refreshing.value = false
      return
    }

    const force = Boolean(opts?.force)
    const cacheKey = `${cat}:${page}:${q.toLowerCase()}`
    if (!force && inflightKey === cacheKey) {
      return
    }
    const isSameKey = loadedKey.value === cacheKey
    // Returning from a post to the exact same already-loaded search query must never re-run a slow search
    if (!force && isSameKey && !error.value) {
      loading.value = false
      refreshing.value = false
      return
    }

    const cached = searchCache.get(cacheKey)
    if (cached && !force) {
      result.value = cached.data
      loadedKey.value = cacheKey
      error.value = ''
      loading.value = false
      refreshing.value = false
      return
    }

    const seq = ++requestSeq
    inflightKey = cacheKey
    error.value = ''
    if (opts?.showSkeleton || (!cached && !isSameKey)) {
      if (!isSameKey) {
        result.value = emptyResult(cat)
      }
      loading.value = true
      refreshing.value = false
    } else {
      refreshing.value = true
      loading.value = false
    }

    if (page === 1) {
      history.add(q, cat, activeCategoryName.value)
    }

    try {
      const fresh = await feedApi.search(q, page, cat, force)
      if (seq !== requestSeq) return
      result.value = fresh
      loadedKey.value = cacheKey
      if (!fresh.fallbackUsed && !fresh.notice) {
        searchCache.set(cacheKey, fresh)
      } else {
        searchCache.invalidate(cacheKey)
      }
      seedPostSummaries(fresh.items)
    } catch (err) {
      if (seq !== requestSeq) return
      if (!cached && !isSameKey) {
        error.value = err instanceof ApiRequestError ? err.message : '搜索请求失败'
      }
    } finally {
      if (seq === requestSeq) {
        inflightKey = ''
        loading.value = false
        refreshing.value = false
      }
    }
  }

  function submitForm() {
    const q = draftKeyword.value.trim()
    if (!q) return
    if (q === activeQuery.value && currentPage.value === 1) {
      void loadSearch({ force: true, showSkeleton: true })
      return
    }
    searchCache.invalidate(`${activeCategory.value}:1:${q.toLowerCase()}`)
    void router.push({ path: '/search', query: buildSearchQuery(q, activeCategory.value, 1) })
  }

  function clearSearch() {
    draftKeyword.value = ''
    if (activeQuery.value) {
      void router.push({ path: '/search', query: buildSearchQuery('', activeCategory.value, 1) })
    }
  }

  function selectCategory(slug: string) {
    const q = draftKeyword.value.trim() || activeQuery.value
    void router.push({ path: '/search', query: buildSearchQuery(q, slug, 1) })
  }

  function applyRecent(item: RecentSearchItem) {
    draftKeyword.value = item.keyword
    void router.push({ path: '/search', query: buildSearchQuery(item.keyword, item.category || 'all', 1) })
  }

  function goPage(next: number) {
    if (!activeQuery.value || next < 1) return
    void router.push({ path: '/search', query: buildSearchQuery(activeQuery.value, activeCategory.value, next) })
    document.getElementById('ag-scroll-pane')?.scrollTo({ top: 0, behavior: 'smooth' })
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  return {
    ns,
    history,
    activeQuery,
    activeCategory,
    activeCategoryName,
    currentPage,
    draftKeyword,
    loading,
    refreshing,
    error,
    result,
    loadSearch,
    submitForm,
    clearSearch,
    selectCategory,
    applyRecent,
    goPage,
  }
}
