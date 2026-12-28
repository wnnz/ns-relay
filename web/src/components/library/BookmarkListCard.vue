<script setup lang="ts">
import { Lock, Trash2 } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import { formatRelativeTime } from '@/lib/time'
import type { Bookmark } from '@/types/account'

defineProps<{
  items: Bookmark[]
}>()

const emit = defineEmits<{
  remove: [postId: number]
}>()
</script>

<template>
  <div class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
    <div
      v-for="item in items"
      :key="item.postId"
      class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-accent/35 transition-colors"
    >
      <RouterLink :to="`/post/${item.postId}`" class="min-w-0 flex-1 space-y-1">
        <div class="flex items-center gap-2 min-w-0">
          <p class="text-sm font-medium text-foreground line-clamp-1 hover:text-primary">
            {{ item.title }}
          </p>
          <Badge v-if="item.rank && item.rank > 0" variant="warning" class="text-[10px] px-1.5 py-0 shrink-0">
            <Lock class="h-2.5 w-2.5" />
            {{ item.rank === 255 ? '私有' : `Lv.${item.rank}` }}
          </Badge>
        </div>
        <div class="flex items-center gap-2 text-xs text-muted-foreground">
          <span class="font-mono text-[11px]">#{{ item.postId }}</span>
          <Badge v-if="item.category" variant="outline" class="text-[10px] px-1.5 py-0">{{ item.category }}</Badge>
          <span v-if="item.author">{{ item.author }}</span>
          <span v-if="item.createdAt">· {{ formatRelativeTime(item.createdAt) }}</span>
        </div>
      </RouterLink>
      <Button
        size="icon"
        variant="ghost"
        class="shrink-0"
        title="从官方收藏移除"
        aria-label="取消官方收藏"
        @click="emit('remove', item.postId)"
      >
        <Trash2 class="h-4 w-4 text-muted-foreground hover:text-destructive" />
      </Button>
    </div>
  </div>
</template>
