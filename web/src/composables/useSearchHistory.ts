import { ref } from 'vue'

export interface RecentSearchItem {
  keyword: string
  category: string
  categoryName: string
  ts: number
}

const STORAGE_KEY = 'nsrelay_recent_searches_v1'
const MAX_ITEMS = 12

function loadStored(): RecentSearchItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed
      .filter(
        (x): x is RecentSearchItem =>
          x && typeof x.keyword === 'string' && typeof x.category === 'string',
      )
      .slice(0, MAX_ITEMS)
  } catch {
    return []
  }
}

const items = ref<RecentSearchItem[]>(loadStored())

function persist() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items.value))
  } catch {
    // ignore storage quota errors
  }
}

export function useSearchHistory() {
  function add(keyword: string, category: string, categoryName: string) {
    const kw = keyword.trim()
    if (!kw) return
    const cat = category || 'all'
    const keyLower = kw.toLowerCase()
    items.value = [
      { keyword: kw, category: cat, categoryName: categoryName || '全部板块', ts: Date.now() },
      ...items.value.filter(
        (x) => !(x.keyword.toLowerCase() === keyLower && x.category === cat),
      ),
    ].slice(0, MAX_ITEMS)
    persist()
  }

  function remove(keyword: string, category: string) {
    const keyLower = keyword.toLowerCase()
    items.value = items.value.filter(
      (x) => !(x.keyword.toLowerCase() === keyLower && x.category === category),
    )
    persist()
  }

  function clear() {
    items.value = []
    persist()
  }

  return {
    items,
    add,
    remove,
    clear,
  }
}
