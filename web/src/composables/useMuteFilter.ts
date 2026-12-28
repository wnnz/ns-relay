import { computed, ref, type Ref } from 'vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import type { PostSummary } from '@/types/feed'

export function useMuteFilter(items: Ref<PostSummary[]>, activeCategory: Ref<string>) {
  const ns = useNsAccountStore()
  const showMuted = ref(false)

  const filteredItems = computed(() => {
    if (showMuted.value || ns.muteRules.length === 0) return items.value
    return items.value.filter((post) => {
      const titleLower = post.title.toLowerCase()
      const authorLower = post.author.toLowerCase()
      for (const rule of ns.muteRules) {
        const pattern = rule.pattern.toLowerCase()
        if (rule.kind === 'keyword' && titleLower.includes(pattern)) return false
        if (rule.kind === 'author' && authorLower === pattern) return false
        if (rule.kind === 'category' && activeCategory.value === 'all' && post.category === pattern) {
          return false
        }
      }
      return true
    })
  })

  const mutedCount = computed(() => Math.max(0, items.value.length - filteredItems.value.length))

  return {
    showMuted,
    filteredItems,
    mutedCount,
  }
}
