<script setup lang="ts">
import SearchRecentList from '@/components/search/SearchRecentList.vue'
import type { SearchHistoryItem } from '@/composables/useSearchHistory'

defineProps<{
  items: SearchHistoryItem[]
}>()

const emit = defineEmits<{
  select: [item: SearchHistoryItem]
  remove: [item: SearchHistoryItem]
  clear: []
}>()
</script>

<template>
  <div class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
    <SearchRecentList
      v-if="items.length > 0"
      :items="items"
      @select="emit('select', $event)"
      @remove="emit('remove', $event)"
      @clear="emit('clear')"
    />
    <div v-else class="py-4 text-center space-y-2">
      <p class="text-sm font-medium text-foreground">输入关键词并按回车即可检索主题</p>
      <p class="text-xs text-muted-foreground">
        支持按上方板块筛选并翻页浏览全部匹配结果（快捷键
        <kbd class="px-1.5 py-0.5 rounded-md bg-muted font-mono text-[11px]">/</kbd>
        快速直达）。
      </p>
    </div>
  </div>
</template>
