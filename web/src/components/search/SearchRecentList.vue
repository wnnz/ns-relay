<script setup lang="ts">
import { Clock, Trash2, X } from 'lucide-vue-next'
import type { RecentSearchItem } from '@/composables/useSearchHistory'

defineProps<{
  items: RecentSearchItem[]
}>()

const emit = defineEmits<{
  select: [item: RecentSearchItem]
  remove: [item: RecentSearchItem]
  clear: []
}>()
</script>

<template>
  <div v-if="items.length > 0" class="space-y-2">
    <div class="flex items-center justify-between px-0.5">
      <span class="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
        <Clock class="h-3.5 w-3.5" />
        最近搜索
      </span>
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[11px] text-muted-foreground hover:text-destructive cursor-pointer"
        @click="emit('clear')"
      >
        <Trash2 class="h-3 w-3" />
        清空
      </button>
    </div>

    <div class="flex flex-wrap gap-1.5">
      <div
        v-for="item in items"
        :key="`${item.category}:${item.keyword}`"
        class="glass-pill inline-flex items-center gap-1 rounded-lg pl-2.5 pr-1 py-1 text-xs transition-colors hover:border-primary/40"
      >
        <button
          type="button"
          class="inline-flex items-center gap-1.5 cursor-pointer text-foreground hover:text-primary"
          @click="emit('select', item)"
        >
          <span class="font-medium max-w-[160px] truncate">{{ item.keyword }}</span>
          <span class="rounded-md bg-primary/12 px-1.5 py-0.5 text-[10px] font-medium text-primary leading-none">
            {{ item.categoryName }}
          </span>
        </button>
        <button
          type="button"
          aria-label="删除该条搜索记录"
          class="inline-flex h-5 w-5 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-destructive cursor-pointer"
          @click="emit('remove', item)"
        >
          <X class="h-3 w-3" />
        </button>
      </div>
    </div>
  </div>
</template>
