<script setup lang="ts">
import { formatRelativeTime } from '@/lib/time'
import type { ReadHistoryItem } from '@/types/account'

defineProps<{
  items: ReadHistoryItem[]
}>()
</script>

<template>
  <div class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
    <RouterLink
      v-for="item in items"
      :key="item.postId"
      :to="`/post/${item.postId}?page=${item.lastPage}`"
      class="block px-4 py-3 hover:bg-accent/35 transition-colors space-y-1"
    >
      <p class="text-sm font-medium text-foreground line-clamp-1">{{ item.title }}</p>
      <p class="text-xs text-muted-foreground">
        上次阅读至第 {{ item.lastPage }} 页 · {{ formatRelativeTime(item.readAt) }}
      </p>
    </RouterLink>
  </div>
</template>
